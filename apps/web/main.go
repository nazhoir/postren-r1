package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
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
	"github.com/google/uuid"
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
	"postren/packages/infrastructure/storage"
	"postren/packages/infrastructure/worker"
	"postren/packages/observability"
	"postren/packages/ui/components/icon"
)

// webFlash is a one-time, server-side confirmation state. Query flags such as
// ?saved=1 are client-controlled and must not be trusted to render success.
type webFlash struct {
	Path string
	Kind string
}

var webFlashStore sync.Map

func flashRedirect(c fiber.Ctx, path, kind, extra string, secure bool) error {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return err
	}
	token := hex.EncodeToString(buf)
	webFlashStore.Store(token, webFlash{Path: path, Kind: kind})
	c.Cookie(&fiber.Cookie{
		Name: "postren_flash", Value: token, Path: "/",
		HTTPOnly: true, Secure: secure, SameSite: "Strict",
	})
	target := path + "?f=" + token
	if extra != "" {
		target += "&" + extra
	}
	return c.Redirect().Status(fiber.StatusSeeOther).To(target)
}

func consumeFlash(c fiber.Ctx, path string, secure bool) string {
	token := c.Cookies("postren_flash")
	if token == "" {
		return ""
	}
	value, ok := webFlashStore.LoadAndDelete(token)
	c.Cookie(&fiber.Cookie{
		Name: "postren_flash", Value: "", Path: "/",
		HTTPOnly: true, Secure: secure, SameSite: "Strict", MaxAge: -1,
	})
	if !ok {
		return ""
	}
	flash, ok := value.(webFlash)
	if !ok || flash.Path != path {
		return ""
	}
	return flash.Kind
}

// webhookOutboxDeliverer adapts the worker's tenant-aware seam to the webhook
// service. Tenant always comes from the outbox row, never from a request body.
type webhookOutboxDeliverer struct {
	service *application.WebhookService
}

func (d webhookOutboxDeliverer) Deliver(ctx context.Context, foundationID, _ string, eventType string, payload []byte) error {
	if d.service == nil {
		return fmt.Errorf("webhook service is not configured")
	}
	return d.service.DeliverToFoundation(domain.WithTenant(ctx, foundationID), foundationID, eventType, payload)
}

