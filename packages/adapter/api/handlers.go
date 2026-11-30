package api

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

	"postren/packages/adapter/tenant"
	"postren/packages/application"
	"postren/packages/domain"
	"postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"
	"postren/packages/observability"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	tokenTTL        = time.Hour
	readyzTimeout   = 2 * time.Second
)

var dtoValidator = validator.New()

// ReadinessChecker checks database readiness and reports pool stats for /readyz.
type ReadinessChecker interface {
	Ping(ctx context.Context) error
	PoolStats() postgres.PoolStats
}

// PageMeta matches components.schemas.PageMeta in docs/technical/openapi.yaml.
type PageMeta struct {
	Page     int  `json:"page"`
	PageSize int  `json:"page_size"`
	Total    int  `json:"total"`
	HasNext  bool `json:"has_next"`
}

// RoleLookup resolves a user's coarse role for privileged web routes.
type RoleLookup interface {
	FindRoleByID(ctx context.Context, userID string) (string, error)
}

// ImpersonationCreator issues a session on behalf of an actor.
type ImpersonationCreator interface {
	CreateImpersonated(ctx context.Context, userID, actorID, reason string) (string, error)
}

// FileStore stores tenant-scoped files in a private object bucket.
type FileStore interface {
	Put(ctx context.Context, foundationID, category, contentType string, data []byte) (string, error)
	Get(ctx context.Context, foundationID, key string) ([]byte, string, error)
}

// Deps holds the services backing the real /api/v1 and /readyz operations.
type Deps struct {
	Readiness      ReadinessChecker
	Idempotency    PersistentIdempotencyStore
	Organizations  *application.OrganizationService
	Users          *application.UserService
	Auth           *application.AuthService
	Audit          *application.AuditService
	Challenges     *application.AuthChallengeService
	Tokens         *application.TokenService
	Sessions       application.SessionStore
	Payments       *application.PaymentService
	Invoices       *application.InvoiceService
	Attendance     *application.AttendanceService
	Academic       *application.AcademicService
	Consent        *application.ConsentService
	PPDB           *application.PPDBService
	Claim          *application.ClaimService
	Family         *application.FamilyService
	KPI            *application.KPIService
	Webhooks       *application.WebhookService
	MFA            *application.MFAService
	Permissions    *application.PermissionService
	Roles          RoleLookup
	Impersonations ImpersonationCreator
	Files          FileStore
}

// ReadyzHandler returns the /readyz readiness probe handler with a 2-second DB
// ping timeout and connection pool statistics.
func ReadyzHandler(checker ReadinessChecker) fiber.Handler {
	return func(c fiber.Ctx) error {
		reqID := observability.RequestID(c)
		if checker == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"code":       "SERVICE_UNAVAILABLE",
				"message":    "database pool is not configured",
				"status":     "not_ready",
				"db_pool":    postgres.PoolStats{},
				"request_id": reqID,
			})
		}
		ctx, cancel := context.WithTimeout(c.Context(), readyzTimeout)
		defer cancel()
		stats := checker.PoolStats()
		if err := checker.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"code":       "SERVICE_UNAVAILABLE",
				"message":    "database unreachable",
				"status":     "not_ready",
				"db_pool":    stats,
				"request_id": reqID,
			})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":     "ready",
			"db_pool":    stats,
			"request_id": reqID,
		})
	}
}

func validateDTO(v any) error {
	err := dtoValidator.Struct(v)
	if err == nil {
		return nil
	}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		fe := ve[0]
		return fmt.Errorf("field %s failed %s validation", strings.ToLower(fe.Field()), fe.Tag())
	}
	return err
}

func parsePagination(c fiber.Ctx) (page, pageSize int, err error) {
	page, pageSize = 1, defaultPageSize
	if raw := c.Query("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil || page < 1 {
			return 0, 0, errors.New("invalid page")
		}
	}
	if raw := c.Query("page_size"); raw != "" {
		pageSize, err = strconv.Atoi(raw)
		if err != nil || pageSize < 1 || pageSize > maxPageSize {
			return 0, 0, errors.New("invalid page_size")
		}
	}
	return page, pageSize, nil
}

