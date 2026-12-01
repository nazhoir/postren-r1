package a11y

import (
	"bytes"
	"context"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"postren/apps/web/pages"
	"postren/packages/ui/components/alertdialog"
	"postren/packages/ui/components/dialog"
	"postren/packages/ui/components/sheet"
)

type oklchColor struct {
	L     float64
	C     float64
	H     float64
	Alpha float64
}

type srgbColor struct {
	R, G, B float64
}

func parseOKLCH(t *testing.T, raw string) oklchColor {
	t.Helper()
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "oklch(") || !strings.HasSuffix(raw, ")") {
		t.Fatalf("invalid oklch value: %q", raw)
	}
	inner := strings.TrimSpace(raw[len("oklch(") : len(raw)-1])
	alpha := 1.0
	if parts := strings.Split(inner, "/"); len(parts) == 2 {
		inner = strings.TrimSpace(parts[0])
		aStr := strings.TrimSpace(parts[1])
		if strings.HasSuffix(aStr, "%") {
			v, err := strconv.ParseFloat(strings.TrimSuffix(aStr, "%"), 64)
			if err != nil {
				t.Fatalf("invalid alpha percentage %q in %q: %v", aStr, raw, err)
			}
			alpha = v / 100.0
		} else {
			v, err := strconv.ParseFloat(aStr, 64)
			if err != nil {
				t.Fatalf("invalid alpha %q in %q: %v", aStr, raw, err)
			}
			alpha = v
		}
	}
	fields := strings.Fields(inner)
	if len(fields) != 3 {
		t.Fatalf("expected 3 oklch channels in %q, got %d", raw, len(fields))
	}
	parseCh := func(s string) float64 {
		if strings.HasSuffix(s, "%") {
			v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
			if err != nil {
				t.Fatalf("invalid channel %q in %q: %v", s, raw, err)
			}
			return v / 100.0
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			t.Fatalf("invalid channel %q in %q: %v", s, raw, err)
		}
		return v
	}
	return oklchColor{
		L:     parseCh(fields[0]),
		C:     parseCh(fields[1]),
		H:     parseCh(fields[2]),
		Alpha: alpha,
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func linearToSRGB(c float64) float64 {
	c = clamp01(c)
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1.0/2.4) - 0.055
}

