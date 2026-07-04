package usage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
	"github.com/rishabh/codex-auth-tui/internal/validator"
)

type Fetcher interface {
	Fetch(ctx context.Context, st store.Store, profile model.Profile) (*model.UsageSnapshot, error)
}

type Service struct {
	CLI   Fetcher
	Local Fetcher
	API   Fetcher
}

func NewService() Service {
	return Service{
		CLI:   CLIFetcher{},
		Local: LocalFetcher{},
		API:   APIFetcher{},
	}
}

func (s Service) Refresh(ctx context.Context, st store.Store, alias, source string) (model.Profile, error) {
	reg, err := st.Registry()
	if err != nil {
		return model.Profile{}, err
	}
	profile, err := st.Profile(alias)
	if err != nil {
		return model.Profile{}, err
	}
	if source == "" {
		source = reg.Usage.DefaultSource
	}
	if source == "" {
		source = "auto"
	}
	snapshot, err := s.fetch(ctx, st, profile, source, reg.ActiveAlias, reg.Usage.APIEnabled)
	if err != nil {
		snapshot = &model.UsageSnapshot{
			Source:    source,
			UpdatedAt: time.Now().UTC(),
			Status:    "unavailable",
			Error:     validator.Redact(err.Error()),
		}
	} else if !BelongsToProfile(profile, reg.ActiveAlias, snapshot) {
		snapshot = &model.UsageSnapshot{
			Source:    snapshot.Source,
			UpdatedAt: time.Now().UTC(),
			Status:    "unavailable",
			Error:     "local usage was captured before this profile became active",
		}
	}
	profile.UsageSnapshot = snapshot
	_ = st.UpdateProfile(profile)
	return profile, nil
}

func (s Service) RefreshAll(ctx context.Context, st store.Store, source string) ([]model.Profile, error) {
	reg, err := st.Registry()
	if err != nil {
		return nil, err
	}
	out := make([]model.Profile, 0, len(reg.Profiles))
	for _, profile := range reg.Profiles {
		refreshed, err := s.Refresh(ctx, st, profile.Alias, source)
		if err != nil {
			return out, err
		}
		out = append(out, refreshed)
	}
	return out, nil
}

func (s Service) fetch(ctx context.Context, st store.Store, profile model.Profile, source, activeAlias string, apiEnabled bool) (*model.UsageSnapshot, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	isActive := profile.Alias == activeAlias
	switch strings.ToLower(source) {
	case "cli":
		if !isActive {
			return nil, fmt.Errorf("cli usage is only available for the active profile; switch to %q or enable api usage", profile.Alias)
		}
		return s.CLI.Fetch(timeoutCtx, st, profile)
	case "local":
		if !isActive {
			return nil, fmt.Errorf("local usage logs are only reliable for the active profile; switch to %q or enable api usage", profile.Alias)
		}
		return s.Local.Fetch(timeoutCtx, st, profile)
	case "api":
		if !apiEnabled {
			return nil, fmt.Errorf("api usage source is disabled; run config usage --source api to enable it")
		}
		return s.API.Fetch(timeoutCtx, st, profile)
	case "auto", "":
		if isActive {
			if snap, err := s.CLI.Fetch(timeoutCtx, st, profile); err == nil {
				return snap, nil
			}
			if snap, err := s.Local.Fetch(timeoutCtx, st, profile); err == nil {
				return snap, nil
			}
		}
		if apiEnabled {
			return s.API.Fetch(timeoutCtx, st, profile)
		}
		if !isActive {
			return nil, fmt.Errorf("usage for inactive profile %q requires switching to it or enabling api usage", profile.Alias)
		}
		return nil, fmt.Errorf("no usage source available")
	default:
		return nil, fmt.Errorf("unknown usage source %q", source)
	}
}

func Freshness(snapshot *model.UsageSnapshot) string {
	if snapshot == nil {
		return "unavailable"
	}
	if snapshot.Status != "" && snapshot.Status != "fresh" {
		return snapshot.Status
	}
	age := time.Since(snapshot.UpdatedAt)
	if age > 15*time.Minute {
		return "stale"
	}
	return "fresh"
}

func VisibleSnapshot(profile model.Profile, activeAlias string) *model.UsageSnapshot {
	if profile.UsageSnapshot == nil {
		return nil
	}
	if !BelongsToProfile(profile, activeAlias, profile.UsageSnapshot) {
		return &model.UsageSnapshot{
			Source:    profile.UsageSnapshot.Source,
			UpdatedAt: profile.UsageSnapshot.UpdatedAt,
			Status:    "unavailable",
			Error:     "usage not refreshed for this profile",
		}
	}
	return profile.UsageSnapshot
}

func BelongsToProfile(profile model.Profile, activeAlias string, snapshot *model.UsageSnapshot) bool {
	if snapshot == nil {
		return false
	}
	switch strings.ToLower(snapshot.Source) {
	case "local", "cli":
		if profile.Alias != activeAlias {
			return false
		}
		if profile.LastUsedAt != nil && snapshot.UpdatedAt.Before(profile.LastUsedAt.UTC()) {
			return false
		}
	}
	return true
}

func Bar(window *model.UsageWindow) string {
	if window == nil {
		return "unavailable"
	}
	used := int(window.UsedPercent + 0.5)
	if used < 0 {
		used = 0
	}
	if used > 100 {
		used = 100
	}
	filled := used / 10
	return strings.Repeat("#", filled) + strings.Repeat("-", 10-filled) + fmt.Sprintf(" %d%%", used)
}