// requirePlatformAdmin resolves the actor from the session cookie and verified
// active_foundation context, never from the request body.
func requirePlatformAdmin(c fiber.Ctx, d *api.Deps) (context.Context, string, string, bool) {
	if d == nil || d.Sessions == nil || d.Roles == nil || d.Organizations == nil {
		_ = observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "platform services unavailable")
		return nil, "", "", false
	}
	if c.Cookies("session_id") == "" {
		_ = observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session authentication required")
		return nil, "", "", false
	}
	ctx, userID, err := sessionTenantContext(c, d)
	if errors.Is(err, domain.ErrForbidden) {
		_ = observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
		return nil, "", "", false
	}
	if err != nil {
		_ = observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session invalid")
		return nil, "", "", false
	}
	ctx = domain.WithActor(ctx, userID)
	role, err := d.Roles.FindRoleByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		_ = observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "platform admin role required")
		return nil, "", "", false
	}
	if err != nil {
		_ = observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "role lookup failed")
		return nil, "", "", false
	}
	if role != domain.RolePlatformAdmin {
		_ = observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "platform admin role required")
		return nil, "", "", false
	}
	return ctx, userID, tenantID(ctx), true
}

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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, cleanup, err := buildDeps(ctx, cfg)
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
	var platformPool *pgxpool.Pool
	var workerCancel context.CancelFunc
	var workerDone chan struct{}
	var cleanupDone chan struct{}
	cleanup := func() {
		closeOnce.Do(func() {
			if workerCancel != nil {
				workerCancel()
				<-workerDone
				<-cleanupDone
			}
			if platformPool != nil {
				platformPool.Close()
			}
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
	auditService := application.NewAuditService(postgres.NewAuditRepository(pool), time.Now)
	orgService := application.NewOrganizationService(postgres.NewOrganizationRepository(pool)).WithAudit(auditService)
	academicService := application.NewAcademicService(postgres.NewAcademicRepository(pool))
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

	// The platform pool has BYPASSRLS, which is required to poll outbox rows
	// across tenants. Without it the worker would silently see no rows.
	if cfg.PlatformDatabaseURL == "" {
		slog.Info("outbox_worker_disabled", "reason", "PLATFORM_DATABASE_URL is empty")
	} else if webhookSigner == nil {
		slog.Info("outbox_worker_disabled", "reason", "WEBHOOK_MASTER_SECRET is empty")
	} else {
		platformPool, err = postgres.NewPoolWithConfig(ctx, cfg.PlatformDatabaseURL, postgres.PoolConfig{
			MaxConns: cfg.DBMaxConns,
			MinConns: cfg.DBMinConns,
		})
		if err != nil {
			cleanup()
			return nil, nil, err
		}
		outboxRepo := postgres.NewOutboxRepository(platformPool)
		outboxWorker := worker.NewOutboxWorker(
			outboxRepo,
			webhookOutboxDeliverer{service: webhookService},
			0, 0, time.Now,
		)
		workerCtx, cancel := context.WithCancel(ctx)
		workerCancel = cancel
		workerDone = make(chan struct{})
		cleanupDone = make(chan struct{})
		go func() {
			defer close(workerDone)
			if err := outboxWorker.Run(workerCtx); err != nil {
				slog.Warn("outbox_worker_stopped", "error", err)
			}
		}()
		go func() {
			defer close(cleanupDone)
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for {
				select {
				case <-workerCtx.Done():
					return
				case <-ticker.C:
					n, err := outboxRepo.Cleanup(workerCtx)
					if err != nil {
						slog.Warn("outbox_cleanup_failed", "error", err)
					} else if n > 0 {
						slog.Info("outbox_cleanup", "rows", n)
					}
				}
			}
		}()
	}

	ppdbService := application.NewPPDBService(
		postgres.NewPPDBRepository(pool), userService, consentService,
		turnstile, auditService, time.Now,
	)
	credentialRepo := postgres.NewCredentialRepository(pool)
	sessionRepo := postgres.NewSessionRepository(pool)
	mfaService := application.NewMFAService(postgres.NewMFARepository(pool, protector), security.TOTP{}, time.Now).WithAudit(auditService)
	challengeService := application.NewAuthChallengeService(
		postgres.NewAuthChallengeRepository(pool, protector), mfaService, notifier, time.Now,
	)
	authService := application.NewAuthService(credentialRepo, sessionRepo, notifier, time.Now).
		WithMFA(mfaService).WithChallenges(challengeService)
	var fileStore api.FileStore
	if s3cfg, err := storage.ConfigFromEnv(); err != nil {
		slog.Info("file_store_disabled", "reason", err.Error())
	} else if store, err := storage.NewS3Store(s3cfg); err != nil {
		slog.Warn("file_store_disabled", "error", err)
	} else if err := store.EnsureBucket(ctx); err != nil {
		slog.Warn("file_store_disabled", "error", err)
	} else {
		fileStore = store
	}
	claimService := application.NewClaimService(
		credentialRepo,
		postgres.NewVerificationRepository(pool),
		postgres.NewClaimUserRepository(pool),
		protector, turnstile, auditService, time.Now,
	)
	familyService := application.NewFamilyService(postgres.NewFamilyRepository(pool), auditService, time.Now)
	permRepo := postgres.NewPositionPermissionRepository(pool)
	permService := application.NewPermissionService(permRepo, postgres.NewOrganizationRepository(pool), permRepo, time.Now).
		WithAudit(auditService)
	return &api.Deps{
		Readiness:     poolReadiness{pool: pool},
		Idempotency:   postgres.NewIdempotencyRepository(pool, postgres.DefaultIdempotencyTTL),
		Organizations: orgService,
		Academic:      academicService,
		Consent:       consentService,
		Users:         userService,
		Auth:          authService,
		Audit:         auditService,
		Challenges:    challengeService,
		Claim:         claimService,
		Family:        familyService,
		Tokens:        application.NewTokenService(postgres.NewTokenRepository(pool), time.Now).WithAudit(auditService),
		Sessions:      sessionRepo,
		Payments:      application.NewPaymentService(postgres.NewPaymentRepository(pool), auditService),
		Invoices:      application.NewInvoiceService(postgres.NewInvoiceRepository(pool)),
		Attendance: application.NewAttendanceService(
			postgres.NewAttendanceRepository(pool), auditService, time.Now,
		),
		PPDB:           ppdbService,
		KPI:            application.NewKPIService(postgres.NewKPIRepository(pool)),
		Webhooks:       webhookService,
		MFA:            mfaService,
		Permissions:    permService,
		Roles:          postgres.NewUserRepository(pool),
		Impersonations: sessionRepo,
		Files:          fileStore,
	}, cleanup, nil
}

// newApp builds the Fiber application and registers all routes.
// Separated from main() so tests can construct the app without binding a port.
func newApp(cfg config.Config, deps ...*api.Deps) *fiber.App {
	var d *api.Deps
	if len(deps) > 0 {
		d = deps[0]
	}
	appCfg := fiber.Config{ReadTimeout: 5 * time.Second}
	// Behind Caddy, c.IP() must use X-Forwarded-For from the trusted proxy
	// allowlist; otherwise every client shares the proxy IP and rate limits
	// become global. Without a configured CIDR, headers are ignored entirely.
	if cidr := strings.TrimSpace(cfg.TrustedProxyCIDR); cidr != "" {
		appCfg.TrustProxy = true
		appCfg.ProxyHeader = fiber.HeaderXForwardedFor
		appCfg.TrustProxyConfig = fiber.TrustProxyConfig{Proxies: []string{cidr}}
		appCfg.EnableIPValidation = true
	}
	app := fiber.New(appCfg)

	app.Use(observability.Middleware())

	app.Get("/healthz", observability.Healthz)

	setupAssetsRoutes(app, cfg.Development)
	api.Register(app, d)

	secureCookies := cfg.AppEnv == "production"
	app.Get("/", func(c fiber.Ctx) error {
		if cfg.AppEnv == "production" {
			if d != nil {
				_, _, err := resolveSessionTenant(c, d, secureCookies)
				if err == nil {
					return c.Redirect().Status(fiber.StatusFound).To("/dashboard")
				}
				if errors.Is(err, domain.ErrForbidden) {
					return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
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
		code, nik, birthDate := c.FormValue("code"), c.FormValue("nik"), c.FormValue("birth_date")
		data.Errors = login.ValidateClaim(code, nik, birthDate)
		if len(data.Errors) > 0 {
			data.ErrorMessage = "Periksa kembali isian klaim."
			return renderTempl(c, pages.Claim(data))
		}
		if d == nil || d.Claim == nil {
			data.ErrorMessage = "Layanan klaim belum tersedia."
			return renderTempl(c, pages.Claim(data))
		}
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			data.ErrorMessage = "Klaim tidak dapat diproses sekarang."
			return renderTempl(c, pages.Claim(data))
		}
		err = d.Claim.Claim(tctx,
			code, nik, birthDate, c.FormValue("cf-turnstile-response"))
		if err != nil {
			data.ErrorMessage = "Klaim tidak dapat diproses. Periksa kode aktivasi, NIK, dan tanggal lahir."
			return renderTempl(c, pages.Claim(data))
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
	})
	app.Get("/change-password", func(c fiber.Ctx) error {
		if _, _, err := resolveSessionTenant(c, d, secureCookies); err != nil {
			return authRedirectOrForbidden(c, err)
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
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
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
		if d.Consent != nil {
			// The claim form's mandatory privacy notice is acknowledged at the
			// first successful password change, when the session owner is known.
			_ = d.Consent.Record(tctx, userID, userID, "privacy_notice", true, "acknowledged during claim")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
	})
	app.Get("/dashboard", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		data := pages.DashboardData{}
		tctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if d.Organizations == nil || d.Users == nil {
			data.ErrorMessage = "Ringkasan yayasan belum tersedia."
			return renderTempl(c, pages.Dashboard(data))
		}
		institutions, err := d.Organizations.ListInstitutions(tctx)
		data.Teams = contextTeams(institutions)
		if err != nil {
			slog.Error("dashboard_institutions_list_failed", "request_id", observability.RequestID(c), "error", err.Error())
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
			slog.Error("dashboard_users_list_failed", "request_id", observability.RequestID(c), "error", err.Error())
			data.ErrorMessage = "Jumlah orang terdata gagal dimuat."
		} else {
			data.TotalStudents = len(users)
		}
		return renderTempl(c, pages.Dashboard(data))
	})
	app.Get("/students", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		data := pages.StudentsData{}
		if consumeFlash(c, "/students", secureCookies) == "saved" {
			data.Saved = true
		}
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if d.Users == nil || d.Organizations == nil {
			data.ErrorMessage = "Daftar siswa belum tersedia."
			return renderTempl(c, pages.Students(data))
		}
		users, err := d.Users.List(tctx)
		if err != nil {
			data.ErrorMessage = "Daftar siswa gagal dimuat."
		} else {
			names := make(map[string]string, len(users))
			for _, user := range users {
				names[user.ID] = user.Name
				student := pages.StudentRow{ID: user.ID, Name: user.Name}
				if assignment, assignErr := d.Users.ActiveAssignment(tctx, user.ID); assignErr == nil && assignment != nil {
					student.InstitutionID = assignment.InstitutionID
				}
				data.Students = append(data.Students, student)
			}
			if d.Family != nil && userID != "" {
				links, linkErr := d.Family.ListChildren(tctx, userID)
				if linkErr != nil {
					data.ErrorMessage = "Relasi wali gagal dimuat."
				}
				for _, link := range links {
					data.Guardians = append(data.Guardians, pages.GuardianRelation{
						StudentID: link.StudentUserID, Name: names[link.StudentUserID], Relation: link.Relationship,
					})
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
				data.Institutions = append(data.Institutions, pages.InstitutionOption{
					ID: institution.ID, Name: institution.Name, EducationLevel: institution.EducationLevel,
				})
			}
		}
		return renderTempl(c, pages.Students(data))
	})
	app.Get("/institutions", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		tctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		data := institutionsPageData(tctx, d)
		if consumeFlash(c, "/institutions", secureCookies) == "saved" {
			data.Saved = true
		}
		return renderTempl(c, pages.Institutions(data))
	})
	app.Post("/institutions", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		formKind := c.FormValue("form")
		action, scope, targetID := "institution:manage", domain.ScopeFoundation, ""
		switch formKind {
		case "position":
			action, scope = "position:manage", domain.ScopeFoundation
		case "academic_year", "major", "major_enroll":
			action, scope, targetID = "academic:manage", domain.ScopeInstitution, strings.TrimSpace(c.FormValue("institution_id"))
		}
		if !webPermissionAllowed(tctx, d, userID, action, scope, targetID, domain.RolePlatformAdmin, domain.RoleStaff) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mengubah struktur yayasan")
		}
		switch formKind {
		case "position":
			name := c.FormValue("position_name")
			if name == "" {
				name = c.FormValue("name")
			}
			return createPosition(tctx, c, d, name, "/institutions", secureCookies)
		case "academic_year":
			name := c.FormValue("academic_year_name")
			if name == "" {
				name = c.FormValue("name")
			}
			return createAcademicYear(tctx, c, d, c.FormValue("institution_id"), name, secureCookies)
		case "major":
			if d == nil || d.Academic == nil {
				return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "academic service is not configured")
			}
			quota, quotaErr := strconv.Atoi(strings.TrimSpace(c.FormValue("quota")))
			if quotaErr != nil || quota < 0 {
				quota = 0
			}
			if _, err := d.Academic.CreateMajor(tctx, strings.TrimSpace(c.FormValue("institution_id")), strings.TrimSpace(c.FormValue("major_name")), quota); err != nil {
				return observability.WriteError(c, fiber.StatusBadRequest, "BAD_REQUEST", "jurusan gagal disimpan")
			}
			return flashRedirect(c, "/institutions", "saved", "", secureCookies)
		case "major_enroll":
			if d == nil || d.Academic == nil {
				return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "academic service is not configured")
			}
			if _, err := d.Academic.EnrollStudentInMajor(tctx,
				strings.TrimSpace(c.FormValue("institution_id")),
				strings.TrimSpace(c.FormValue("student_id")),
				strings.TrimSpace(c.FormValue("major_id"))); err != nil && !errors.Is(err, domain.ErrConflict) {
				return observability.WriteError(c, fiber.StatusBadRequest, "BAD_REQUEST", "siswa gagal didaftarkan ke jurusan")
			}
			return flashRedirect(c, "/institutions", "saved", "", secureCookies)
		}
		errs := login.FieldErrors{}
		name := strings.TrimSpace(c.FormValue("name"))
		typ := strings.TrimSpace(c.FormValue("type"))
		level := strings.TrimSpace(c.FormValue("education_level"))
		if name == "" {
			errs["name"] = "Nama lembaga wajib diisi."
		}
		if typ == "" {
			errs["type"] = "Jenis lembaga wajib diisi."
		}
		if level == "" {
			errs["education_level"] = "Jenjang pendidikan wajib diisi."
		}
		if len(errs) == 0 && (d == nil || d.Organizations == nil) {
			errs["form"] = "Layanan lembaga belum tersedia."
		}
		if len(errs) == 0 {
			foundationID, tenantErr := domain.TenantFromContext(tctx)
			if tenantErr != nil {
				errs["form"] = "Permintaan tidak dapat diproses."
			} else if _, createErr := d.Organizations.CreateInstitution(tctx, foundationID, name, typ, level); createErr != nil {
				if errors.Is(createErr, domain.ErrConflict) {
					errs["name"] = "Lembaga dengan nama tersebut sudah ada."
				} else {
					errs["form"] = "Lembaga gagal disimpan."
				}
			}
		}
		if len(errs) > 0 {
			data := institutionsPageData(tctx, d)
			data.FieldErrors = errs
			return renderTempl(c, pages.Institutions(data))
		}
		return flashRedirect(c, "/institutions", "saved", "", secureCookies)
	})
	app.Post("/institutions/positions", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if !webPermissionAllowed(tctx, d, userID, "position:manage", domain.ScopeFoundation, "", domain.RolePlatformAdmin, domain.RoleStaff) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mengubah jabatan")
		}
		origin := "/institutions"
		if c.FormValue("redirect") == "/staff" {
			origin = "/staff"
		}
		return createPosition(tctx, c, d, c.FormValue("name"), origin, secureCookies)
	})
	app.Post("/institutions/academic-years", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if !webPermissionAllowed(tctx, d, userID, "academic:manage", domain.ScopeInstitution, strings.TrimSpace(c.FormValue("institution_id")), domain.RolePlatformAdmin, domain.RoleStaff) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mengubah tahun ajaran")
		}
		return createAcademicYear(tctx, c, d, c.FormValue("institution_id"), c.FormValue("name"), secureCookies)
	})
	app.Get("/staff", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		tctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		data := staffPageData(tctx, d)
		if consumeFlash(c, "/staff", secureCookies) == "saved" {
			data.Saved = true
		}
		return renderTempl(c, pages.Staff(data))
	})
	app.Post("/staff", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if !webPermissionAllowed(tctx, d, userID, "position:manage", domain.ScopeFoundation, "", domain.RolePlatformAdmin, domain.RoleStaff) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mengubah staf")
		}
		name := c.FormValue("position_name")
		if name == "" {
			name = c.FormValue("name")
		}
		return createPosition(tctx, c, d, name, "/staff", secureCookies)
	})
	app.Get("/settings/privacy", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		data := privacyPageData(tctx, d, userID)
		if consumeFlash(c, "/settings/privacy", secureCookies) == "saved" {
			data.Saved = true
		}
		return renderTempl(c, pages.Privacy(data))
	})
	app.Post("/settings/privacy", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		return applyConsentForm(tctx, c, d, userID, secureCookies)
	})
	app.Post("/settings/privacy/consent", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		return applyConsentDecision(tctx, c, d, userID, c.FormValue("purpose"), c.FormValue("decision"), c.FormValue("reason"), secureCookies)
	})
	app.Get("/attendance", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		tctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		data := attendancePageData(tctx, d, c.Query("institution_id"), c.Query("date"))
		switch consumeFlash(c, "/attendance", secureCookies) {
		case "saved":
			data.Saved = true
		case "duplicate":
			data.Duplicate = true
		}
		return renderTempl(c, pages.Attendance(data))
	})
	app.Post("/attendance", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if !webPermissionAllowed(tctx, d, userID, "attendance:record", domain.ScopeClassroom, "", domain.RoleStaff, domain.RoleTeacher) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mencatat absensi")
		}
		studentID := strings.TrimSpace(c.FormValue("student_id"))
		institutionID := strings.TrimSpace(c.FormValue("institution_id"))
		date := strings.TrimSpace(c.FormValue("date"))
		status := webAttendanceStatus[strings.ToLower(strings.TrimSpace(c.FormValue("status")))]
		errs := login.FieldErrors{}
		if studentID == "" {
			errs["student_id"] = "Siswa wajib dipilih."
		}
		day, dateErr := time.Parse("2006-01-02", date)
		if dateErr != nil {
			errs["date"] = "Tanggal harus berformat YYYY-MM-DD."
		}
		if status == "" {
			errs["status"] = "Status kehadiran tidak dikenal."
		}
		if len(errs) == 0 && (d == nil || d.Attendance == nil) {
			errs["form"] = "Layanan absensi belum tersedia."
		}
		if len(errs) == 0 {
			if _, recordErr := d.Attendance.Record(tctx, userID, studentID, day, status); recordErr != nil {
				if errors.Is(recordErr, domain.ErrConflict) {
					return flashRedirect(c, "/attendance", "duplicate",
						"institution_id="+url.QueryEscape(institutionID)+"&date="+url.QueryEscape(date), secureCookies)
				}
				errs["form"] = "Absensi gagal disimpan."
			}
		}
		if len(errs) > 0 {
			data := attendancePageData(tctx, d, c.FormValue("institution_id"), date)
			data.FieldErrors = errs
			return renderTempl(c, pages.Attendance(data))
		}
		return flashRedirect(c, "/attendance", "saved", "", secureCookies)
	})
	app.Post("/app/tenant-switch", webauth.RequireCSRF, func(c fiber.Ctx) error {
		if d == nil || d.Organizations == nil || d.Sessions == nil || d.Users == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "tenant service is not configured")
		}
		token := c.Cookies("session_id")
		if token == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session authentication required")
		}
		targetInput := strings.TrimSpace(c.FormValue("foundation_id"))
		if targetInput == "" {
			targetInput = strings.TrimSpace(c.FormValue("foundation"))
		}
		if targetInput == "" {
			return observability.WriteError(c, fiber.StatusBadRequest, "INVALID_REQUEST", "foundation is required")
		}

		var targetFoundation *domain.Foundation
		var resolveErr error
		if _, parseErr := uuid.Parse(targetInput); parseErr == nil {
			targetFoundation, resolveErr = d.Organizations.ResolveFoundationByID(c.Context(), targetInput)
		} else {
			targetFoundation, resolveErr = d.Organizations.ResolveFoundation(c.Context(), targetInput)
		}
		if resolveErr != nil || targetFoundation == nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
		}

		var callerCtx context.Context
		var userID string
		if hostCtx, hostErr := hostTenantContext(c, d); hostErr == nil {
			if uid, getErr := d.Sessions.Get(hostCtx, token); getErr == nil && uid != "" {
				callerCtx = hostCtx
				userID = uid
			}
		}
		if userID == "" {
			if activeID := strings.TrimSpace(c.Cookies("active_foundation")); activeID != "" {
				if _, parseErr := uuid.Parse(activeID); parseErr == nil {
					if af, afErr := d.Organizations.ResolveFoundationByID(c.Context(), activeID); afErr == nil {
						afCtx := domain.WithTenant(c.Context(), af.ID)
						if uid, getErr := d.Sessions.Get(afCtx, token); getErr == nil && uid != "" {
							callerCtx = afCtx
							userID = uid
						}
					}
				}
			}
		}
		targetCtx := domain.WithTenant(c.Context(), targetFoundation.ID)
		if userID == "" {
			if uid, getErr := d.Sessions.Get(targetCtx, token); getErr == nil && uid != "" {
				callerCtx = targetCtx
				userID = uid
			}
		}
		if userID == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session invalid")
		}

		allowed, err := d.Users.HasActiveMembership(targetCtx, userID)
		if err != nil || !allowed {
			if d.Audit != nil && callerCtx != nil {
				if callerFID := tenantID(callerCtx); callerFID != "" {
					_ = d.Audit.Record(callerCtx, callerFID, userID, "tenant.switch_denied", "foundation", targetFoundation.ID,
						"membership check failed", nil, map[string]any{"target_foundation_id": targetFoundation.ID})
				}
			}
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "user is not an active member of target foundation")
		}

		c.Cookie(webauth.NewActiveFoundationCookie(targetFoundation.ID, secureCookies))
		if d.Audit != nil {
			_ = d.Audit.Record(targetCtx, targetFoundation.ID, userID, "tenant.switch", "foundation", targetFoundation.ID,
				"active foundation switched", nil, map[string]any{"foundation_id": targetFoundation.ID, "subdomain": targetFoundation.Subdomain})
		}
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
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			return renderTempl(c, pages.LoginFeedback(generic))
		}
		outcome, err := d.Auth.LoginWithChallenge(tctx, niy, password)
		switch {
		case errors.Is(err, application.ErrChallengeEmailUnverified):
			return renderTempl(c, pages.LoginFeedback("Email administrator belum terverifikasi. Hubungi operator untuk memverifikasi email sebelum login."))
		case errors.Is(err, application.ErrMFARequired), errors.Is(err, application.ErrInvalidCredentials), errors.Is(err, application.ErrAccountLocked), err != nil:
			return renderTempl(c, pages.LoginFeedback(generic))
		}
		if outcome.ChallengeToken != "" {
			c.Cookie(&fiber.Cookie{
				Name: "mfa_challenge", Value: outcome.ChallengeToken, Path: "/",
				HTTPOnly: true, Secure: secureCookies, SameSite: "Strict", MaxAge: 300,
			})
			return c.Redirect().Status(fiber.StatusSeeOther).To("/mfa/verify")
		}
		c.Cookie(webauth.ClearActiveFoundationCookie(secureCookies))
		c.Cookie(webauth.NewSessionCookie(outcome.SessionToken, secureCookies))
		if outcome.MustChangePassword {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/change-password?niy=" + url.QueryEscape(niy))
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/dashboard")
	})

	app.Get("/mfa/verify", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		token := c.Cookies("mfa_challenge")
		if token == "" {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		method := d.Challenges.Method(tctx, tenantID(tctx), token)
		return renderTempl(c, pages.MFAVerify(pages.MFAVerifyData{
			Method: method, Expiry: "Kode berlaku selama 5 menit.",
		}))
	})

	app.Post("/mfa/verify", ratelimit.Login(), webauth.RequireCSRF, func(c fiber.Ctx) error {
		token := c.Cookies("mfa_challenge")
		if token == "" || d == nil || d.Challenges == nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		userID, err := d.Challenges.Verify(tctx, tenantID(tctx), token, c.FormValue("code"))
		if err != nil {
			method := "email_otp"
			return renderTempl(c, pages.MFAVerify(pages.MFAVerifyData{
				Method: method, Message: "Kode tidak valid, kedaluwarsa, atau terlalu banyak percobaan.",
				Expiry: "Kode berlaku selama 5 menit.",
			}))
		}
		sessionToken, err := d.Auth.CompleteLogin(tctx, userID)
		if err != nil && !errors.Is(err, application.ErrPasswordChangeRequired) {
			return renderTempl(c, pages.MFAVerify(pages.MFAVerifyData{
				Method: "totp", Message: "Verifikasi berhasil tetapi sesi gagal dibuat.",
			}))
		}
		c.Cookie(&fiber.Cookie{Name: "mfa_challenge", Value: "", Path: "/", MaxAge: -1, HTTPOnly: true, Secure: secureCookies, SameSite: "Strict"})
		c.Cookie(webauth.ClearActiveFoundationCookie(secureCookies))
		c.Cookie(webauth.NewSessionCookie(sessionToken, secureCookies))
		if errors.Is(err, application.ErrPasswordChangeRequired) {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/change-password")
		}
		return c.Redirect().Status(fiber.StatusSeeOther).To("/dashboard")
	})

	app.Post("/mfa/resend", ratelimit.Login(), webauth.RequireCSRF, func(c fiber.Ctx) error {
		token := c.Cookies("mfa_challenge")
		if token == "" || d == nil || d.Challenges == nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		challenge, err := d.Challenges.Details(tctx, tenantID(tctx), token)
		if err != nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		statusMessage := "Kode baru telah dikirim."
		errMessage := ""
		if err := d.Challenges.Resend(tctx, tenantID(tctx), token, challenge.NIY, challenge.Email); err != nil {
			statusMessage = ""
			errMessage = "Kirim ulang belum tersedia. Tunggu sebentar sebelum mencoba lagi."
		}
		return renderTempl(c, pages.MFAVerify(pages.MFAVerifyData{
			Method: "email_otp", Message: errMessage, StatusMessage: statusMessage,
			Cooldown: "Pengiriman ulang dapat dilakukan setiap 60 detik.",
			Expiry:   "Kode berlaku selama 5 menit.",
		}))
	})

	app.Get("/settings/security", webauth.IssueCSRF(secureCookies), func(c fiber.Ctx) error {
		if _, _, err := resolveSessionTenant(c, d, secureCookies); err != nil {
			return authRedirectOrForbidden(c, err)
		}
		return renderTempl(c, pages.SecuritySettings("", "", ""))
	})

	app.Post("/settings/security/enroll", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if errors.Is(err, domain.ErrForbidden) {
			return authRedirectOrForbidden(c, err)
		}
		if err != nil || d.MFA == nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		secret, uri, err := d.MFA.Enroll(tctx, tenantID(tctx), userID, "Postren", userID)
		if err != nil {
			return renderTempl(c, pages.SecuritySettings("", "", "Pendaftaran MFA gagal."))
		}
		return renderTempl(c, pages.SecuritySettings(secret, uri, ""))
	})

	app.Post("/settings/security/confirm", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if errors.Is(err, domain.ErrForbidden) {
			return authRedirectOrForbidden(c, err)
		}
		if err != nil || d.MFA == nil {
			return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
		}
		if err := d.MFA.Confirm(tctx, tenantID(tctx), userID, c.FormValue("code")); err != nil {
			return renderTempl(c, pages.SecuritySettings("", "", "Kode tidak valid. Coba lagi."))
		}
		return renderTempl(c, pages.SecuritySettings("", "", "", "MFA berhasil diaktifkan."))
	})

	// Q8: Browser-session API token issuance lives outside /api/v1 behind
	// HttpOnly session cookie + CSRF double-submit protection so /api/v1
	// stays 100% cookie-free.
	app.Post("/app/family/link", webauth.RequireCSRF, func(c fiber.Ctx) error {
		tctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if err != nil {
			return authRedirectOrForbidden(c, err)
		}
		if !webPermissionAllowed(tctx, d, userID, "position:manage", domain.ScopeFoundation, "", domain.RolePlatformAdmin, domain.RoleStaff) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "role tidak diizinkan mengubah relasi keluarga")
		}
		if d == nil || d.Family == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "family service is not configured")
		}
		link := func(v string) bool { return v == "true" || v == "on" || v == "1" }
		if err := d.Family.LinkGuardian(tctx,
			strings.TrimSpace(c.FormValue("guardian_id")),
			strings.TrimSpace(c.FormValue("student_id")),
			strings.TrimSpace(c.FormValue("relationship")),
			link(c.FormValue("primary")), link(c.FormValue("emergency_contact")), link(c.FormValue("cost_bearer"))); err != nil && !errors.Is(err, domain.ErrConflict) {
			return observability.WriteError(c, fiber.StatusBadRequest, "BAD_REQUEST", "relasi keluarga gagal disimpan")
		}
		return flashRedirect(c, "/students", "saved", "", secureCookies)
	})
	app.Post("/app/api-tokens", webauth.RequireCSRF, func(c fiber.Ctx) error {
		if d == nil || d.Organizations == nil || d.Sessions == nil || d.Tokens == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "token service is not configured")
		}
		if c.Cookies("session_id") == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session authentication required")
		}
		ctx, userID, err := resolveSessionTenant(c, d, secureCookies)
		if errors.Is(err, domain.ErrForbidden) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
		}
		if err != nil || userID == "" {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session invalid")
		}
		ctx = domain.WithActor(ctx, userID)
		const ttl = time.Hour
		raw, meta, err := d.Tokens.Issue(ctx, userID, tenantID(ctx), ttl)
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

	app.Post("/app/mfa/enroll", webauth.RequireCSRF, func(c fiber.Ctx) error {
		ctx, userID, foundationID, ok := requirePlatformAdmin(c, d)
		if !ok {
			return nil
		}
		if d.MFA == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "MFA service unavailable")
		}
		secret, uri, err := d.MFA.Enroll(ctx, foundationID, userID, "Postren", userID)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "MFA enrollment failed")
		}
		return c.JSON(fiber.Map{
			"secret":      secret,
			"otpauth_uri": uri,
			"request_id":  observability.RequestID(c),
		})
	})

	app.Post("/app/mfa/confirm", webauth.RequireCSRF, func(c fiber.Ctx) error {
		ctx, userID, foundationID, ok := requirePlatformAdmin(c, d)
		if !ok {
			return nil
		}
		if d.MFA == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "MFA service unavailable")
		}
		if err := d.MFA.Confirm(ctx, foundationID, userID, c.FormValue("code")); err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "INVALID_CODE", "invalid authenticator code")
		}
		return c.JSON(fiber.Map{"status": "enabled", "request_id": observability.RequestID(c)})
	})

	app.Post("/app/platform/impersonate", webauth.RequireCSRF, func(c fiber.Ctx) error {
		ctx, actorID, _, ok := requirePlatformAdmin(c, d)
		if !ok {
			return nil
		}
		if d.Impersonations == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "impersonation unavailable")
		}
		target := c.FormValue("target_user_id")
		reason := c.FormValue("reason")
		if target == "" || reason == "" {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "target_user_id and reason are required")
		}
		token, err := d.Impersonations.CreateImpersonated(ctx, target, actorID, reason)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "impersonation failed")
		}
		c.Cookie(webauth.NewSessionCookie(token, secureCookies))
		return c.JSON(fiber.Map{"status": "impersonating", "request_id": observability.RequestID(c)})
	})

	app.Post("/app/files", webauth.RequireCSRF, func(c fiber.Ctx) error {
		ctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if errors.Is(err, domain.ErrForbidden) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
		}
		if err != nil {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session required")
		}
		if d.Files == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "file store unavailable")
		}
		foundationID, err := domain.TenantFromContext(ctx)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "tenant missing")
		}
		header, err := c.FormFile("file")
		if err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "file is required")
		}
		file, err := header.Open()
		if err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "file cannot be read")
		}
		defer func() { _ = file.Close() }()
		data, err := io.ReadAll(file)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "file read failed")
		}
		key, err := d.Files.Put(ctx, foundationID, c.FormValue("category"), header.Header.Get("Content-Type"), data)
		if err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "INVALID_FILE", "file rejected")
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"key": key, "request_id": observability.RequestID(c),
		})
	})

	app.Get("/app/files/*", func(c fiber.Ctx) error {
		ctx, _, err := resolveSessionTenant(c, d, secureCookies)
		if errors.Is(err, domain.ErrForbidden) {
			return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
		}
		if err != nil {
			return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "session required")
		}
		if d.Files == nil {
			return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "file store unavailable")
		}
		foundationID, err := domain.TenantFromContext(ctx)
		if err != nil {
			return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "tenant missing")
		}
		data, contentType, err := d.Files.Get(ctx, foundationID, c.Params("*"))
		if err != nil {
			return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "file not found")
		}
		c.Set("Content-Type", contentType)
		return c.Send(data)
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
func tenantID(ctx context.Context) string {
	id, _ := domain.TenantFromContext(ctx)
	return id
}

