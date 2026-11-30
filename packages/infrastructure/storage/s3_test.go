package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestDetectMIMEAndValidation(t *testing.T) {
	pdf := []byte("%PDF-1.4\nfake document")
	png := []byte("\x89PNG\r\n\x1a\nfake")
	jpg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00}

	if got := detectMIME(pdf); got != "application/pdf" {
		t.Fatalf("pdf detected as %q", got)
	}
	if got := detectMIME(png); got != "image/png" {
		t.Fatalf("png detected as %q", got)
	}
	if got := detectMIME(jpg); got != "image/jpeg" {
		t.Fatalf("jpeg detected as %q", got)
	}
	if got := detectMIME([]byte("<html>not a document</html>")); got != "" {
		t.Fatalf("html detected as %q", got)
	}
	if !safeSegment("foundation-1") || safeSegment("../other") || safeSegment("a/b") || safeSegment("") {
		t.Fatal("segment validation is wrong")
	}
}

func TestPutRejectsMismatchBeforeUpload(t *testing.T) {
	store := &S3Store{}
	pdf := []byte("%PDF-1.4\nfake document")
	if _, err := store.Put(context.Background(), "foundation-1", "payment-proof", "image/png", pdf); !errors.Is(err, ErrInvalidMIME) {
		t.Fatalf("declared/actual mismatch = %v, want ErrInvalidMIME", err)
	}
	if _, err := store.Put(context.Background(), "foundation-1", "unknown", "application/pdf", pdf); !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("unknown category = %v, want ErrInvalidCategory", err)
	}
	if _, err := store.Put(context.Background(), "../foundation", "payment-proof", "application/pdf", pdf); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("traversal key = %v, want ErrInvalidKey", err)
	}
}

func TestS3StoreRoundTripAgainstLocalMinIO(t *testing.T) {
	cfg, err := ConfigFromEnv()
	if err != nil {
		t.Skipf("S3 environment not configured: %v", err)
	}
	store, err := NewS3Store(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := store.EnsureBucket(ctx); err != nil {
		t.Skipf("S3 endpoint not reachable: %v", err)
	}

	pdf := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n%%EOF\n")
	key, err := store.Put(ctx, "foundation-e2e", "payment-proof", "application/pdf", pdf)
	if err != nil {
		t.Fatal(err)
	}
	if len(key) <= len("foundation-e2e/payment-proof/") || key[:len("foundation-e2e/payment-proof/")] != "foundation-e2e/payment-proof/" {
		t.Fatalf("unexpected key layout: %q", key)
	}

	got, contentType, err := store.Get(ctx, "foundation-e2e", key)
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "application/pdf" || !bytes.Equal(got, pdf) {
		t.Fatalf("round trip mismatch: type=%q bytes=%d", contentType, len(got))
	}

	if _, _, err := store.Get(ctx, "other-foundation", key); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("cross-tenant get = %v, want ErrInvalidKey", err)
	}
	if _, err := store.PresignGet(ctx, "other-foundation", key, time.Minute); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("cross-tenant presign = %v, want ErrInvalidKey", err)
	}

	signed, err := store.PresignGet(ctx, "foundation-e2e", key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(signed)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Equal(body, pdf) {
		t.Fatalf("presigned download status=%d bytes=%d", resp.StatusCode, len(body))
	}
}