func paginate[T any](items []T, page, pageSize int) ([]T, PageMeta) {
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []T{}, PageMeta{Page: page, PageSize: pageSize, Total: total, HasNext: false}
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], PageMeta{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		HasNext:  end < total,
	}
}

func requireIdempotencyKey(c fiber.Ctx) error {
	key := strings.TrimSpace(c.Get("Idempotency-Key"))
	if len(key) < 8 || len(key) > 128 {
		return errors.New("Idempotency-Key header is required (8-128 characters)")
	}
	return nil
}

// bearerActor resolves the acting user from an opaque Bearer token. The API
// never accepts a cookie or a client-supplied actor id.
func bearerActor(ctx context.Context, c fiber.Ctx, deps *Deps) (string, error) {
	if deps == nil || deps.Tokens == nil {
		return "", errors.New("token service not configured")
	}
	authHeader := c.Get(fiber.HeaderAuthorization)
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", errors.New("missing bearer token")
	}
	raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if raw == "" {
		return "", errors.New("missing bearer token")
	}
	token, err := deps.Tokens.Verify(ctx, raw)
	if err != nil || token.UserID == "" {
		return "", errors.New("invalid bearer token")
	}
	return token.UserID, nil
}

func requirePermission(ctx context.Context, c fiber.Ctx, deps *Deps, actorID, action string, scope domain.Scope, targetScopeID string) bool {
	if deps == nil || deps.Permissions == nil {
		return true
	}
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		_ = observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "tenant missing")
		return false
	}
	allowed, err := deps.Permissions.EvaluateUserPermission(ctx, foundationID, actorID, action, scope, targetScopeID)
	if err != nil {
		_ = observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "permission check failed")
		return false
	}
	if !allowed {
		_ = observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "insufficient permissions")
		return false
	}
	return true
}

func tenantContext(c fiber.Ctx, deps *Deps) (context.Context, error) {
	subdomain, err := tenant.FromHost(c.Hostname())
	if err != nil {
		return nil, err
	}
	foundation, err := deps.Organizations.ResolveFoundation(c.Context(), subdomain)
	if err != nil {
		return nil, err
	}
	return domain.WithTenant(c.Context(), foundation.ID), nil
}

func realHandler(id string, deps *Deps) fiber.Handler {
	switch id {
	case "issueApiToken":
		return func(c fiber.Ctx) error { return issueApiToken(c, deps) }
	case "revokeApiToken":
		return func(c fiber.Ctx) error { return revokeApiToken(c, deps) }
	case "listStudents":
		return func(c fiber.Ctx) error { return listStudents(c, deps) }
	case "createPpdbApplication":
		return func(c fiber.Ctx) error { return createPpdbApplication(c, deps) }
	case "getPpdbApplication":
		return func(c fiber.Ctx) error { return getPpdbApplication(c, deps) }
	case "decidePpdbApplication":
		return func(c fiber.Ctx) error { return decidePpdbApplication(c, deps) }
	case "listInvoices":
		return func(c fiber.Ctx) error { return listInvoices(c, deps) }
	case "recordPayment":
		return func(c fiber.Ctx) error { return recordPayment(c, deps) }
	case "refundPayment":
		return func(c fiber.Ctx) error { return refundPayment(c, deps) }
	case "listAttendance":
		return func(c fiber.Ctx) error { return listAttendance(c, deps) }
	case "recordAttendance":
		return func(c fiber.Ctx) error { return recordAttendance(c, deps) }
	case "getKpiReport":
		return func(c fiber.Ctx) error { return getKpiReport(c, deps) }
	case "listWebhooks":
		return func(c fiber.Ctx) error { return listWebhooks(c, deps) }
	case "createWebhook":
		return func(c fiber.Ctx) error { return createWebhook(c, deps) }
	case "deleteWebhook":
		return func(c fiber.Ctx) error { return deleteWebhook(c, deps) }
	case "rotateWebhook":
		return func(c fiber.Ctx) error { return rotateWebhook(c, deps) }
	default:
		return stub(id)
	}
}

