package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

// Table as created by builds that predate client_id, schema_migrations and payment_attempts.
const legacyPaymentsTable = `CREATE TABLE payments (
	id TEXT PRIMARY KEY, vendor_id TEXT NOT NULL, bank_account_id TEXT NOT NULL,
	client_name TEXT NOT NULL, client_phone TEXT NOT NULL DEFAULT '', client_email TEXT NOT NULL DEFAULT '',
	concept TEXT NOT NULL, amount_cents INTEGER NOT NULL, due_date TEXT, method TEXT NOT NULL,
	status TEXT NOT NULL, pey_id TEXT NOT NULL, payment_link_url TEXT NOT NULL DEFAULT '',
	codi_qr_string TEXT NOT NULL DEFAULT '', codi_qr_image TEXT NOT NULL DEFAULT '',
	reminder_count INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, settled_at TEXT)`

func TestMigrationsUpgradeLegacyPaymentsToChargesAndAttempts(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "payments.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(legacyPaymentsTable); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payments (id, vendor_id, bank_account_id, client_name, concept, amount_cents, method, status, pey_id, codi_qr_string, created_at)
		VALUES ('old-qr', 'vendor-1', 'bank-1', 'Luis', 'Anticipo', 100, 'CODI_QR', 'PENDING_PAYMENT', 'pey-qr', 'QRDATA', '2026-11-01T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO payments (id, vendor_id, bank_account_id, client_name, concept, amount_cents, due_date, method, status, pey_id, payment_link_url, reminder_count, created_at, settled_at)
		VALUES ('old-link', 'vendor-1', 'bank-1', 'Ana', 'Renta', 5000, '2026-11-30', 'PAYMENT_LINK', 'SETTLED', 'pey-link', 'https://pay.example/x', 2, '2026-11-02T10:00:00Z', '2026-11-03T09:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	repository, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}

	qr, found, err := repository.Find("old-qr")
	if err != nil || !found {
		t.Fatalf("old-qr: %v %v", found, err)
	}
	if qr.Status != definitions.ChargePending || qr.Version != 1 || qr.ClientID != "" || qr.UpdatedAt != "2026-11-01T10:00:00Z" ||
		qr.Attempt.Method != definitions.MethodCodiQR || qr.Attempt.PeyID != "pey-qr" || qr.Attempt.QRString != "QRDATA" ||
		qr.Attempt.BankAccountID != "bank-1" || qr.Attempt.Status != definitions.AttemptActive ||
		qr.Attempt.ExpiresAt != "2026-11-01T10:06:00.000Z" {
		t.Fatalf("old-qr converted: %+v", qr)
	}

	link, found, err := repository.Find("old-link")
	if err != nil || !found {
		t.Fatalf("old-link: %v %v", found, err)
	}
	if link.Status != definitions.ChargePaid || link.PaidCents != 5000 || link.PaidMethod != definitions.PaidCard || link.PaidAt != "2026-11-03T09:00:00Z" ||
		link.ReminderCount != 2 || link.DueDate != "2026-11-30" || link.Attempt.Status != definitions.AttemptPaid ||
		link.Attempt.LinkURL != "https://pay.example/x" || link.Attempt.ExpiresAt != "" {
		t.Fatalf("old-link converted: %+v", link)
	}

	for _, column := range []string{"method", "bank_account_id", "pey_id", "payment_link_url", "codi_qr_string", "codi_qr_image", "settled_at"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('payments') WHERE name = ?`, column).Scan(&count); err != nil || count != 0 {
			t.Fatalf("legacy column %s still on payments (count=%d err=%v)", column, count, err)
		}
	}
	if events, err := repository.EventsByPayment("old-link"); err != nil || len(events) != 2 ||
		events[0].Type != definitions.EventPaymentReceived || events[0].At != "2026-11-03T09:00:00Z" || events[0].Method != definitions.PaidCard ||
		events[1].Type != definitions.EventChargeCreated || events[1].Method != definitions.MethodPaymentLink {
		t.Fatalf("old-link history backfilled: %v %+v", err, events)
	}
	if events, err := repository.EventsByPayment("old-qr"); err != nil || len(events) != 1 || events[0].AmountCents != 100 {
		t.Fatalf("old-qr history backfilled: %v %+v", err, events)
	}
	var version int
	if qr.PaidCents != 0 || qr.Note != "" || len(qr.Tags) != 0 {
		t.Fatalf("old-qr note and balance: %+v", qr)
	}
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations WHERE module = 'payments'`).Scan(&version); err != nil || version != 4 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	if _, err := NewSQLiteRepository(db); err != nil {
		t.Fatalf("reopening must be a no-op: %v", err)
	}
}
