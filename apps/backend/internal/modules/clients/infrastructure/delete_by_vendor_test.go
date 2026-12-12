package infrastructure

import (
	"contractors-platform/backend/internal/modules/clients/domain"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestDeleteByVendorOnlyRemovesThatVendor(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "clients.db"))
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
			for _, client := range []domain.Client{
				person("vendor-1", "Luis", "5551234567"),
				person("vendor-1", "Ana", "5551234568"),
				person("vendor-2", "Eva", "5551234569"),
			} {
				if _, err := repository.Save(client); err != nil {
					t.Fatal(err)
				}
			}
			if err := repository.DeleteByVendor("vendor-1"); err != nil {
				t.Fatal(err)
			}
			if listed, err := repository.List("vendor-1"); err != nil || len(listed) != 0 {
				t.Fatalf("vendor-1: %v %+v", err, listed)
			}
			if listed, err := repository.List("vendor-2"); err != nil || len(listed) != 1 {
				t.Fatalf("vendor-2 must keep its client: %v %+v", err, listed)
			}
		})
	}
}