type tokenRequest struct {
	GrantType string `json:"grant_type" validate:"required,eq=password"`
	NIY       string `json:"niy" validate:"required,min=1"`
	Password  string `json:"password" validate:"required,min=8"`
}

func issueApiToken(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	var req tokenRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid token request")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "tenant missing")
	}

	sessionToken, err := deps.Auth.Login(ctx, req.NIY, req.Password)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication failed")
	}
	userID, err := deps.Sessions.Get(ctx, sessionToken)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "session lookup failed")
	}
	ctx = domain.WithActor(ctx, userID)

	raw, meta, err := deps.Tokens.Issue(ctx, userID, foundationID, tokenTTL)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "token issue failed")
	}
	return c.JSON(fiber.Map{
		"id":         meta.ID,
		"token":      raw,
		"expires_in": int(tokenTTL.Seconds()),
		"request_id": observability.RequestID(c),
	})
}

func revokeApiToken(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	revoked, err := deps.Tokens.RevokeWithReceipt(ctx, c.Params("id"))
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "token not found")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "token revocation failed")
	}
	return c.JSON(fiber.Map{
		"id":         revoked.ID,
		"revoked_at": revoked.RevokedAt.UTC().Format(time.RFC3339),
		"request_id": observability.RequestID(c),
	})
}

var allowedStudentSorts = map[string]bool{
	"":                true,
	"name_asc":        true,
	"name_desc":       true,
	"niy_asc":         true,
	"niy_desc":        true,
	"created_at_desc": true,
}

var allowedStudentStatuses = map[string]bool{
	"":            true,
	"active":      true,
	"inactive":    true,
	"graduated":   true,
	"transferred": true,
}

func listStudents(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	if !requirePermission(ctx, c, deps, actorID, "student:read", domain.ScopeFoundation, "") {
		return nil
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	sortParam := c.Query("sort")
	if !allowedStudentSorts[sortParam] {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid sort parameter")
	}
	statusParam := c.Query("filter_status")
	if !allowedStudentStatuses[statusParam] {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid filter_status parameter")
	}

	users, err := deps.Users.List(ctx)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "list students failed")
	}
	switch sortParam {
	case "name_asc", "":
		sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	case "name_desc":
		sort.Slice(users, func(i, j int) bool { return users[i].Name > users[j].Name })
	case "niy_asc":
		sort.Slice(users, func(i, j int) bool { return users[i].NIY < users[j].NIY })
	case "niy_desc":
		sort.Slice(users, func(i, j int) bool { return users[i].NIY > users[j].NIY })
	}

	slice, meta := paginate(users, page, pageSize)
	return c.JSON(fiber.Map{
		"data":       slice,
		"meta":       meta,
		"request_id": observability.RequestID(c),
	})
}

type ppdbRequest struct {
	Name          string `json:"name" validate:"required,min=1"`
	NIK           string `json:"nik" validate:"required,min=1"`
	PlaceOfBirth  string `json:"place_of_birth" validate:"required,min=1"`
	DateOfBirth   string `json:"date_of_birth" validate:"required"`
	GuardianName  string `json:"guardian_name" validate:"required,min=1"`
	GuardianEmail string `json:"guardian_email" validate:"required,email"`
	Address       string `json:"address"`
	InstitutionID string `json:"institution_id" validate:"required,min=1"`
	MajorID       string `json:"major_id"`
	CaptchaToken  string `json:"captcha_token"`
	Consent       string `json:"consent" validate:"required,oneof=granted declined"`
}

