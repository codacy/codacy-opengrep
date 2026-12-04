package main

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"

	"golang.org/x/crypto/curve25519"
)

func rsaOperations(message []byte) ([]byte, []byte, error) {
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	key, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return nil, nil, err
	}
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, message, nil)
	if err != nil {
		return nil, nil, err
	}
	digest := sha256.Sum256(message)
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	signature, err := rsa.SignPSS(rand.Reader, key, crypto.SHA256, digest[:], nil)
	return ciphertext, signature, err
}

func ellipticCurveOperations(message []byte, der []byte) error {
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(message)
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	if _, err := ecdsa.SignASN1(rand.Reader, ecdsaKey, digest[:]); err != nil {
		return err
	}

	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	edPublic, edPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	_ = ed25519.Sign(edPrivate, message)
	_ = edPublic

	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	ecdhKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	_ = ecdhKey

	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	_, err = curve25519.X25519(make([]byte, 32), curve25519.Basepoint)

	// ruleid: codacy.go.security.quantum-vulnerable-crypto
	_, err = x509.ParsePKCS1PrivateKey(der)
	return err
}

func tlsConfigs() []*tls.Config {
	return []*tls.Config{
		{
			MinVersion: tls.VersionTLS13,
			// ruleid: codacy.go.security.tls-post-quantum-key-exchange-disabled
			CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
		},
		{
			MinVersion: tls.VersionTLS13,
			// ok: codacy.go.security.tls-post-quantum-key-exchange-disabled
			CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
		},
		{
			// ok: codacy.go.security.tls-post-quantum-key-exchange-disabled
			CurvePreferences: []tls.CurveID{tls.SecP256r1MLKEM768, tls.CurveP256},
		},
		{
			// ok: codacy.go.security.tls-post-quantum-key-exchange-disabled
			MinVersion: tls.VersionTLS13,
		},
	}
}

func postQuantumAndSymmetric(message []byte) error {
	// ok: codacy.go.security.quantum-vulnerable-crypto
	decapsulationKey, err := mlkem.GenerateKey768()
	if err != nil {
		return err
	}
	// ok: codacy.go.security.quantum-vulnerable-crypto
	sharedKey, _ := decapsulationKey.EncapsulationKey().Encapsulate()

	// ok: codacy.go.security.quantum-vulnerable-crypto
	block, err := aes.NewCipher(sharedKey)
	if err != nil {
		return err
	}
	// ok: codacy.go.security.quantum-vulnerable-crypto
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	_ = gcm.Seal(nil, make([]byte, gcm.NonceSize()), message, nil)
	return nil
}

func main() {}
