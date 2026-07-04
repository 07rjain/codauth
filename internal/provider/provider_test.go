package provider

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKnownProviders(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range All {
		if seen[p.Name] {
			t.Fatalf("duplicate provider name: %s", p.Name)
		}
		seen[p.Name] = true
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid("codex") {
		t.Fatal("expected codex to be valid")
	}
	if !IsValid("claude") {
		t.Fatal("expected claude to be valid")
	}
	if IsValid("nonexistent") {
		t.Fatal("expected nonexistent to be invalid")
	}
}

func TestAuthDir(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := AuthDir("codex")
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(home, ".codex") {
		t.Fatalf("expected ~/.codex, got %s", dir)
	}
	dir, err = AuthDir("claude")
	if err != nil {
		t.Fatal(err)
	}
	if dir != filepath.Join(home, ".claude") {
		t.Fatalf("expected ~/.claude, got %s", dir)
	}
}

func TestAuthFilePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path, err := AuthFilePath("codex")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(home, ".codex", "auth.json") {
		t.Fatalf("got %s", path)
	}
	path, err = AuthFilePath("claude")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(home, ".claude", "credentials.json") {
		t.Fatalf("got %s", path)
	}
	_, err = AuthFilePath("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
}

func TestInfoByName(t *testing.T) {
	info, ok := InfoByName("codex")
	if !ok || info.Name != "codex" || info.Label != "Codex" {
		t.Fatalf("unexpected info: %#v", info)
	}
	_, ok = InfoByName("nonexistent")
	if ok {
		t.Fatal("expected not found")
	}
}
