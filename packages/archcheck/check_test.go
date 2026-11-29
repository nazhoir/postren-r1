package archcheck

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestDomainForbiddenImports(t *testing.T) {
	violations, err := Check(filepath.Join("..", "domain"))
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		for _, v := range violations {
			t.Error(v.String())
		}
		t.Fatalf("domain has %d forbidden imports", len(violations))
	}
}

func TestCheckRejectsForbiddenImports(t *testing.T) {
	for _, bad := range Forbidden {
		t.Run(bad, func(t *testing.T) {
			dir := t.TempDir()
			src := "package probe\nimport _ " + strconv.Quote(bad) + "\n"
			if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			violations, err := Check(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(violations) == 0 {
				t.Fatalf("checker accepted forbidden import %q", bad)
			}
			if violations[0].Import != bad {
				t.Fatalf("reported import %q, want %q", violations[0].Import, bad)
			}
		})
	}
}

func TestCheckHandlesRawStringAndSubpackage(t *testing.T) {
	dir := t.TempDir()
	src := "package probe\nimport _ `net/http/httptest`\n"
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	violations, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 1 {
		t.Fatalf("raw-string subpackage import produced %d violations, want 1: %v", len(violations), violations)
	}
}

func TestCheckAllowsCleanImport(t *testing.T) {
	dir := t.TempDir()
	src := "package probe\nimport _ \"strings\"\n"
	if err := os.WriteFile(filepath.Join(dir, "probe.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	violations, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("checker rejected a clean import: %v", violations)
	}
}
