package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"postren/packages/domain"
)

type recordingRow struct {
	val string
	err error
}

func (r recordingRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) > 0 {
		if ptr, ok := dest[0].(*string); ok {
			*ptr = r.val
		}
	}
	return nil
}

type recordingTx struct {
	pgx.Tx
	execs     []recordedQuery
	queryRows []recordedQuery
	rowResult recordingRow
}

type recordedQuery struct {
	sql  string
	args []any
}

func (t *recordingTx) Commit(context.Context) error   { return nil }
func (t *recordingTx) Rollback(context.Context) error { return nil }
func (t *recordingTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	t.execs = append(t.execs, recordedQuery{sql: sql, args: args})
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}
func (t *recordingTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	t.queryRows = append(t.queryRows, recordedQuery{sql: sql, args: args})
	return t.rowResult
}

type recordingBeginner struct {
	tx *recordingTx
}

func (b recordingBeginner) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return b.tx, nil
}

func TestSessionRepositoryHashesTokenWithSHA256(t *testing.T) {
	tx := &recordingTx{rowResult: recordingRow{val: "user-123"}}
	repo := &SessionRepository{manager: &Manager{beginner: recordingBeginner{tx: tx}}}
	ctx := domain.WithTenant(context.Background(), "foundation-1")

	rawToken, err := repo.Create(ctx, "user-123")
	if err != nil {
		t.Fatal(err)
	}
	if rawToken == "" {
		t.Fatal("expected non-empty raw session token")
	}
	wantHash := HashSessionToken(rawToken)
	if len(wantHash) != 64 || wantHash == rawToken {
		t.Fatalf("unexpected hash: %q", wantHash)
	}

	var storedToken string
	for _, q := range tx.execs {
		if strings.Contains(q.sql, "INSERT INTO session") {
			storedToken, _ = q.args[2].(string)
		}
	}
	if storedToken != wantHash {
		t.Fatalf("stored session.token = %q, want SHA-256 hex %q (must never store plaintext %q)", storedToken, wantHash, rawToken)
	}

	userID, err := repo.Get(ctx, rawToken)
	if err != nil {
		t.Fatal(err)
	}
	if userID != "user-123" {
		t.Fatalf("userID = %q, want user-123", userID)
	}
	if len(tx.queryRows) != 1 || tx.queryRows[0].args[0] != wantHash {
		t.Fatalf("Get queried with %v, want SHA-256 hash %q", tx.queryRows, wantHash)
	}
}
