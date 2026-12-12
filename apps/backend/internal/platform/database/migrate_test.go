package database

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func openTemp(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "app.db")
}

func TestMigrateRunsEachVersionOncePerModule(t *testing.T) {
	path := openTemp(t)
	db, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	migrations := []Migration{
		{Version: 1, Name: "create", Statements: []string{`CREATE TABLE things (id TEXT PRIMARY KEY)`}},
		{Version: 2, Name: "seed", Apply: func(executor Executor) error {
			calls++
			_, err := executor.Exec(`INSERT INTO things (id) VALUES ('a')`)
			return err
		}},
	}
	if err := Migrate(db, "things", migrations); err != nil {
		t.Fatal(err)
	}
	// Another module in the same file keeps its own version line.
	if err := Migrate(db, "others", []Migration{{Version: 1, Name: "create", Statements: []string{`CREATE TABLE others (id TEXT)`}}}); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	reopened, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := Migrate(reopened, "things", migrations); err != nil {
		t.Fatalf("second run must be a no-op: %v", err)
	}
	var count int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM things`).Scan(&count); err != nil || count != 1 || calls != 1 {
		t.Fatalf("count=%d calls=%d err=%v", count, calls, err)
	}

	migrations = append(migrations, Migration{Version: 3, Name: "column", Statements: []string{`ALTER TABLE things ADD COLUMN label TEXT NOT NULL DEFAULT ''`}})
	if err := Migrate(reopened, "things", migrations); err != nil {
		t.Fatal(err)
	}
	if present, err := hasColumn(reopened, "things", "label"); err != nil || !present {
		t.Fatalf("version 3 not applied: %v %v", present, err)
	}
}

func TestMigrateRollsBackAFailedVersion(t *testing.T) {
	db, err := OpenSQLite(openTemp(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	failing := []Migration{
		{Version: 1, Name: "create", Statements: []string{`CREATE TABLE things (id TEXT)`}},
		{Version: 2, Name: "broken", Statements: []string{`CREATE TABLE half (id TEXT)`}, Apply: func(Executor) error {
			return errors.New("boom")
		}},
	}
	if err := Migrate(db, "things", failing); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected failure, got %v", err)
	}
	if present, _ := hasColumn(db, "half", "id"); present {
		t.Fatal("failed migration left its table behind")
	}
	var version int
	_ = db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE module = 'things'`).Scan(&version)
	if version != 1 {
		t.Fatalf("version=%d, want 1", version)
	}
}

func TestMigrateRejectsBadVersionsAndNewerDatabases(t *testing.T) {
	db, err := OpenSQLite(openTemp(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Migrate(db, "things", []Migration{{Version: 2, Name: "gap"}}); err == nil {
		t.Fatal("expected version gap error")
	}
	two := []Migration{{Version: 1, Name: "a"}, {Version: 2, Name: "b"}}
	if err := Migrate(db, "things", two); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db, "things", two[:1]); err == nil {
		t.Fatal("an older build must refuse a newer database")
	}
}

func TestAddColumnIfMissingIsIdempotent(t *testing.T) {
	db, err := OpenSQLite(openTemp(t))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE things (id TEXT)`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := AddColumnIfMissing(db, "things", "label", "TEXT NOT NULL DEFAULT ''"); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	if present, err := hasColumn(db, "things", "label"); err != nil || !present {
		t.Fatalf("present=%v err=%v", present, err)
	}
}
