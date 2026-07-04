package model

import (
	"testing"
	"time"
)

func TestDefaultRegistry(t *testing.T) {
	reg := DefaultRegistry()
	if reg.Version != RegistryVersion {
		t.Fatalf("expected version %d, got %d", RegistryVersion, reg.Version)
	}
	if reg.ActiveProfiles == nil {
		t.Fatal("expected ActiveProfiles map to be initialized")
	}
	if reg.ActiveAlias != "" {
		t.Fatalf("expected empty ActiveAlias, got %q", reg.ActiveAlias)
	}
	if len(reg.Profiles) != 0 {
		t.Fatalf("expected 0 profiles, got %d", len(reg.Profiles))
	}
}

func TestActiveForProvider(t *testing.T) {
	reg := Registry{
		ActiveAlias: "work",
		ActiveProfiles: map[string]string{
			"codex":  "work",
			"claude": "personal",
		},
	}
	if got := reg.ActiveForProvider("codex"); got != "work" {
		t.Fatalf("expected work, got %q", got)
	}
	if got := reg.ActiveForProvider("claude"); got != "personal" {
		t.Fatalf("expected personal, got %q", got)
	}
	if got := reg.ActiveForProvider("unknown"); got != "" {
		t.Fatalf("expected empty for unknown, got %q", got)
	}
}

func TestActiveForProviderBackwardCompat(t *testing.T) {
	reg := Registry{ActiveAlias: "work"}
	if got := reg.ActiveForProvider("codex"); got != "work" {
		t.Fatalf("expected work from backward compat, got %q", got)
	}
	if got := reg.ActiveForProvider(""); got != "work" {
		t.Fatalf("expected work for empty provider, got %q", got)
	}
	if got := reg.ActiveForProvider("claude"); got != "" {
		t.Fatalf("expected empty for claude, got %q", got)
	}
}

func TestSetActiveForProvider(t *testing.T) {
	reg := DefaultRegistry()
	reg = reg.SetActiveForProvider("codex", "work")
	if reg.ActiveProfiles["codex"] != "work" {
		t.Fatalf("expected codex active to be work, got %q", reg.ActiveProfiles["codex"])
	}
	if reg.ActiveAlias != "work" {
		t.Fatalf("expected ActiveAlias to be work (backward compat), got %q", reg.ActiveAlias)
	}
	reg = reg.SetActiveForProvider("claude", "personal")
	if reg.ActiveProfiles["claude"] != "personal" {
		t.Fatalf("expected claude active to be personal")
	}
	if reg.ActiveAlias != "work" {
		t.Fatalf("expected ActiveAlias to stay work")
	}
}

func TestProfileProvider(t *testing.T) {
	if got := ProfileProvider(Profile{Alias: "test", Provider: "claude"}); got != "claude" {
		t.Fatalf("expected claude, got %q", got)
	}
	if got := ProfileProvider(Profile{Alias: "test", Provider: ""}); got != DefaultProvider {
		t.Fatalf("expected default %q, got %q", DefaultProvider, got)
	}
}

func TestDisplayAlias(t *testing.T) {
	if got := DisplayAlias(Profile{Alias: "work", Provider: "codex"}); got != "work" {
		t.Fatalf("expected work, got %q", got)
	}
	if got := DisplayAlias(Profile{Alias: "work", Provider: ""}); got != "work" {
		t.Fatalf("expected work for empty provider, got %q", got)
	}
	if got := DisplayAlias(Profile{Alias: "personal", Provider: "claude"}); got != "claude:personal" {
		t.Fatalf("expected claude:personal, got %q", got)
	}
}

func TestActiveProviderAliases(t *testing.T) {
	reg := Registry{
		ActiveAlias: "work",
		ActiveProfiles: map[string]string{
			"codex":  "work",
			"claude": "personal",
		},
	}
	aliases := reg.ActiveProviderAliases()
	if aliases["codex"] != "work" {
		t.Fatalf("expected codex->work, got %q", aliases["codex"])
	}
	if aliases["claude"] != "personal" {
		t.Fatalf("expected claude->personal, got %q", aliases["claude"])
	}
}

func TestDefaultProviderConstant(t *testing.T) {
	if DefaultProvider != "codex" {
		t.Fatalf("expected default provider to be codex, got %q", DefaultProvider)
	}
}

func TestProfileDefaults(t *testing.T) {
	now := time.Now()
	p := Profile{
		Alias:     "test",
		Provider:  "openai",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if p.Alias != "test" {
		t.Fatal("alias not set")
	}
	if p.Provider != "openai" {
		t.Fatal("provider not set")
	}
	if p.Fingerprint != "" {
		t.Fatal("fingerprint should be empty by default")
	}
	if p.Metadata.AuthType != "" {
		t.Fatal("auth type should be empty by default")
	}
}
