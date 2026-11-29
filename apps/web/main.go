package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/apps/web/assets"
	"postren/apps/web/components/blocks/login"
	sidebarblock "postren/apps/web/components/blocks/sidebar"
	"postren/apps/web/pages"
	"postren/packages/adapter/api"
	"postren/packages/adapter/captcha"
	"postren/packages/adapter/notification"
	"postren/packages/adapter/ratelimit"
	"postren/packages/adapter/tenant"
	"postren/packages/adapter/webauth"
	"postren/packages/application"
	"postren/packages/config"
	"postren/packages/domain"
	"postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"
	"postren/packages/observability"
	"postren/packages/ui/components/icon"
)

type poolReadiness struct {
	pool *pgxpool.Pool
}

func (r poolReadiness) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r poolReadiness) PoolStats() postgres.PoolStats {
	return postgres.Stats(r.pool)
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	setupLogger(cfg)

	deps, cleanup, err := buildDeps(context.Background(), cfg)
	if err != nil {
		slog.Error("dependency_setup_failed", "error", err)
		os.Exit(1)
	}
	defer cleanup()

	ln, err := listen(cfg.Port)
	if err != nil {
		slog.Error("listen_failed", "error", err)
		cleanup()
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := newApp(cfg, deps)
	serveErr := make(chan error, 1)
	go func() { serveErr <- app.Listener(ln) }()

	slog.Info("server_started", "port", ln.Addr().(*net.TCPAddr).Port)

	select {
	case err := <-serveErr:
		if err != nil {
			slog.Error("server_failed", "error", err)
			cleanup()
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("shutdown_started")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			slog.Error("shutdown_failed", "error", err)
		}
		cleanup()
		slog.Info("shutdown_complete")
	}
}

func setupLogger(cfg config.Config) {
	level := slog.LevelInfo
	if cfg.AppEnv == "development" {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

// buildDeps opens the database and wires the services used by real API
// endpoints. It fails fast: a missing or unreachable DB prevents startup, and
// returns a cleanup callback that cleanly closes the pgxpool.
func buildDeps(ctx context.Context, cfg config.Config) (*api.Deps, func(), error) {
	pool, err := postgres.NewPoolWithConfig(ctx, cfg.DatabaseURL, postgres.PoolConfig{
		MaxConns: cfg.DBMaxConns,
		MinConns: cfg.DBMinConns,
	})
	if err != nil {
		return nil, nil, err
	}
	var closeOnce sync.Once
	cleanup := func() {
		closeOnce.Do(func() {
			pool.Close()
		})
	}

	protector, err := security.NewPIIProtectorWithVersion(cfg.EncryptionKey, cfg.BlindIndexKey, cfg.PIIKeyVersion)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	notifier, err := notification.NewSMTPNotifier(notification.Config{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser,
		Password: cfg.SMTPPassword, From: cfg.SMTPFrom,
	})
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	orgService := application.NewOrganizationService(postgres.NewOrganizationRepository(pool))
	auditService := application.NewAuditService(postgres.NewAuditRepository(pool), time.Now)
	userService := application.NewUserService(postgres.NewUserRepository(pool), protector, time.Now)
	consentService := application.NewConsentService(postgres.NewConsentRepository(pool), auditService, time.Now)

	var turnstile application.CaptchaVerifier
	if cfg.TurnstileSecretKey != "" {
		verifier, err := captcha.NewTurnstileVerifier(captcha.Config{
			SiteKey: cfg.TurnstileSiteKey, SecretKey: cfg.TurnstileSecretKey,
		})
		if err != nil {
			cleanup()
			return nil, nil, err
		}
		turnstile = verifier
	}

	// Never fall back to a hardcoded webhook master secret. In production
	// config.Load() fails fast; in dev/test an empty secret leaves webhook
	// signing cleanly unconfigured (503 SERVICE_UNAVAILABLE).
	var webhookSigner *security.TenantWebhookSigner
	if cfg.WebhookMasterKey != "" {
		webhookSigner, err = security.NewTenantWebhookSigner(cfg.WebhookMasterKey)
		if err != nil {
			cleanup()
			return nil, nil, err
		}
	}

	webhookService := application.NewWebhookService(
		postgres.NewWebhookRepository(pool), auditService, webhookSigner, cfg.WebhookURL, time.Now,
	)
	ppdbService := application.NewPPDBService(
		postgres.NewPPDBRepository(pool), userService, consentService,
		turnstile, auditService, time.Now,
	)
	credentialRepo := postgres.NewCredentialRepository(pool)
	sessionRepo := postgres.NewSessionRepository(pool)
	authService := application.NewAuthService(credentialRepo, sessionRepo, notifier, time.Now)
	claimService := application.NewClaimService(
		credentialRepo,
		postgres.NewVerificationRepository(pool),
		postgres.NewClaimUserRepository(pool),
		protector, turnstile, auditService, time.Now,
	)
	familyService := application.NewFamilyService(postgres.NewFamilyRepository(pool), auditService, time.Now)
	return &api.Deps{
		Readiness:     poolReadiness{pool: pool},
		Idempotency:   postgres.NewIdempotencyRepository(pool, postgres.DefaultIdempotencyTTL),
		Organizations: orgService,
		Users:         userService,
		Auth:          authService,
		Claim:         claimService,
		Family:        familyService,
		Tokens:        application.NewTokenService(postgres.NewTokenRepository(pool), time.Now),
		Sessions:      sessionRepo,
		Payments:      application.NewPaymentService(postgres.NewPaymentRepository(pool), auditService),
		Invoices:      application.NewInvoiceService(postgres.NewInvoiceRepository(pool)),
		Attendance: application.NewAttendanceService(
			postgres.NewAttendanceRepository(pool), auditService, time.Now,
		),
		PPDB:     ppdbService,
		KPI:      application.NewKPIService(postgres.NewKPIRepository(pool)),
		Webhooks: webhookService,
	}, cleanup, nil
}

// newApp builds the Fiber application and registers all routes.
// Separated from main() so tests can construct the app without binding a port.
func newApp(cfg config.Config, deps ...*api.Deps) *fiber.App {
	var d *api.Deps
	if len(deps) > 0 {
		d = deps[0]
	}
	app := fiber.New(fiber.Config{
		ReadTimeout: 5 * time.Second,
	})

	app.Use(observability.Middleware())

	app.Get("/healthz", observability.Healthz)

	setupAssetsRoutes(app, cfg.Development)
	api.Register(app, d)

	secureCookies := cfg.AppEnv == "production"
	app.Get("/", func(c fiber.Ctx) error {
		if cfg.AppEnv == "production" {
			if d != nil {
				if _, _, err := sessionTenantContext(c, d); err == nil {
					return c.Redirect().Status(fiber.StatusFound).To("/dashboard")
				}
			}
			return c.Redirect().Status(fiber.StatusFound).To("/login")
		}
		return renderTempl(c, pages.Home())
	})
	app.Get("/login", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		return renderTempl(c, pages.Login())
	})
	consentNote := "Persetujuan opsional dapat dicabut kapan saja melalui menu Privasi."
	app.Get("/claim", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		return renderTempl(c, pages.Claim(pages.ClaimData{SiteKey: cfg.TurnstileSiteKey, ConsentNote: consentNote}))
	})
	app.Post("/claim", ratelimit.Login(), func(c fiber.Ctx) error {
		data := pages.ClaimData{SiteKey: cfg.TurnstileSiteKey, ConsentNote: consentNote}
		if d == nil || d.Claim == nil {
			data.ErrorMessage = "Layanan klaim belum tersedia."
			return renderTempl(c, pages.Claim(data))
		}
		tctx, err := tenantContext(c, d)
		if err != nil {
			data.ErrorMessage = "Klaim tidak dapat diproses sekarang."
			return renderTempl(c, pages.Claim(data))
		}
		err = d.Claim.Claim(tctx,
			c.FormValue("code"), c.FormValue("nik"), c.FormValue("birth_date"),
			c.FormValue("cf-turnstile-response"))
		if err != nil {
			data.ErrorMessage = "Klaim tidak dapat diproses. Periksa kode aktivasi, NIK, dan tanggal lahir."
			return renderTempl(c, pages.Claim(data))
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
	})
	app.Get("/change-password", func(c fiber.Ctx) error {
		if _, _, err := sessionTenantContext(c, d); err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		return renderTempl(c, pages.ChangePassword(c.Query("niy"), nil))
	})
	app.Post("/change-password", ratelimit.Login(), func(c fiber.Ctx) error {
		niy := c.FormValue("niy")
		current := c.FormValue("current_password")
		next := c.FormValue("new_password")
		errs := login.FieldErrors{}
		if next != c.FormValue("confirm_password") {
			errs["confirm_password"] = "Password baru dan konfirmasi tidak sama."
		}
		if len(next) < 12 {
			errs["new_password"] = "Password baru minimal 12 karakter."
		}
		renderErrors := func() error { return renderTempl(c, pages.ChangePassword(niy, errs)) }
		if len(errs) > 0 {
			return renderErrors()
		}
		if d == nil || d.Auth == nil || d.Users == nil {
			errs["form"] = "Layanan autentikasi belum tersedia."
			return renderErrors()
		}
		tctx, userID, err := sessionTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		owner, err := d.Users.FindByNIY(tctx, niy)
		if err != nil || owner.ID != userID {
			errs["form"] = "Permintaan tidak dapat diproses."
			return renderErrors()
		}
		if err := d.Auth.ChangePassword(tctx, niy, current, next); err != nil {
			errs["form"] = "Password sementara tidak cocok atau password baru ditolak."
			return renderErrors()
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
	})
	app.Get("/dashboard", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		data := pages.DashboardData{}
		tctx, _, err := sessionTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		if d.Organizations == nil || d.Users == nil {
			data.ErrorMessage = "Ringkasan yayasan belum tersedia."
			return renderTempl(c, pages.Dashboard(data))
		}
		institutions, err := d.Organizations.ListInstitutions(tctx)
		data.Teams = contextTeams(institutions)
		if err != nil {
			data.ErrorMessage = "Daftar lembaga gagal dimuat."
		} else {
			for _, institution := range institutions {
				if institution.DeletedAt != nil {
					continue
				}
				data.ActiveInstitutions++
				data.Institutions = append(data.Institutions, pages.DashboardInstitution{
					Name: institution.Name, EducationLevel: institution.EducationLevel, Active: true,
				})
			}
		}
		users, err := d.Users.List(tctx)
		if err != nil {
			data.ErrorMessage = "Jumlah orang terdata gagal dimuat."
		} else {
			data.TotalStudents = len(users)
		}
		return renderTempl(c, pages.Dashboard(data))
	})
	app.Get("/siswa", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		data := pages.SiswaData{}
		tctx, _, err := sessionTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		if d.Users == nil || d.Organizations == nil {
			data.ErrorMessage = "Daftar siswa belum tersedia."
			return renderTempl(c, pages.Siswa(data))
		}
		users, err := d.Users.List(tctx)
		if err != nil {
			data.ErrorMessage = "Daftar siswa gagal dimuat."
		} else {
			names := make(map[string]string, len(users))
			for _, user := range users {
				names[user.ID] = user.Name
				student := pages.SiswaStudent{ID: user.ID, Name: user.Name}
				if assignment, assignErr := d.Users.ActiveAssignment(tctx, user.ID); assignErr == nil && assignment != nil {
					student.InstitutionID = assignment.InstitutionID
				}
				data.Students = append(data.Students, student)
			}
			if token := c.Cookies("session_id"); token != "" && d.Sessions != nil && d.Family != nil {
				if guardianID, getErr := d.Sessions.Get(tctx, token); getErr == nil {
					links, linkErr := d.Family.ListChildren(tctx, guardianID)
					if linkErr != nil {
						data.ErrorMessage = "Relasi wali gagal dimuat."
					}
					for _, link := range links {
						data.Guardians = append(data.Guardians, pages.SiswaGuardian{
							StudentID: link.StudentUserID, Name: names[link.StudentUserID], Relation: link.Relationship,
						})
					}
				}
			}
		}
		institutions, err := d.Organizations.ListInstitutions(tctx)
		data.Teams = contextTeams(institutions)
		if err != nil {
			data.ErrorMessage = "Daftar lembaga gagal dimuat."
		} else {
			for _, institution := range institutions {
				if institution.DeletedAt != nil {
					continue
				}
				data.Institutions = append(data.Institutions, pages.SiswaInstitution{
					ID: institution.ID, Name: institution.Name, EducationLevel: institution.EducationLevel,
				})
			}
		}
		return renderTempl(c, pages.Siswa(data))
	})
	app.Post("/app/tenant-switch", webauth.RequireCSRF, func(c fiber.Ctx) error {
		if d == nil || d.Organizations == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "tenant service is not configured")
		}
		tctx, err := tenantContext(c, d)
		if err != nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
		}
		subdomain := strings.TrimSpace(c.FormValue("foundation"))
		if subdomain == "" {
			return observability.WriteError(c, fiber.StatusBadRequest, "INVALID_REQUEST", "foundation is required")
		}
		if _, err := d.Organizations.ResolveFoundation(tctx, subdomain); err != nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
		}
		c.Cookie(&fiber.Cookie{Name: "active_foundation", Value: subdomain, Path: "/", HTTPOnly: true, Secure: secureCookies, SameSite: "Strict"})
		return c.Redirect().Status(fiber.StatusSeeOther).To("/dashboard")
	})
	app.Post("/login", ratelimit.Login(), func(c fiber.Ctx) error {
		niy := c.FormValue("niy")
		password := c.FormValue("password")
		fieldErrors := login.Validate(niy, password)
		if len(fieldErrors) > 0 {
			return renderTempl(c, login.LoginForm(fieldErrors))
		}
		generic := "Masuk gagal. Periksa NIY dan password, lalu coba lagi."
		if d == nil || d.Auth == nil || d.Sessions == nil {
			return renderTempl(c, pages.LoginFeedback("Layanan autentikasi belum tersedia."))
		}
		tctx, err := tenantContext(c, d)
		if err != nil {
			return renderTempl(c, pages.LoginFeedback(generic))
		}
		token, err := d.Auth.Login(tctx, niy, password)
		switch {
		case errors.Is(err, application.ErrPasswordChangeRequired):
			c.Cookie(webauth.NewSessionCookie(token, secureCookies))
			return c.Redirect().Status(fiber.StatusSeeOther).To("/change-password?niy=" + url.QueryEscape(niy))
		case errors.Is(err, application.ErrInvalidCredentials), errors.Is(err, application.ErrAccountLocked):
			return renderTempl(c, pages.LoginFeedback(generic))
		case err != nil:
			return renderTempl(c, pages.LoginFeedback(generic))
		}
		c.Cookie(webauth.NewSessionCookie(token, secureCookies))
		return c.Redirect().Status(fiber.StatusSeeOther).To("/dashboard")
	})

	// Q8: Browser-session API token issuance lives outside /api/v1 behind
	// HttpOnly session cookie + CSRF double-submit protection so /api/v1
	// stays 100% cookie-free.
	app.Post("/app/api-tokens", webauth.RequireCSRF, func(c fiber.Ctx) error {
		if d == nil || d.Organizations == nil || d.Sessions == nil || d.Tokens == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "token service is not configured")
		}
		sessionToken := c.Cookies("session_id")
		if sessionToken == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session authentication required")
		}
		subdomain, err := tenant.FromHost(c.Hostname())
		if err != nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
		}
		foundation, err := d.Organizations.ResolveFoundation(c.Context(), subdomain)
		if err != nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
		}
		ctx := domain.WithTenant(c.Context(), foundation.ID)
		userID, err := d.Sessions.Get(ctx, sessionToken)
		if err != nil || userID == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session invalid")
		}
		const ttl = time.Hour
		raw, meta, err := d.Tokens.Issue(ctx, userID, foundation.ID, ttl)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "token issue failed")
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"id":         meta.ID,
			"token":      raw,
			"expires_in": int(ttl.Seconds()),
			"request_id": observability.RequestID(c),
		})
	})

	return app
}