func hostTenantContext(c fiber.Ctx, d *api.Deps) (context.Context, error) {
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

func authRedirectOrForbidden(c fiber.Ctx, err error) error {
	if errors.Is(err, domain.ErrForbidden) {
		return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "active foundation context is unauthorized or invalid")
	}
	return c.Redirect().Status(fiber.StatusSeeOther).To("/login")
}

// resolveSessionTenant requires a valid server-side session and honors a
// verified active_foundation cookie before falling back to Host. Invalid,
// deleted, or unauthorized active_foundation cookies clear the cookie and fail
// closed with domain.ErrForbidden.
func resolveSessionTenant(c fiber.Ctx, d *api.Deps, secureCookies bool) (context.Context, string, error) {
	if d == nil || d.Sessions == nil {
		return nil, "", fmt.Errorf("session store is not configured")
	}
	token := c.Cookies("session_id")
	if token == "" {
		return nil, "", fmt.Errorf("session required")
	}
	activeID := strings.TrimSpace(c.Cookies("active_foundation"))
	if activeID == "" {
		tctx, err := hostTenantContext(c, d)
		if err != nil {
			return nil, "", err
		}
		userID, err := d.Sessions.Get(tctx, token)
		if err != nil || userID == "" {
			return nil, "", fmt.Errorf("session invalid")
		}
		return domain.WithActor(tctx, userID), userID, nil
	}

	clearAndForbid := func() (context.Context, string, error) {
		c.Cookie(webauth.ClearActiveFoundationCookie(secureCookies))
		return nil, "", domain.ErrForbidden
	}
	if _, err := uuid.Parse(activeID); err != nil {
		return clearAndForbid()
	}
	if d.Organizations == nil || d.Users == nil {
		return clearAndForbid()
	}
	targetFoundation, err := d.Organizations.ResolveFoundationByID(c.Context(), activeID)
	if err != nil || targetFoundation == nil {
		return clearAndForbid()
	}
	targetCtx := domain.WithTenant(c.Context(), targetFoundation.ID)

	var userID string
	if uid, getErr := d.Sessions.Get(targetCtx, token); getErr == nil && uid != "" {
		userID = uid
	} else if hostCtx, hostErr := hostTenantContext(c, d); hostErr == nil {
		if uid, getErr := d.Sessions.Get(hostCtx, token); getErr == nil && uid != "" {
			userID = uid
		}
	}
	if userID == "" {
		c.Cookie(webauth.ClearActiveFoundationCookie(secureCookies))
		return nil, "", fmt.Errorf("session invalid")
	}
	allowed, err := d.Users.HasActiveMembership(targetCtx, userID)
	if err != nil || !allowed {
		return clearAndForbid()
	}
	return domain.WithActor(targetCtx, userID), userID, nil
}

