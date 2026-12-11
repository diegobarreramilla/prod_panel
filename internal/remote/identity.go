// Package remote connects paired phones with the PC: pairing through a QR
// code, mutual TLS with pinned certificates, and syncing tasks both ways.
// The server side runs in the daemon; the client side is the phone's.
// See docs/PROTOCOLO_MOVIL.md.
package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// Identity is a device's key pair and certificate. Nobody signs them: each
// side remembers the other's fingerprint when pairing.
type Identity struct {
	Cert        tls.Certificate
	Fingerprint string
}

// Fingerprint identifies a certificate: SHA-256 of its DER, base64url.
func Fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// NewIdentity makes a key pair and a self-signed certificate for name.
func NewIdentity(name string) (Identity, []byte, []byte, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Identity{}, nil, nil, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 64))
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(30, 0, 0), // pinned, not trusted by date
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		return Identity{}, nil, nil, err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return Identity{}, nil, nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	id, err := parseIdentity(certPEM, keyPEM)
	return id, certPEM, keyPEM, err
}

func parseIdentity(certPEM, keyPEM []byte) (Identity, error) {
	c, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return Identity{}, err
	}
	return Identity{Cert: c, Fingerprint: Fingerprint(c.Certificate[0])}, nil
}

// LoadIdentity reads dir/cert.pem and dir/key.pem, creating them the first
// time. The key never leaves this device.
func LoadIdentity(dir, name string) (Identity, error) {
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	certPEM, err1 := os.ReadFile(certPath)
	keyPEM, err2 := os.ReadFile(keyPath)
	if err1 == nil && err2 == nil {
		return parseIdentity(certPEM, keyPEM)
	}
	if !errors.Is(err1, os.ErrNotExist) && err1 != nil {
		return Identity{}, err1
	}
	id, certPEM, keyPEM, err := NewIdentity(name)
	if err != nil {
		return Identity{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Identity{}, err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return Identity{}, err
	}
	return id, os.WriteFile(certPath, certPEM, 0o600)
}