func srgbToLinear(c float64) float64 {
	c = clamp01(c)
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func oklchToSRGB(c oklchColor) srgbColor {
	hRad := c.H * math.Pi / 180.0
	a := c.C * math.Cos(hRad)
	b := c.C * math.Sin(hRad)

	l_ := c.L + 0.3963377774*a + 0.2158037573*b
	m_ := c.L - 0.1055613458*a - 0.0638541728*b
	s_ := c.L - 0.0894841775*a - 1.2914855480*b

	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_

	rLin := +4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	gLin := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	bLin := -0.0041960863*l - 0.7034186147*m + 1.7076147010*s

	return srgbColor{
		R: linearToSRGB(rLin),
		G: linearToSRGB(gLin),
		B: linearToSRGB(bLin),
	}
}

func compositeOver(fg oklchColor, bg srgbColor) srgbColor {
	fgRGB := oklchToSRGB(fg)
	a := clamp01(fg.Alpha)
	return srgbColor{
		R: a*fgRGB.R + (1-a)*bg.R,
		G: a*fgRGB.G + (1-a)*bg.G,
		B: a*fgRGB.B + (1-a)*bg.B,
	}
}

func relativeLuminance(c srgbColor) float64 {
	return 0.2126*srgbToLinear(c.R) + 0.7152*srgbToLinear(c.G) + 0.0722*srgbToLinear(c.B)
}

func contrastRatio(fg, bg oklchColor) float64 {
	bgRGB := oklchToSRGB(bg)
	fgRGB := compositeOver(fg, bgRGB)
	l1 := relativeLuminance(fgRGB)
	l2 := relativeLuminance(bgRGB)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func parseCSSBlockTokens(t *testing.T, css, selector string) map[string]string {
	t.Helper()
	re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(selector) + `\s*\{(.*?)\}`)
	m := re.FindStringSubmatch(css)
	if len(m) < 2 {
		t.Fatalf("selector %q not found in globals.css", selector)
	}
	tokens := map[string]string{}
	declRe := regexp.MustCompile(`(--[a-z0-9-]+)\s*:\s*([^;]+);`)
	for _, match := range declRe.FindAllStringSubmatch(m[1], -1) {
		tokens[strings.TrimSpace(match[1])] = strings.TrimSpace(match[2])
	}
	return tokens
}

func TestWCAGTokenContrastInvariants(t *testing.T) {
	cssPath := filepath.Join("..", "..", "packages", "ui", "styles", "globals.css")
	raw, err := os.ReadFile(cssPath)
	if err != nil {
		t.Fatalf("read globals.css: %v", err)
	}
	css := string(raw)

	if strings.Contains(css, "outline-ring/50") {
		t.Errorf("globals.css must not fade focus outlines with outline-ring/50")
	}
	if !strings.Contains(css, "outline-ring;") {
		t.Errorf("globals.css must apply 100%% opacity outline-ring in @layer base")
	}

	light := parseCSSBlockTokens(t, css, ":root")
	dark := parseCSSBlockTokens(t, css, ".dark")

	mustToken := func(m map[string]string, name string) oklchColor {
		t.Helper()
		val, ok := m[name]
		if !ok {
			t.Fatalf("missing token %s", name)
		}
		return parseOKLCH(t, val)
	}

	destructiveBtnText := parseOKLCH(t, "oklch(0.985 0 0)")

	checks := []struct {
		name     string
		fg       oklchColor
		bg       oklchColor
		minRatio float64
	}{
		{"light foreground on background", mustToken(light, "--foreground"), mustToken(light, "--background"), 4.5},
		{"light card-foreground on card", mustToken(light, "--card-foreground"), mustToken(light, "--card"), 4.5},
		{"light primary-foreground on primary", mustToken(light, "--primary-foreground"), mustToken(light, "--primary"), 4.5},
		{"light muted-foreground on card", mustToken(light, "--muted-foreground"), mustToken(light, "--card"), 4.5},
		{"light muted-foreground on muted", mustToken(light, "--muted-foreground"), mustToken(light, "--muted"), 4.5},
		{"light ring on background (SC 1.4.11)", mustToken(light, "--ring"), mustToken(light, "--background"), 3.0},
		{"light sidebar-ring on sidebar (SC 1.4.11)", mustToken(light, "--sidebar-ring"), mustToken(light, "--sidebar"), 3.0},
		{"light input border on card (SC 1.4.11)", mustToken(light, "--input"), mustToken(light, "--card"), 3.0},
		{"light destructive text on card", mustToken(light, "--destructive"), mustToken(light, "--card"), 4.5},
		{"solid destructive button text on light destructive", destructiveBtnText, mustToken(light, "--destructive"), 4.5},

		{"dark foreground on background", mustToken(dark, "--foreground"), mustToken(dark, "--background"), 4.5},
		{"dark card-foreground on card", mustToken(dark, "--card-foreground"), mustToken(dark, "--card"), 4.5},
		{"dark primary-foreground on primary", mustToken(dark, "--primary-foreground"), mustToken(dark, "--primary"), 4.5},
		{"dark muted-foreground on card", mustToken(dark, "--muted-foreground"), mustToken(dark, "--card"), 4.5},
		{"dark ring on card (SC 1.4.11)", mustToken(dark, "--ring"), mustToken(dark, "--card"), 3.0},
		{"dark sidebar-ring on sidebar (SC 1.4.11)", mustToken(dark, "--sidebar-ring"), mustToken(dark, "--sidebar"), 3.0},
		{"dark input border on card (SC 1.4.11)", mustToken(dark, "--input"), mustToken(dark, "--card"), 3.0},
		{"dark destructive text on card", mustToken(dark, "--destructive"), mustToken(dark, "--card"), 4.5},
	}

	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			ratio := contrastRatio(tc.fg, tc.bg)
			if ratio < tc.minRatio {
				t.Errorf("%s: contrast %.2f:1 is below WCAG 2.1 AA minimum %.1f:1", tc.name, ratio, tc.minRatio)
			}
		})
	}
}

