//go:build !windows

package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func defaultDownloadDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "linux" {
		if dir := os.Getenv("XDG_DOWNLOAD_DIR"); filepath.IsAbs(dir) {
			return dir, nil
		}
		config := os.Getenv("XDG_CONFIG_HOME")
		if !filepath.IsAbs(config) {
			config = filepath.Join(home, ".config")
		}
		if data, err := os.ReadFile(filepath.Join(config, "user-dirs.dirs")); err == nil {
			if dir := configuredDownloadDir(string(data), home); dir != "" {
				return dir, nil
			}
		}
	}
	return filepath.Join(home, "Downloads"), nil
}

// Read XDG's literal assignment without sourcing or executing shell code.
func configuredDownloadDir(config, home string) string {
	for _, line := range strings.Split(config, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.TrimSpace(key) != "XDG_DOWNLOAD_DIR" {
			continue
		}
		dir, err := strconv.Unquote(strings.TrimSpace(value))
		if err != nil {
			continue
		}
		if dir == "$HOME" || strings.HasPrefix(dir, "$HOME/") {
			dir = home + strings.TrimPrefix(dir, "$HOME")
		} else if dir == "${HOME}" || strings.HasPrefix(dir, "${HOME}/") {
			dir = home + strings.TrimPrefix(dir, "${HOME}")
		}
		if filepath.IsAbs(dir) {
			return dir
		}
	}
	return ""
}
