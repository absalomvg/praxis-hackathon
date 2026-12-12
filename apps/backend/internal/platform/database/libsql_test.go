package database

import "testing"

func TestOpenLibSQLRejectsAFilePath(t *testing.T) {
	if _, err := OpenLibSQL("/tmp/app.db"); err == nil {
		t.Fatal("a filesystem path is not a remote database URL")
	}
}
