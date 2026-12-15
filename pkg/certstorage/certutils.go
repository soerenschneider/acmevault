package certstorage

import (
	"bytes"
	"crypto"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/go-acme/lego/v5/certcrypto"
)

const (
	vaultCertKeyPrivateKey = "private_key"
	vaultCertKeyCert       = "cert"
	vaultCertKeyDomain     = "domain"
	vaultCertKeyIssuer     = "issuer"
	vaultCertKeyUrl        = "url"
	vaultCertKeyStableUrl  = "stable_url"
	vaultVersion           = "version"

	VaultAccountKeyUri     = "uri"
	VaultAccountKeyEmail   = "email"
	VaultAccountKeyAccount = "account"
	VaultAccountKeyKey     = "key"
)

type CertMetadata struct {
	Expiry time.Time
	Domain string
}

func CertToMap(res *AcmeCertificate) map[string]interface{} {
	if res == nil {
		return map[string]interface{}{}
	}

	data := map[string]interface{}{
		vaultCertKeyCert:      res.Certificate,
		vaultCertKeyDomain:    res.Domain,
		vaultCertKeyIssuer:    res.IssuerCertificate,
		vaultCertKeyUrl:       res.CertURL,
		vaultCertKeyStableUrl: res.CertStableURL,
		vaultVersion:          "v1",
	}

	if res.PrivateKey != nil {
		data[vaultCertKeyPrivateKey] = res.PrivateKey
	}

	return data
}

func MapToCert(data map[string]interface{}) (*AcmeCertificate, error) {
	res := &AcmeCertificate{}
	if len(data) < 5 {
		return nil, errors.New("empty/incomplete map provided")
	}

	res.Domain = fmt.Sprint(data[vaultCertKeyDomain])
	res.CertStableURL = fmt.Sprint(data[vaultCertKeyStableUrl])
	res.CertURL = fmt.Sprint(data[vaultCertKeyUrl])

	_, ok := data[vaultCertKeyPrivateKey]
	if ok {
		privRaw := fmt.Sprintf("%s", data[vaultCertKeyPrivateKey])
		priv, err := base64.StdEncoding.DecodeString(privRaw)
		if err != nil {
			return nil, fmt.Errorf("can not decode private key: %w", err)
		}
		res.PrivateKey = priv
	}

	certRaw := fmt.Sprintf("%s", data[vaultCertKeyCert])
	cert, err := base64.StdEncoding.DecodeString(certRaw)
	if err != nil {
		return nil, fmt.Errorf("can not decode certificate: %w", err)
	}
	res.Certificate = cert

	issuerRaw := fmt.Sprintf("%s", data[vaultCertKeyIssuer])
	issuer, err := base64.StdEncoding.DecodeString(issuerRaw)
	if err != nil {
		return nil, fmt.Errorf("can not decode issuer cert: %w", err)
	}
	res.IssuerCertificate = issuer

	return res, nil
}

func ConvertToPem(privateKey crypto.PrivateKey) (string, error) {
	pemKey := certcrypto.PEMBlock(privateKey)
	s := &bytes.Buffer{}
	err := pem.Encode(s, pemKey)
	return s.String(), err
}

func FromPem(keyData []byte) (crypto.Signer, error) {
	keyBlock, _ := pem.Decode(keyData)

	switch keyBlock.Type {
	case "RSA PRIVATE KEY":
		key, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
		if err != nil {
			return nil, err
		}
		return key, nil
	case "EC PRIVATE KEY":
		key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
		if err != nil {
			return nil, err
		}
		return key, nil
	}

	return nil, errors.New("unknown private key type")
}
