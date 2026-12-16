package app

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"testing"
	"time"

	"contractors-platform/backend/internal/modules/accounts"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	accinfra "contractors-platform/backend/internal/modules/accounts/infrastructure"
	clientsinfra "contractors-platform/backend/internal/modules/clients/infrastructure"
	groupsinfra "contractors-platform/backend/internal/modules/groups/infrastructure"
	"contractors-platform/backend/internal/modules/onboarding/infrastructure"
	"contractors-platform/backend/internal/modules/payments/definitions"
	paymentsdomain "contractors-platform/backend/internal/modules/payments/domain"
	paymentsinfra "contractors-platform/backend/internal/modules/payments/infrastructure"
	"contractors-platform/backend/internal/platform/database"
)

// TestLibSQLChargeSurvivesRestart boots every module on one libSQL database, the same
// path DATABASE_URL uses in production, and checks a signed settlement is still there
// after the connection is closed and opened again.
func TestLibSQLChargeSurvivesRestart(t *testing.T) {
	raw := os.Getenv("LIBSQL_TEST_URL")
	if raw == "" {
		t.Skip("LIBSQL_TEST_URL is not set")
	}
	open := func() *sql.DB {
		t.Helper()
		db, err := database.OpenLibSQL(raw)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	db := open()
	if _, err := infrastructure.NewSQLiteRepository(db); err != nil {
		t.Fatal(err)
	}
	if _, err := accinfra.NewSQLiteRepository(db); err != nil {
		t.Fatal(err)
	}
	if _, err := clientsinfra.NewSQLiteRepository(db); err != nil {
		t.Fatal(err)
	}
	if _, err := groupsinfra.NewSQLiteRepository(db); err != nil {
		t.Fatal(err)
	}
	paymentsRepo, err := paymentsinfra.NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	modules := map[string]bool{}
	rows, err := db.Query(`SELECT DISTINCT module FROM schema_migrations`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var module string
		if err := rows.Scan(&module); err != nil {
			t.Fatal(err)
		}
		modules[module] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	for _, module := range []string{"clients", "groups", "onboarding", "payments"} {
		if !modules[module] {
			t.Fatalf("missing migration module %s in %v", module, modules)
		}
	}
	var accountTables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'accounts'`).Scan(&accountTables); err != nil || accountTables != 1 {
		t.Fatalf("accounts table: %d %v", accountTables, err)
	}

	attempt := paymentsdomain.NewAttempt("pay-libsql", definitions.MethodCodiQR, "bank-1", time.Unix(1790724818, 0).UTC())
	saved, err := paymentsRepo.Create(paymentsdomain.Payment{
		ID: "pay-libsql", VendorID: "vendor-libsql", ClientName: "Luis López", Concept: "Prueba",
		AmountCents: 1, Status: definitions.ChargePending, Version: definitions.FirstVersion,
		Attempt: paymentsdomain.AttachResult(attempt, paymentsdomain.Result{PeyID: "01LIBSQL", QR: "QRDATA"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = open()
	paymentsRepo, err = paymentsinfra.NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	reopened, found, err := paymentsRepo.Find(saved.ID)
	if err != nil || !found || reopened.Status != definitions.ChargePending {
		t.Fatalf("after restart: found=%v err=%v %+v", found, err, reopened)
	}
	settled, matched, duplicate, err := paymentsRepo.AcceptSettlement("wh-libsql", "01LIBSQL", "", time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil || !matched || duplicate || settled.Status != definitions.ChargePaid || settled.PaidCents != 1 {
		t.Fatalf("settle: matched=%v duplicate=%v err=%v %+v", matched, duplicate, err, settled)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = open()
	defer db.Close()
	paymentsRepo, err = paymentsinfra.NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	final, found, err := paymentsRepo.Find(saved.ID)
	events, eventErr := paymentsRepo.EventsByPayment(saved.ID)
	if err != nil || eventErr != nil || !found || final.Status != definitions.ChargePaid {
		t.Fatalf("settled after restart: found=%v err=%v %v %+v events=%+v", found, err, eventErr, final, events)
	}
	paid := false
	for _, event := range events {
		if event.Type == definitions.EventPaymentReceived {
			paid = true
		}
	}
	if !paid {
		t.Fatalf("missing payment_received: %+v", events)
	}

	handler, err := NewWith(Dependencies{
		Onboardings: infrastructure.NewMemoryRepository(),
		Accounts:    accinfra.NewMemoryRepository(),
		Banks:       infrastructure.NewUnavailablePey(),
		Hasher:      accounts.NewPBKDF2Hasher(1_000),
		Mailer:      accounts.NewLogMailer(),
		Policy:      accdomain.StrictPolicy(),
		Clock:       time.Now,
		Ready:       func(ctx context.Context) error { return db.PingContext(ctx) },
	})
	if err != nil {
		t.Fatal(err)
	}
	response := doJSON(handler, http.MethodGet, "/api/health", nil, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("health through libsql: %d %s", response.Code, response.Body)
	}
}
