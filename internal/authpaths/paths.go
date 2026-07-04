package authpaths

import (
	"os"
	"path/filepath"
	"runtime"
)

type Paths struct {
	CodexHome   string
	AuthPath    string
	ManagerDir  string
	Registry    string
	ProfilesDir string
	BackupsDir  string
}

func Resolve(codexHomeOverride, authPathOverride string) (Paths, error) {
	home := codexHomeOverride
	if home == "" {
		home = os.Getenv("CODEX_HOME")
	}
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, err
		}
		if runtime.GOOS == "windows" {
			home = filepath.Join(userHome, ".codex")
		} else {
			home = filepath.Join(userHome, ".codex")
		}
	}
	authPath := authPathOverride
	if authPath == "" {
		authPath = filepath.Join(home, "auth.json")
	}
	manager := filepath.Join(home, "auth-manager")
	return Paths{
		CodexHome:   home,
		AuthPath:    authPath,
		ManagerDir:  manager,
		Registry:    filepath.Join(manager, "registry.json"),
		ProfilesDir: filepath.Join(manager, "profiles"),
		BackupsDir:  filepath.Join(manager, "backups"),
	}, nil
}

func (p Paths) ProfileDir(alias string) string {
	return filepath.Join(p.ProfilesDir, alias)
}

func (p Paths) ProfileAuth(alias string) string {
	return filepath.Join(p.ProfileDir(alias), "auth.json")
}

func (p Paths) ProfileMetadata(alias string) string {
	return filepath.Join(p.ProfileDir(alias), "metadata.json")
}
