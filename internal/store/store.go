package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/authpaths"
	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/provider"
	"github.com/rishabh/codex-auth-tui/internal/validator"
)

type Store struct {
	Paths authpaths.Paths
}

func New(paths authpaths.Paths) Store {
	return Store{Paths: paths}
}

func (s Store) AuthPathForProvider(prov string) (string, error) {
	if prov == "" || prov == model.DefaultProvider {
		return s.Paths.AuthPath, nil
	}
	return provider.AuthFilePath(prov)
}

func (s Store) Ensure() error {
	for _, dir := range []string{s.Paths.ManagerDir, s.Paths.ProfilesDir, s.Paths.BackupsDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	if _, err := os.Stat(s.Paths.Registry); errors.Is(err, os.ErrNotExist) {
		reg := model.DefaultRegistry()
		return s.WriteRegistry(reg)
	}
	return nil
}

func (s Store) Registry() (model.Registry, error) {
	if err := s.Ensure(); err != nil {
		return model.Registry{}, err
	}
	raw, err := os.ReadFile(s.Paths.Registry)
	if err != nil {
		return model.Registry{}, err
	}
	var reg model.Registry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return model.Registry{}, err
	}
	if reg.Version == 0 {
		reg.Version = model.RegistryVersion
	}
	if reg.ApplyMode == "" {
		reg.ApplyMode = "copy"
	}
	if reg.Usage.DefaultSource == "" {
		reg.Usage.DefaultSource = "auto"
	}
	if reg.Usage.RefreshIntervalSeconds == 0 {
		reg.Usage.RefreshIntervalSeconds = 300
	}
	if reg.Profiles == nil {
		reg.Profiles = []model.Profile{}
	}
	if reg.ActiveProfiles == nil {
		reg.ActiveProfiles = map[string]string{}
	}
	if reg.ActiveAlias != "" {
		if _, ok := reg.ActiveProfiles[model.DefaultProvider]; !ok {
			reg.ActiveProfiles[model.DefaultProvider] = reg.ActiveAlias
		}
	}
	for i, p := range reg.Profiles {
		if p.Provider == "" {
			reg.Profiles[i].Provider = model.DefaultProvider
		}
	}
	return reg, nil
}

func (s Store) WriteRegistry(reg model.Registry) error {
	reg.Version = model.RegistryVersion
	return writeJSONAtomic(s.Paths.Registry, reg, 0o600)
}

func (s Store) SaveCurrent(alias, prov string, overwrite bool) (model.Profile, error) {
	if err := validator.Alias(alias); err != nil {
		return model.Profile{}, err
	}
	if prov == "" {
		prov = model.DefaultProvider
	}
	authPath, err := s.AuthPathForProvider(prov)
	if err != nil {
		return model.Profile{}, err
	}
	raw, err := os.ReadFile(authPath)
	if err != nil {
		return model.Profile{}, fmt.Errorf("read active auth for %s: %w", prov, err)
	}
	meta, fp, err := validator.ParseAuth(raw, alias)
	if err != nil {
		return model.Profile{}, err
	}
	reg, err := s.Registry()
	if err != nil {
		return model.Profile{}, err
	}
	idx := indexOf(reg.Profiles, alias)
	if idx >= 0 && !overwrite {
		return model.Profile{}, fmt.Errorf("profile %q already exists", alias)
	}
	if err := os.MkdirAll(s.Paths.ProfileDir(alias), 0o700); err != nil {
		return model.Profile{}, err
	}
	if err := writeFileAtomic(s.Paths.ProfileAuth(alias), raw, 0o600); err != nil {
		return model.Profile{}, err
	}
	now := time.Now().UTC()
	profile := model.Profile{
		Alias:       alias,
		Provider:    prov,
		File:        filepath.ToSlash(filepath.Join("profiles", alias, "auth.json")),
		CreatedAt:   now,
		UpdatedAt:   now,
		Fingerprint: fp,
		Metadata:    meta,
	}
	activeProviderAlias := reg.ActiveForProvider(prov)
	if activeProviderAlias == "" && fp != "" {
		reg = reg.SetActiveForProvider(prov, alias)
		profile.LastUsedAt = &now
	}
	if idx >= 0 {
		profile.CreatedAt = reg.Profiles[idx].CreatedAt
		if profile.LastUsedAt == nil {
			profile.LastUsedAt = reg.Profiles[idx].LastUsedAt
		}
		profile.UsageSnapshot = reg.Profiles[idx].UsageSnapshot
		reg.Profiles[idx] = profile
	} else {
		reg.Profiles = append(reg.Profiles, profile)
	}
	if err := writeJSONAtomic(s.Paths.ProfileMetadata(alias), profile.Metadata, 0o600); err != nil {
		return model.Profile{}, err
	}
	if err := s.WriteRegistry(reg); err != nil {
		return model.Profile{}, err
	}
	return profile, nil
}

