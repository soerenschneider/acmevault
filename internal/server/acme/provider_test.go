package acme

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"testing"

	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/soerenschneider/acmevault/internal/config"
)

func generateCertPrivateKey(keyType string) (crypto.Signer, error) {
	legoKeyType, err := toLegoKeyType(keyType)
	if err != nil {
		return nil, err
	}
	return certcrypto.GeneratePrivateKey(legoKeyType)
}

func TestToLegoKeyType(t *testing.T) {
	tests := []struct {
		keyType string
		rsaBits int
		curve   elliptic.Curve
		wantErr bool
	}{
		{keyType: config.KeyTypeRsa4096, rsaBits: 4096},
		{keyType: config.KeyTypeEc384, curve: elliptic.P384()},
		{keyType: "rsa2048", wantErr: true},
		{keyType: "rsa3072", wantErr: true},
		{keyType: "ec256", wantErr: true},
		{keyType: "RSA4096", wantErr: true},
		{keyType: "EC384", wantErr: true},
		{keyType: "MLDSA65", wantErr: true},
		{keyType: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.keyType, func(t *testing.T) {
			key, err := generateCertPrivateKey(tt.keyType)
			if (err != nil) != tt.wantErr {
				t.Fatalf("generateCertPrivateKey() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}

			switch k := key.(type) {
			case *rsa.PrivateKey:
				if k.N.BitLen() != tt.rsaBits {
					t.Errorf("got %d bit RSA key, want %d", k.N.BitLen(), tt.rsaBits)
				}
			case *ecdsa.PrivateKey:
				if k.Curve != tt.curve {
					t.Errorf("got curve %s, want %s", k.Curve.Params().Name, tt.curve.Params().Name)
				}
			default:
				t.Fatalf("unexpected key type %T", key)
			}
		})
	}
}

func TestSupportedCertKeyTypesAreSecure(t *testing.T) {
	for name, keyType := range supportedCertKeyTypes {
		key, err := generateCertPrivateKey(name)
		if err != nil {
			t.Fatalf("could not generate key for %s: %v", name, err)
		}
		switch k := key.(type) {
		case *rsa.PrivateKey:
			if k.N.BitLen() < 4096 {
				t.Errorf("%s (%s) is an insecure RSA key size: %d", name, keyType, k.N.BitLen())
			}
		case *ecdsa.PrivateKey:
			if k.Curve.Params().BitSize <= 256 {
				t.Errorf("%s (%s) is an insecure curve: %s", name, keyType, k.Curve.Params().Name)
			}
		default:
			t.Errorf("%s (%s) has unexpected key type %T", name, keyType, key)
		}
	}
}
