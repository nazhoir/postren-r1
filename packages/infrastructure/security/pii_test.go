package security

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func key(seed byte) string {
	data := bytes.Repeat([]byte{seed}, 32)
	return base64.StdEncoding.EncodeToString(data)
}

func TestProtectRoundTrip(t *testing.T) {
	p, err := NewPIIProtector(key(1), key(2))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, index, err := p.Protect("3201012345678901")
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := p.Decrypt(ciphertext)
	if err != nil || plaintext != "3201012345678901" {
		t.Fatalf("plaintext=%q err=%v", plaintext, err)
	}
	_, sameIndex, err := p.Protect("3201012345678901")
	if err != nil || !bytes.Equal(index, sameIndex) {
		t.Fatalf("blind index is not deterministic: %v", err)
	}
	_, otherIndex, _ := p.Protect("3201012345678902")
	if bytes.Equal(index, otherIndex) {
		t.Fatal("different values share a blind index")
	}
	if bytes.Contains(ciphertext, []byte("3201012345678901")) {
		t.Fatal("plaintext visible in ciphertext")
	}
}

func TestProtectForTenantIsolationAndVersion(t *testing.T) {
	p, err := NewPIIProtectorWithVersion(key(1), key(2), 2)
	if err != nil {
		t.Fatal(err)
	}
	if p.KeyVersion() != 2 || p.KeyVersionTag() != "v2" {
		t.Fatalf("unexpected key version: %d / %s", p.KeyVersion(), p.KeyVersionTag())
	}

	cipherA, idxA, err := p.ProtectForTenant("foundation-a", "nik", "3201012345678901")
	if err != nil {
		t.Fatal(err)
	}
	_, idxA2, err := p.ProtectForTenant("foundation-a", "nik", "3201012345678901")
	if err != nil {
		t.Fatal(err)
	}
	_, idxB, err := p.ProtectForTenant("foundation-b", "nik", "3201012345678901")
	if err != nil {
		t.Fatal(err)
	}
	_, idxKK, err := p.ProtectForTenant("foundation-a", "kk", "3201012345678901")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(idxA, idxA2) {
		t.Fatal("same tenant/field/value produced different blind indexes")
	}
	if bytes.Equal(idxA, idxB) {
		t.Fatal("different tenants produced identical blind indexes (cross-tenant correlation leak)")
	}
	if bytes.Equal(idxA, idxKK) {
		t.Fatal("different fields produced identical blind indexes")
	}
	if got, err := p.Decrypt(cipherA); err != nil || got != "3201012345678901" {
		t.Fatalf("decrypt failed: got=%q err=%v", got, err)
	}

	hexA := p.BlindIndexForTenant("foundation-a", "nik", "3201012345678901")
	hexB := p.BlindIndexForTenant("foundation-b", "nik", "3201012345678901")
	if len(hexA) != 64 || hexA == hexB {
		t.Fatalf("unexpected hex blind indexes: a=%q b=%q", hexA, hexB)
	}

	if _, _, err := p.ProtectForTenant("", "nik", "3201012345678901"); err == nil {
		t.Fatal("empty foundation_id accepted")
	}
}

func TestNewPIIProtectorValidatesKeys(t *testing.T) {
	if _, err := NewPIIProtector(); err == nil {
		t.Fatal("missing keys accepted")
	}
	if _, err := NewPIIProtector("not-base64", key(2)); err == nil {
		t.Fatal("invalid key accepted")
	}
	if _, err := NewPIIProtectorWithVersion(key(1), key(2), 0); err == nil {
		t.Fatal("key version 0 accepted")
	}
}
