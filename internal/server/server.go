package server

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/internal/metrics"
	"github.com/soerenschneider/acmevault/internal/server/acme"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
	"go.uber.org/multierr"
	"golang.org/x/sync/errgroup"
)

const maxConcurrentGoRoutines = 5

type AcmeVault struct {
	acmeClient  acme.AcmeDealer
	certStorage CertStorage
	domains     []config.DomainsConfig
}

type CertStorage interface {
	// Authenticate authenticates against the storage subsystem and returns an error about the success of the operation.
	Authenticate() error

	// WriteCertificate writes the full certificate to the underlying storage.
	WriteCertificate(ctx context.Context, resource *certstorage.AcmeCertificate) error

	// ReadPublicCertificateData reads the public portion of the certificate data (without the private key) from the
	// storage subsystem. This is intended to be used by the server component that does not need to have permission
	// to read the full certificate data.
	ReadPublicCertificateData(ctx context.Context, domain string) (*certstorage.AcmeCertificate, error)

	// ReadFullCertificateData reads all data for a given certificate and is intended to be used by the client component.
	ReadFullCertificateData(ctx context.Context, domain string) (*certstorage.AcmeCertificate, error)

	// CanWriteCertificate checks whether the certificate for the given domain can be written to the storage subsystem
	// without actually writing it. It returns nil if writing is permitted.
	CanWriteCertificate(ctx context.Context, domain string) error

	// Logout cleans up and logs out of the storage subsystem.
	Logout() error
}

func New(domains []config.DomainsConfig, acmeClient acme.AcmeDealer, storage CertStorage) (*AcmeVault, error) {
	if len(domains) == 0 {
		return nil, errors.New("no domains given")
	}

	if nil == acmeClient {
		return nil, errors.New("no acmeClient client provided")
	}

	if nil == storage {
		return nil, errors.New("no storage provider given")
	}

	return &AcmeVault{
		acmeClient:  acmeClient,
		certStorage: storage,
		domains:     domains,
	}, nil
}

func (c *AcmeVault) getGoroutineCount() int {
	return min(maxConcurrentGoRoutines, len(c.domains))
}

func (c *AcmeVault) CheckCerts(ctx context.Context) error {
	metrics.ServerLatestIterationTimestamp.SetToCurrentTime()

	var g errgroup.Group
	g.SetLimit(c.getGoroutineCount())

	var mu sync.Mutex
	var errs error

	for _, data := range c.domains {
		g.Go(func() error {
			if ctx.Err() != nil {
				return nil // context cancelled, skip remaining work
			}
			if err := c.obtainAndHandleCert(ctx, data); err != nil {
				mu.Lock()
				errs = multierr.Append(errs, err)
				mu.Unlock()
			}
			return nil
		})
	}

	_ = g.Wait() // workers always return nil, errors are collected in errs
	return errs
}

func (c *AcmeVault) obtainAndHandleCert(ctx context.Context, domain config.DomainsConfig) error {
	read, err := c.certStorage.ReadPublicCertificateData(ctx, domain.Domain)
	if err != nil {
		if errors.Is(err, certstorage.ErrNotFound) {
			log.Info().Str("domain", domain.Domain).Msg("No cert data found in storage, obtaining new cert")
			return c.obtainCert(ctx, domain)
		}
		if errors.Is(err, certstorage.ErrInvalidData) {
			log.Warn().Str("domain", domain.Domain).Err(err).Msg("Invalid cert data in storage, obtaining new cert")
			return c.obtainCert(ctx, domain)
		}
		// do not obtain a new cert on other errors, e.g. storage being unavailable, to not run into the ACME
		// provider's rate limits
		return fmt.Errorf("could not read cert data for domain %s: %w", domain.Domain, err)
	}

	log.Info().Str("domain", domain.Domain).Msg("Read cert data for domain")
	renewCert, err := read.NeedsRenewal()
	if err != nil {
		log.Warn().Str("domain", domain.Domain).Err(err).Msg("Could not determine cert lifetime, obtaining new cert")
		return c.obtainCert(ctx, domain)
	}

	if renewCert {
		if err := c.checkWritePermission(ctx, domain.Domain); err != nil {
			return err
		}
		renewed, err := c.acmeClient.RenewCert(ctx, domain, read)
		metrics.CertificatesRenewals.Inc()
		if err != nil {
			metrics.CertificatesRenewErrors.Inc()
			return fmt.Errorf("renewing cert failed for domain %s: %w", domain.Domain, err)
		}
		return handleReceivedCert(ctx, renewed, c.certStorage)
	}
	return nil
}

// checkWritePermission verifies that a certificate can be stored before requesting it, so we do not obtain
// certificates that are thrown away afterwards and needlessly run into the ACME provider's rate limits.
func (c *AcmeVault) checkWritePermission(ctx context.Context, domain string) error {
	if err := c.certStorage.CanWriteCertificate(ctx, domain); err != nil {
		metrics.CertWritePermissionErrors.WithLabelValues(domain).Inc()
		return fmt.Errorf("not requesting cert for domain %s, as it can not be written to storage: %w", domain, err)
	}
	return nil
}

func (c *AcmeVault) obtainCert(ctx context.Context, domain config.DomainsConfig) error {
	if err := c.checkWritePermission(ctx, domain.Domain); err != nil {
		return err
	}

	log.Info().Str("domain", domain.Domain).Msg("Trying to obtain cert from configured ACME provider")
	obtained, err := c.acmeClient.ObtainCert(ctx, domain)
	metrics.CertificatesRetrieved.Inc()
	if err != nil {
		metrics.CertificatesRetrievalErrors.Inc()
		return fmt.Errorf("obtaining cert for domain %s failed: %w", domain.Domain, err)
	}
	return handleReceivedCert(ctx, obtained, c.certStorage)
}

func handleReceivedCert(ctx context.Context, cert *certstorage.AcmeCertificate, storage CertStorage) error {
	if cert == nil {
		return errors.New("received empty cert, this is weird and should not happen")
	}

	expiry, err := cert.GetExpiryTimestamp()
	if err != nil {
		metrics.CertErrors.WithLabelValues(cert.Domain, "unknown-expiry").Inc()
	} else {
		metrics.CertServerExpiryTimestamp.WithLabelValues(cert.Domain).Set(float64(expiry.Unix()))
	}

	err = storage.WriteCertificate(ctx, cert)
	if err != nil {
		metrics.CertWriteError.WithLabelValues("server").Inc()
		return fmt.Errorf("received valid certificate for domain %s but storing it failed: %w", cert.Domain, err)
	}

	metrics.CertWrites.WithLabelValues("server").Inc()
	return nil
}