func createPpdbApplication(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	var req ppdbRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid application")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	if req.Consent == "declined" {
		return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "guardian consent is required")
	}
	captchaToken := strings.TrimSpace(req.CaptchaToken)
	if captchaToken == "" {
		captchaToken = strings.TrimSpace(c.Get("X-Turnstile-Token"))
	}
	if captchaToken == "" {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "captcha_token is required")
	}
	birthDate, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid date_of_birth (expected YYYY-MM-DD)")
	}
	app, err := deps.PPDB.Create(ctx, req.Name, req.PlaceOfBirth, birthDate, req.NIK, "",
		req.GuardianName, req.GuardianEmail, req.InstitutionID, req.MajorID,
		captchaToken, c.IP(), true)
	if errors.Is(err, application.ErrConsentDeclined) {
		return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "guardian consent is required")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":             app.ID,
		"status":         app.Status,
		"institution_id": app.InstitutionID,
		"link_token":     app.LinkToken,
		"request_id":     observability.RequestID(c),
	})
}

func formatPPDBResponse(c fiber.Ctx, app *domain.PPDBApplication) fiber.Map {
	var majorID any
	if app.MajorID != "" {
		majorID = app.MajorID
	}
	var decisionReason any
	if app.DecisionReason != "" {
		decisionReason = app.DecisionReason
	}
	var decidedAt any
	if !app.DecidedAt.IsZero() {
		decidedAt = app.DecidedAt.UTC().Format(time.RFC3339)
	}
	return fiber.Map{
		"id":              app.ID,
		"status":          app.Status,
		"institution_id":  app.InstitutionID,
		"major_id":        majorID,
		"decision_reason": decisionReason,
		"decided_at":      decidedAt,
		"request_id":      observability.RequestID(c),
	}
}

func getPpdbApplication(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	linkToken := strings.TrimSpace(c.Get("X-Link-Token"))
	if len(linkToken) < 32 {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "X-Link-Token header is required")
	}
	birthRaw := strings.TrimSpace(c.Query("birth_date"))
	if birthRaw == "" {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "birth_date query parameter is required")
	}
	birthDate, err := time.Parse("2006-01-02", birthRaw)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid birth_date (expected YYYY-MM-DD)")
	}
	app, err := deps.PPDB.GetStatusVerified(ctx, c.Params("id"), linkToken, birthDate)
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "application not found")
	}
	if errors.Is(err, application.ErrInvalidLinkToken) {
		return observability.WriteError(c, fiber.StatusForbidden, "FORBIDDEN", "link token or birth_date verification failed")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "status lookup failed")
	}
	return c.JSON(formatPPDBResponse(c, app))
}

type decisionRequest struct {
	Decision string `json:"decision" validate:"required,oneof=accepted rejected verified"`
	Reason   string `json:"reason"`
}

func decidePpdbApplication(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "ppdb:decide", domain.ScopeInstitution, "") {
		return nil
	}
	var req decisionRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid decision")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	app, err := deps.PPDB.Decide(ctx, actorID, c.Params("id"), req.Decision, req.Reason)
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "application not found")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.JSON(formatPPDBResponse(c, app))
}

var allowedInvoiceStatuses = map[string]bool{
	"":        true,
	"unpaid":  true,
	"paid":    true,
	"overdue": true,
}

var allowedInvoiceSorts = map[string]bool{
	"":                true,
	"due_date_asc":    true,
	"due_date_desc":   true,
	"created_at_desc": true,
	"amount_desc":     true,
}