// renderTempl writes a templ component to the Fiber response body.
func renderTempl(c fiber.Ctx, component templ.Component) error {
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return component.Render(c.Context(), c.Response().BodyWriter())
}

// tenantContext resolves the request host to a foundation id. The id lives in
// context only, never in a request body, so repositories can enforce RLS.
func tenantContext(c fiber.Ctx, d *api.Deps) (context.Context, error) {
	if d == nil || d.Organizations == nil {
		return nil, fmt.Errorf("organization service is not configured")
	}
	subdomain, err := tenant.FromHost(c.Hostname())
	if err != nil {
		return nil, err
	}
	foundation, err := d.Organizations.ResolveFoundation(c.Context(), subdomain)
	if err != nil {
		return nil, err
	}
	return domain.WithTenant(c.Context(), foundation.ID), nil
}

// sessionTenantContext resolves the tenant, then requires a valid server-side
// session. Web pages that read tenant data must not rely on the Host header
// alone.
func sessionTenantContext(c fiber.Ctx, d *api.Deps) (context.Context, string, error) {
	tctx, err := tenantContext(c, d)
	if err != nil {
		return nil, "", err
	}
	if d == nil || d.Sessions == nil {
		return nil, "", fmt.Errorf("session store is not configured")
	}
	token := c.Cookies("session_id")
	if token == "" {
		return nil, "", fmt.Errorf("session required")
	}
	userID, err := d.Sessions.Get(tctx, token)
	if err != nil || userID == "" {
		return nil, "", fmt.Errorf("session invalid")
	}
	return tctx, userID, nil
}

