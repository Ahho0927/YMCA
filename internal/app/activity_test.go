package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"ymca/internal/lms"
)

func TestReadOnlyActivities(t *testing.T) {
	for _, tc := range []struct{ group, id, status, content, deadline string }{
		{"tests", "TES-example", "未実施", "Use a calculator.", "2026-10-16T00:00:00+09:00"},
		{"questionnaires", "ANK-example", "回答済", "Share feedback.", "2026-10-16T12:00:00+09:00"},
	} {
		t.Run(tc.group, func(t *testing.T) {
			dir, calls := appLMS(t)
			out, _, err := executeApp("--state-dir", dir, "courses", "801105Z", tc.group, "list", "--json")
			var items []lms.Activity
			if err != nil || json.Unmarshal([]byte(out), &items) != nil || len(items) != 1 || items[0].ID != tc.id || items[0].Deadline != nil || items[0].Section == "" || strings.Contains(strings.Join(*calls, " "), "linkKyozaiTitle") {
				t.Fatal(out, err, *calls)
			}
			out, _, err = executeApp("--state-dir", dir, "courses", "KOG-a", tc.group, tc.id, "show", "--json")
			var detail lms.Activity
			if err != nil || json.Unmarshal([]byte(out), &detail) != nil || detail.Status != tc.status || !strings.Contains(detail.Content, tc.content) || !strings.Contains(out, tc.deadline) || strings.Contains(out, "PRIVATE") {
				t.Fatal(out, err)
			}
			if tc.group == "tests" && (detail.TimeLimit != "15分" || detail.Attempts != "1回" || detail.AvailableUntil == nil || detail.AvailableUntil.Equal(*detail.Deadline)) {
				t.Fatal(out)
			}
			out, _, err = executeApp("--state-dir", dir, "courses", "*", tc.group, "*", "show", "--json")
			if err != nil || json.Unmarshal([]byte(out), &items) != nil || len(items) != 4 || items[3].ID != tc.id || items[3].CourseID == items[0].CourseID {
				t.Fatal(out, err)
			}
			out, _, err = executeApp("--state-dir", dir, "courses", "KOG-a", tc.group, tc.id, "show")
			if err != nil || !strings.Contains(out, tc.content) {
				t.Fatal(out, err)
			}
			_, _, err = executeApp("--state-dir", dir, "courses", "KOG-a", tc.group, "RPT-example", "show")
			if !errors.Is(err, lms.ErrNotFound) {
				t.Fatal(err)
			}
			for _, action := range []string{"start", "submit", "answer"} {
				n := len(*calls)
				_, _, err = executeApp("--state-dir", dir, "courses", "KOG-a", tc.group, tc.id, action)
				if err == nil || len(*calls) != n {
					t.Fatal(action, err)
				}
			}
		})
	}
}

func TestActivityRejectsStartRedirect(t *testing.T) {
	dir, _ := appLMS(t)
	base := http.DefaultTransport
	http.DefaultTransport = appTransport(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "linkKyozaiTitle") {
			return &http.Response{Request: r, StatusCode: 302, Header: http.Header{"Location": {"/lms/test/start"}}, Body: http.NoBody}, nil
		}
		return base.RoundTrip(r)
	})
	out, _, err := executeApp("--state-dir", dir, "courses", "KOG-a", "tests", "TES-example", "show", "--json")
	if !errors.Is(err, lms.ErrStructure) || !strings.Contains(out, `"error"`) {
		t.Fatal(err, out)
	}
}