func listInvoices(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	if !requirePermission(ctx, c, deps, actorID, "invoice:read", domain.ScopeInstitution, "") {
		return nil
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	statusFilter := c.Query("filter_status")
	if !allowedInvoiceStatuses[statusFilter] {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid filter_status")
	}
	sortParam := c.Query("sort")
	if !allowedInvoiceSorts[sortParam] {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid sort parameter")
	}
	studentFilter := c.Query("filter_student_id")

	invoices, err := deps.Invoices.List(ctx)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "list invoices failed")
	}
	filtered := make([]domain.Invoice, 0, len(invoices))
	for _, inv := range invoices {
		if statusFilter != "" && inv.Status != statusFilter {
			continue
		}
		if studentFilter != "" && inv.UserID != studentFilter {
			continue
		}
		filtered = append(filtered, inv)
	}
	switch sortParam {
	case "due_date_asc", "":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].DueDate.Before(filtered[j].DueDate) })
	case "due_date_desc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].DueDate.After(filtered[j].DueDate) })
	case "created_at_desc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].CreatedAt.After(filtered[j].CreatedAt) })
	case "amount_desc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].Amount > filtered[j].Amount })
	}

	slice, meta := paginate(filtered, page, pageSize)
	return c.JSON(fiber.Map{
		"data":       slice,
		"meta":       meta,
		"request_id": observability.RequestID(c),
	})
}

type paymentRequest struct {
	InvoiceID string  `json:"invoice_id" validate:"required_without=UserID"`
	UserID    string  `json:"user_id" validate:"required_without=InvoiceID"`
	Amount    float64 `json:"amount" validate:"required,gt=0"`
	Currency  string  `json:"currency" validate:"omitempty,len=3"`
	Method    string  `json:"method" validate:"required,oneof=cash transfer_manual"`
	ProofURL  string  `json:"proof_url"`
	ProofRef  string  `json:"proof_ref"`
	Reason    string  `json:"reason"`
}

func formatPaymentResponse(c fiber.Ctx, payment *domain.PaymentLedger) fiber.Map {
	resp := fiber.Map{
		"id":         payment.ID,
		"invoice_id": payment.InvoiceID,
		"amount":     payment.Amount,
		"currency":   payment.Currency,
		"method":     payment.Method,
		"status":     payment.Status,
		"request_id": observability.RequestID(c),
	}
	if !payment.CreatedAt.IsZero() {
		resp["created_at"] = payment.CreatedAt.UTC().Format(time.RFC3339)
	}
	return resp
}

func recordPayment(c fiber.Ctx, deps *Deps) error {
	if err := requireIdempotencyKey(c); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "payment:record", domain.ScopeInstitution, "") {
		return nil
	}
	var req paymentRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid payment request")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	currency := req.Currency
	if currency == "" {
		currency = "IDR"
	}
	proof := req.ProofURL
	if proof == "" {
		proof = req.ProofRef
	}
	userID := req.UserID
	if userID == "" {
		userID = actorID
	}
	payment, err := deps.Payments.RecordForInvoice(ctx, actorID, userID, req.InvoiceID, req.Amount, currency, req.Method, proof, req.Reason)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(formatPaymentResponse(c, payment))
}

type refundRequest struct {
	Reason string  `json:"reason" validate:"required,min=3"`
	Amount float64 `json:"amount" validate:"omitempty,gt=0"`
}

func refundPayment(c fiber.Ctx, deps *Deps) error {
	if err := requireIdempotencyKey(c); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "payment:refund", domain.ScopeInstitution, "") {
		return nil
	}
	var req refundRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid refund request")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	payment, err := deps.Payments.RefundAmount(ctx, actorID, c.Params("id"), req.Amount, req.Reason)
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "payment not found")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.Status(fiber.StatusOK).JSON(formatPaymentResponse(c, payment))
}

var attendanceStatusMap = map[string]string{
	"present":   "present",
	"sick":      "sick",
	"excused":   "excused",
	"absent":    "absent",
	"late":      "late",
	"hadir":     "present",
	"sakit":     "sick",
	"izin":      "excused",
	"alpa":      "absent",
	"terlambat": "late",
}

var allowedAttendanceSorts = map[string]bool{
	"":               true,
	"date_desc":      true,
	"date_asc":       true,
	"student_id_asc": true,
}

