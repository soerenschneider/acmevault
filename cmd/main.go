package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"os/user"
	"path"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/acmevault/internal"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/internal/metrics"
	"github.com/soerenschneider/acmevault/internal/server"
	"github.com/soerenschneider/acmevault/internal/server/acme"
	"github.com/soerenschneider/acmevault/pkg/certstorage/vault"
	"golang.org/x/term"
)

func main() {
	configPath := parseCli()
	log.Info().Msgf("acmevault-server version %s, commit %s", internal.BuildVersion, internal.CommitHash)
	conf, err := config.GetConfig(configPath)
	if err != nil {
		log.Fatal().Err(err).Msgf("Could not load config")
	}

	if err := conf.Validate(); err != nil {
		log.Fatal().Err(err).Msgf("Invalid configuration provided")
	}
	setupLogLevel(conf.Verbose)

	deps := buildDeps(conf)
	run(conf, deps)
}

const (
	envConfFile = "ACMEVAULT_CONFIG_FILE"
	cliConfFile = "config"
	cliVersion  = "version"
)

func parseCli() (configFile string) {
	flag.StringVar(&configFile, cliConfFile, os.Getenv(envConfFile), "path to the config file")
	version := flag.Bool(cliVersion, false, "Print version and exit")
	flag.Parse()

	if *version {
		fmt.Printf("%s (revision %s)", internal.BuildVersion, internal.CommitHash)
		os.Exit(0)
	}

	if len(configFile) == 0 {
		log.Fatal().Msgf("No config file specified, use flag '-%s' or env var '%s'", cliConfFile, envConfFile)
	}

	if strings.HasPrefix(configFile, "~/") {
		configFile = path.Join(getUserHomeDirectory(), configFile[2:])
	}

	return
}

// startTokenRenewal logs in to vault, keeps renewing the token in the background and blocks until the first
// login succeeded.
func startTokenRenewal(ctx context.Context, renewer *vault.TokenRenewer) {
	appFatalErrors := make(chan error, 1)
	vaultAuthReady := &sync.WaitGroup{}
	vaultAuthReady.Add(1)
	go renewer.StartTokenRenewal(ctx, vaultAuthReady, appFatalErrors)

	vaultLoginWait := make(chan struct{})
	go func() {
		log.Info().Msg("Waiting for vault login to succeed...")
		vaultAuthReady.Wait()
		close(vaultLoginWait)
	}()

	select {
	case <-vaultLoginWait:
		log.Info().Msg("Login to vault succeeded")
	case <-time.After(60 * time.Second):
		log.Fatal().Err(errors.New("vault login timeout exceeded")).Msg("can not login to vault")
	}
}

func getUserHomeDirectory() string {
	usr, _ := user.Current()
	dir := usr.HomeDir
	return dir
}

func run(conf config.AcmeVaultConfig, deps *deps) {
	if len(conf.MetricsAddr) > 0 {
		go metrics.StartMetricsServer(conf.MetricsAddr)
	}

	ctx, cancel := context.WithCancel(context.Background())
	ticker := time.NewTicker(time.Duration(conf.IntervalSeconds) * time.Second)
	defer func() {
		ticker.Stop()
		cancel()
	}()

	done := make(chan os.Signal, 1)
	signal.Notify(done,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT)

	// auth methods without automatic renewal already logged in while building the deps
	if deps.vaultTokenRenewer != nil {
		startTokenRenewal(ctx, deps.vaultTokenRenewer)
	}

	acmeClient, err := acme.NewGoLegoDealer(deps.storage, conf, deps.dnsProvider)
	dieOnError(err, "Could not initialize acme client")

	acmeVault, err := server.New(conf.Domains, acmeClient, deps.storage)
	dieOnError(err, "Couldn't build server")

	// cancel immediately on a signal, so that a running check is aborted as well
	go func() {
		<-done
		log.Info().Msg("Received signal, quitting")
		cancel()
	}()

	checkCerts := func() {
		if err := acmeVault.CheckCerts(ctx); err != nil && ctx.Err() == nil {
			log.Error().Err(err).Msg("error checking certs")
		}
	}

	checkCerts()
	for ctx.Err() == nil {
		select {
		case <-ticker.C:
			checkCerts()
		case <-ctx.Done():
		}
	}

	// only log out after all work that uses the token has been cancelled
	ticker.Stop()
	if err := deps.storage.Logout(); err != nil {
		log.Warn().Err(err).Msg("Logging out failed")
	}

	log.Info().Msg("Done, bye!")
}

func setupLogLevel(debug bool) {
	level := zerolog.InfoLevel
	if debug {
		level = zerolog.DebugLevel
	}
	zerolog.SetGlobalLevel(level)
	//#nosec:G115
	if term.IsTerminal(int(os.Stdout.Fd())) {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: "15:04:05",
		})
	}
}
