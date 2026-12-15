package acme

import (
	"crypto"
	"fmt"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/registration"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
)

const accountPrivateKeyType = certcrypto.RSA4096

// supportedCertKeyTypes maps the configurable key types to lego's key types. Insecure key types (RSA < 4096 bits,
// EC <= 256 bits) are deliberately absent.
var supportedCertKeyTypes = map[string]certcrypto.KeyType{
	config.KeyTypeRsa4096: certcrypto.RSA4096,
	config.KeyTypeRsa8192: certcrypto.RSA8192,
	config.KeyTypeEc384:   certcrypto.EC384,
}

type AcmeDealer interface {
	RegisterAccount() (*registration.Resource, error)
	ObtainCert(domain config.DomainsConfig) (*certstorage.AcmeCertificate, error)
	RenewCert(domain config.DomainsConfig, cert *certstorage.AcmeCertificate) (*certstorage.AcmeCertificate, error)
}

func GeneratePrivateKey() (crypto.PrivateKey, error) {
	return certcrypto.GeneratePrivateKey(accountPrivateKeyType)
}

func toLegoKeyType(keyType string) (certcrypto.KeyType, error) {
	legoKeyType, ok := supportedCertKeyTypes[keyType]
	if !ok {
		return "", fmt.Errorf("unsupported key type %q", keyType)
	}
	return legoKeyType, nil
}

func generateCertPrivateKey(keyType string) (crypto.PrivateKey, error) {
	legoKeyType, err := toLegoKeyType(keyType)
	if err != nil {
		return nil, err
	}
	return certcrypto.GeneratePrivateKey(legoKeyType)
}
