package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromAppliesNearestFileWithoutOverride(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "apps", "backend")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte("# comment\nexport ENVFILE_TEST_NEW=from-file\nENVFILE_TEST_QUOTED=\"kept value\"\nENVFILE_TEST_ALREADY=from-file\n")
	if err := os.WriteFile(filepath.Join(root, ".env"), body, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENVFILE_TEST_ALREADY", "from-process")
	restore := func(key string) {
		previous, existed := os.LookupEnv(key)
		os.Unsetenv(key)
		t.Cleanup(func() {
			if existed {
				os.Setenv(key, previous)
				return
			}
			os.Unsetenv(key)
		})
	}
	restore("ENVFILE_TEST_NEW")
	restore("ENVFILE_TEST_QUOTED")

	loaded, err := LoadFrom(nested)
	if err != nil {
		t.Fatal(err)
	}
	if loaded != filepath.Join(root, ".env") {
		t.Fatalf("loaded %q", loaded)
	}
	if got := os.Getenv("ENVFILE_TEST_NEW"); got != "from-file" {
		t.Fatalf("ENVFILE_TEST_NEW=%q", got)
	}
	if got := os.Getenv("ENVFILE_TEST_QUOTED"); got != "kept value" {
		t.Fatalf("ENVFILE_TEST_QUOTED=%q", got)
	}
	if got := os.Getenv("ENVFILE_TEST_ALREADY"); got != "from-process" {
		t.Fatalf("ENVFILE_TEST_ALREADY=%q", got)
	}
}

func TestLoadFromMissingFile(t *testing.T) {
	loaded, err := LoadFrom(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if loaded != "" {
		t.Fatalf("loaded %q", loaded)
	}
}

func TestLoadFromRejectsABrokenLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("NOT_A_PAIR\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(dir); err == nil {
		t.Fatal("expected an error")
	}
}
