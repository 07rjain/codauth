package doctor

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/rishabh/codex-auth-tui/internal/store"
)

type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func Run(st store.Store) []Check {
	checks := []Check{}
	if err := st.Ensure(); err != nil {
		checks = append(checks, Check{Name: "manager init", OK: false, Detail: err.Error()})
		return checks
	}
	checks = append(checks, exists("active auth", st.Paths.AuthPath))
	checks = append(checks, exists("manager dir", st.Paths.ManagerDir))
	checks = append(checks, exists("registry", st.Paths.Registry))
	checks = append(checks, exists("profiles dir", st.Paths.ProfilesDir))
	checks = append(checks, exists("backups dir", st.Paths.BackupsDir))
	reg, err := st.Registry()
	if err != nil {
		checks = append(checks, Check{Name: "registry parse", OK: false, Detail: err.Error()})
	} else {
		checks = append(checks, Check{Name: "registry parse", OK: true, Detail: fmt.Sprintf("%d profiles", len(reg.Profiles))})
		for _, profile := range reg.Profiles {
			checks = append(checks, exists("profile "+profile.Alias, st.Paths.ProfileAuth(profile.Alias)))
		}
	}
	if path, err := exec.LookPath("codex"); err == nil {
		checks = append(checks, Check{Name: "codex cli", OK: true, Detail: path})
	} else {
		checks = append(checks, Check{Name: "codex cli", OK: false, Detail: "not found in PATH"})
	}
	if info, err := os.Stat(st.Paths.AuthPath); err == nil {
		checks = append(checks, Check{Name: "active auth permissions", OK: info.Mode().Perm()&0o077 == 0, Detail: info.Mode().Perm().String()})
	}
	return checks
}

func exists(name, path string) Check {
	if _, err := os.Stat(path); err != nil {
		return Check{Name: name, OK: false, Detail: path + ": " + err.Error()}
	}
	return Check{Name: name, OK: true, Detail: path}
}