// sessionTenantContext resolves the tenant and authenticated actor using the
// request protocol for cookie security flags.
func sessionTenantContext(c fiber.Ctx, d *api.Deps) (context.Context, string, error) {
	return resolveSessionTenant(c, d, c.Protocol() == "https")
}

// webRoleAllowed gates tenant writes on the canonical role from the database,
// not on menu visibility. An unresolvable role fails closed.
func webRoleAllowed(tctx context.Context, d *api.Deps, userID string, allowed ...string) bool {
	if d == nil || d.Users == nil || userID == "" {
		return false
	}
	role, err := d.Users.CurrentRole(tctx, userID)
	if err != nil || role == "" {
		return false
	}
	for _, candidate := range allowed {
		if role == candidate {
			return true
		}
	}
	return false
}

// webPermissionAllowed enforces both canonical base role and granular
// position_permission rules when PermissionService is configured.
func webPermissionAllowed(tctx context.Context, d *api.Deps, userID, action string, scope domain.Scope, targetScopeID string, allowed ...string) bool {
	if !webRoleAllowed(tctx, d, userID, allowed...) {
		return false
	}
	if d.Permissions == nil {
		return true
	}
	if role, err := d.Users.CurrentRole(tctx, userID); err == nil && role == domain.RolePlatformAdmin {
		return true
	}
	foundationID, err := domain.TenantFromContext(tctx)
	if err != nil {
		return false
	}
	ok, err := d.Permissions.EvaluateUserPermission(tctx, foundationID, userID, action, scope, targetScopeID)
	return err == nil && ok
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

func institutionsPageData(tctx context.Context, d *api.Deps) pages.InstitutionsData {
	var data pages.InstitutionsData
	if d == nil || d.Organizations == nil {
		data.ErrorMessage = "Layanan lembaga belum tersedia."
		return data
	}
	institutions, err := d.Organizations.ListInstitutions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar lembaga gagal dimuat."
		return data
	}
	data.Teams = contextTeams(institutions)
	for _, institution := range institutions {
		if institution.DeletedAt != nil {
			continue
		}
		data.Institutions = append(data.Institutions, pages.InstitutionView{
			ID: institution.ID, Name: institution.Name,
			Type: institution.Type, EducationLevel: institution.EducationLevel,
		})
	}
	positions, err := d.Organizations.ListPositions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar jabatan gagal dimuat."
	} else {
		for _, position := range positions {
			data.Positions = append(data.Positions, pages.PositionView{ID: position.ID, Name: position.Name})
		}
	}
	if d.Academic == nil {
		return data
	}
	for _, institution := range institutions {
		if institution.DeletedAt != nil {
			continue
		}
		years, yearErr := d.Academic.ListAcademicYears(tctx, institution.ID)
		if yearErr != nil {
			data.ErrorMessage = "Daftar tahun ajaran gagal dimuat."
			continue
		}
		for _, year := range years {
			data.AcademicYears = append(data.AcademicYears, pages.AcademicYearView{
				ID: year.ID, InstitutionID: year.InstitutionID, Name: year.Name, Active: year.Active,
			})
		}
	}
	return data
}

