package acme

import (
	"crypto"
	"errors"
	"fmt"
	"regexp"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/challenge"
	"github.com/go-acme/lego/v4/challenge/dns01"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/registration"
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
	legoKeyType, err := toLegoKeyType(defaultKeyType)
	if err != nil {
		return nil, err
	}

	legoConfig := lego.NewConfig(account)
	legoConfig.Certificate.KeyType = legoKeyType
	if len(acmeUrl) > 0 {
		legoConfig.CADirURL = acmeUrl
	}

	l := &GoLego{defaultKeyType: defaultKeyType}
	l.client, err = lego.NewClient(legoConfig)
	if err != nil {
		return nil, err
	}
	return l, nil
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

func NewGoLegoDealer(accountStorage AccountStorage, conf config.AcmeVaultConfig, dnsProvider challenge.Provider) (*GoLego, error) {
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
		reg, err := l.RegisterAccount()
		if err != nil {
			return nil, fmt.Errorf("can not register new account: %w", err)
		}
		account.Registration = reg
		if err = accountStorage.WriteAccount(*account); err != nil {
			log.Warn().Err(err).Msg("Error while writing account information")
		}
	}

	var opts []dns01.ChallengeOption
	if len(conf.AcmeCustomDnsServers) > 0 {
		opts = append(opts, dns01.AddRecursiveNameservers(conf.AcmeCustomDnsServers))
	}

	if err := l.client.Challenge.SetDNS01Provider(dnsProvider, opts...); err != nil {
		return nil, fmt.Errorf("could not set dns challenge: %w", err)
	}

	return l, nil
}

func (l *GoLego) RegisterAccount() (*registration.Resource, error) {
	return l.client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
}

func (l *GoLego) generatePrivateKey(domain config.DomainsConfig) (crypto.PrivateKey, error) {
	keyType := domain.GetKeyType(l.defaultKeyType)
	key, err := generateCertPrivateKey(keyType)
	if err != nil {
		return nil, fmt.Errorf("could not generate %s private key for domain %s: %w", keyType, domain.Domain, err)
	}
	log.Debug().Str("domain", domain.Domain).Str("keyType", keyType).Msg("Generated private key")
	return key, nil
}

func (l *GoLego) ObtainCert(domain config.DomainsConfig) (*certstorage.AcmeCertificate, error) {
	key, err := l.generatePrivateKey(domain)
	if err != nil {
		return nil, err
	}

	domains := []string{domain.Domain}
	domains = append(domains, domain.Sans...)
	request := certificate.ObtainRequest{
		Domains:    domains,
		PrivateKey: key,
		Bundle:     true,
	}

	legoCert, err := l.client.Certificate.Obtain(request)
	if err != nil {
		return nil, err
	}
	acmeCert := fromLego(legoCert)
	return &acmeCert, nil
}

func (l *GoLego) RenewCert(domain config.DomainsConfig, cert *certstorage.AcmeCertificate) (*certstorage.AcmeCertificate, error) {
	if cert == nil {
		return nil, errors.New("empty certificate provided")
	}

	// always use a fresh private key of the configured type, so changes to the key type are applied on renewal
	key, err := l.generatePrivateKey(domain)
	if err != nil {
		return nil, err
	}

	oldLego := toLego(cert)
	oldLego.CSR = nil
	oldLego.PrivateKey = certcrypto.PEMEncode(key)
	opts := &certificate.RenewOptions{
		Bundle:         true,
		PreferredChain: "",
		MustStaple:     false,
	}
	newlegoCert, err := l.client.Certificate.RenewWithOptions(oldLego, opts)
	if err != nil {
		return nil, err
	}
	acmeCert := fromLego(newlegoCert)
	return &acmeCert, nil
}

func toLego(other *certstorage.AcmeCertificate) certificate.Resource {
	if nil == other {
		return certificate.Resource{}
	}

	return certificate.Resource{
		Domain:            other.Domain,
		CertURL:           other.CertURL,
		CertStableURL:     other.CertStableURL,
		PrivateKey:        other.PrivateKey,
		Certificate:       other.Certificate,
		IssuerCertificate: other.IssuerCertificate,
		CSR:               other.CSR,
	}
}

func fromLego(other *certificate.Resource) certstorage.AcmeCertificate {
	if nil == other {
		return certstorage.AcmeCertificate{}
	}

	return certstorage.AcmeCertificate{
		Domain:            other.Domain,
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
