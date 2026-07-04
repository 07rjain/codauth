package switcher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rishabh/codex-auth-tui/internal/authpaths"
	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

func setupTestStore(t *testing.T) (store.Store, authpaths.Paths) {
	t.Helper()
	dir := t.TempDir()
	paths, err := authpaths.Resolve(filepath.Join(dir, ".codex"), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.CodexHome, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return store.New(paths), paths
}

func TestUseCreatesBackupAndSwitches(t *testing.T) {
	st, paths := setupTestStore(t)
	if _, err := st.SaveCurrent("old", "codex", false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"new"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveCurrent("new", "codex", false); err != nil {
		t.Fatal(err)
	}
	result, err := Use(st, "old")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(result.BackupPath); err != nil {
		t.Fatalf("expected backup: %v", err)
	}
	active, err := os.ReadFile(paths.AuthPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != `{"access_token":"old"}` {
		t.Fatalf("unexpected active auth: %s", active)
	}
	profile, err := st.Profile("old")
	if err != nil {
		t.Fatal(err)
	}
	if profile.UsageSnapshot == nil || profile.UsageSnapshot.Status != "unavailable" {
		t.Fatalf("expected usage snapshot to be cleared after switch, got %#v", profile.UsageSnapshot)
	}
}

func TestUseSetsActivePerProvider(t *testing.T) {
	st, _ := setupTestStore(t)
	if _, err := st.SaveCurrent("profile-a", "codex", false); err != nil {
		t.Fatal(err)
	}
	if _, err := Use(st, "profile-a"); err != nil {
		t.Fatal(err)
	}
	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if reg.ActiveForProvider("codex") != "profile-a" {
		t.Fatalf("expected profile-a active for codex, got %q", reg.ActiveForProvider("codex"))
	}
	if reg.ActiveAlias != "profile-a" {
		t.Fatalf("expected ActiveAlias profile-a, got %q", reg.ActiveAlias)
	}
}

func TestUseBackupPathIncludesProvider(t *testing.T) {
	st, paths := setupTestStore(t)
	if _, err := st.SaveCurrent("main", "codex", false); err != nil {
		t.Fatal(err)
	}
	// Write different auth to switch back to main
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"original"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := Use(st, "main")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.HasPrefix(filepath.Base(result.BackupPath), "codex.") {
		t.Fatalf("expected backup filename to start with 'codex.', got %q", filepath.Base(result.BackupPath))
	}
}

func TestUseWritesToCodexAuthPath(t *testing.T) {
	st, paths := setupTestStore(t)
	// Save "primary" with the initial auth content ("old")
	if _, err := st.SaveCurrent("primary", "codex", false); err != nil {
		t.Fatal(err)
	}
	// Write a different auth and save as "secondary"
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"secondary"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveCurrent("secondary", "codex", false); err != nil {
		t.Fatal(err)
	}
	// Switch to "primary" - should restore its auth to paths.AuthPath
	if _, err := Use(st, "primary"); err != nil {
		t.Fatal(err)
	}
	active, err := os.ReadFile(paths.AuthPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != `{"access_token":"old"}` {
		t.Fatalf("expected auth to be switched to 'old' content, got: %s", active)
	}
}

func TestExportProfile(t *testing.T) {
	st, _ := setupTestStore(t)
	// setupTestStore writes {"access_token":"old"} to auth path,
	// so SaveCurrent will save that content
	if _, err := st.SaveCurrent("export-test", "codex", false); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out, err := Export(st, "export-test", dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"access_token":"old"}` {
		t.Fatalf("unexpected exported content: %s", raw)
	}
}

func TestUseFailsForNonexistentProfile(t *testing.T) {
	st, _ := setupTestStore(t)
	_, err := Use(st, "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent profile")
	}
}

func TestUseSetsProfileProvider(t *testing.T) {
	st, paths := setupTestStore(t)
	if _, err := st.SaveCurrent("myname", "codex", false); err != nil {
		t.Fatal(err)
	}
	// Verify profile has correct provider before switch
	p, err := st.Profile("myname")
	if err != nil {
		t.Fatal(err)
	}
	if model.ProfileProvider(p) != "codex" {
		t.Fatalf("expected provider codex, got %q", model.ProfileProvider(p))
	}

	// Write different auth to auth path (simulating switching to a different session)
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"different"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	// Switch back to myname - should restore its auth
	if _, err := Use(st, "myname"); err != nil {
		t.Fatal(err)
	}
	active, _ := os.ReadFile(paths.AuthPath)
	// setupTestStore wrote {"access_token":"old"} to AuthPath, and SaveCurrent saved that
	if string(active) != `{"access_token":"old"}` {
		t.Fatalf("expected auth to be switched: %s", active)
	}
}
