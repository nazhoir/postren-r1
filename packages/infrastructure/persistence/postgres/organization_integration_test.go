package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docker/docker/client"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

// One Postgres container per package (PL-041/Q9), shared by tests with TRUNCATE
// between cases. The app connects as a non-superuser so RLS is effective.
var (
	testPool   *pgxpool.Pool
	testAppDSN string
	testSvc    *application.OrganizationService
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err == nil {
		_, err = dockerClient.Ping(ctx)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "SKIP integration tests: Docker unavailable")
		os.Exit(0)
	}
	_ = dockerClient.Close()
	container, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("postren"), postgres.WithUsername("postren"), postgres.WithPassword("postren"),
		postgres.BasicWaitStrategies())
	if err != nil {
		fmt.Fprintf(os.Stderr, "SKIP integration tests, Docker unavailable: %v\n", err)
		os.Exit(0)
	}
	terminate := func() { _ = container.Terminate(context.Background()) }

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dsn = strings.Replace(dsn, "@localhost:", "@127.0.0.1:", 1)
	migrations, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(migrations) == 0 {
		fmt.Fprintf(os.Stderr, "no migrations found: %v\n", err)
		os.Exit(1)
	}
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := admin.Exec(ctx, "select 1"); err != nil {
		fmt.Fprintf(os.Stderr, "database not ready: %v\n", err)
		os.Exit(1)
	}
	for _, path := range migrations {
		migration, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for i, statement := range splitStatements(string(migration)) {
			if _, err := admin.Exec(ctx, statement); err != nil {
				fmt.Fprintf(os.Stderr, "apply %s statement %d: %v\n", filepath.Base(path), i, err)
				os.Exit(1)
			}
		}
	}
	bootstrap := `CREATE ROLE postren_app LOGIN PASSWORD 'app';
GRANT USAGE ON SCHEMA public TO postren_app;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON ALL TABLES IN SCHEMA public TO postren_app;`
	if _, err := admin.Exec(ctx, bootstrap); err != nil {
		fmt.Fprintf(os.Stderr, "create app role: %v\n", err)
		os.Exit(1)
	}
	admin.Close()

	appDSN := strings.Replace(dsn, "postren:postren@", "postren_app:app@", 1)
	testAppDSN = appDSN
	testPool, err = pgxpool.New(ctx, appDSN)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testSvc = application.NewOrganizationService(pgrepo.NewOrganizationRepository(testPool))
	code := m.Run()
	testPool.Close()
	terminate()
	os.Exit(code)
}

// splitStatements separates top-level statements while keeping DO bodies
// wrapped in $$ intact.
func splitStatements(sql string) []string {
	var out []string
	var buf strings.Builder
	inDollar, inComment := false, false
	for i := 0; i < len(sql); i++ {
		if inComment {
			buf.WriteByte(sql[i])
			if sql[i] == '\n' {
				inComment = false
			}
			continue
		}
		if strings.HasPrefix(sql[i:], "--") {
			inComment = true
			buf.WriteString("--")
			i++
			continue
		}
		if strings.HasPrefix(sql[i:], "$$") {
			inDollar = !inDollar
			buf.WriteString("$$")
			i++
			continue
		}
		buf.WriteByte(sql[i])
		if sql[i] == ';' && !inDollar {
			if statement := strings.TrimSpace(buf.String()); statement != "" {
				out = append(out, statement)
			}
			buf.Reset()
		}
	}
	if statement := strings.TrimSpace(buf.String()); statement != "" {
		out = append(out, statement)
	}
	return out
}

func resetDB(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	_, err := testPool.Exec(ctx, `TRUNCATE position_permission, idempotency_key, guardian_student, classroom_enrollment, student_major_enrollment, auth_challenge, webhook_subscription, grade, ppdb_application, attendance, invoice, payment_ledger, institution, position, assignment, consent, account, session, verification, audit_log, api_token, outbox_event, major, subject, classroom, academic_year, "user", foundation CASCADE`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestInstitutionTenantIsolation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()

	a, err := testSvc.CreateFoundation(ctx, "Yayasan A", "yayasan-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := testSvc.CreateFoundation(ctx, "Yayasan B", "yayasan-b")
	if err != nil {
		t.Fatal(err)
	}

	ctxA := domain.WithTenant(ctx, a.ID)
	ctxB := domain.WithTenant(ctx, b.ID)
	if _, err := testSvc.CreateInstitution(ctxA, a.ID, "SD A", "school", "SD"); err != nil {
		t.Fatal(err)
	}
	if _, err := testSvc.CreateInstitution(ctxB, b.ID, "SMP B", "school", "SMP"); err != nil {
		t.Fatal(err)
	}

	listA, err := testSvc.ListInstitutions(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	if len(listA) != 1 || listA[0].Name != "SD A" {
		t.Fatalf("tenant A sees %+v", listA)
	}
	listB, err := testSvc.ListInstitutions(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(listB) != 1 || listB[0].Name != "SMP B" {
		t.Fatalf("tenant B sees %+v", listB)
	}
	if _, err := testSvc.ListInstitutions(ctx); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("no tenant context: got %v", err)
	}
}

func TestListPositionsTenantIsolation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	a, err := testSvc.CreateFoundation(ctx, "Yayasan Jabatan A", "jabatan-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := testSvc.CreateFoundation(ctx, "Yayasan Jabatan B", "jabatan-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithTenant(ctx, a.ID)
	ctxB := domain.WithTenant(ctx, b.ID)
	if _, err := testSvc.CreateFoundationPosition(ctxA, a.ID, "Kepala"); err != nil {
		t.Fatal(err)
	}
	if _, err := testSvc.CreateFoundationPosition(ctxB, b.ID, "Guru"); err != nil {
		t.Fatal(err)
	}

	positionsA, err := testSvc.ListPositions(ctxA)
	if err != nil || len(positionsA) != 1 || positionsA[0].Name != "Kepala" {
		t.Fatalf("positions A = %+v err = %v", positionsA, err)
	}
	positionsB, err := testSvc.ListPositions(ctxB)
	if err != nil || len(positionsB) != 1 || positionsB[0].Name != "Guru" {
		t.Fatalf("positions B = %+v err = %v", positionsB, err)
	}
	if _, err := testSvc.ListPositions(ctx); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("no tenant context: got %v", err)
	}
}

func TestFoundationDuplicateSubdomain(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	if _, err := testSvc.CreateFoundation(ctx, "Yayasan A", "pilot"); err != nil {
		t.Fatal(err)
	}
	if _, err := testSvc.CreateFoundation(ctx, "Yayasan Duplikat", "pilot"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate subdomain: got %v", err)
	}
}

func TestFindFoundationByID(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	created, err := testSvc.CreateFoundation(ctx, "Yayasan ByID", "by-id")
	if err != nil {
		t.Fatal(err)
	}
	got, err := testSvc.ResolveFoundationByID(ctx, created.ID)
	if err != nil || got.ID != created.ID || got.Subdomain != "by-id" {
		t.Fatalf("ResolveFoundationByID = %+v err=%v", got, err)
	}
	if _, err := testSvc.ResolveFoundationByID(ctx, "01a22499-0000-7000-8000-000000000000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown ID err = %v, want ErrNotFound", err)
	}
}
