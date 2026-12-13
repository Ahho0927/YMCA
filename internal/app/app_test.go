package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"ymca/internal/lms"
)

func TestOfflineProfileJSON(t *testing.T) {
	var out, stderr bytes.Buffer
	if e := Execute(context.Background(), []string{"profile", "show", "--file", "../lms/testdata/dashboard.html", "--json"}, &out, &stderr); e != nil {
		t.Fatal(e)
	}
	var profile profileResult
	if e := json.Unmarshal(out.Bytes(), &profile); e != nil {
		t.Fatal(e)
	}
	if profile.Verified || profile.Name != "Example Student" || profile.PreviousLogin == nil {
		t.Fatal(profile)
	}
	if stderr.Len() != 0 || strings.Contains(out.String(), "SID=") {
		t.Fatal("output polluted")
	}
}
func TestErrorsAndExitCodes(t *testing.T) {
	for _, args := range [][]string{{"--unknown"}, {"assignments", "show"}, {"materials", "download", "--all"}} {
		var out, errOut bytes.Buffer
		e := Execute(context.Background(), args, &out, &errOut)
		if ExitCode(e) != 2 {
			t.Fatalf("%v returned %v (%d)", args, e, ExitCode(e))
		}
	}
	var out, stderr bytes.Buffer
	if e := Execute(context.Background(), []string{"--state-dir", t.TempDir(), "profile", "show"}, &out, &stderr); ExitCode(e) != 3 {
		t.Fatalf("auth error: %v", e)
	}
}
func TestSanitizeError(t *testing.T) {
	s := SafeError(usageError{lms.ErrAuth})
	if s == "" {
		t.Fatal(s)
	}
	if safeText("hello\x1b[31m\x00") != "hello[31m" {
		t.Fatal("terminal controls retained")
	}
}

func TestCommandErrorsInJSON(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		json bool
	}{
		{[]string{"auth", "status", "--json"}, 3, true},
		{[]string{"courses", "bad", "show", "--json"}, 2, true},
		{[]string{"missing-command", "--json"}, 2, true},
		{[]string{"auth", "status", "--json=false"}, 3, false},
		{[]string{"profile", "show", "--file", "--json"}, 1, false},
		{[]string{"auth", "status", "--", "--json"}, 2, false},
	} {
		var out, stderr bytes.Buffer
		args := append([]string{"--state-dir", t.TempDir()}, tc.args...)
		err := Execute(context.Background(), args, &out, &stderr)
		if ExitCode(err) != tc.code {
			t.Fatalf("%v returned %v", tc.args, err)
		}
		if tc.json {
			var response map[string]string
			if err := json.Unmarshal(out.Bytes(), &response); err != nil || len(response) != 1 || response["error"] == "" {
				t.Fatalf("%v wrote %q: %v", tc.args, out.String(), err)
			}
		} else if out.Len() != 0 {
			t.Fatalf("%v wrote %q", tc.args, out.String())
		}
	}
}

func TestZshCompletionDoesNotAccessLMS(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := Execute(context.Background(), []string{"--state-dir", t.TempDir(), "completion", "zsh"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "#compdef ymca") || stderr.Len() != 0 {
		t.Fatal("completion script was not generated")
	}
}

func TestLoginSuccessIsReadableEvenWithJSONFlag(t *testing.T) {
	var out bytes.Buffer
	a := App{out: &out, json: true}
	if err := a.loginSuccess("example-user"); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Successfully logged in as example-user\n" {
		t.Fatal("login result should be plain text without JSON or terminal escapes", out.String())
	}
}
