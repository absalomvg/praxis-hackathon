package infrastructure

import (
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestBaselineMigrationUpgradesATableFromBeforeMigrations(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "payments.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Table as created by builds that predate client_id and schema_migrations.
	if _, err := db.Exec(`CREATE TABLE payments (
		id TEXT PRIMARY KEY, vendor_id TEXT NOT NULL, bank_account_id TEXT NOT NULL,
		client_name TEXT NOT NULL, client_phone TEXT NOT NULL DEFAULT '', client_email TEXT NOT NULL DEFAULT '',
		concept TEXT NOT NULL, amount_cents INTEGER NOT NULL, due_date TEXT, method TEXT NOT NULL,
		status TEXT NOT NULL, pey_id TEXT NOT NULL, payment_link_url TEXT NOT NULL DEFAULT '',
		codi_qr_string TEXT NOT NULL DEFAULT '', codi_qr_image TEXT NOT NULL DEFAULT '',
		reminder_count INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, settled_at TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payments (id, vendor_id, bank_account_id, client_name, concept, amount_cents, method, status, pey_id, created_at)
		VALUES ('old-1', 'vendor-1', 'bank-1', 'Luis', 'Anticipo', 100, 'CODI_QR', 'PENDING_PAYMENT', 'pey-1', '2026-11-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	repository, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	payment, found, err := repository.Find("old-1")
	if err != nil || !found || payment.ClientID != "" || payment.ClientName != "Luis" {
		t.Fatalf("old row after upgrade: found=%v err=%v %+v", found, err, payment)
	}
	var version int
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations WHERE module = 'payments'`).Scan(&version); err != nil || version != 1 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	if _, err := NewSQLiteRepository(db); err != nil {
		t.Fatalf("reopening must be a no-op: %v", err)
	}
}
