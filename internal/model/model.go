package model

import "time"

const RegistryVersion = 1

type Registry struct {
	Version        int            `json:"version"`
	ActiveAlias    string         `json:"activeAlias"`
	ActiveProfiles map[string]string `json:"activeProfiles,omitempty"`
	ApplyMode      string         `json:"applyMode"`
	Usage          UsageConfig    `json:"usage"`
	Profiles       []Profile      `json:"profiles"`
}

type UsageConfig struct {
	DefaultSource          string `json:"defaultSource"`
	RefreshIntervalSeconds int    `json:"refreshIntervalSeconds"`
	APIEnabled             bool   `json:"apiEnabled"`
}

type Profile struct {
	Alias         string         `json:"alias"`
	Provider      string         `json:"provider"`
	File          string         `json:"file"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	LastUsedAt    *time.Time     `json:"lastUsedAt,omitempty"`
	Fingerprint   string         `json:"fingerprint"`
	Metadata      Metadata       `json:"metadata"`
	UsageSnapshot *UsageSnapshot `json:"usageSnapshot,omitempty"`
}

type Metadata struct {
	Label    string `json:"label"`
	AuthType string `json:"authType"`
	Email    string `json:"email,omitempty"`
	Team     string `json:"team,omitempty"`
	Plan     string `json:"plan,omitempty"`
}

type UsageSnapshot struct {
	Source    string       `json:"source"`
	UpdatedAt time.Time    `json:"updatedAt"`
	Primary   *UsageWindow `json:"primary,omitempty"`
	Secondary *UsageWindow `json:"secondary,omitempty"`
	Credits   *Credits     `json:"credits,omitempty"`
	Status    string       `json:"status"`
	Error     string       `json:"error,omitempty"`
}

type UsageWindow struct {
	Label       string     `json:"label"`
	UsedPercent float64    `json:"usedPercent"`
	ResetsAt    *time.Time `json:"resetsAt,omitempty"`
}

type Credits struct {
	Remaining float64 `json:"remaining"`
	Unit      string  `json:"unit,omitempty"`
}

func DefaultRegistry() Registry {
	reg := Registry{
		Version:   RegistryVersion,
		ApplyMode: "copy",
		Usage: UsageConfig{
			DefaultSource:          "auto",
			RefreshIntervalSeconds: 300,
			APIEnabled:             false,
		},
		Profiles: []Profile{},
	}
	if DefaultProvider != "" {
		reg.ActiveProfiles = map[string]string{}
	}
	return reg
}

var DefaultProvider = "codex"

func (r Registry) ActiveForProvider(provider string) string {
	if r.ActiveProfiles != nil {
		if alias, ok := r.ActiveProfiles[provider]; ok {
			return alias
		}
	}
	if provider == DefaultProvider || provider == "" {
		return r.ActiveAlias
	}
	return ""
}

func (r Registry) SetActiveForProvider(provider, alias string) Registry {
	if r.ActiveProfiles == nil {
		r.ActiveProfiles = map[string]string{}
	}
	r.ActiveProfiles[provider] = alias
	if provider == DefaultProvider {
		r.ActiveAlias = alias
	}
	return r
}

func (r Registry) ActiveProviderAliases() map[string]string {
	out := map[string]string{}
	if r.ActiveAlias != "" {
		out[DefaultProvider] = r.ActiveAlias
	}
	for provider, alias := range r.ActiveProfiles {
		out[provider] = alias
	}
	return out
}

func ProfileProvider(p Profile) string {
	if p.Provider != "" {
		return p.Provider
	}
	return DefaultProvider
}

func DisplayAlias(p Profile) string {
	prov := ProfileProvider(p)
	if prov == DefaultProvider {
		return p.Alias
	}
	return prov + ":" + p.Alias
}