// contextTeams turns real institutions into switcher options. The product name
// is used only when the foundation has no institution yet.
func contextTeams(institutions []domain.Institution) []sidebarblock.Team {
	teams := make([]sidebarblock.Team, 0, len(institutions)+1)
	for _, institution := range institutions {
		if institution.DeletedAt != nil {
			continue
		}
		teams = append(teams, sidebarblock.Team{
			Name: institution.Name, Logo: icon.Logo, RoleLabel: institution.EducationLevel,
		})
	}
	if len(teams) == 0 {
		teams = append(teams, sidebarblock.Team{
			Name: "Postren", Logo: icon.Logo, RoleLabel: "Belum ada lembaga",
		})
	}
	teams[0].Active = true
	return teams
}

// listen binds the port. An explicit PORT binds exactly (the templ proxy in
// the Taskfile points at it, so silently moving would break hot reload);
// without PORT it walks from 8090 to the next free port like node dev
// servers do.
func listen(port int) (net.Listener, error) {
	if port != 0 {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
		if err != nil {
			return nil, fmt.Errorf("port %d is busy - stop the other app or run with another port, e.g. 'task dev PORT=%d'", port, port+1)
		}
		return ln, nil
	}
	for candidate := 8090; candidate < 8100; candidate++ {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(candidate))
		if err == nil {
			return ln, nil
		}
	}
	return nil, fmt.Errorf("no free port found from 8090 upwards")
}

func setupAssetsRoutes(app *fiber.App, development bool) {
	var cfg static.Config
	if development {
		cfg = static.Config{MaxAge: 0}
		app.Use("/assets", func(c fiber.Ctx) error {
			c.Set("Cache-Control", "no-store")
			return c.Next()
		})
		app.Use("/assets", static.New("./assets", cfg))
	} else {
		app.Use("/assets", func(c fiber.Ctx) error {
			path := strings.TrimPrefix(c.Path(), "/assets/")
			if strings.HasPrefix(path, "js/shadcn-templ-") {
				c.Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				c.Set("Cache-Control", "no-cache")
			}
			return c.Next()
		})
		app.Use("/assets", static.New("", static.Config{FS: assets.Assets}))
	}
}
