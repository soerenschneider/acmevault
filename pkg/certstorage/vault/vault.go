package vault

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/go-acme/lego/v4/acme"
	"github.com/go-acme/lego/v4/registration"
	"github.com/hashicorp/vault/api"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/internal/metrics"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
)

const (
	timeout        = 10 * time.Second
	backoffRetries = 5
)

type VaultBackend struct {
	client   *api.Client
	conf     config.VaultConfig
	basePath string
}

func NewVaultBackend(vaultClient *api.Client, vaultConfig config.VaultConfig) (*VaultBackend, error) {
	vault := &VaultBackend{
		client:   vaultClient,
		conf:     vaultConfig,
		basePath: fmt.Sprintf("acmevault/%s", vaultConfig.PathPrefix),
		//basePath: fmt.Sprintf("%s/data/%s", vaultConfig.Kv2MountPath, vaultConfig.PathPrefix),
	}

	return vault, nil
}

// WriteCertificate writes the private key and the certificate data to separate paths, so the server only needs
// permission to write, but never to read, private keys. The private key is written first: if writing the certificate
// data fails afterwards, the previously stored certificate is still read on the next run and the certificate is
// obtained again. Writing the certificate data first would leave a new certificate next to the old private key that
// is not renewed until it is about to expire.
func (vault *VaultBackend) WriteCertificate(ctx context.Context, resource *certstorage.AcmeCertificate) error {
	// save private key
	privateKey := resource.PrivateKey
	resource.PrivateKey = nil

	data := map[string]interface{}{
		"private_key": privateKey,
	}
	secretPath := vault.getSecretDataPath(resource.Domain)
	if err := vault.writeKv2Secret(ctx, secretPath, data); err != nil {
		return fmt.Errorf("could not write secret data for domain %s: %w", resource.Domain, err)
	}

	data = certstorage.CertToMap(resource)
	certPath := vault.getCertDataPath(resource.Domain)
	if err := vault.writeKv2Secret(ctx, certPath, data); err != nil {
		return fmt.Errorf("could not write certificate data for %s: %w", resource.Domain, err)
	}

	return nil
}

// CanWriteCertificate checks whether the current token is allowed to write both the certificate data and the private
// key for the given domain. It does not write anything and only evaluates the token's policies, so it can be used
// before requesting a certificate from the ACME provider to avoid obtaining certificates that can not be stored.
// The check requires the token to be allowed to use sys/capabilities-self, it can be disabled via
// SkipWritePermissionCheck.
func (vault *VaultBackend) CanWriteCertificate(ctx context.Context, domain string) error {
	if vault.conf.SkipWritePermissionCheck {
		return nil
	}

	for _, secretPath := range []string{vault.getCertDataPath(domain), vault.getSecretDataPath(domain)} {
		if err := vault.checkKv2WriteCapability(ctx, secretPath); err != nil {
			return err
		}
	}
	return nil
}

func (vault *VaultBackend) checkKv2WriteCapability(ctx context.Context, secretPath string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// writes to a kv2 secret engine are performed against the "data" sub-path
	fullPath := path.Join(vault.conf.Kv2MountPath, "data", secretPath)
	capabilities, err := vault.client.Sys().CapabilitiesSelfWithContext(ctx, fullPath)
	if err != nil {
		return fmt.Errorf("could not look up capabilities for path %s: %w", fullPath, translateError(err))
	}

	if !hasWriteCapability(capabilities) {
		return fmt.Errorf("%w: missing create or update capability for path %s (got %v)", certstorage.ErrPermissionDenied, fullPath, capabilities)
	}
	return nil
}

// hasWriteCapability returns whether the given capabilities allow writing a kv2 secret. Vault requires "create" for
// new secrets and "update" for existing ones, either of them is accepted here as both cases are possible.
func hasWriteCapability(capabilities []string) bool {
	if slices.Contains(capabilities, "deny") {
		return false
	}
	return slices.Contains(capabilities, "root") ||
		slices.Contains(capabilities, "create") ||
		slices.Contains(capabilities, "update")
}

func (vault *VaultBackend) ReadPublicCertificateData(ctx context.Context, domain string) (*certstorage.AcmeCertificate, error) {
	certPath := vault.getCertDataPath(domain)
	data, err := vault.readKv2Secret(ctx, certPath)
	if err != nil {
		return nil, fmt.Errorf("could not read public cert data from vault for domain %s: %w", domain, err)
	}

	cert, err := certstorage.MapToCert(data)
	if err != nil {
		return nil, fmt.Errorf("%w: could not parse public cert data from vault for domain %s: %w", certstorage.ErrInvalidData, domain, err)
	}
	return cert, nil
}

func (vault *VaultBackend) ReadFullCertificateData(ctx context.Context, domain string) (*certstorage.AcmeCertificate, error) {
	cert, err := vault.ReadPublicCertificateData(ctx, domain)
	if err != nil {
		return nil, err
	}

	privateKeyPath := vault.getSecretDataPath(domain)
	data, err := vault.readKv2Secret(ctx, privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("could not read private data from vault for domain %s: %w", domain, err)
	}

	_, ok := data["private_key"]
	if !ok {
		return nil, fmt.Errorf("successfully readKv2Secret secret from vault but no private key data avaialble for domain: %s", domain)
	}

	privRaw := fmt.Sprintf("%s", data["private_key"])
	priv, err := base64.StdEncoding.DecodeString(privRaw)
	if err != nil {
		return nil, fmt.Errorf("can not decode private key: %w", err)
	}
	cert.PrivateKey = priv

	return cert, err
}

