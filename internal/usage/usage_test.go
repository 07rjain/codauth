package usage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/authpaths"
	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

func TestBarAndFreshness(t *testing.T) {
	if got := Bar(&model.UsageWindow{Label: "5h", UsedPercent: 42}); got != "####------ 42%" {
		t.Fatalf("unexpected bar: %s", got)
	}
	if got := Freshness(nil); got != "unavailable" {
		t.Fatalf("unexpected nil freshness: %s", got)
	}
	snap := &model.UsageSnapshot{UpdatedAt: time.Now().Add(-20 * time.Minute), Status: "fresh"}
	if got := Freshness(snap); got != "stale" {
		t.Fatalf("unexpected stale freshness: %s", got)
	}
}

func TestLocalFetcherParsesCodexRateLimits(t *testing.T) {
	dir := t.TempDir()
	paths, err := authpaths.Resolve(filepath.Join(dir, ".codex"), "")
	if err != nil {
		t.Fatal(err)
	}
	sessionDir := filepath.Join(paths.CodexHome, "sessions", "2026", "05", "18")
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"timestamp":"2026-05-18T12:28:09.265Z","type":"event_msg","payload":{"type":"token_count","rate_limits":{"limit_id":"codex","primary":{"used_percent":17.5,"window_minutes":300,"resets_at":1779125257},"secondary":{"used_percent":66,"window_minutes":10080,"resets_at":1779597506},"credits":null,"plan_type":"plus"}}}`
	if err := os.WriteFile(filepath.Join(sessionDir, "rollout.jsonl"), []byte(fixture+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := (LocalFetcher{}).Fetch(context.Background(), store.New(paths), model.Profile{Alias: "personal", Provider: "codex"})
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Primary == nil || snapshot.Primary.UsedPercent != 17.5 || snapshot.Primary.Label != "5h" {
		t.Fatalf("unexpected primary window: %#v", snapshot.Primary)
	}
	if snapshot.Secondary == nil || snapshot.Secondary.UsedPercent != 66 || snapshot.Secondary.Label != "weekly" {
		t.Fatalf("unexpected secondary window: %#v", snapshot.Secondary)
	}
	if snapshot.Primary.ResetsAt == nil || snapshot.Primary.ResetsAt.Unix() != 1779125257 {
		t.Fatalf("unexpected reset time: %#v", snapshot.Primary.ResetsAt)
	}
}

func TestRefreshDoesNotUseLocalLogsForInactiveProfiles(t *testing.T) {
	dir := t.TempDir()
	paths, err := authpaths.Resolve(filepath.Join(dir, ".codex"), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.CodexHome, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paths.AuthPath, []byte(`{"access_token":"active"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	st := store.New(paths)
	if _, err := st.SaveCurrent("active", "codex", false); err != nil {
		t.Fatal(err)
	}
	importPath := filepath.Join(dir, "other.json")
	if err := os.WriteFile(importPath, []byte(`{"access_token":"other"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Import("other", "codex", importPath, false); err != nil {
		t.Fatal(err)
	}
	sessionDir := filepath.Join(paths.CodexHome, "sessions", "2026", "05", "18")
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	fixture := `{"timestamp":"2026-05-18T12:28:09.265Z","type":"event_msg","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":12,"window_minutes":300,"resets_at":1779125257},"secondary":{"used_percent":34,"window_minutes":10080,"resets_at":1779597506}}}}`
	if err := os.WriteFile(filepath.Join(sessionDir, "rollout.jsonl"), []byte(fixture+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	refreshed, err := NewService().Refresh(context.Background(), st, "other", "local")
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.UsageSnapshot == nil || refreshed.UsageSnapshot.Status != "unavailable" {
		t.Fatalf("expected inactive local refresh to be unavailable, got %#v", refreshed.UsageSnapshot)
	}
	if refreshed.UsageSnapshot.Primary != nil || refreshed.UsageSnapshot.Secondary != nil {
		t.Fatalf("inactive profile should not receive active profile usage: %#v", refreshed.UsageSnapshot)
	}
}

func TestVisibleSnapshotHidesLocalSnapshotsForInactiveAndPreSwitch(t *testing.T) {
	now := time.Now().UTC()
	snapshot := &model.UsageSnapshot{
		Source:    "local",
		UpdatedAt: now.Add(-1 * time.Minute),
		Status:    "fresh",
		Primary:   &model.UsageWindow{Label: "5h", UsedPercent: 50},
	}
	lastUsed := now
	active := model.Profile{Alias: "work", Provider: "codex", LastUsedAt: &lastUsed, UsageSnapshot: snapshot}
	if visible := VisibleSnapshot(active, "work"); visible == nil || visible.Status != "unavailable" {
		t.Fatalf("expected pre-switch active snapshot to be hidden, got %#v", visible)
	}
	inactive := model.Profile{Alias: "personal", Provider: "codex", UsageSnapshot: snapshot}
	if visible := VisibleSnapshot(inactive, "work"); visible == nil || visible.Status != "unavailable" {
		t.Fatalf("expected inactive local snapshot to be hidden, got %#v", visible)
	}
	apiSnapshot := &model.UsageSnapshot{Source: "api", UpdatedAt: now, Status: "fresh", Primary: &model.UsageWindow{Label: "5h", UsedPercent: 10}}
	inactive.UsageSnapshot = apiSnapshot
	if visible := VisibleSnapshot(inactive, "work"); visible != apiSnapshot {
		t.Fatalf("expected api snapshot to remain visible")
	}
}