func listAttendance(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	if !requirePermission(ctx, c, deps, actorID, "attendance:read", domain.ScopeClassroom, "") {
		return nil
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	sortParam := c.Query("sort")
	if !allowedAttendanceSorts[sortParam] {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid sort parameter")
	}
	statusFilter := c.Query("filter_status")
	if statusFilter != "" {
		normalized, ok := attendanceStatusMap[statusFilter]
		if !ok {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid filter_status")
		}
		statusFilter = normalized
	}

	var from, to time.Time
	fromRaw := c.Query("filter_date_from")
	if fromRaw == "" {
		fromRaw = c.Query("from")
	}
	if fromRaw != "" {
		from, err = time.Parse("2006-01-02", fromRaw)
		if err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid filter_date_from")
		}
	}
	toRaw := c.Query("filter_date_to")
	if toRaw == "" {
		toRaw = c.Query("to")
	}
	if toRaw != "" {
		to, err = time.Parse("2006-01-02", toRaw)
		if err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid filter_date_to")
		}
	}
	studentID := c.Query("filter_student_id")
	if studentID == "" {
		studentID = c.Query("student_id")
	}

	records, err := deps.Attendance.List(ctx, studentID, from, to)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "list attendance failed")
	}
	filtered := make([]domain.Attendance, 0, len(records))
	for _, r := range records {
		if statusFilter != "" && r.Status != statusFilter {
			continue
		}
		filtered = append(filtered, r)
	}
	switch sortParam {
	case "date_desc", "":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].AttendanceDate.After(filtered[j].AttendanceDate) })
	case "date_asc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].AttendanceDate.Before(filtered[j].AttendanceDate) })
	case "student_id_asc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].UserID < filtered[j].UserID })
	}

	slice, meta := paginate(filtered, page, pageSize)
	return c.JSON(fiber.Map{
		"data":       slice,
		"meta":       meta,
		"request_id": observability.RequestID(c),
	})
}

type attendanceRequest struct {
	StudentID string `json:"student_id" validate:"required,min=1"`
	Date      string `json:"date" validate:"required"`
	Status    string `json:"status" validate:"required"`
}

func recordAttendance(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "attendance:record", domain.ScopeClassroom, "") {
		return nil
	}
	var req attendanceRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid attendance request")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid date (expected YYYY-MM-DD)")
	}
	status, ok := attendanceStatusMap[req.Status]
	if !ok {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid attendance status")
	}
	record, err := deps.Attendance.Record(ctx, actorID, req.StudentID, date, status)
	if errors.Is(err, domain.ErrConflict) {
		return observability.WriteError(c, fiber.StatusConflict, "CONFLICT", "attendance already recorded")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":         record.ID,
		"student_id": record.UserID,
		"date":       record.AttendanceDate.Format("2006-01-02"),
		"status":     record.Status,
		"request_id": observability.RequestID(c),
	})
}

func getKpiReport(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	if !requirePermission(ctx, c, deps, actorID, "kpi:read", domain.ScopeFoundation, "") {
		return nil
	}
	kpi, err := deps.KPI.Get(ctx)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "KPI computation failed")
	}
	return c.JSON(fiber.Map{
		"attendance":  kpi.Attendance,
		"overdue":     kpi.Overdue,
		"admission":   kpi.Admission,
		"grade_trend": kpi.GradeTrend,
		"request_id":  observability.RequestID(c),
	})
}

type webhookView struct {
	ID         string   `json:"id"`
	URL        string   `json:"url"`
	Events     []string `json:"events"`
	Status     string   `json:"status"`
	KeyVersion int      `json:"key_version"`
	RotatedAt  *string  `json:"rotated_at"`
	CreatedAt  string   `json:"created_at"`
}

