package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"postren/packages/application"
	"postren/packages/domain"
	"postren/packages/infrastructure/security"
	"postren/packages/observability"
)

type tokenFoundationRepo struct{}

func (tokenFoundationRepo) CreateFoundation(context.Context, *domain.Foundation) error { return nil }
func (tokenFoundationRepo) FindFoundationBySubdomain(_ context.Context, subdomain string) (*domain.Foundation, error) {
	if subdomain != "pilot" {
		return nil, domain.ErrNotFound
	}
	return &domain.Foundation{ID: "foundation-1", Subdomain: subdomain}, nil
}
func (tokenFoundationRepo) CreateInstitution(context.Context, *domain.Institution) error { return nil }
func (tokenFoundationRepo) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return nil, nil
}
func (tokenFoundationRepo) CreatePosition(context.Context, *domain.Position) error { return nil }

type tokenAccounts struct {
	byNIY map[string]*domain.LoginAccount
}

func (s *tokenAccounts) FindByNIY(_ context.Context, niy string) (*domain.LoginAccount, error) {
	acc, ok := s.byNIY[niy]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *acc
	return &copy, nil
}
func (s *tokenAccounts) FindByUserID(_ context.Context, userID string) (*domain.LoginAccount, error) {
	for _, acc := range s.byNIY {
		if acc.UserID == userID {
			copy := *acc
			return &copy, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *tokenAccounts) Save(_ context.Context, acc *domain.LoginAccount) error {
	s.byNIY[acc.NIY] = acc
	return nil
}

type tokenSessions struct{ byToken map[string]string }

func (s *tokenSessions) Create(_ context.Context, userID string) (string, error) {
	s.byToken["sess-"+userID] = userID
	return "sess-" + userID, nil
}
func (s *tokenSessions) Get(_ context.Context, token string) (string, error) {
	userID, ok := s.byToken[token]
	if !ok {
		return "", domain.ErrNotFound
	}
	return userID, nil
}

type tokenNotifier struct{}

func (tokenNotifier) SendOTP(context.Context, string, string, string) error { return nil }

type tokenStoreFake struct {
	saved  []*domain.APIToken
	byHash map[string]*domain.APIToken
	byID   map[string]*domain.APIToken
}

func newTokenStoreFake() *tokenStoreFake {
	return &tokenStoreFake{
		byHash: map[string]*domain.APIToken{},
		byID:   map[string]*domain.APIToken{},
	}
}

func (s *tokenStoreFake) Save(_ context.Context, token *domain.APIToken) error {
	copy := *token
	s.saved = append(s.saved, &copy)
	s.byHash[copy.Hash] = &copy
	s.byID[copy.ID] = &copy
	return nil
}
func (s *tokenStoreFake) FindByHash(_ context.Context, hash string) (*domain.APIToken, error) {
	t, ok := s.byHash[hash]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *t
	return &copy, nil
}
func (s *tokenStoreFake) FindByID(_ context.Context, id string) (*domain.APIToken, error) {
	t, ok := s.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *t
	return &copy, nil
}

type fakeAuditStore struct{}

func (fakeAuditStore) Append(context.Context, *domain.AuditEntry) error { return nil }

type fakeWebhookStore struct {
	byID   map[string]*domain.WebhookSubscription
	nonces map[string]bool
}

func (s *fakeWebhookStore) Register(_ context.Context, sub *domain.WebhookSubscription) error {
	copy := *sub
	s.byID[sub.ID] = &copy
	return nil
}
func (s *fakeWebhookStore) FindByID(_ context.Context, id string) (*domain.WebhookSubscription, error) {
	sub, ok := s.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *sub
	return &copy, nil
}
func (s *fakeWebhookStore) List(_ context.Context) ([]domain.WebhookSubscription, error) {
	out := make([]domain.WebhookSubscription, 0, len(s.byID))
	for _, sub := range s.byID {
		out = append(out, *sub)
	}
	return out, nil
}
func (s *fakeWebhookStore) Delete(_ context.Context, id string) error {
	sub, ok := s.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	sub.Status = "revoked"
	return nil
}
func (s *fakeWebhookStore) Rotate(_ context.Context, id string, version int, at time.Time) error {
	sub, ok := s.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	sub.KeyVersion = version
	sub.RotatedAt = at
	return nil
}
func (s *fakeWebhookStore) ClaimNonce(_ context.Context, id, nonce string, _ time.Time) (bool, error) {
	if _, ok := s.byID[id]; !ok {
		return false, domain.ErrNotFound
	}
	key := id + ":" + nonce
	if s.nonces == nil {
		s.nonces = map[string]bool{}
	}
	if s.nonces[key] {
		return false, nil
	}
	s.nonces[key] = true
	return true, nil
}

type fakePPDBStore struct {
	byID map[string]*domain.PPDBApplication
}

func (s *fakePPDBStore) Append(_ context.Context, app *domain.PPDBApplication) error {
	copy := *app
	s.byID[app.ID] = &copy
	return nil
}
func (s *fakePPDBStore) FindByID(_ context.Context, id string) (*domain.PPDBApplication, error) {
	app, ok := s.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *app
	return &copy, nil
}
func (s *fakePPDBStore) Decide(_ context.Context, id, actorID, status, reason string, at time.Time) error {
	app, ok := s.byID[id]
	if !ok {
		return domain.ErrNotFound
	}
	app.Status = status
	app.DecisionBy = actorID
	app.DecisionReason = reason
	app.DecidedAt = at
	return nil
}

type fakeCaptcha struct{}

func (fakeCaptcha) Verify(context.Context, string, string) error { return nil }

type fakeUserRepo struct {
	users []domain.UserView
}

func (r *fakeUserRepo) Create(_ context.Context, u *domain.User) error {
	r.users = append(r.users, domain.UserView{ID: u.ID, NIY: u.NIY, Name: u.Name, BirthPlace: u.BirthPlace, BirthDate: u.BirthDate})
	return nil
}
func (r *fakeUserRepo) CountByFoundation(context.Context) (int, error) { return len(r.users), nil }
func (r *fakeUserRepo) FindByNIKIndex(context.Context, []byte) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *fakeUserRepo) FindByNIY(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *fakeUserRepo) List(context.Context) ([]domain.UserView, error) { return r.users, nil }
func (r *fakeUserRepo) CreateAssignment(context.Context, *domain.Assignment) error {
	return nil
}
func (r *fakeUserRepo) FindActiveAssignment(context.Context, string) (*domain.Assignment, error) {
	return nil, domain.ErrNotFound
}

type fakeConsentRepo struct{}

func (fakeConsentRepo) Append(context.Context, *domain.Consent) error { return nil }
func (fakeConsentRepo) Latest(context.Context, string, string) (*domain.Consent, error) {
	return nil, domain.ErrNotFound
}
func (fakeConsentRepo) ListByUser(context.Context, string) ([]domain.Consent, error) { return nil, nil }
func (fakeConsentRepo) UserView(context.Context, string) (*domain.UserView, error) {
	return nil, domain.ErrNotFound
}
func (fakeConsentRepo) Anonymize(context.Context, string) error { return nil }

type fakeProtector struct{}

func (fakeProtector) Protect(p string) ([]byte, []byte, error) { return []byte(p), []byte(p), nil }

func tokenTestApp() (*fiber.App, *tokenStoreFake) {
	hash, _ := application.HashPassword("secretpassword")
	accounts := &tokenAccounts{byNIY: map[string]*domain.LoginAccount{
		"123456": {
			Account: domain.Account{ID: "acc-1", UserID: "user-1", PasswordHash: hash},
			NIY:     "123456", Email: "user@pilot.postren.example",
		},
	}}
	sessions := &tokenSessions{byToken: map[string]string{"sess-1": "user-1"}}
	store := newTokenStoreFake()
	auditSvc := application.NewAuditService(fakeAuditStore{}, time.Now)
	signer, _ := security.NewTenantWebhookSigner("test-master-secret-0123456789")
	userSvc := application.NewUserService(&fakeUserRepo{}, fakeProtector{}, time.Now)
	consentSvc := application.NewConsentService(fakeConsentRepo{}, auditSvc, time.Now)

	publicLookup := func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	deps := &Deps{
		Organizations: application.NewOrganizationService(tokenFoundationRepo{}),
		Users:         userSvc,
		Auth:          application.NewAuthService(accounts, sessions, tokenNotifier{}, time.Now),
		Tokens:        application.NewTokenService(store, time.Now),
		Sessions:      sessions,
		Webhooks: application.NewWebhookService(
			&fakeWebhookStore{byID: map[string]*domain.WebhookSubscription{}}, auditSvc, signer, "", time.Now,
			application.WithWebhookDNSLookup(publicLookup),
		),
		PPDB: application.NewPPDBService(&fakePPDBStore{byID: map[string]*domain.PPDBApplication{}}, userSvc, consentSvc, fakeCaptcha{}, auditSvc, time.Now),
	}
	app := fiber.New()
	app.Use(observability.Middleware())
	Register(app, deps)
	return app, store
}

func doAPI(app *fiber.App, method, path, body string, headers map[string]string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "pilot.postren.example"
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestIssueAndRevokeApiToken(t *testing.T) {
	app, store := tokenTestApp()
	status, body := doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"123456","password":"secretpassword"}`, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	rawToken, _ := body["token"].(string)
	tokenID, _ := body["id"].(string)
	if rawToken == "" || tokenID == "" || body["expires_in"] != float64(3600) || body["request_id"] == "" {
		t.Fatalf("unexpected body: %v", body)
	}
	if len(store.saved) != 1 || store.saved[0].FoundationID != "foundation-1" || store.saved[0].UserID != "user-1" {
		t.Fatalf("unexpected stored token: %+v", store.saved)
	}

	// Wrong password -> 401
	status, _ = doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"123456","password":"wrongpassword"}`, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d, want 401", status)
	}

	// session_exchange is strictly forbidden on /api/v1 (Q8)
	status, _ = doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"session_exchange","session_token":"sess-1"}`, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("session_exchange status = %d, want 400", status)
	}

	// DELETE /api/v1/auth/tokens/{id} revokes token
	status, revBody := doAPI(app, http.MethodDelete, "/api/v1/auth/tokens/"+tokenID, "", map[string]string{
		fiber.HeaderAuthorization: "Bearer " + rawToken,
	})
	if status != http.StatusOK || revBody["id"] != tokenID || revBody["revoked_at"] == "" || revBody["request_id"] == "" {
		t.Fatalf("revoke status=%d body=%v", status, revBody)
	}
}

func TestWebhookLifecycleAndAntiSSRF(t *testing.T) {
	app, _ := tokenTestApp()
	_, tok := doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"123456","password":"secretpassword"}`, nil)
	auth := map[string]string{fiber.HeaderAuthorization: "Bearer " + tok["token"].(string)}

	// SSRF target rejected with 422
	status, _ := doAPI(app, http.MethodPost, "/api/v1/webhooks", `{"url":"https://169.254.169.254/latest/meta-data/","events":["payment.recorded"]}`, auth)
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("SSRF webhook status = %d, want 422", status)
	}

	// Valid public HTTPS webhook created
	status, created := doAPI(app, http.MethodPost, "/api/v1/webhooks", `{"url":"https://hooks.example.com/postren","events":["payment.recorded"]}`, auth)
	if status != http.StatusCreated || created["id"] == "" || created["secret"] == "" || created["key_version"] != float64(1) || created["request_id"] == "" {
		t.Fatalf("create webhook status=%d body=%v", status, created)
	}
	whID := created["id"].(string)

	// List webhooks returns standard list envelope
	status, listBody := doAPI(app, http.MethodGet, "/api/v1/webhooks", "", auth)
	if status != http.StatusOK || listBody["request_id"] == "" {
		t.Fatalf("list webhooks status=%d body=%v", status, listBody)
	}
	meta, _ := listBody["meta"].(map[string]any)
	if meta["total"] != float64(1) || meta["page"] != float64(1) {
		t.Fatalf("unexpected webhook list meta: %v", meta)
	}

	// Rotate webhook
	status, rot := doAPI(app, http.MethodPost, "/api/v1/webhooks/"+whID+"/rotate", `{}`, auth)
	if status != http.StatusOK || rot["key_version"] != float64(2) || rot["grace_until"] == "" || rot["request_id"] == "" {
		t.Fatalf("rotate webhook status=%d body=%v", status, rot)
	}

	// Delete webhook
	status, del := doAPI(app, http.MethodDelete, "/api/v1/webhooks/"+whID, "", auth)
	if status != http.StatusOK || del["status"] != "revoked" || del["request_id"] == "" {
		t.Fatalf("delete webhook status=%d body=%v", status, del)
	}
}