func staffPageData(tctx context.Context, d *api.Deps) pages.StaffData {
	var data pages.StaffData
	if d == nil || d.Organizations == nil || d.Users == nil {
		data.ErrorMessage = "Data staf belum tersedia."
		return data
	}
	institutions, err := d.Organizations.ListInstitutions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar lembaga gagal dimuat."
	} else {
		data.Teams = contextTeams(institutions)
	}
	positions, err := d.Organizations.ListPositions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar jabatan gagal dimuat."
	} else {
		for _, position := range positions {
			data.Positions = append(data.Positions, pages.PositionView{ID: position.ID, Name: position.Name})
		}
	}
	users, err := d.Users.List(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar staf gagal dimuat."
		return data
	}
	institutionNames := make(map[string]string, len(institutions))
	for _, institution := range institutions {
		institutionNames[institution.ID] = institution.Name
	}
	positionNames := make(map[string]string, len(data.Positions))
	for _, position := range data.Positions {
		positionNames[position.ID] = position.Name
	}
	for _, user := range users {
		assignment, assignErr := d.Users.ActiveAssignment(tctx, user.ID)
		if assignErr != nil || assignment == nil {
			continue
		}
		data.Assignments = append(data.Assignments, pages.AssignmentView{
			ID: assignment.ID, UserID: user.ID, UserName: user.Name,
			InstitutionID: assignment.InstitutionID, InstitutionName: institutionNames[assignment.InstitutionID],
			PositionID: assignment.PositionID, PositionName: positionNames[assignment.PositionID],
			ValidFrom: assignment.ValidFrom.Format("2006-01-02"),
		})
	}
	return data
}

