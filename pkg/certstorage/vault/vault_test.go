package vault

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/hashicorp/vault/api"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
)

func TestVaultBackend_getSecretDataPath(t *testing.T) {
	type fields struct {
		client           *api.Client
		conf             config.VaultConfig
		namespacedPrefix string
	}
	tests := []struct {
		name   string
		fields fields
		args   string
		want   string
	}{
		{
			name: "custom domain path",
			fields: fields{
				client: nil,
				conf: config.VaultConfig{
					DomainPathFormat: "machine-%s",
				},
				namespacedPrefix: "acmevault",
			},
			args: "test.domain.tld",
			want: "acmevault/client/machine-test.domain.tld/privatekey",
		},
		{
			name: "no domain format given",
			fields: fields{
				client:           nil,
				conf:             config.VaultConfig{},
				namespacedPrefix: "acmevault",
			},
			args: "test.domain.tld",
			want: "acmevault/client/test.domain.tld/privatekey",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vault := &VaultBackend{
				client:   tt.fields.client,
				conf:     tt.fields.conf,
				basePath: tt.fields.namespacedPrefix,
			}
			if got := vault.getSecretDataPath(tt.args); got != tt.want {
				t.Errorf("getSecretDataPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultBackend_WriteCertificate(t *testing.T) {
	const (
		keyPath  = "/v1/secret/data/acmevault/prefix/client/example.com/privatekey"
		certPath = "/v1/secret/data/acmevault/prefix/client/example.com/certificate"
	)

	tests := []struct {
		name       string
		failPath   string
		wantWrites []string
		wantErr    bool
	}{
		{
			name:       "private key is written before certificate data",
			wantWrites: []string{keyPath, certPath},
		},
		{
			name:       "certificate data is not written if writing private key fails",
			failPath:   keyPath,
			wantWrites: []string{keyPath},
			wantErr:    true,
		},
		{
			name:       "writing certificate data fails",
			failPath:   certPath,
			wantWrites: []string{keyPath, certPath},
			wantErr:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var writes []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writes = append(writes, r.URL.Path)
				if r.URL.Path == tt.failPath {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"version": 1}})
			}))
			defer srv.Close()

			backend := newTestBackend(t, srv.URL, config.VaultConfig{Kv2MountPath: "secret", PathPrefix: "prefix"})
			cert := &certstorage.AcmeCertificate{Domain: "example.com", PrivateKey: []byte("key"), Certificate: []byte("cert")}

			err := backend.WriteCertificate(context.Background(), cert)
			if (err != nil) != tt.wantErr {
				t.Fatalf("WriteCertificate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(writes, tt.wantWrites) {
				t.Fatalf("writes = %v, want %v", writes, tt.wantWrites)
			}
		})
	}
}

func newTestBackend(t *testing.T, addr string, conf config.VaultConfig) *VaultBackend {
	t.Helper()
	clientConf := api.DefaultConfig()
	clientConf.Address = addr
	clientConf.MaxRetries = 0
	client, err := api.NewClient(clientConf)
	if err != nil {
		t.Fatal(err)
	}
	client.SetToken("test")

	backend, err := NewVaultBackend(client, conf)
	if err != nil {
		t.Fatal(err)
	}
	return backend
}

func TestHasWriteCapability(t *testing.T) {
	tests := []struct {
		name         string
		capabilities []string
		want         bool
	}{
		{name: "create only", capabilities: []string{"create"}, want: true},
		{name: "update only", capabilities: []string{"update"}, want: true},
		{name: "full access", capabilities: []string{"create", "read", "update"}, want: true},
		{name: "root", capabilities: []string{"root"}, want: true},
		{name: "read only", capabilities: []string{"read"}, want: false},
		{name: "deny", capabilities: []string{"deny"}, want: false},
		{name: "empty", capabilities: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasWriteCapability(tt.capabilities); got != tt.want {
				t.Errorf("hasWriteCapability(%v) = %v, want %v", tt.capabilities, got, tt.want)
			}
		})
	}
}

func TestVaultBackend_CanWriteCertificate(t *testing.T) {
	tests := []struct {
		name         string
		capabilities map[string][]string
		statusCode   int
		skipCheck    bool
		wantErr      error
		wantAnyErr   bool
	}{
		{
			name:       "check disabled, capabilities are not looked up",
			skipCheck:  true,
			statusCode: http.StatusInternalServerError,
		},
		{
			name: "both paths writable",
			capabilities: map[string][]string{
				"secret/data/acmevault/prefix/client/example.com/certificate": {"create", "update", "read"},
				"secret/data/acmevault/prefix/client/example.com/privatekey":  {"create", "update"},
			},
		},
		{
			name: "private key path not writable",
			capabilities: map[string][]string{
				"secret/data/acmevault/prefix/client/example.com/certificate": {"create", "update", "read"},
				"secret/data/acmevault/prefix/client/example.com/privatekey":  {"deny"},
			},
			wantErr: certstorage.ErrPermissionDenied,
		},
		{
			name: "certificate path read only",
			capabilities: map[string][]string{
				"secret/data/acmevault/prefix/client/example.com/certificate": {"read"},
				"secret/data/acmevault/prefix/client/example.com/privatekey":  {"create"},
			},
			wantErr: certstorage.ErrPermissionDenied,
		},
		{
			name:       "capabilities lookup fails",
			statusCode: http.StatusInternalServerError,
			wantAnyErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(capabilitiesHandler(t, tt.statusCode, tt.capabilities))
			defer srv.Close()

			backend := newTestBackend(t, srv.URL, config.VaultConfig{Kv2MountPath: "secret", PathPrefix: "prefix", SkipWritePermissionCheck: tt.skipCheck})
			assertErr(t, backend.CanWriteCertificate(context.Background(), "example.com"), tt.wantErr, tt.wantAnyErr)
		})
	}
}

func capabilitiesHandler(t *testing.T, statusCode int, capabilities map[string][]string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/sys/capabilities-self" {
			t.Errorf("unexpected request to %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if statusCode != 0 {
			w.WriteHeader(statusCode)
			return
		}
		var body struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		caps, ok := capabilities[body.Path]
		if !ok {
			t.Errorf("unexpected path %q", body.Path)
			caps = []string{"deny"}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"capabilities": caps, body.Path: caps},
		})
	}
}

func assertErr(t *testing.T, err, wantErr error, wantAnyErr bool) {
	t.Helper()
	switch {
	case wantErr != nil:
		if !errors.Is(err, wantErr) {
			t.Fatalf("error = %v, want %v", err, wantErr)
		}
	case wantAnyErr:
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	default:
		if err != nil {
			t.Fatalf("unexpected error = %v", err)
		}
	}
}