func TestLiveUIComponentAccessibilityAndAssets(t *testing.T) {
	t.Run("self-hosted HTMX v2 in base layout", func(t *testing.T) {
		baseBytes, err := os.ReadFile(filepath.Join("..", "..", "apps", "web", "layouts", "base.templ"))
		if err != nil {
			t.Fatalf("read base.templ: %v", err)
		}
		baseSrc := string(baseBytes)
		if strings.Contains(baseSrc, "cdn.jsdelivr.net") || strings.Contains(baseSrc, "htmx.org@4") {
			t.Errorf("base.templ must not load HTMX from external beta CDN")
		}
		if !strings.Contains(baseSrc, `src="/assets/js/htmx.min.js"`) {
			t.Errorf("base.templ must reference local /assets/js/htmx.min.js")
		}

		htmxPath := filepath.Join("..", "..", "apps", "web", "assets", "js", "htmx.min.js")
		info, err := os.Stat(htmxPath)
		if err != nil {
			t.Fatalf("self-hosted htmx.min.js missing: %v", err)
		}
		if info.Size() < 10_000 {
			t.Errorf("htmx.min.js unexpectedly small (%d bytes)", info.Size())
		}
		htmxContent, err := os.ReadFile(htmxPath)
		if err != nil {
			t.Fatalf("read htmx.min.js: %v", err)
		}
		if !strings.Contains(string(htmxContent), "htmx") {
			t.Errorf("htmx.min.js does not appear to contain HTMX script")
		}
	})

	t.Run("sidebar trigger Indonesian label and 44px touch target", func(t *testing.T) {
		sidebarBytes, err := os.ReadFile(filepath.Join("..", "..", "packages", "ui", "components", "sidebar", "sidebar.templ"))
		if err != nil {
			t.Fatalf("read sidebar.templ: %v", err)
		}
		sidebarSrc := string(sidebarBytes)
		if strings.Contains(sidebarSrc, "Toggle Sidebar") {
			t.Errorf("sidebar.templ must not contain English 'Toggle Sidebar'")
		}
		if !strings.Contains(sidebarSrc, ">Menu<") {
			t.Errorf("sidebar.templ Trigger must render visible Indonesian 'Menu' label")
		}
		if !strings.Contains(sidebarSrc, `aria-label":                 "Menu navigasi"`) && !strings.Contains(sidebarSrc, `"Menu navigasi"`) {
			t.Errorf("sidebar.templ Trigger must include aria-label 'Menu navigasi'")
		}
		if !strings.Contains(sidebarSrc, "min-h-11") || !strings.Contains(sidebarSrc, "min-w-11") {
			t.Errorf("sidebar.templ Trigger must enforce min-h-11 min-w-11 (>= 44x44px)")
		}
	})

	t.Run("button focus ring and solid destructive contrast", func(t *testing.T) {
		btnBytes, err := os.ReadFile(filepath.Join("..", "..", "packages", "ui", "components", "button", "button.templ"))
		if err != nil {
			t.Fatalf("read button.templ: %v", err)
		}
		btnSrc := string(btnBytes)
		if strings.Contains(btnSrc, "ring-ring/30") {
			t.Errorf("button.templ must not fade focus ring with ring-ring/30")
		}
		if strings.Contains(btnSrc, "bg-destructive/10") {
			t.Errorf("button.templ must not use low-contrast bg-destructive/10")
		}
		if !strings.Contains(btnSrc, "focus-visible:ring-ring") {
			t.Errorf("button.templ must use full-opacity focus-visible:ring-ring")
		}
		if !strings.Contains(btnSrc, "bg-destructive text-[oklch(0.985_0_0)]") {
			t.Errorf("button.templ VariantDestructive must use solid bg-destructive with oklch(0.985 0 0) text")
		}
	})

	t.Run("dashboard renders supplied data without placeholder numbers", func(t *testing.T) {
		dashSrcBytes, err := os.ReadFile(filepath.Join("..", "..", "apps", "web", "pages", "dashboard.templ"))
		if err != nil {
			t.Fatalf("read dashboard.templ: %v", err)
		}
		if strings.Contains(string(dashSrcBytes), `Href: "/"`) {
			t.Errorf("dashboard.templ must not link to orphan showcase route '/'")
		}

		var buf bytes.Buffer
		data := pages.DashboardData{
			ActiveInstitutions: 2,
			TotalStudents:      20,
			Institutions: []pages.DashboardInstitution{
				{Name: "Sekolah Satu", EducationLevel: "SD", Active: true},
			},
		}
		if err := pages.Dashboard(data).Render(context.Background(), &buf); err != nil {
			t.Fatalf("render Dashboard: %v", err)
		}
		html := buf.String()
		for _, want := range []string{
			`<html lang="id">`,
			`/assets/js/htmx.min.js`,
			`aria-label="Menu navigasi"`,
			`>Menu<`,
			`Lembaga aktif:`,
			`Orang terdata:`,
			`Sekolah Satu`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("rendered dashboard missing %q", want)
			}
		}
		for _, forbid := range []string{
			`cdn.jsdelivr.net`,
			`Toggle Sidebar`,
			`Postren Elementary`,
			`Postren Middle School`,
		} {
			if strings.Contains(html, forbid) {
				t.Errorf("rendered dashboard must not contain %q", forbid)
			}
		}
		// Verify the dashboard main content / breadcrumb has no link to orphan "/".
		if mainIdx := strings.Index(html, `<main`); mainIdx >= 0 {
			if strings.Contains(html[mainIdx:], `href="/"`) {
				t.Errorf("dashboard main/breadcrumb must not contain href=\"/\"")
			}
		}
	})
}