func privacyPageData(tctx context.Context, d *api.Deps, userID string) pages.PrivacyData {
	var data pages.PrivacyData
	if d == nil || d.Organizations == nil {
		data.ErrorMessage = "Menu privasi belum tersedia."
		return data
	}
	institutions, err := d.Organizations.ListInstitutions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar lembaga gagal dimuat."
	} else {
		data.Teams = contextTeams(institutions)
	}
	purposes := []struct {
		id       string
		label    string
		optional bool
	}{
		{"privacy_notice", "Pemberitahuan privasi", false},
		{"optional_media", "Penggunaan gambar dan video", true},
		{"optional_third_party", "Pemberian data kepada pihak ketiga", true},
	}
	var consents []domain.Consent
	if d.Consent == nil {
		data.ErrorMessage = "Layanan consent belum tersedia."
	} else {
		consents, err = d.Consent.ListForUser(tctx, userID)
		if err != nil {
			data.ErrorMessage = "Riwayat consent gagal dimuat."
		}
	}
	latest := make(map[string]domain.Consent, len(consents))
	for _, consent := range consents {
		if _, seen := latest[consent.Purpose]; !seen {
			latest[consent.Purpose] = consent
		}
	}
	for _, purpose := range purposes {
		consent, seen := latest[purpose.id]
		granted := seen && consent.Status == domain.ConsentGranted && consent.RevokedAt.IsZero()
		if purpose.id == "privacy_notice" && granted {
			data.NoticeAcknowledged = true
		}
		data.Purposes = append(data.Purposes, pages.ConsentPurposeView{
			Purpose: purpose.id, Label: purpose.label, Granted: granted, Optional: purpose.optional,
		})
	}
	for _, consent := range consents {
		data.Audit = append(data.Audit, pages.ConsentEntryView{
			Purpose: consent.Purpose, Status: string(consent.Status),
			RecordedAt: consent.RecordedAt.Format("2006-01-02 15:04"),
		})
	}
	return data
}

