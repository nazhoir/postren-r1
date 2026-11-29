// Package security implements the PII protection port with AES-256-GCM and a
// keyed tenant-scoped HMAC blind index (schema-review-R1 Q7, R1.1 Q9).
package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// PIIProtector encrypts a value and derives a deterministic tenant-scoped blind
// index for equality lookups. Keys are supplied at runtime and never stored in code.
type PIIProtector struct {
	aead       cipher.AEAD
	hmacKey    []byte
	keyVersion int
}

// NewPIIProtector constructs a PIIProtector with default key version 1.
func NewPIIProtector(encodedKeys ...string) (*PIIProtector, error) {
	if len(encodedKeys) != 2 {
		return nil, errors.New("security: encryption key and blind index key are required")
	}
	return NewPIIProtectorWithVersion(encodedKeys[0], encodedKeys[1], 1)
}

// NewPIIProtectorWithVersion constructs a PIIProtector tagged with an explicit
// key version (>= 1) to support zero-downtime PII key rotation.
func NewPIIProtectorWithVersion(encodedEncryptionKey, encodedBlindKey string, keyVersion int) (*PIIProtector, error) {
	if keyVersion < 1 {
		return nil, errors.New("security: PII key version must be >= 1")
	}
	encryptionKey, err := base64.StdEncoding.DecodeString(encodedEncryptionKey)
	if err != nil || len(encryptionKey) != 32 {
		return nil, errors.New("security: ENCRYPTION_KEY must be base64 of 32 bytes")
	}
	blindKey, err := base64.StdEncoding.DecodeString(encodedBlindKey)
	if err != nil || len(blindKey) != 32 {
		return nil, errors.New("security: BLIND_INDEX_KEY must be base64 of 32 bytes")
	}
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &PIIProtector{
		aead:       aead,
		hmacKey:    blindKey,
		keyVersion: keyVersion,
	}, nil
}

// KeyVersion returns the active key version number (defaults to 1).
func (p *PIIProtector) KeyVersion() int {
	if p.keyVersion < 1 {
		return 1
	}
	return p.keyVersion
}

// KeyVersionTag returns the canonical version tag (e.g. "v1").
func (p *PIIProtector) KeyVersionTag() string {
	return fmt.Sprintf("v%d", p.KeyVersion())
}

// Decrypt reverses Protect / ProtectForTenant. Used by authorized PDP subject-access flows.
func (p *PIIProtector) Decrypt(ciphertext []byte) (string, error) {
	if len(ciphertext) < p.aead.NonceSize() {
		return "", errors.New("security: ciphertext too short")
	}
	nonce, body := ciphertext[:p.aead.NonceSize()], ciphertext[p.aead.NonceSize():]
	plaintext, err := p.aead.Open(nil, nonce, body, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// BlindIndexBytesForTenant computes the raw 32-byte tenant-scoped HMAC-SHA256:
// HMAC-SHA256(key, foundationID + ":" + field + ":" + normalizedPlaintext).
// Scoping by foundationID and field prevents cross-tenant and cross-field correlation.
func (p *PIIProtector) BlindIndexBytesForTenant(foundationID, field, plaintext string) []byte {
	normalized := strings.TrimSpace(plaintext)
	mac := hmac.New(sha256.New, p.hmacKey)
	_, _ = mac.Write([]byte(foundationID))
	_, _ = mac.Write([]byte(":"))
	_, _ = mac.Write([]byte(field))
	_, _ = mac.Write([]byte(":"))
	_, _ = mac.Write([]byte(normalized))
	return mac.Sum(nil)
}

// BlindIndexForTenant returns the hex-encoded tenant-scoped blind index string
// for foundationID, field, and plaintext.
func (p *PIIProtector) BlindIndexForTenant(foundationID, field, plaintext string) string {
	return hex.EncodeToString(p.BlindIndexBytesForTenant(foundationID, field, plaintext))
}

// ProtectForTenant encrypts plaintext with AES-256-GCM (random nonce) and
// derives a tenant- and field-scoped HMAC-SHA256 blind index.
func (p *PIIProtector) ProtectForTenant(foundationID, field, plaintext string) (ciphertext, blindIndex []byte, err error) {
	if strings.TrimSpace(foundationID) == "" {
		return nil, nil, errors.New("security: foundation_id is required for tenant-scoped blind index")
	}
	if strings.TrimSpace(field) == "" {
		return nil, nil, errors.New("security: field name is required for tenant-scoped blind index")
	}
	nonce := make([]byte, p.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	ciphertext = p.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return ciphertext, p.BlindIndexBytesForTenant(foundationID, field, plaintext), nil
}

// Protect returns a random-nonce ciphertext and a deterministic blind index.
// Prefer ProtectForTenant so blind indexes are isolated per foundation.
func (p *PIIProtector) Protect(plaintext string) (ciphertext, blindIndex []byte, err error) {
	nonce := make([]byte, p.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	ciphertext = p.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	mac := hmac.New(sha256.New, p.hmacKey)
	_, _ = mac.Write([]byte(plaintext))
	return ciphertext, mac.Sum(nil), nil
}