func (s Store) SaveCurrentFromPath(alias, prov, authPath string, overwrite bool) (model.Profile, error) {
	if err := validator.Alias(alias); err != nil {
		return model.Profile{}, err
	}
	if prov == "" {
		prov = model.DefaultProvider
	}
	raw, err := os.ReadFile(authPath)
	if err != nil {
		return model.Profile{}, fmt.Errorf("read auth from %s: %w", authPath, err)
	}
	meta, fp, err := validator.ParseAuth(raw, alias)
	if err != nil {
		return model.Profile{}, err
	}
	reg, err := s.Registry()
	if err != nil {
		return model.Profile{}, err
	}
	idx := indexOf(reg.Profiles, alias)
	if idx >= 0 && !overwrite {
		return model.Profile{}, fmt.Errorf("profile %q already exists", alias)
	}
	if err := os.MkdirAll(s.Paths.ProfileDir(alias), 0o700); err != nil {
		return model.Profile{}, err
	}
	if err := writeFileAtomic(s.Paths.ProfileAuth(alias), raw, 0o600); err != nil {
		return model.Profile{}, err
	}
	now := time.Now().UTC()
	profile := model.Profile{
		Alias:       alias,
		Provider:    prov,
		File:        filepath.ToSlash(filepath.Join("profiles", alias, "auth.json")),
		CreatedAt:   now,
		UpdatedAt:   now,
		Fingerprint: fp,
		Metadata:    meta,
	}
	if idx >= 0 {
		profile.CreatedAt = reg.Profiles[idx].CreatedAt
		profile.LastUsedAt = reg.Profiles[idx].LastUsedAt
		profile.UsageSnapshot = reg.Profiles[idx].UsageSnapshot
		reg.Profiles[idx] = profile
	} else {
		reg.Profiles = append(reg.Profiles, profile)
	}
	if err := writeJSONAtomic(s.Paths.ProfileMetadata(alias), profile.Metadata, 0o600); err != nil {
		return model.Profile{}, err
	}
	if err := s.WriteRegistry(reg); err != nil {
		return model.Profile{}, err
	}
	return profile, nil
}

func (s Store) Import(alias, prov, path string, overwrite bool) (model.Profile, error) {
	if err := validator.Alias(alias); err != nil {
		return model.Profile{}, err
	}
	if prov == "" {
		prov = model.DefaultProvider
	}
	info, err := os.Stat(path)
	if err != nil {
		return model.Profile{}, err
	}
	if info.Size() > 1024*1024 {
		return model.Profile{}, fmt.Errorf("refusing to import auth larger than 1 MB")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return model.Profile{}, err
	}
	meta, fp, err := validator.ParseAuth(raw, alias)
	if err != nil {
		return model.Profile{}, err
	}
	reg, err := s.Registry()
	if err != nil {
		return model.Profile{}, err
	}
	idx := indexOf(reg.Profiles, alias)
	if idx >= 0 && !overwrite {
		return model.Profile{}, fmt.Errorf("profile %q already exists", alias)
	}
	if err := os.MkdirAll(s.Paths.ProfileDir(alias), 0o700); err != nil {
		return model.Profile{}, err
	}
	if err := writeFileAtomic(s.Paths.ProfileAuth(alias), raw, 0o600); err != nil {
		return model.Profile{}, err
	}
	now := time.Now().UTC()
	profile := model.Profile{
		Alias:       alias,
		Provider:    prov,
		File:        filepath.ToSlash(filepath.Join("profiles", alias, "auth.json")),
		CreatedAt:   now,
		UpdatedAt:   now,
		Fingerprint: fp,
		Metadata:    meta,
	}
	if idx >= 0 {
		profile.CreatedAt = reg.Profiles[idx].CreatedAt
		profile.LastUsedAt = reg.Profiles[idx].LastUsedAt
		profile.UsageSnapshot = reg.Profiles[idx].UsageSnapshot
		reg.Profiles[idx] = profile
	} else {
		reg.Profiles = append(reg.Profiles, profile)
	}
	if err := writeJSONAtomic(s.Paths.ProfileMetadata(alias), profile.Metadata, 0o600); err != nil {
		return model.Profile{}, err
	}
	if err := s.WriteRegistry(reg); err != nil {
		return model.Profile{}, err
	}
	return profile, nil
}

