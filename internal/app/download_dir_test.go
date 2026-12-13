//go:build !windows

package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDownloadDestination(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DOWNLOAD_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir, _ := appLMS(t)
	out, _, err := executeApp("--state-dir", dir, "courses", "KOG-a", "materials", "SRY-example", "download", "FIL-second", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]string
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 1 {
		t.Fatal(out, err)
	}
	if filepath.Dir(rows[0]["path"]) != filepath.Join(home, "Downloads") {
		t.Fatal("wrong default destination", rows)
	}
	if _, err := os.Stat(rows[0]["path"]); err != nil {
		t.Fatal(err)
	}
}

func TestConfiguredDownloadDir(t *testing.T) {
	for _, tc := range []struct{ config, want string }{
		{`XDG_DOWNLOAD_DIR="$HOME/ダウンロード"`, "/home/example/ダウンロード"},
		{`XDG_DOWNLOAD_DIR="${HOME}/My Downloads"`, "/home/example/My Downloads"},
		{`XDG_DOWNLOAD_DIR="/media/files"`, "/media/files"},
		{`XDG_DOWNLOAD_DIR="$HOME"`, "/home/example"},
		{`# XDG_DOWNLOAD_DIR="/ignored"`, ""},
		{`XDG_DOWNLOAD_DIR="relative"`, ""},
		{`XDG_DOWNLOAD_DIR=$(echo /tmp/unsafe)`, ""},
	} {
		if got := configuredDownloadDir(tc.config, "/home/example"); got != tc.want {
			t.Fatalf("%q: got %q, want %q", tc.config, got, tc.want)
		}
	}
}