func renderInstitutionErrors(tctx context.Context, c fiber.Ctx, d *api.Deps, errs login.FieldErrors) error {
	data := institutionsPageData(tctx, d)
	data.FieldErrors = errs
	return renderTempl(c, pages.Institutions(data))
}

func renderStaffErrors(tctx context.Context, c fiber.Ctx, d *api.Deps, errs login.FieldErrors) error {
	data := staffPageData(tctx, d)
	data.FieldErrors = errs
	return renderTempl(c, pages.Staff(data))
}

func renderPrivacyError(tctx context.Context, c fiber.Ctx, d *api.Deps, userID string) error {
	data := privacyPageData(tctx, d, userID)
	data.ErrorMessage = "Permintaan consent tidak dapat diproses."
	return renderTempl(c, pages.Privacy(data))
}

func createPosition(tctx context.Context, c fiber.Ctx, d *api.Deps, name, origin string, secure bool) error {
	name = strings.TrimSpace(name)
	errs := login.FieldErrors{}
	if name == "" {
		errs["name"] = "Nama jabatan wajib diisi."
		errs["position_name"] = "Nama jabatan wajib diisi."
	}
	if len(errs) == 0 && (d == nil || d.Organizations == nil) {
		errs["form"] = "Layanan jabatan belum tersedia."
	}
	if len(errs) == 0 {
		foundationID, tenantErr := domain.TenantFromContext(tctx)
		if tenantErr != nil {
			errs["form"] = "Permintaan tidak dapat diproses."
		} else if _, createErr := d.Organizations.CreateFoundationPosition(tctx, foundationID, name); createErr != nil {
			if errors.Is(createErr, domain.ErrConflict) {
				errs["name"] = "Jabatan dengan nama tersebut sudah ada."
				errs["position_name"] = errs["name"]
			} else {
				errs["form"] = "Jabatan gagal disimpan."
			}
		}
	}
	if len(errs) > 0 {
		if origin == "/staff" {
			return renderStaffErrors(tctx, c, d, errs)
		}
		return renderInstitutionErrors(tctx, c, d, errs)
	}
	return flashRedirect(c, origin, "saved", "", secure)
}

