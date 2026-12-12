package infrastructure

import (
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestLegacyVendorsGainTheFreePlan(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "vendors.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range vendorTables() { // schema created before migrations existed
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	for _, statement := range []string{
		`INSERT INTO vendors (id, name, profession) VALUES ('old', 'Ana', 'Electricista')`,
		`INSERT INTO businesses (vendor_id, business_name, business_activity, rfc) VALUES ('old', '', '', '')`,
		`INSERT INTO bank_accounts (vendor_id, clabe) VALUES ('old', '002010077777777771')`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	repository, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	user, found := repository.Find("old")
	if !found || user.Plan != definitions.PlanFree || user.CLABE != "002010077777777771" {
		t.Fatalf("legacy vendor: %v %+v", found, user)
	}
	if _, err := NewSQLiteRepository(db); err != nil {
		t.Fatalf("reopen: %v", err)
	}
}
