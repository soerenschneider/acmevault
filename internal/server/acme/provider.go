package acme

import (
	"context"
	"crypto"
	"fmt"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certcrypto"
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
	RegisterAccount(ctx context.Context) (*acme.ExtendedAccount, error)
	ObtainCert(ctx context.Context, domain config.DomainsConfig) (*certstorage.AcmeCertificate, error)
	RenewCert(ctx context.Context, domain config.DomainsConfig, cert *certstorage.AcmeCertificate) (*certstorage.AcmeCertificate, error)
}

func GeneratePrivateKey() (crypto.Signer, error) {
	return certcrypto.GeneratePrivateKey(accountPrivateKeyType)
}

func toLegoKeyType(keyType string) (certcrypto.KeyType, error) {
	legoKeyType, ok := supportedCertKeyTypes[keyType]
	if !ok {
		return "", fmt.Errorf("unsupported key type %q", keyType)
	}
	return legoKeyType, nil
}
