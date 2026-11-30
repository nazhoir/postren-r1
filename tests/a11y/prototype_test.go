package a11y

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const prototypeDir = "../../docs/design/prototype"

func TestPrototypeAccessibilityInvariants(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(prototypeDir, "*.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 12 {
		t.Fatalf("expected 12 prototype screens, got %d", len(files))
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			body, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			html := string(body)

			checks := []struct {
				name string
				ok   bool
			}{
				{"lang=id", strings.Contains(html, `lang="id"`)},
				{"one h1", strings.Count(html, "<h1") == 1},
				{"skip link", strings.Contains(html, `class="skip" href="#main"`)},
				{"labeled menu", strings.Contains(html, `id="menuButton"`) &&
					strings.Contains(html, `aria-expanded="false"`) &&
					strings.Contains(html, `aria-controls="mobileMenu"`)},
				{"mobile sheet", strings.Contains(html, `id="mobileMenu"`) &&
					strings.Contains(html, `role="dialog"`)},
				{"archive comment", strings.Contains(html, "ARSIP HISTORIS")},
				{"archive banner", strings.Contains(html, `class="prototype-archive-banner"`) &&
					strings.Contains(html, `aria-label="Arsip historis"`) &&
					strings.Contains(html, "Arsip Historis")},
			}
			for _, check := range checks {
				if !check.ok {
					t.Errorf("%s: missing %s", filepath.Base(file), check.name)
				}
			}

			// Every local HTML link must resolve to a file in the prototype folder.
			for _, href := range strings.Split(html, `href="`) {
				if !strings.Contains(href, ".html") {
					continue
				}
				end := strings.IndexByte(href, '"')
				if end < 0 {
					continue
				}
				target := href[:end]
				if _, err := os.Stat(filepath.Join(prototypeDir, target)); err != nil {
					t.Errorf("%s: broken link %q", filepath.Base(file), target)
				}
			}
		})
	}

	styles, err := os.ReadFile(filepath.Join(prototypeDir, "styles.css"))
	if err != nil {
		t.Fatalf("read prototype styles.css: %v", err)
	}
	if !strings.Contains(string(styles), ".prototype-archive-banner") {
		t.Errorf("docs/design/prototype/styles.css missing .prototype-archive-banner styling")
	}
}