func (vault *VaultBackend) WriteAccount(acmeRegistration certstorage.AcmeAccount) error {
	jsonBytes, err := json.MarshalIndent(acmeRegistration.Registration.Body, "", "\t")
	if err != nil {
		return err
	}

	key, _ := certstorage.ConvertToPem(acmeRegistration.Key)

	data := map[string]interface{}{
		certstorage.VaultAccountKeyUri:     acmeRegistration.Registration.URI,
		certstorage.VaultAccountKeyAccount: jsonBytes,
		certstorage.VaultAccountKeyKey:     key,
		certstorage.VaultAccountKeyEmail:   acmeRegistration.Email,
	}

	accountPath := vault.getAccountPath(acmeRegistration.Email)

	err = vault.writeKv2Secret(context.Background(), accountPath, data)
	return err
}

func (vault *VaultBackend) ReadAccount(hash string) (*certstorage.AcmeAccount, error) {
	accountPath := vault.getAccountPath(hash)
	data, err := vault.readKv2Secret(context.Background(), accountPath)
	if err != nil {
		return nil, fmt.Errorf("could not readKv2Secret account from vault: %w", translateError(err))
	}

	var account acme.Account
	accountData := fmt.Sprintf("%v", data[certstorage.VaultAccountKeyAccount])
	accountJson, err := base64.StdEncoding.DecodeString(accountData)
	if err != nil {
		return nil, fmt.Errorf("couldn't decode string: %w", err)
	}

	if err = json.Unmarshal(accountJson, &account); err != nil {
		return nil, fmt.Errorf("couldn't unmarshal json: %w", err)
	}

	registration := &registration.Resource{
		URI:  fmt.Sprintf("%s", data[certstorage.VaultAccountKeyUri]),
		Body: account,
	}

	decodedKey, err := certstorage.FromPem([]byte(fmt.Sprintf("%v", data[certstorage.VaultAccountKeyKey])))
	if err != nil {
		return nil, fmt.Errorf("can not decode pem private key: %w", err)
	}
	conf := certstorage.AcmeAccount{
		Email:        fmt.Sprintf("%v", data[certstorage.VaultAccountKeyEmail]),
		Key:          decodedKey,
		Registration: registration,
	}

	return &conf, nil
}

func (vault *VaultBackend) Authenticate() error {
	return nil
}

func (vault *VaultBackend) Logout() error {
	return vault.client.Auth().Token().RevokeSelf("xxx")
}

func (vault *VaultBackend) ReadAwsCredentials() (aws.Credentials, error) {
	metrics.AwsDynCredentialsRequested.Inc()
	path := vault.getAwsCredentialsPath()
	secret, err := vault.client.Logical().Read(path)
	if err != nil {
		metrics.AwsDynCredentialsRequestErrors.Inc()
		return aws.Credentials{}, fmt.Errorf("could not gather dynamic credentials: %w", err)
	}

	return mapVaultAwsCredentialResponse(secret)
}

func (vault *VaultBackend) writeKv2Secret(ctx context.Context, secretPath string, data map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_, err := vault.client.KVv2(vault.conf.Kv2MountPath).Put(ctx, secretPath, data)
	return err
}

func (vault *VaultBackend) readKv2Secret(ctx context.Context, path string) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	secret, err := vault.client.KVv2(vault.conf.Kv2MountPath).Get(ctx, path)
	if err != nil {
		return nil, translateError(err)
	}

	if secret == nil {
		return nil, certstorage.ErrNotFound
	}

	return secret.Data, nil
}

func translateError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, api.ErrSecretNotFound) {
		return certstorage.ErrNotFound
	}

	var vaultErr *api.ResponseError
	if !errors.As(err, &vaultErr) {
		return err
	}

	if vaultErr.StatusCode == 404 {
		return certstorage.ErrNotFound
	}

	if vaultErr.StatusCode == 403 {
		return certstorage.ErrPermissionDenied
	}

	return err
}

func (vault *VaultBackend) formatDomain(domain string) string {
	if len(vault.conf.DomainPathFormat) == 0 {
		return domain
	}
	return fmt.Sprintf(vault.conf.DomainPathFormat, domain)
}

func (vault *VaultBackend) getAwsCredentialsPath() string {
	return fmt.Sprintf("%s/creds/%s", vault.conf.AwsMountPath, vault.conf.AwsRole)
}

func (vault *VaultBackend) getAccountPath(hash string) string {
	return fmt.Sprintf("%s/server/account/%s", vault.basePath, hash)
}

func (vault *VaultBackend) getCertDataPath(domain string) string {
	domainFormatted := vault.formatDomain(domain)
	return fmt.Sprintf("%s/client/%s/certificate", vault.basePath, domainFormatted)
}

func (vault *VaultBackend) getSecretDataPath(domain string) string {
	domainFormatted := vault.formatDomain(domain)
	return fmt.Sprintf("%s/client/%s/privatekey", vault.basePath, domainFormatted)
}