func splitEvents(csv string) []string {
	if strings.TrimSpace(csv) == "" {
		return []string{}
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func listWebhooks(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	if !requirePermission(ctx, c, deps, actorID, "webhook:manage", domain.ScopeFoundation, "") {
		return nil
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	subs, err := deps.Webhooks.List(ctx)
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "list webhooks failed")
	}
	views := make([]webhookView, 0, len(subs))
	for _, sub := range subs {
		var rotated *string
		if !sub.RotatedAt.IsZero() {
			formatted := sub.RotatedAt.UTC().Format(time.RFC3339)
			rotated = &formatted
		}
		views = append(views, webhookView{
			ID:         sub.ID,
			URL:        sub.URL,
			Events:     splitEvents(sub.Events),
			Status:     sub.Status,
			KeyVersion: sub.KeyVersion,
			RotatedAt:  rotated,
			CreatedAt:  sub.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	slice, meta := paginate(views, page, pageSize)
	return c.JSON(fiber.Map{
		"data":       slice,
		"meta":       meta,
		"request_id": observability.RequestID(c),
	})
}

type webhookCreateRequest struct {
	URL    string   `json:"url" validate:"required"`
	Events []string `json:"events" validate:"required,min=1,dive,required"`
}

func createWebhook(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "webhook:manage", domain.ScopeFoundation, "") {
		return nil
	}
	var req webhookCreateRequest
	if err := c.Bind().Body(&req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "invalid webhook request")
	}
	if err := validateDTO(req); err != nil {
		return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}
	if err := security.ValidateWebhookURL(req.URL); err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	created, err := deps.Webhooks.Register(ctx, actorID, req.URL, req.Events)
	if errors.Is(err, application.ErrWebhookNotConfigured) {
		return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "webhook signing is not configured")
	}
	if errors.Is(err, security.ErrInvalidWebhookURL) {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"id":          created.Subscription.ID,
		"url":         created.Subscription.URL,
		"events":      splitEvents(created.Subscription.Events),
		"secret":      created.Secret,
		"key_version": created.Subscription.KeyVersion,
		"status":      created.Subscription.Status,
		"request_id":  observability.RequestID(c),
	})
}

func deleteWebhook(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "webhook:manage", domain.ScopeFoundation, "") {
		return nil
	}
	sub, err := deps.Webhooks.Delete(ctx, actorID, c.Params("id"))
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "subscription not found")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusInternalServerError, "INTERNAL", "delete webhook failed")
	}
	return c.JSON(fiber.Map{
		"id":         sub.ID,
		"status":     sub.Status,
		"request_id": observability.RequestID(c),
	})
}

func rotateWebhook(c fiber.Ctx, deps *Deps) error {
	ctx, err := tenantContext(c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "tenant not found")
	}
	actorID, err := bearerActor(ctx, c, deps)
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
	}
	ctx = domain.WithActor(ctx, actorID)
	if !requirePermission(ctx, c, deps, actorID, "webhook:manage", domain.ScopeFoundation, "") {
		return nil
	}
	created, err := deps.Webhooks.Rotate(ctx, actorID, c.Params("id"))
	if errors.Is(err, domain.ErrNotFound) {
		return observability.WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "subscription not found")
	}
	if errors.Is(err, application.ErrWebhookNotConfigured) {
		return observability.WriteError(c, fiber.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "webhook signing is not configured")
	}
	if err != nil {
		return observability.WriteError(c, fiber.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", err.Error())
	}
	graceUntil := created.Subscription.RotatedAt.Add(domain.WebhookRotationGrace)
	return c.JSON(fiber.Map{
		"id":          created.Subscription.ID,
		"url":         created.Subscription.URL,
		"events":      splitEvents(created.Subscription.Events),
		"secret":      created.Secret,
		"key_version": created.Subscription.KeyVersion,
		"rotated_at":  created.Subscription.RotatedAt.UTC().Format(time.RFC3339),
		"grace_until": graceUntil.UTC().Format(time.RFC3339),
		"request_id":  observability.RequestID(c),
	})
}
