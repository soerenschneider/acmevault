package config

import (
	"net/url"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type VaultConfig struct {
	Addr       string `yaml:"addr" env:"ADDR" validate:"required,http_url"`
	AuthMethod string `yaml:"authMethod" env:"AUTH_METHOD" validate:"required,oneof=token approle kubernetes implicit"`
	Token      string `yaml:"token" env:"TOKEN" validate:"required_if=AuthMethod 'token'"`

	RoleId       string `yaml:"roleId" env:"APPROLE_ROLE_ID" validate:"required_if=AuthMethod 'approle'"`
	SecretId     string `yaml:"secretId" env:"APPROLE_SECRET_ID" validate:"excluded_unless=SecretIdFile '',required_if=SecretIdFile '' AuthMethod 'approle'"`
	SecretIdFile string `yaml:"secretIdFile" env:"APPROLE_SECRET_ID_FILE" validate:"excluded_unless=SecretId '',required_if=SecretId '' AuthMethod 'approle'"`

	K8sRoleId    string `yaml:"k8sRoleId" env:"K8S_ROLE_ID" validate:"required_if=AuthMethod 'kubernetes'"`
	K8sMountPath string `yaml:"k8sMountPath" env:"K8S_MOUNT" `

	PathPrefix       string `yaml:"pathPrefix" env:"PATH_PREFIX" validate:"required,startsnotwith=/,startsnotwith=/secret,endsnotwith=/,ne=acmevault"`
	DomainPathFormat string `yaml:"domainPathFormat" env:"DOMAIN_PATH_FORMAT" validate:"omitempty,containsrune=%"`

	Kv2MountPath string `yaml:"kv2MountPath" env:"KV2_MOUNT" validate:"required,endsnotwith=/,startsnotwith=/"`

	// SkipWritePermissionCheck disables checking the token's capabilities via sys/capabilities-self before requesting
	// a certificate from the ACME provider.
	SkipWritePermissionCheck bool `yaml:"skipWritePermissionCheck" env:"SKIP_WRITE_PERMISSION_CHECK"`

	AwsMountPath string `yaml:"awsMountPath" env:"AWS_MOUNT" validate:"required,endsnotwith=/,startsnotwith=/"`
	AwsRole      string `yaml:"awsRole" env:"AWS_ROLE" validate:"required"`
}

func defaultVaultConfig() VaultConfig {
	return VaultConfig{
		Token:        os.Getenv("VAULT_TOKEN"),
		Addr:         os.Getenv("VAULT_ADDR"),
		AwsRole:      "acmevault",
		AwsMountPath: "aws",
		Kv2MountPath: "secret",
	}
}

// defaultPathPrefix derives the path prefix from the host of the ACME directory url, so that accounts and
// certificates of different ACME providers don't overwrite each other.
func defaultPathPrefix(acmeUrl string) string {
	parsed, err := url.Parse(acmeUrl)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Host)
}

func (conf *VaultConfig) Validate() error {
	return validate.Struct(conf)
}

func (conf *VaultConfig) LoadSecretIdFromFile() bool {
	return len(conf.SecretIdFile) > 0
}

func (conf *VaultConfig) UseAutoRenewAuth() bool {
	return conf.AuthMethod != "token" && conf.AuthMethod != "implicit"
}
