package infrastructure

import (
	onboardinginfra "contractors-platform/backend/internal/modules/onboarding/infrastructure"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestVendorPortReadsOnboardingRowsAndPaymentReopens(t *testing.T) {
	dir := t.TempDir()
	vendors, err := database.OpenSQLite(filepath.Join(dir, "vendors.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer vendors.Close()
	if _, err := onboardinginfra.NewSQLiteRepository(vendors); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"vendor-1", "vendor-no-bank"} {
		if _, err := vendors.Exec(`INSERT INTO vendors (id, name, profession) VALUES (?, ?, ?)`, id, "Ana", "Electricista"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := vendors.Exec(`INSERT INTO bank_accounts (vendor_id, clabe, codi_status, bank_account_id) VALUES (?, ?, ?, ?)`,
		"vendor-1", "002010077777777771", "ACTIVE", "bank-vendor-1"); err != nil {
		t.Fatal(err)
	}

	source := NewSQLiteVendors(vendors)
	account, found, err := source.Account("vendor-1")
	if err != nil || !found || account.BankAccountID != "bank-vendor-1" || account.CodiStatus != "ACTIVE" {
		t.Fatalf("account: found=%v err=%v %+v", found, err, account)
	}
	if _, found, err := source.Account("missing"); err != nil || found {
		t.Fatalf("missing vendor: found=%v err=%v", found, err)
	}
	if account, found, err := source.Account("vendor-no-bank"); err != nil || !found || account.BankAccountID != "" || domain.AccountReady(account) {
		t.Fatalf("vendor without bank row must be found but not ready: found=%v err=%v %+v", found, err, account)
	}

	paymentsPath := filepath.Join(dir, "payments.db")
	paymentsDB, err := database.OpenSQLite(paymentsPath)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := NewSQLiteRepository(paymentsDB)
	if err != nil {
		t.Fatal(err)
	}
	payment := pendingCharge("pay-1", "vendor-1", definitions.MethodPaymentLink, "pey-1")
	payment.Attempt.BankAccountID = account.BankAccountID
	if _, err := repository.Create(payment); err != nil {
		t.Fatal(err)
	}
	if found, ok, err := repository.Find("pay-1"); err != nil || !ok || found.VendorID != "vendor-1" || found.Attempt.LinkURL != payment.Attempt.LinkURL {
		t.Fatalf("find: ok=%v err=%v %+v", ok, err, found)
	}
	if _, ok, err := repository.Find("missing"); err != nil || ok {
		t.Fatalf("find missing: ok=%v err=%v", ok, err)
	}
	if err := paymentsDB.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := database.OpenSQLite(paymentsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	again, err := NewSQLiteRepository(reopened)
	if err != nil {
		t.Fatal(err)
	}
	stored, ok, err := again.Find("pay-1")
	if err != nil || !ok {
		t.Fatalf("reopened find: %v %v", ok, err)
	}
	if stored.DueDate != "2026-12-01" || stored.Attempt.BankAccountID != "bank-vendor-1" || stored.ClientID != "client-1" ||
		stored.AmountCents != 15000 || stored.CreatedAt == "" || stored.Status != definitions.ChargePending ||
		stored.Version != definitions.FirstVersion || stored.Attempt.Status != definitions.AttemptActive || stored.Attempt.PaymentID != "pay-1" {
		t.Fatalf("reopened: %+v", stored)
	}
}

func TestSettleMarksTheMatchingAttemptAndItsCharge(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "payments.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	sqlite, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	for name, repository := range map[string]domain.Repository{"memory": NewMemoryRepository(), "sqlite": sqlite} {
		t.Run(name, func(t *testing.T) {
			if _, err := repository.Create(pendingCharge("pay-qr", "vendor-1", definitions.MethodCodiQR, "pey-qr")); err != nil {
				t.Fatal(err)
			}
			if _, err := repository.Create(pendingCharge("pay-link", "vendor-1", definitions.MethodPaymentLink, "pey-link")); err != nil {
				t.Fatal(err)
			}
			settled, found, err := repository.SettleByReference("pey-qr", "", "2026-11-14T12:01:00Z")
			if err != nil || !found || settled.ID != "pay-qr" || settled.Status != definitions.ChargePaid ||
				settled.PaidMethod != definitions.PaidCodi || settled.PaidAt != "2026-11-14T12:01:00Z" ||
				settled.Version != 2 || settled.Attempt.Status != definitions.AttemptPaid {
				t.Fatalf("by pey id: found=%v err=%v %+v", found, err, settled)
			}
			again, _, _ := repository.SettleByReference("pey-qr", "", "2026-11-14T13:00:00Z")
			if again.Version != 2 || again.PaidAt != "2026-11-14T12:01:00Z" {
				t.Fatalf("settling twice must not change it: %+v", again)
			}
			byCharge, found, err := repository.SettleByReference("", "pay-link", "2026-11-14T12:02:00Z")
			if err != nil || !found || byCharge.PaidMethod != definitions.PaidCard || byCharge.Status != definitions.ChargePaid {
				t.Fatalf("by charge id: found=%v err=%v %+v", found, err, byCharge)
			}
			if _, found, err := repository.SettleByReference("unknown", "missing", ""); err != nil || found {
				t.Fatalf("unknown reference: found=%v err=%v", found, err)
			}
			listed, err := repository.ListByVendor("vendor-1")
			if err != nil || len(listed) != 2 || listed[0].ID != "pay-link" || listed[1].Attempt.PeyID != "pey-qr" {
				t.Fatalf("list: %v %+v", err, listed)
			}
		})
	}
}