func TestUIComponentFocusAndModalInvariants(t *testing.T) {
	uiRoot := filepath.Join("..", "..", "packages", "ui", "components")
	forbiddenRings := []string{"ring-ring/50", "ring-ring/30", "outline-ring/50", "outline-ring/30", "ring-sidebar-ring/"}
	err := filepath.WalkDir(uiRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || filepath.Ext(path) != ".templ" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(raw)
		for _, tok := range forbiddenRings {
			if strings.Contains(src, tok) {
				t.Errorf("%s contains forbidden low-opacity focus ring token %q", path, tok)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk ui components: %v", err)
	}

	navMenuBytes, err := os.ReadFile(filepath.Join(uiRoot, "navigationmenu", "navigationmenu.templ"))
	if err != nil {
		t.Fatalf("read navigationmenu.templ: %v", err)
	}
	navMenuSrc := string(navMenuBytes)
	if strings.Contains(navMenuSrc, "focus:ring-0") || strings.Contains(navMenuSrc, "focus:outline-none") {
		t.Errorf("navigationmenu.templ must not strip focus indicator with focus:ring-0 / focus:outline-none")
	}

	menubarBytes, err := os.ReadFile(filepath.Join(uiRoot, "menubar", "menubar.templ"))
	if err != nil {
		t.Fatalf("read menubar.templ: %v", err)
	}
	if !strings.Contains(string(menubarBytes), "focus-visible:ring-2 focus-visible:ring-ring") {
		t.Errorf("menubar.templ Trigger must include focus-visible:ring-2 focus-visible:ring-ring")
	}

	cssBytes, err := os.ReadFile(filepath.Join("..", "..", "packages", "ui", "styles", "globals.css"))
	if err != nil {
		t.Fatalf("read globals.css: %v", err)
	}
	css := string(cssBytes)
	for _, want := range []string{"cursor: pointer", "cursor: not-allowed", "prefers-reduced-motion: reduce"} {
		if !strings.Contains(css, want) {
			t.Errorf("globals.css missing %q", want)
		}
	}

	modalCases := []struct {
		name         string
		render       func(*bytes.Buffer) error
		expectSize11 bool
	}{
		{
			name: "sheet",
			render: func(buf *bytes.Buffer) error {
				comp := sheet.Sheet(sheet.Props{ID: "test-sheet"})
				ctx := templ.WithChildren(context.Background(), sheet.Content())
				return comp.Render(ctx, buf)
			},
			expectSize11: true,
		},
		{
			name: "dialog",
			render: func(buf *bytes.Buffer) error {
				comp := dialog.Dialog(dialog.Props{ID: "test-dialog"})
				ctx := templ.WithChildren(context.Background(), dialog.Content())
				return comp.Render(ctx, buf)
			},
			expectSize11: true,
		},
		{
			name: "alertdialog",
			render: func(buf *bytes.Buffer) error {
				comp := alertdialog.AlertDialog(alertdialog.Props{ID: "test-alertdialog"})
				ctx := templ.WithChildren(context.Background(), alertdialog.Content())
				return comp.Render(ctx, buf)
			},
		},
	}
	for _, tc := range modalCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tc.render(&buf); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			html := buf.String()
			if !strings.Contains(html, `aria-modal="true"`) {
				t.Errorf("%s must render aria-modal=\"true\", got: %s", tc.name, html)
			}
			if tc.expectSize11 && !strings.Contains(html, "size-11") {
				t.Errorf("%s close button must use size-11 (>=44px)", tc.name)
			}
		})
	}
}

