package acme

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"
	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
)

const DnsProviderRoute53 = "route53"

// removes double line breaks
var lineBreaksRegex = regexp.MustCompile(`(\r\n?|\n){2,}`)

type GoLego struct {
	client         *lego.Client
	defaultKeyType string
}

func buildLegoClient(account *certstorage.AcmeAccount, acmeUrl string, defaultKeyType string) (*GoLego, error) {
	// fail early on an unsupported key type instead of on the first certificate request
	if _, err := toLegoKeyType(defaultKeyType); err != nil {
		return nil, err
	}

	legoConfig := lego.NewConfig(account)
	if len(acmeUrl) > 0 {
		legoConfig.CADirURL = acmeUrl
	}

	client, err := lego.NewClient(legoConfig)
	if err != nil {
		return nil, err
	}
	return &GoLego{client: client, defaultKeyType: defaultKeyType}, nil
}

func getAccount(accountStorage AccountStorage, email string) (*certstorage.AcmeAccount, bool, error) {
	account, err := accountStorage.ReadAccount(email)
	if err == nil {
		log.Info().Str("email", email).Msg("retrieved account data")
		return account, false, nil
	}

	if !errors.Is(err, certstorage.ErrNotFound) {
		return nil, false, err
	}

	log.Warn().Msg("No (valid) account data found in vault, attempting to register a new account")
	key, err := GeneratePrivateKey()
	if err != nil {
		return nil, false, fmt.Errorf("could not generate private key for ACME account: %w", err)
	}

	return &certstorage.AcmeAccount{
		Email: email,
		Key:   key,
	}, true, nil
}

func NewGoLegoDealer(ctx context.Context, accountStorage AccountStorage, conf config.AcmeVaultConfig, dnsProvider challenge.Provider) (*GoLego, error) {
	log.Info().Str("email", conf.AcmeEmail).Msg("Trying to read account details from vault")
	account, registerNewAccount, err := getAccount(accountStorage, conf.AcmeEmail)
	if err != nil {
		return nil, err
	}

	l, err := buildLegoClient(account, conf.AcmeUrl, conf.GetKeyType())
	if err != nil {
		return nil, err
	}

	if registerNewAccount {
		reg, err := l.RegisterAccount(ctx)
		if err != nil {
			return nil, fmt.Errorf("can not register new account: %w", err)
		}
		account.Registration = reg
		if err = accountStorage.WriteAccount(*account); err != nil {
			log.Warn().Err(err).Msg("Error while writing account information")
		}
	}

	if len(conf.AcmeCustomDnsServers) > 0 {
		// lego v5 configures the resolvers used for the propagation check on a process-wide dns client
		opts := dns01.NewOptions()
		opts.RecursiveNameservers = conf.AcmeCustomDnsServers
		dns01.SetDefaultClient(dns01.NewClient(opts))
	}

	if err := l.client.Challenge.SetDNS01Provider(dnsProvider); err != nil {
		return nil, fmt.Errorf("could not set dns challenge: %w", err)
	}

	return l, nil
}

func (l *GoLego) RegisterAccount(ctx context.Context) (*acme.ExtendedAccount, error) {
	return l.client.Registration.Register(ctx, registration.RegisterOptions{TermsOfServiceAgreed: true})
}

func (l *GoLego) keyType(domain config.DomainsConfig) (certcrypto.KeyType, error) {
	keyType := domain.GetKeyType(l.defaultKeyType)
	legoKeyType, err := toLegoKeyType(keyType)
	if err != nil {
		return "", fmt.Errorf("can not use key type for domain %s: %w", domain.Domain, err)
	}
	log.Debug().Str("domain", domain.Domain).Str("keyType", keyType).Msg("Using key type")
	return legoKeyType, nil
}

func (l *GoLego) ObtainCert(ctx context.Context, domain config.DomainsConfig) (*certstorage.AcmeCertificate, error) {
	keyType, err := l.keyType(domain)
	if err != nil {
		return nil, err
	}

	domains := []string{domain.Domain}
	domains = append(domains, domain.Sans...)
	request := certificate.ObtainRequest{
		Domains: domains,
		KeyType: keyType,
		Bundle:  true,
	}

	legoCert, err := l.client.Certificate.Obtain(ctx, request)
	if err != nil {
		return nil, err
	}
	acmeCert := fromLego(domain.Domain, legoCert)
	return &acmeCert, nil
}

func (l *GoLego) RenewCert(ctx context.Context, domain config.DomainsConfig, cert *certstorage.AcmeCertificate) (*certstorage.AcmeCertificate, error) {
	if cert == nil {
		return nil, errors.New("empty certificate provided")
	}

	keyType, err := l.keyType(domain)
	if err != nil {
		return nil, err
	}

	// without a private key and CSR, lego generates a fresh private key of the given type, so changes to the key
	// type are applied on renewal
	oldLego := toLego(cert)
	oldLego.PrivateKey = nil
	oldLego.CSR = nil
	opts := &certificate.RenewOptions{
		KeyType:        keyType,
		Bundle:         true,
		PreferredChain: "",
		MustStaple:     false,
	}
	newlegoCert, err := l.client.Certificate.Renew(ctx, oldLego, opts)
	if err != nil {
		return nil, err
	}
	acmeCert := fromLego(domain.Domain, newlegoCert)
	return &acmeCert, nil
}

func toLego(other *certstorage.AcmeCertificate) certificate.Resource {
	if nil == other {
		return certificate.Resource{}
	}

	return certificate.Resource{
		Domains:           []string{other.Domain},
		CertURL:           other.CertURL,
		CertStableURL:     other.CertStableURL,
		PrivateKey:        other.PrivateKey,
		Certificate:       other.Certificate,
		IssuerCertificate: other.IssuerCertificate,
		CSR:               other.CSR,
	}
}

// fromLego converts lego's certificate resource. The domain is passed explicitly, as it determines where the
// certificate is stored and must therefore not depend on the order of lego's domain list.
func fromLego(domain string, other *certificate.Resource) certstorage.AcmeCertificate {
	if nil == other {
		return certstorage.AcmeCertificate{}
	}

	return certstorage.AcmeCertificate{
		Domain:            domain,
		CertURL:           other.CertURL,
		CertStableURL:     other.CertStableURL,
		PrivateKey:        fixLineBreaks(other.PrivateKey),
		Certificate:       fixLineBreaks(other.Certificate),
		IssuerCertificate: fixLineBreaks(other.IssuerCertificate),
		CSR:               fixLineBreaks(other.CSR),
	}
}

func fixLineBreaks(input []byte) (ret []byte) {
	ret = []byte(lineBreaksRegex.ReplaceAll(input, []byte("$1")))
	return
}