func createAcademicYear(tctx context.Context, c fiber.Ctx, d *api.Deps, institutionID, name string, secure bool) error {
	institutionID, name = strings.TrimSpace(institutionID), strings.TrimSpace(name)
	active := c.FormValue("active") != ""
	errs := login.FieldErrors{}
	if name == "" {
		errs["name"] = "Nama tahun ajaran wajib diisi."
		errs["academic_year_name"] = errs["name"]
	}
	if institutionID == "" && (d == nil || d.Organizations == nil) {
		errs["form"] = "Layanan lembaga belum tersedia."
	}
	if institutionID == "" && len(errs) == 0 {
		// shortcut: the page has no institution picker; the first institution is
		// used, add a selector when the UI supports multiple institutions.
		institutions, listErr := d.Organizations.ListInstitutions(tctx)
		if listErr != nil {
			errs["form"] = "Daftar lembaga gagal dimuat."
		}
		for _, institution := range institutions {
			if institution.DeletedAt == nil {
				institutionID = institution.ID
				break
			}
		}
		if institutionID == "" {
			errs["institution_id"] = "Lembaga wajib dipilih."
		}
	}
	if len(errs) == 0 && (d == nil || d.Academic == nil) {
		errs["form"] = "Layanan tahun ajaran belum tersedia."
	}
	if len(errs) == 0 {
		year, createErr := d.Academic.CreateAcademicYear(tctx, institutionID, name, false)
		switch {
		case errors.Is(createErr, domain.ErrConflict):
			errs["name"] = "Tahun ajaran dengan nama tersebut sudah ada."
			errs["academic_year_name"] = errs["name"]
		case createErr != nil:
			errs["form"] = "Tahun ajaran gagal disimpan."
		case active:
			if activateErr := d.Academic.SetActiveAcademicYear(tctx, institutionID, year.ID); activateErr != nil {
				if errors.Is(activateErr, domain.ErrConflict) {
					errs["active"] = "Tahun ajaran aktif lain sudah ada."
				} else {
					errs["form"] = "Tahun ajaran gagal diaktifkan."
				}
			}
		}
	}
	if len(errs) > 0 {
		return renderInstitutionErrors(tctx, c, d, errs)
	}
	return flashRedirect(c, "/institutions", "saved", "", secure)
}

func applyConsentDecision(tctx context.Context, c fiber.Ctx, d *api.Deps, userID, purpose, decision, reason string, secure bool) error {
	knownPurpose := purpose == "privacy_notice" || purpose == "optional_media" || purpose == "optional_third_party"
	knownDecision := decision == "grant" || decision == "decline" || decision == "withdraw"
	if !knownPurpose || !knownDecision || (purpose == "privacy_notice" && decision != "grant") || d == nil || d.Consent == nil {
		return renderPrivacyError(tctx, c, d, userID)
	}
	var recordErr error
	switch decision {
	case "grant":
		recordErr = d.Consent.Record(tctx, userID, userID, purpose, true, reason)
	case "decline":
		recordErr = d.Consent.Record(tctx, userID, userID, purpose, false, reason)
	case "withdraw":
		recordErr = d.Consent.Withdraw(tctx, userID, userID, purpose, reason)
	}
	if recordErr != nil {
		return renderPrivacyError(tctx, c, d, userID)
	}
	return flashRedirect(c, "/settings/privacy", "saved", "", secure)
}

func applyConsentForm(tctx context.Context, c fiber.Ctx, d *api.Deps, userID string, secure bool) error {
	if d == nil || d.Consent == nil {
		return renderPrivacyError(tctx, c, d, userID)
	}
	values, err := url.ParseQuery(string(c.Body()))
	if err != nil {
		return renderPrivacyError(tctx, c, d, userID)
	}
	optional := map[string]bool{"optional_media": true, "optional_third_party": true}
	seen := map[string]bool{}
	for _, purpose := range values["optional_purpose"] {
		if !optional[purpose] {
			return renderPrivacyError(tctx, c, d, userID)
		}
		if err := d.Consent.Record(tctx, userID, userID, purpose, true, ""); err != nil {
			return renderPrivacyError(tctx, c, d, userID)
		}
		seen[purpose] = true
	}
	for _, purpose := range values["revoke"] {
		if !optional[purpose] {
			return renderPrivacyError(tctx, c, d, userID)
		}
		if err := d.Consent.Withdraw(tctx, userID, userID, purpose, ""); err != nil {
			return renderPrivacyError(tctx, c, d, userID)
		}
		seen[purpose] = true
	}
	// Unchecking an optional purpose is a withdrawal; privacy_notice is
	// mandatory and the revoke form already carries explicit decisions.
	if len(values["revoke"]) == 0 {
		consents, listErr := d.Consent.ListForUser(tctx, userID)
		if listErr != nil {
			return renderPrivacyError(tctx, c, d, userID)
		}
		latest := map[string]bool{}
		for _, consent := range consents {
			if !optional[consent.Purpose] {
				continue
			}
			if _, checked := latest[consent.Purpose]; !checked {
				latest[consent.Purpose] = consent.Status == domain.ConsentGranted && consent.RevokedAt.IsZero()
			}
		}
		for purpose, granted := range latest {
			if granted && !seen[purpose] {
				if err := d.Consent.Withdraw(tctx, userID, userID, purpose, ""); err != nil {
					return renderPrivacyError(tctx, c, d, userID)
				}
			}
		}
	}
	return flashRedirect(c, "/settings/privacy", "saved", "", secure)
}

var webAttendanceStatus = map[string]string{
	"present": "present", "hadir": "present",
	"sick": "sick", "sakit": "sick",
	"excused": "excused", "izin": "excused",
	"absent": "absent", "alpa": "absent",
	"late": "late", "terlambat": "late",
}

func attendancePageData(tctx context.Context, d *api.Deps, institutionID, date string) pages.AttendanceData {
	data := pages.AttendanceData{InstitutionID: institutionID, Date: date}
	if d == nil || d.Organizations == nil || d.Users == nil {
		data.ErrorMessage = "Data absensi belum tersedia."
		return data
	}
	institutions, err := d.Organizations.ListInstitutions(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar lembaga gagal dimuat."
	} else {
		data.Teams = contextTeams(institutions)
		for _, institution := range institutions {
			if institution.DeletedAt != nil {
				continue
			}
			data.Institutions = append(data.Institutions, pages.InstitutionOption{
				ID: institution.ID, Name: institution.Name, EducationLevel: institution.EducationLevel,
			})
		}
	}
	users, err := d.Users.List(tctx)
	if err != nil {
		data.ErrorMessage = "Daftar siswa gagal dimuat."
		return data
	}
	day, validDate := time.Parse("2006-01-02", date)
	for _, user := range users {
		assignment, assignErr := d.Users.ActiveAssignment(tctx, user.ID)
		if assignErr != nil || assignment == nil {
			continue
		}
		if institutionID != "" && assignment.InstitutionID != institutionID {
			continue
		}
		student := pages.AttendanceStudent{ID: user.ID, Name: user.Name, InstitutionID: assignment.InstitutionID}
		if validDate == nil && d.Attendance != nil {
			records, listErr := d.Attendance.List(tctx, user.ID, day, day)
			if listErr != nil {
				data.ErrorMessage = "Riwayat absensi gagal dimuat."
			} else if len(records) > 0 {
				student.Status = records[0].Status
			}
		}
		data.Students = append(data.Students, student)
	}
	return data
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
