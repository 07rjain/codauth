package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const (
	Codex     = "codex"
	Claude    = "claude"
	OpenAI    = "openai"
	Cursor    = "cursor"
	Copilot   = "copilot"
	Gemini    = "gemini"
	Windsurf  = "windsurf"
	Grok      = "grok"
	Perplexity = "perplexity"
	DeepSeek  = "deepseek"
)

type Info struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	AuthFile string `json:"-"`
}

var All = []Info{
	{Name: Codex, Label: "Codex"},
	{Name: Claude, Label: "Claude Code"},
	{Name: OpenAI, Label: "OpenAI"},
	{Name: Cursor, Label: "Cursor"},
	{Name: Copilot, Label: "Copilot"},
	{Name: Gemini, Label: "Gemini"},
	{Name: Windsurf, Label: "Windsurf"},
	{Name: Grok, Label: "Grok"},
	{Name: Perplexity, Label: "Perplexity"},
	{Name: DeepSeek, Label: "DeepSeek"},
}

func AuthDir(name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch name {
	case Codex:
		return filepath.Join(home, ".codex"), nil
	case Claude:
		return filepath.Join(home, ".claude"), nil
	case OpenAI:
		return filepath.Join(home, ".openai"), nil
	case Cursor:
		return filepath.Join(home, ".cursor"), nil
	case Copilot:
		config, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(config, "github-copilot"), nil
	case Gemini:
		config, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(config, "gcloud"), nil
	case Windsurf:
		return filepath.Join(home, ".windsurf"), nil
	case Grok:
		return filepath.Join(home, ".grok"), nil
	case Perplexity:
		return filepath.Join(home, ".perplexity"), nil
	case DeepSeek:
		return filepath.Join(home, ".deepseek"), nil
	default:
		return "", fmt.Errorf("unknown provider %q", name)
	}
}

func AuthFilePath(name string) (string, error) {
	dir, err := AuthDir(name)
	if err != nil {
		return "", err
	}
	switch name {
	case Codex:
		return filepath.Join(dir, "auth.json"), nil
	case Claude:
		return filepath.Join(dir, "credentials.json"), nil
	case OpenAI:
		return filepath.Join(dir, "auth.json"), nil
	case Cursor:
		return filepath.Join(dir, "Cookie"), nil
	case Copilot:
		return filepath.Join(dir, "hosts.json"), nil
	case Gemini:
		return filepath.Join(dir, "application_default_credentials.json"), nil
	case Windsurf:
		return filepath.Join(dir, "auth.json"), nil
	case Grok:
		return filepath.Join(dir, "auth.json"), nil
	case Perplexity:
		return filepath.Join(dir, "auth.json"), nil
	case DeepSeek:
		return filepath.Join(dir, "auth.json"), nil
	default:
		return "", fmt.Errorf("unknown provider %q", name)
	}
}

func IsValid(name string) bool {
	for _, p := range All {
		if p.Name == name {
			return true
		}
	}
	return false
}

func InfoByName(name string) (Info, bool) {
	for _, p := range All {
		if p.Name == name {
			return p, true
		}
	}
	return Info{}, false
}

func DefaultAuthDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, ".codex"), nil
	}
	return filepath.Join(home, ".codex"), nil
}