func assertFooterOutsideMain(t *testing.T, name, html string) {
	t.Helper()
	mainOpen := strings.Index(html, "<main")
	mainClose := strings.Index(html, "</main>")
	footerOpen := strings.Index(html, "<footer")
	footerClose := strings.Index(html, "</footer>")
	if mainOpen < 0 || mainClose <= mainOpen {
		t.Fatalf("%s: missing or malformed <main> element", name)
	}
	if footerOpen < 0 || footerClose <= footerOpen {
		t.Fatalf("%s: missing or malformed <footer> element", name)
	}
	if footerOpen <= mainClose {
		t.Errorf("%s: <footer> (idx %d) must be placed outside </main> (idx %d)", name, footerOpen, mainClose)
	}
}

func TestLivePagesFooterOutsideMainAndNoInlineHandlers(t *testing.T) {
	pageCases := []struct {
		name string
		comp templ.Component
	}{
		{"Login", pages.Login()},
		{"MFAVerify", pages.MFAVerify(pages.MFAVerifyData{Method: "totp"})},
		{"ChangePassword", pages.ChangePassword("NIY-001", nil)},
		{"Claim", pages.Claim(pages.ClaimData{})},
		{"SecuritySettings", pages.SecuritySettings("", "", "")},
		{"Dashboard", pages.Dashboard(pages.DashboardData{})},
		{"Students", pages.Students(pages.StudentsData{})},
		{"Institutions", pages.Institutions(pages.InstitutionsData{})},
		{"Staff", pages.Staff(pages.StaffData{})},
		{"Privacy", pages.Privacy(pages.PrivacyData{})},
		{"Attendance", pages.Attendance(pages.AttendanceData{})},
	}

	for _, tc := range pageCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tc.comp.Render(context.Background(), &buf); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			assertFooterOutsideMain(t, tc.name, buf.String())
		})
	}

	for _, dir := range []string{
		filepath.Join("..", "..", "apps", "web", "pages"),
		filepath.Join("..", "..", "apps", "web", "components"),
	} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || filepath.Ext(path) != ".templ" {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			src := string(raw)
			if strings.Contains(src, "onclick=") || strings.Contains(src, "onchange=") {
				t.Errorf("%s must not contain inline onclick= or onchange= event handlers", path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
}

func TestAuthFeedbackSemanticsAndIcons(t *testing.T) {
	t.Run("SecuritySettings error uses role=alert and icon", func(t *testing.T) {
		var buf bytes.Buffer
		if err := pages.SecuritySettings("", "", "Kode tidak valid. Coba lagi.").Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		if !strings.Contains(html, `role="alert"`) || !strings.Contains(html, `data-testid="security-message"`) || !strings.Contains(html, "<svg") {
			t.Errorf("expected alert role, security-message testid, and Lucide SVG icon, got: %s", html)
		}
	})

	t.Run("SecuritySettings success uses role=status without text-destructive", func(t *testing.T) {
		var buf bytes.Buffer
		if err := pages.SecuritySettings("", "", "", "MFA berhasil diaktifkan.").Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		if !strings.Contains(html, `role="status"`) || !strings.Contains(html, `data-testid="security-message"`) || !strings.Contains(html, "<svg") {
			t.Errorf("expected status role, security-message testid, and Lucide SVG icon, got: %s", html)
		}
		if strings.Contains(html, `data-testid="security-message"`) && strings.Contains(html, `role="alert"`) {
			t.Errorf("SecuritySettings success must not render role=\"alert\"")
		}
	})

	t.Run("MFAVerify resend success uses role=status and icon", func(t *testing.T) {
		var buf bytes.Buffer
		if err := pages.MFAVerify(pages.MFAVerifyData{Method: "email_otp", StatusMessage: "Kode baru telah dikirim."}).Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		if !strings.Contains(html, `id="mfa-status"`) || !strings.Contains(html, `role="status"`) || !strings.Contains(html, "<svg") {
			t.Errorf("expected mfa-status role=status and Lucide SVG icon")
		}
		if strings.Contains(html, `id="mfa-error"`) {
			t.Errorf("MFAVerify resend success must not render id=\"mfa-error\"")
		}
	})

	t.Run("MFAVerify error uses role=alert and icon", func(t *testing.T) {
		var buf bytes.Buffer
		if err := pages.MFAVerify(pages.MFAVerifyData{Method: "totp", Message: "Kode tidak valid."}).Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		if !strings.Contains(html, `id="mfa-error"`) || !strings.Contains(html, `role="alert"`) || !strings.Contains(html, "<svg") {
			t.Errorf("expected mfa-error role=alert and Lucide SVG icon")
		}
	})

	t.Run("LoginFeedback error uses role=alert, icon, and /login link", func(t *testing.T) {
		var buf bytes.Buffer
		if err := pages.LoginFeedback("Masuk gagal.").Render(context.Background(), &buf); err != nil {
			t.Fatal(err)
		}
		html := buf.String()
		if !strings.Contains(html, `role="alert"`) || !strings.Contains(html, "<svg") || !strings.Contains(html, `href="/login"`) {
			t.Errorf("expected alert role, Lucide icon, and /login link, got: %s", html)
		}
		if strings.Contains(html, `href="/dashboard"`) {
			t.Errorf("LoginFeedback error must not link to /dashboard")
		}
	})

	t.Run("Staff and Privacy loading states render aria-busy status", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			comp templ.Component
		}{
			{"Staff", pages.Staff(pages.StaffData{Loading: true})},
			{"Privacy", pages.Privacy(pages.PrivacyData{Loading: true})},
		} {
			var buf bytes.Buffer
			if err := tc.comp.Render(context.Background(), &buf); err != nil {
				t.Fatalf("render %s loading: %v", tc.name, err)
			}
			html := buf.String()
			if !strings.Contains(html, `role="status"`) || !strings.Contains(html, `aria-busy="true"`) {
				t.Errorf("%s loading state must render role=\"status\" and aria-busy=\"true\"", tc.name)
			}
		}
	})
}