func TestPPDBConsentAndLinkTokenVerification(t *testing.T) {
	app, _ := tokenTestApp()

	// Declined consent -> 403 FORBIDDEN
	declinedBody := `{"name":"Anak Satu","nik":"3201012345678901","place_of_birth":"Bandung","date_of_birth":"2015-03-12","guardian_name":"Wali","guardian_email":"wali@example.com","institution_id":"inst-1","captcha_token":"tok","consent":"declined"}`
	status, _ := doAPI(app, http.MethodPost, "/api/v1/ppdb/applications", declinedBody, nil)
	if status != http.StatusForbidden {
		t.Fatalf("declined consent status = %d, want 403", status)
	}

	// Granted consent -> 201 with link_token
	grantedBody := `{"name":"Anak Satu","nik":"3201012345678901","place_of_birth":"Bandung","date_of_birth":"2015-03-12","guardian_name":"Wali","guardian_email":"wali@example.com","institution_id":"inst-1","captcha_token":"tok","consent":"granted"}`
	status, created := doAPI(app, http.MethodPost, "/api/v1/ppdb/applications", grantedBody, nil)
	if status != http.StatusCreated || created["id"] == "" || created["link_token"] == "" || created["request_id"] == "" {
		t.Fatalf("create ppdb status=%d body=%v", status, created)
	}
	appID := created["id"].(string)
	linkToken := created["link_token"].(string)

	// Missing X-Link-Token -> 401
	status, _ = doAPI(app, http.MethodGet, "/api/v1/ppdb/applications/"+appID+"?birth_date=2015-03-12", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("missing X-Link-Token status = %d, want 401", status)
	}

	// Wrong birth_date -> 403
	status, _ = doAPI(app, http.MethodGet, "/api/v1/ppdb/applications/"+appID+"?birth_date=2016-01-01", "", map[string]string{
		"X-Link-Token": linkToken,
	})
	if status != http.StatusForbidden {
		t.Fatalf("wrong birth_date status = %d, want 403", status)
	}

	// Valid X-Link-Token + matching birth_date -> 200
	status, found := doAPI(app, http.MethodGet, "/api/v1/ppdb/applications/"+appID+"?birth_date=2015-03-12", "", map[string]string{
		"X-Link-Token": linkToken,
	})
	if status != http.StatusOK || found["id"] != appID || found["status"] != "submitted" || found["request_id"] == "" {
		t.Fatalf("valid get ppdb status=%d body=%v", status, found)
	}
}

