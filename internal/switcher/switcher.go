package switcher

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

type Result struct {
	BackupPath string
	AuthPath   string
}

func Use(st store.Store, alias string) (Result, error) {
	profile, err := st.Profile(alias)
	if err != nil {
		return Result{}, err
	}
	prov := model.ProfileProvider(profile)
	targetPath, err := st.AuthPathForProvider(prov)
	if err != nil {
		return Result{}, fmt.Errorf("resolve auth path for %s: %w", prov, err)
	}
	profileAuth := st.Paths.ProfileAuth(profile.Alias)
	raw, err := os.ReadFile(profileAuth)
	if err != nil {
		return Result{}, fmt.Errorf("read profile auth: %w", err)
	}
	backup := filepath.Join(st.Paths.BackupsDir, prov+"."+time.Now().UTC().Format("20060102T150405Z")+".json")
	if active, err := os.ReadFile(targetPath); err == nil {
		if err := writeFileAtomic(backup, active, 0o600); err != nil {
			return Result{}, fmt.Errorf("write backup: %w", err)
		}
	}
	if err := writeFileAtomic(targetPath, raw, 0o600); err != nil {
		return Result{}, fmt.Errorf("write active auth: %w", err)
	}
	if err := st.SetActive(alias); err != nil {
		return Result{}, err
	}
	return Result{BackupPath: backup, AuthPath: targetPath}, nil
}

func Export(st store.Store, alias, outDir string) (string, error) {
	profile, err := st.Profile(alias)
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(st.Paths.ProfileAuth(profile.Alias))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return "", err
	}
	out := filepath.Join(outDir, alias+".auth.json")
	if err := writeFileAtomic(out, raw, 0o600); err != nil {
		return "", err
	}
	return out, nil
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
