package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rishabh/codex-auth-tui/internal/authpaths"
)

func setupTestStore(t *testing.T) (Store, string) {
	t.Helper()
	dir := t.TempDir()
	paths, err := authpaths.Resolve(filepath.Join(dir, ".codex"), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.CodexHome, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return New(paths), dir
}

func TestSaveImportRenameRemove(t *testing.T) {
	st, _ := setupTestStore(t)
	if _, err := st.SaveCurrent("personal", "codex", false); err != nil {
		t.Fatal(err)
	}
	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(reg.Profiles))
	}
	if err := st.Rename("personal", "work"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Profile("work"); err != nil {
		t.Fatal(err)
	}
	reg, err = st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if reg.ActiveAlias != "work" {
		t.Fatalf("expected active alias to follow renamed profile, got %q", reg.ActiveAlias)
	}
	if err := st.Remove("work"); err == nil {
		t.Fatal("expected removing active profile to fail")
	}
}

func TestSaveCurrentWithProvider(t *testing.T) {
	st, _ := setupTestStore(t)

	// Save with explicit provider
	p, err := st.SaveCurrent("work", "codex", false)
	if err != nil {
		t.Fatal(err)
	}
	if p.Provider != "codex" {
		t.Fatalf("expected provider codex, got %q", p.Provider)
	}
	if p.Alias != "work" {
		t.Fatalf("expected alias work, got %q", p.Alias)
	}

	// Verify provider is persisted
	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(reg.Profiles))
	}
	if reg.Profiles[0].Provider != "codex" {
		t.Fatalf("expected provider codex in registry, got %q", reg.Profiles[0].Provider)
	}
}

func TestSaveCurrentDefaultProvider(t *testing.T) {
	st, _ := setupTestStore(t)

	// Empty provider should default to codex
	p, err := st.SaveCurrent("test", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if p.Provider != "codex" {
		t.Fatalf("expected provider codex, got %q", p.Provider)
	}
}

func TestProfilesByProvider(t *testing.T) {
	st, _ := setupTestStore(t)

	// Save two codex profiles
	if _, err := st.SaveCurrent("work", "codex", false); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveCurrent("personal", "codex", true); err != nil {
		t.Fatal(err)
	}

	profiles, err := st.ProfilesByProvider("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 2 {
		t.Fatalf("expected 2 codex profiles, got %d", len(profiles))
	}

	profiles, err = st.ProfilesByProvider("claude")
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("expected 0 claude profiles, got %d", len(profiles))
	}
}

func TestProvidersWithProfiles(t *testing.T) {
	st, _ := setupTestStore(t)

	// Save profiles for codex provider
	if _, err := st.SaveCurrent("work", "codex", false); err != nil {
		t.Fatal(err)
	}

	providers, err := st.ProvidersWithProfiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) != 1 {
		t.Fatalf("expected 1 provider, got %d: %v", len(providers), providers)
	}
	if providers[0] != "codex" {
		t.Fatalf("expected codex, got %q", providers[0])
	}
}

func TestRegistryBackwardCompat(t *testing.T) {
	st, dir := setupTestStore(t)

	// Manually write a registry without provider fields (old format)
	oldRegistry := `{
		"version": 1,
		"activeAlias": "personal",
		"applyMode": "copy",
		"usage": {"defaultSource": "auto", "refreshIntervalSeconds": 300, "apiEnabled": false},
		"profiles": [
			{"alias": "personal", "file": "profiles/personal/auth.json", "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z", "fingerprint": "sha256:abc", "metadata": {"label": "personal", "authType": "chatgpt-oauth", "email": "user@example.com"}}
		]
	}`
	regPath := filepath.Join(dir, ".codex", "auth-manager", "registry.json")
	if err := os.MkdirAll(filepath.Dir(regPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(regPath, []byte(oldRegistry), 0o600); err != nil {
		t.Fatal(err)
	}

	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}

	// ActiveAlias should be preserved
	if reg.ActiveAlias != "personal" {
		t.Fatalf("expected ActiveAlias personal, got %q", reg.ActiveAlias)
	}

	// ActiveProfiles should be populated from ActiveAlias
	if reg.ActiveProfiles["codex"] != "personal" {
		t.Fatalf("expected codex active to be personal, got %q", reg.ActiveProfiles["codex"])
	}

	// Profile should have provider defaulted to codex
	if len(reg.Profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(reg.Profiles))
	}
	if reg.Profiles[0].Provider != "codex" {
		t.Fatalf("expected provider codex (defaulted), got %q", reg.Profiles[0].Provider)
	}
}

func TestActivePerProvider(t *testing.T) {
	st, _ := setupTestStore(t)

	if _, err := st.SaveCurrent("codex-work", "codex", false); err != nil {
		t.Fatal(err)
	}

	// The first saved profile should be automatically set as active
	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if reg.ActiveForProvider("codex") != "codex-work" {
		t.Fatalf("expected codex-work active, got %q", reg.ActiveForProvider("codex"))
	}

	// SetActive should update per-provider
	if err := st.SetActive("codex-work"); err != nil {
		t.Fatal(err)
	}
	reg, _ = st.Registry()
	if reg.ActiveForProvider("codex") != "codex-work" {
		t.Fatalf("expected codex-work after SetActive, got %q", reg.ActiveForProvider("codex"))
	}
}

func TestAuthPathForProvider(t *testing.T) {
	st, _ := setupTestStore(t)

	// For codex, it should return the store's configured auth path
	path, err := st.AuthPathForProvider("codex")
	if err != nil {
		t.Fatal(err)
	}
	if path != st.Paths.AuthPath {
		t.Fatalf("expected %q, got %q", st.Paths.AuthPath, path)
	}

	// For empty provider, should also return the store's auth path
	path, err = st.AuthPathForProvider("")
	if err != nil {
		t.Fatal(err)
	}
	if path != st.Paths.AuthPath {
		t.Fatalf("expected %q for empty provider, got %q", st.Paths.AuthPath, path)
	}
}

func TestMultipleCodexProfiles(t *testing.T) {
	st, _ := setupTestStore(t)

	aliases := []string{"work", "personal", "client"}
	for _, alias := range aliases {
		if _, err := st.SaveCurrent(alias, "codex", true); err != nil {
			t.Fatal(err)
		}
	}

	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Profiles) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(reg.Profiles))
	}

	profiles, err := st.ProfilesByProvider("codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 3 {
		t.Fatalf("expected 3 codex profiles, got %d", len(profiles))
	}
}

func TestImportWithProvider(t *testing.T) {
	st, dir := setupTestStore(t)

	importPath := filepath.Join(dir, "imported.json")
	if err := os.WriteFile(importPath, []byte(`{"access_token":"imported-token"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	p, err := st.Import("imported", "codex", importPath, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.Provider != "codex" {
		t.Fatalf("expected provider codex, got %q", p.Provider)
	}
	if p.Alias != "imported" {
		t.Fatalf("expected alias imported, got %q", p.Alias)
	}

	reg, err := st.Registry()
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(reg.Profiles))
	}
}