type capturingAuditStore struct {
	entries []*domain.AuditEntry
}

func (s *capturingAuditStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	copy := *entry
	s.entries = append(s.entries, &copy)
	return nil
}

func TestApiTokenAuditHooks(t *testing.T) {
	hash, _ := application.HashPassword("secretpassword")
	accounts := &tokenAccounts{byNIY: map[string]*domain.LoginAccount{
		"123456": {
			Account: domain.Account{ID: "acc-1", UserID: "user-1", PasswordHash: hash},
			NIY:     "123456", Email: "user1@pilot.postren.example",
		},
		"654321": {
			Account: domain.Account{ID: "acc-2", UserID: "user-2", PasswordHash: hash},
			NIY:     "654321", Email: "user2@pilot.postren.example",
		},
	}}
	sessions := &tokenSessions{byToken: map[string]string{}}
	store := newTokenStoreFake()
	auditStore := &capturingAuditStore{}
	auditSvc := application.NewAuditService(auditStore, time.Now)

	deps := &Deps{
		Organizations: application.NewOrganizationService(tokenFoundationRepo{}),
		Auth:          application.NewAuthService(accounts, sessions, tokenNotifier{}, time.Now),
		Tokens:        application.NewTokenService(store, time.Now).WithAudit(auditSvc),
		Sessions:      sessions,
		Audit:         auditSvc,
	}
	app := fiber.New()
	app.Use(observability.Middleware())
	Register(app, deps)

	// Issue token for user-1
	status, body1 := doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"123456","password":"secretpassword"}`, nil)
	if status != http.StatusOK {
		t.Fatalf("issue user-1 status = %d, body = %v", status, body1)
	}
	raw1, _ := body1["token"].(string)
	tokenID1, _ := body1["id"].(string)

	// Issue token for user-2 so user-2 can revoke user-1's token via Bearer auth
	status, body2 := doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"654321","password":"secretpassword"}`, nil)
	if status != http.StatusOK {
		t.Fatalf("issue user-2 status = %d, body = %v", status, body2)
	}
	raw2, _ := body2["token"].(string)

	// Revoke user-1's token while authenticated as user-2
	status, revBody := doAPI(app, http.MethodDelete, "/api/v1/auth/tokens/"+tokenID1, "", map[string]string{
		fiber.HeaderAuthorization: "Bearer " + raw2,
	})
	if status != http.StatusOK {
		t.Fatalf("revoke status = %d, body = %v", status, revBody)
	}

	if len(auditStore.entries) != 3 {
		t.Fatalf("audit entries = %d, want 3", len(auditStore.entries))
	}

	tests := []struct {
		name         string
		entry        *domain.AuditEntry
		wantAction   string
		wantActorID  string
		wantEntityID string
		secretToken  string
		secretHash   string
	}{
		{
			name:         "issue user-1 token records authenticated actor without secret",
			entry:        auditStore.entries[0],
			wantAction:   "api_token.issue",
			wantActorID:  "user-1",
			wantEntityID: tokenID1,
			secretToken:  raw1,
			secretHash:   store.byID[tokenID1].Hash,
		},
		{
			name:         "revoke token records bearer actor from context without secret",
			entry:        auditStore.entries[2],
			wantAction:   "api_token.revoke",
			wantActorID:  "user-2",
			wantEntityID: tokenID1,
			secretToken:  raw1,
			secretHash:   store.byID[tokenID1].Hash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.entry.FoundationID != "foundation-1" {
				t.Errorf("foundation_id = %q, want %q", tt.entry.FoundationID, "foundation-1")
			}
			if tt.entry.Action != tt.wantAction {
				t.Errorf("action = %q, want %q", tt.entry.Action, tt.wantAction)
			}
			if tt.entry.Entity != "api_token" {
				t.Errorf("entity = %q, want %q", tt.entry.Entity, "api_token")
			}
			if tt.entry.EntityID != tt.wantEntityID {
				t.Errorf("entity_id = %q, want %q", tt.entry.EntityID, tt.wantEntityID)
			}
			if tt.entry.ActorID != tt.wantActorID {
				t.Errorf("actor_id = %q, want %q", tt.entry.ActorID, tt.wantActorID)
			}
			after := string(tt.entry.After)
			if tt.secretToken != "" && strings.Contains(after, tt.secretToken) {
				t.Errorf("audit After leaked raw token")
			}
			if tt.secretHash != "" && strings.Contains(after, tt.secretHash) {
				t.Errorf("audit After leaked token hash")
			}
		})
	}
}
