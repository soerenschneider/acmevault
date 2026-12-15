package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/acme"
	"github.com/soerenschneider/acmevault/internal/config"
	"github.com/soerenschneider/acmevault/pkg/certstorage"
	"github.com/stretchr/testify/mock"
)

func TestObtainAndHandleCert(t *testing.T) {
	domain := config.DomainsConfig{Domain: "example.com"}
	obtained := &certstorage.AcmeCertificate{Domain: "example.com", Certificate: selfSignedCert(t, 90*24*time.Hour)}
	renewed := &certstorage.AcmeCertificate{Domain: "example.com", Certificate: selfSignedCert(t, 90*24*time.Hour)}

	tests := []struct {
		name       string
		stored     *certstorage.AcmeCertificate
		readErr    error
		writeErr   error
		wantObtain bool
		wantRenew  bool
		wantErr    bool
	}{
		{
			name:       "no cert stored, obtain new cert",
			readErr:    certstorage.ErrNotFound,
			wantObtain: true,
		},
		{
			name:       "invalid cert data stored, obtain new cert",
			readErr:    fmt.Errorf("%w: could not parse", certstorage.ErrInvalidData),
			wantObtain: true,
		},
		{
			name:       "stored cert can not be parsed, obtain new cert",
			stored:     &certstorage.AcmeCertificate{Domain: "example.com"},
			wantObtain: true,
		},
		{
			name:    "storage unavailable, do not obtain new cert",
			readErr: errors.New("connection refused"),
			wantErr: true,
		},
		{
			name:    "permission denied, do not obtain new cert",
			readErr: certstorage.ErrPermissionDenied,
			wantErr: true,
		},
		{
			name:      "stored cert expires soon, renew cert",
			stored:    &certstorage.AcmeCertificate{Domain: "example.com", Certificate: selfSignedCert(t, 10*24*time.Hour)},
			wantRenew: true,
		},
		{
			name:     "no cert stored but cert can not be written, do not obtain new cert",
			readErr:  certstorage.ErrNotFound,
			writeErr: certstorage.ErrPermissionDenied,
			wantErr:  true,
		},
		{
			name:     "stored cert expires soon but cert can not be written, do not renew cert",
			stored:   &certstorage.AcmeCertificate{Domain: "example.com", Certificate: selfSignedCert(t, 10*24*time.Hour)},
			writeErr: certstorage.ErrPermissionDenied,
			wantErr:  true,
		},
		{
			name:     "write permission can not be determined, do not obtain new cert",
			readErr:  certstorage.ErrNotFound,
			writeErr: errors.New("connection refused"),
			wantErr:  true,
		},
		{
			name:   "stored cert still valid, do nothing",
			stored: &certstorage.AcmeCertificate{Domain: "example.com", Certificate: selfSignedCert(t, 89*24*time.Hour)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dealer := &MockAcmeDealer{}
			certStorage := &MockStorage{}
			server := AcmeVault{
				acmeClient:  dealer,
				certStorage: certStorage,
				domains:     []config.DomainsConfig{domain},
			}

			certStorage.On("ReadPublicCertificateData", domain.Domain).Return(tt.stored, tt.readErr)
			dealer.On("ObtainCert").Return(obtained, nil)
			dealer.On("RenewCert").Return(renewed, nil)
			certStorage.On("CanWriteCertificate", domain.Domain).Return(tt.writeErr)
			certStorage.On("WriteCertificate", mock.Anything).Return(nil)

			err := server.obtainAndHandleCert(context.Background(), domain)
			if (err != nil) != tt.wantErr {
				t.Fatalf("obtainAndHandleCert() error = %v, wantErr %v", err, tt.wantErr)
			}

			assertCertRequested(t, dealer, certStorage, "ObtainCert", tt.wantObtain, obtained)
			assertCertRequested(t, dealer, certStorage, "RenewCert", tt.wantRenew, renewed)

			requested := tt.wantObtain || tt.wantRenew
			switch {
			case requested:
				certStorage.AssertCalled(t, "CanWriteCertificate", domain.Domain)
			case tt.writeErr == nil:
				certStorage.AssertNotCalled(t, "CanWriteCertificate", mock.Anything)
				certStorage.AssertNotCalled(t, "WriteCertificate", mock.Anything)
			default:
				certStorage.AssertNotCalled(t, "WriteCertificate", mock.Anything)
			}
		})
	}
}

func assertCertRequested(t *testing.T, dealer *MockAcmeDealer, storage *MockStorage, method string, want bool, cert *certstorage.AcmeCertificate) {
	t.Helper()
	if want {
		dealer.AssertCalled(t, method)
		storage.AssertCalled(t, "WriteCertificate", cert)
	} else {
		dealer.AssertNotCalled(t, method)
	}
}

func selfSignedCert(t *testing.T, validFor time.Duration) []byte {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(validFor),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

type MockAcmeDealer struct {
	mock.Mock
}

func (m *MockAcmeDealer) RegisterAccount(ctx context.Context) (*acme.ExtendedAccount, error) {
	args := m.Called()
	if nil == args.Get(0) {
		return nil, args.Error(1)
	}
	return args.Get(0).(*acme.ExtendedAccount), args.Error(1)
}

func (m *MockAcmeDealer) ObtainCert(ctx context.Context, domains config.DomainsConfig) (*certstorage.AcmeCertificate, error) {
	args := m.Called()
	if nil == args.Get(0) {
		return nil, args.Error(1)
	}
	return args.Get(0).(*certstorage.AcmeCertificate), args.Error(1)
}

func (m *MockAcmeDealer) RenewCert(ctx context.Context, domain config.DomainsConfig, cert *certstorage.AcmeCertificate) (*certstorage.AcmeCertificate, error) {
	args := m.Called()
	if nil == args.Get(0) {
		return nil, args.Error(1)
	}

	return args.Get(0).(*certstorage.AcmeCertificate), args.Error(1)
}

type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) Authenticate() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockStorage) WriteCertificate(_ context.Context, resource *certstorage.AcmeCertificate) error {
	args := m.Called(resource)
	return args.Error(0)
}

func (m *MockStorage) ReadPublicCertificateData(_ context.Context, domain string) (*certstorage.AcmeCertificate, error) {
	args := m.Called(domain)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*certstorage.AcmeCertificate), args.Error(1)
}

func (m *MockStorage) ReadFullCertificateData(_ context.Context, domain string) (*certstorage.AcmeCertificate, error) {
	args := m.Called(domain)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*certstorage.AcmeCertificate), args.Error(1)
}

func (m *MockStorage) CanWriteCertificate(_ context.Context, domain string) error {
	args := m.Called(domain)
	return args.Error(0)
}

func (m *MockStorage) Logout() error {
	args := m.Called()
	return args.Error(0)
}
