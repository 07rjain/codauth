package usage

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

type LocalFetcher struct{}

func (LocalFetcher) Fetch(ctx context.Context, st store.Store, profile model.Profile) (*model.UsageSnapshot, error) {
	roots := []string{
		filepath.Join(st.Paths.CodexHome, "sessions"),
		filepath.Join(st.Paths.CodexHome, "archived_sessions"),
		st.Paths.CodexHome,
	}
	paths := collectJSONL(ctx, roots)
	var latest *model.UsageSnapshot
	for _, root := range roots {
		_ = root
	}
	for _, path := range paths {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		candidate := scanJSONL(path)
		if candidate == nil {
			continue
		}
		if latest == nil || candidate.UpdatedAt.After(latest.UpdatedAt) {
			latest = candidate
		}
	}
	if latest == nil {
		return nil, fmt.Errorf("no local usage snapshots found")
	}
	return latest, nil
}

func collectJSONL(ctx context.Context, roots []string) []string {
	seen := map[string]bool{}
	paths := []string{}
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			continue
		}
		if !info.IsDir() && filepath.Ext(root) == ".jsonl" {
			paths = append(paths, root)
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".jsonl" {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
			return nil
		})
	}
	sort.Slice(paths, func(i, j int) bool {
		left, leftErr := os.Stat(paths[i])
		right, rightErr := os.Stat(paths[j])
		if leftErr != nil || rightErr != nil {
			return paths[i] > paths[j]
		}
		return left.ModTime().After(right.ModTime())
	})
	return paths
}

func scanJSONL(path string) *model.UsageSnapshot {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var latest *model.UsageSnapshot
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		var row map[string]any
		if json.Unmarshal(scanner.Bytes(), &row) != nil {
			continue
		}
		snapshot := snapshotFromRow(row)
		if snapshot == nil {
			continue
		}
		if latest == nil || snapshot.UpdatedAt.After(latest.UpdatedAt) {
			latest = snapshot
		}
	}
	return latest
}

func snapshotFromRow(row map[string]any) *model.UsageSnapshot {
	payload, _ := row["payload"].(map[string]any)
	if payload == nil {
		return nil
	}
	rateLimits, _ := payload["rate_limits"].(map[string]any)
	if rateLimits == nil {
		return nil
	}
	timestamp := time.Now().UTC()
	if rawTimestamp, ok := row["timestamp"].(string); ok {
		if parsed, err := time.Parse(time.RFC3339Nano, rawTimestamp); err == nil {
			timestamp = parsed.UTC()
		}
	}
	snapshot := &model.UsageSnapshot{
		Source:    "local",
		UpdatedAt: timestamp,
		Status:    "fresh",
		Primary:   parseWindow("5h", rateLimits["primary"]),
		Secondary: parseWindow("weekly", rateLimits["secondary"]),
	}
	if credits, ok := rateLimits["credits"].(map[string]any); ok {
		if remaining, ok := number(credits["remaining"]); ok {
			snapshot.Credits = &model.Credits{Remaining: remaining}
			if unit, ok := credits["unit"].(string); ok {
				snapshot.Credits.Unit = unit
			}
		}
	}
	if snapshot.Primary == nil && snapshot.Secondary == nil && snapshot.Credits == nil {
		return nil
	}
	return snapshot
}

func parseWindow(defaultLabel string, value any) *model.UsageWindow {
	m, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	percent := percentFromMap(m)
	if percent < 0 {
		return nil
	}
	label := defaultLabel
	if minutes, ok := number(m["window_minutes"]); ok {
		switch int(minutes) {
		case 300:
			label = "5h"
		case 10080:
			label = "weekly"
		}
	}
	return &model.UsageWindow{
		Label:       label,
		UsedPercent: percent,
		ResetsAt:    resetFromMap(m),
	}
}
