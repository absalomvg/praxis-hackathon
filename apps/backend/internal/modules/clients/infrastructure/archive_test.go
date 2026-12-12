package infrastructure

import (
	"contractors-platform/backend/internal/modules/clients/domain"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestArchiveIsStoredAndSurvivesProfileUpdates(t *testing.T) {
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
			saved, err := repository.Save(person("vendor-1", "Luis", "5551234567"))
			if err != nil {
				t.Fatal(err)
			}
			archived, err := repository.SetArchived("vendor-1", saved.ID, "2026-12-01T00:00:00Z")
			if err != nil || !archived.Archived() || archived.ArchivedAt != "2026-12-01T00:00:00Z" {
				t.Fatalf("archive: %v %+v", err, archived)
			}
			if _, err := repository.SetArchived("vendor-2", saved.ID, "x"); err != domain.ErrClientNotFound {
				t.Fatalf("another vendor must not archive it: %v", err)
			}
			edited := archived
			edited.Name = "Luis Pérez"
			edited.ArchivedAt = ""
			if updated, err := repository.Update(edited); err != nil || !updated.Archived() {
				t.Fatalf("a profile edit must not unarchive: %v %+v", err, updated)
			}
			found, _, err := repository.Find("vendor-1", saved.ID)
			if err != nil || !found.Archived() || found.Name != "Luis Pérez" {
				t.Fatalf("find: %v %+v", err, found)
			}
			if restored, err := repository.SetArchived("vendor-1", saved.ID, ""); err != nil || restored.Archived() {
				t.Fatalf("unarchive: %v %+v", err, restored)
			}
		})
	}
}
