package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAcmeVaultServerConfigFromFile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    AcmeVaultConfig
		wantErr bool
	}{
		{
			name: "example json config",
			path: "../../contrib/config.json",
			want: AcmeVaultConfig{
				Vault: VaultConfig{
					Addr:         "https://vault:8200",
					SecretId:     "secretId",
					RoleId:       "roleId",
					PathPrefix:   "preprod",
					AuthMethod:   "approle",
					Kv2MountPath: "secret",
					AwsMountPath: "custom-aws-mountpath",
					AwsRole:      "my-custom-role",
				},
				AcmeEmail:       "my@email.tld",
				AcmeUrl:         letsEncryptUrl,
				AcmeDnsProvider: "",
				IntervalSeconds: 43200,
				Domains: []DomainsConfig{
					{
						Domain: "domain1.tld",
						Sans:   []string{"domain3.tld", "domain4.tld"},
					},
					{
						Domain: "domain2.tld",
					},
				},
				MetricsAddr: "127.0.0.1:9112",
				KeyType:     DefaultKeyType,
			},
			wantErr: false,
		},
		{
			name: "example yaml config",
			path: "../../contrib/config.yaml",
			want: AcmeVaultConfig{
				Vault: VaultConfig{
					Addr:         "https://vault:8200",
					SecretId:     "secretId",
					RoleId:       "roleId",
					PathPrefix:   "preprod",
					AuthMethod:   "approle",
					Kv2MountPath: "secret",
					AwsMountPath: "custom-aws-mountpath",
					AwsRole:      "my-custom-role",
				},
				AcmeEmail:       "my@email.tld",
				AcmeUrl:         letsEncryptStagingUrl,
				AcmeDnsProvider: "",
				IntervalSeconds: 43200,
				Domains: []DomainsConfig{
					{
						Domain: "domain1.tld",
						Sans:   []string{"domain3.tld", "domain4.tld"},
					},
					{
						Domain: "domain2.tld",
					},
				},
				MetricsAddr: "127.0.0.1:9112",
				KeyType:     DefaultKeyType,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := read(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("Read() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Read() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAcmeVaultServerConfig_Validate(t *testing.T) {
	type fields struct {
		VaultConfig          VaultConfig
		AcmeEmail            string
		AcmeUrl              string
		AcmeDnsProvider      string
		AcmeCustomDnsServers []string
		IntervalSeconds      int
		Domains              []DomainsConfig
		MetricsAddr          string
		KeyType              string
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "valid example",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "approle",
					Kv2MountPath:     "secret",
					AwsMountPath:     "custom-aws-mountpath",
					AwsRole:          "my-custom-role",
					SecretId:         "secret-id",
					RoleId:           "role",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: []string{"8.8.8.8", "2001:4860:4860::8888"},
				IntervalSeconds:      3600,
				Domains: []DomainsConfig{
					{
						Domain: "valid.domain",
						Sans:   []string{"another.valid.domain"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
				KeyType:     DefaultKeyType,
			},
			wantErr: false,
		},
		{
			name: "invalid custom dns servers",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "approle",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: []string{"not.an.ip"},
				IntervalSeconds:      3600,
				Domains: []DomainsConfig{
					{
						Domain: "valid.domain",
						Sans:   []string{"another.valid.domain"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "domain has no valid fqdn",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      3600,
				Domains: []DomainsConfig{
					{
						Domain: "nofqdn",
						Sans:   []string{"another.valid.domain"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "sans has no valid fqdn",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      3600,
				Domains: []DomainsConfig{
					{
						Domain: "valid.fqdn",
						Sans:   []string{"novalidfqdn", "valid.fqdn"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "interval seconds too low",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      3599,
				Domains: []DomainsConfig{
					{
						Domain: "valid.fqdn",
						Sans:   []string{"one.more.valid.fqdn", "another.valid.fqdn"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "interval seconds too high",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      86401,
				Domains: []DomainsConfig{
					{
						Domain: "valid.fqdn",
						Sans:   []string{"one.more.valid.fqdn", "another.valid.fqdn"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "invalid acme email",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
					AwsMountPath:     "custom-aws-mountpath",
					AwsRole:          "my-custom-role",
				},
				AcmeEmail:            "bla",
				AcmeUrl:              letsEncryptUrl,
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      86400,
				Domains: []DomainsConfig{
					{
						Domain: "valid.fqdn",
						Sans:   []string{"one.more.valid.fqdn", "another.valid.fqdn"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
		{
			name: "invalid acme url",
			fields: fields{
				VaultConfig: VaultConfig{
					Token:            "token",
					Addr:             "https://my-vault",
					PathPrefix:       "bla",
					DomainPathFormat: "blub-%s",
					AuthMethod:       "token",
					Kv2MountPath:     "secret",
				},
				AcmeEmail:            "ac@me.com",
				AcmeUrl:              "not valid url!",
				AcmeDnsProvider:      "",
				AcmeCustomDnsServers: nil,
				IntervalSeconds:      86400,
				Domains: []DomainsConfig{
					{
						Domain: "valid.fqdn",
						Sans:   []string{"one.more.valid.fqdn", "another.valid.fqdn"},
					},
				},
				MetricsAddr: "127.0.0.1:9100",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := AcmeVaultConfig{
				Vault:                tt.fields.VaultConfig,
				AcmeEmail:            tt.fields.AcmeEmail,
				AcmeUrl:              tt.fields.AcmeUrl,
				AcmeDnsProvider:      tt.fields.AcmeDnsProvider,
				AcmeCustomDnsServers: tt.fields.AcmeCustomDnsServers,
				IntervalSeconds:      tt.fields.IntervalSeconds,
				Domains:              tt.fields.Domains,
				MetricsAddr:          tt.fields.MetricsAddr,
				KeyType:              tt.fields.KeyType,
			}
			if err := conf.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAcmeVaultServerConfig_ValidateKeyType(t *testing.T) {
	tests := []struct {
		name          string
		keyType       string
		domainKeyType string
		wantErr       bool
	}{
		{name: "rsa4096", keyType: KeyTypeRsa4096},
		{name: "rsa8192", keyType: KeyTypeRsa8192},
		{name: "ec384", keyType: KeyTypeEc384},
		{name: "domain override", keyType: KeyTypeRsa4096, domainKeyType: KeyTypeEc384},
		{name: "global key type empty falls back to default", keyType: ""},
		{name: "global rsa2048 is insecure", keyType: "rsa2048", wantErr: true},
		{name: "global rsa3072 is not allowed", keyType: "rsa3072", wantErr: true},
		{name: "global ec256 is insecure", keyType: "ec256", wantErr: true},
		{name: "global lego notation is rejected", keyType: "4096", wantErr: true},
		{name: "global unknown key type", keyType: "ed25519", wantErr: true},
		{name: "domain rsa2048 is insecure", keyType: KeyTypeRsa4096, domainKeyType: "rsa2048", wantErr: true},
		{name: "domain rsa3072 is not allowed", keyType: KeyTypeRsa4096, domainKeyType: "rsa3072", wantErr: true},
		{name: "domain ec256 is insecure", keyType: KeyTypeRsa4096, domainKeyType: "ec256", wantErr: true},
		{name: "domain unknown key type", keyType: KeyTypeRsa4096, domainKeyType: "P256", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := getDefaultConfig()
			conf.Vault = VaultConfig{
				Token:        "token",
				Addr:         "https://my-vault",
				PathPrefix:   "bla",
				AuthMethod:   "token",
				Kv2MountPath: "secret",
				AwsMountPath: "aws",
				AwsRole:      "acmevault",
			}
			conf.AcmeEmail = "ac@me.com"
			conf.KeyType = tt.keyType
			conf.Domains = []DomainsConfig{{Domain: "valid.domain", KeyType: tt.domainKeyType}}

			if err := conf.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAcmeVaultConfig_GetKeyType(t *testing.T) {
	if got := (AcmeVaultConfig{}).GetKeyType(); got != DefaultKeyType {
		t.Errorf("GetKeyType() = %v, want %v", got, DefaultKeyType)
	}
	if got := (AcmeVaultConfig{KeyType: KeyTypeEc384}).GetKeyType(); got != KeyTypeEc384 {
		t.Errorf("GetKeyType() = %v, want %v", got, KeyTypeEc384)
	}
}

func TestDomainsConfig_GetKeyType(t *testing.T) {
	if got := (DomainsConfig{}).GetKeyType(KeyTypeRsa4096); got != KeyTypeRsa4096 {
		t.Errorf("GetKeyType() = %v, want %v", got, KeyTypeRsa4096)
	}
	if got := (DomainsConfig{KeyType: KeyTypeEc384}).GetKeyType(KeyTypeRsa4096); got != KeyTypeEc384 {
		t.Errorf("GetKeyType() = %v, want %v", got, KeyTypeEc384)
	}
}

func TestGetConfig_DefaultPathPrefix(t *testing.T) {
	tests := []struct {
		name       string
		config     string
		wantPrefix string
	}{
		{
			name:       "derived from default acme url",
			config:     "email: my@email.tld\n",
			wantPrefix: "acme-v02.api.letsencrypt.org",
		},
		{
			name:       "derived from configured acme url",
			config:     "acmeUrl: " + letsEncryptStagingUrl + "\n",
			wantPrefix: "acme-staging-v02.api.letsencrypt.org",
		},
		{
			name:       "explicitly configured",
			config:     "vault:\n  pathPrefix: preprod\n",
			wantPrefix: "preprod",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.config), 0600); err != nil {
				t.Fatal(err)
			}

			got, err := GetConfig(path)
			if err != nil {
				t.Fatalf("GetConfig() error = %v", err)
			}
			if got.Vault.PathPrefix != tt.wantPrefix {
				t.Errorf("GetConfig() PathPrefix = %v, want %v", got.Vault.PathPrefix, tt.wantPrefix)
			}
		})
	}
}