func (s Store) Profile(alias string) (model.Profile, error) {
	reg, err := s.Registry()
	if err != nil {
		return model.Profile{}, err
	}
	for _, p := range reg.Profiles {
		if p.Alias == alias {
			return p, nil
		}
	}
	return model.Profile{}, fmt.Errorf("profile %q not found", alias)
}

func (s Store) ProfilesByProvider(provider string) ([]model.Profile, error) {
	reg, err := s.Registry()
	if err != nil {
		return nil, err
	}
	var out []model.Profile
	for _, p := range reg.Profiles {
		if model.ProfileProvider(p) == provider {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s Store) ProvidersWithProfiles() ([]string, error) {
	reg, err := s.Registry()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range reg.Profiles {
		prov := model.ProfileProvider(p)
		if !seen[prov] {
			seen[prov] = true
			out = append(out, prov)
		}
	}
	return out, nil
}

func (s Store) Remove(alias string) error {
	reg, err := s.Registry()
	if err != nil {
		return err
	}
	if reg.ActiveAlias == alias {
		return fmt.Errorf("refusing to remove active profile %q", alias)
	}
	idx := indexOf(reg.Profiles, alias)
	if idx < 0 {
		return fmt.Errorf("profile %q not found", alias)
	}
	reg.Profiles = append(reg.Profiles[:idx], reg.Profiles[idx+1:]...)
	if err := os.RemoveAll(s.Paths.ProfileDir(alias)); err != nil {
		return err
	}
	return s.WriteRegistry(reg)
}

func (s Store) Rename(oldAlias, newAlias string) error {
	if err := validator.Alias(newAlias); err != nil {
		return err
	}
	reg, err := s.Registry()
	if err != nil {
		return err
	}
	oldIdx := indexOf(reg.Profiles, oldAlias)
	if oldIdx < 0 {
		return fmt.Errorf("profile %q not found", oldAlias)
	}
	if indexOf(reg.Profiles, newAlias) >= 0 {
		return fmt.Errorf("profile %q already exists", newAlias)
	}
	if err := os.Rename(s.Paths.ProfileDir(oldAlias), s.Paths.ProfileDir(newAlias)); err != nil {
		return err
	}
	now := time.Now().UTC()
	p := reg.Profiles[oldIdx]
	p.Alias = newAlias
	p.File = filepath.ToSlash(filepath.Join("profiles", newAlias, "auth.json"))
	p.UpdatedAt = now
	if p.Metadata.Label == oldAlias {
		p.Metadata.Label = newAlias
	}
	reg.Profiles[oldIdx] = p
	if reg.ActiveAlias == oldAlias {
		reg.ActiveAlias = newAlias
	}
	return s.WriteRegistry(reg)
}

func (s Store) UpdateProfile(profile model.Profile) error {
	reg, err := s.Registry()
	if err != nil {
		return err
	}
	idx := indexOf(reg.Profiles, profile.Alias)
	if idx < 0 {
		return fmt.Errorf("profile %q not found", profile.Alias)
	}
	profile.UpdatedAt = time.Now().UTC()
	reg.Profiles[idx] = profile
	return s.WriteRegistry(reg)
}

func (s Store) SetActive(alias string) error {
	reg, err := s.Registry()
	if err != nil {
		return err
	}
	idx := indexOf(reg.Profiles, alias)
	if idx < 0 {
		return fmt.Errorf("profile %q not found", alias)
	}
	now := time.Now().UTC()
	prov := model.ProfileProvider(reg.Profiles[idx])
	reg = reg.SetActiveForProvider(prov, alias)
	reg.Profiles[idx].LastUsedAt = &now
	reg.Profiles[idx].UsageSnapshot = &model.UsageSnapshot{
		Source:    "switch",
		UpdatedAt: now,
		Status:    "unavailable",
		Error:     "usage needs refresh after switching accounts",
	}
	return s.WriteRegistry(reg)
}

func (s Store) SetUsageConfig(source string, interval int) error {
	reg, err := s.Registry()
	if err != nil {
		return err
	}
	if source != "" {
		reg.Usage.DefaultSource = source
	}
	if interval > 0 {
		reg.Usage.RefreshIntervalSeconds = interval
	}
	if source == "api" {
		reg.Usage.APIEnabled = true
	}
	return s.WriteRegistry(reg)
}

func indexOf(profiles []model.Profile, alias string) int {
	for i, p := range profiles {
		if p.Alias == alias {
			return i
		}
	}
	return -1
}

func writeJSONAtomic(path string, value any, perm os.FileMode) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return writeFileAtomic(path, raw, perm)
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
