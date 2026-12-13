package lms

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestAttendanceSubmission(t *testing.T) {
	const entry = `<form name="corsCoaeActionForm" id="entryform" method="post" action="/lms/corsCoae/entry;SID=fixture" enctype="multipart/form-data"><input type="hidden" name="TOKEN" value="fixture-token"><input type="hidden" name="jyugyoHiddenId" value="lesson-1"><input type="password" name="password"></form>`
	for _, tc := range []struct {
		name, dialog, response, wantError string
		submits                           int
	}{
		{"accepted", entry, "<div class=messageArea>出席登録が完了しました。</div>", "", 1},
		{"rejected", entry, entry, "did not accept", 1},
		{"unknown response", entry, "<p>OK</p>", "did not confirm", 1},
		{"redirect", entry, "", "redirected", 1},
		{"expired", entry, "<form id=gakuninLoginForm></form>", "session is missing or expired", 1},
		{"selection required", "<p>授業を選択してください</p>", "", "select the lesson", 0},
		{"wrong post target", strings.Replace(entry, "/lms/corsCoae/entry", "/lms/logout", 1), "", ErrStructure.Error(), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			submits, prompts, captures := 0, 0, 0
			home := fixture(t)
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch strings.SplitN(r.URL.Path, ";", 2)[0] {
				case "/lms/homeHoml/doIndex":
					fmt.Fprint(w, home)
				case "/lms/homeHoml/linkKougi":
					fmt.Fprint(w, `<a class="logoutButton">Logout</a><div class="courseControls"><input type="button" onclick="syussekiSentakuAdd();"></div><div id="iframeCosa"><form name="corsCosaActionForm" method="post" action="/lms/corsCosa/;SID=fixture"></form></div>`)
				case "/lms/corsCosa/":
					fmt.Fprint(w, tc.dialog)
				case "/lms/corsCoae/entry":
					submits++
					if r.Method != http.MethodPost || r.ParseMultipartForm(1024) != nil || r.PostForm.Get("TOKEN") != "fixture-token" ||
						r.PostForm.Get("jyugyoHiddenId") != "lesson-1" || r.PostForm.Get("password") != "abc+日本 語" {
						t.Error("attendance form was not sent as expected")
					}
					if tc.name == "redirect" {
						http.Redirect(w, r, "/unexpected", http.StatusTemporaryRedirect)
						return
					}
					fmt.Fprint(w, tc.response)
				default:
					t.Error("unexpected request", r.URL.Path)
					http.NotFound(w, r)
				}
			})
			c.Capture = func(path string, _ []byte) error {
				captures++
				if strings.Contains(path, "/entry") {
					t.Error("captured attendance response")
				}
				return nil
			}
			err := c.SubmitAttendance("KOG-a", func(course Course) (string, error) {
				prompts++
				if course.ID != "KOG-a" {
					return "", errors.New("wrong course")
				}
				return "abc+日本 語", nil
			})
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("error = %v, want %q", err, tc.wantError)
			}
			if submits != tc.submits || prompts != tc.submits || captures != 3 {
				t.Fatalf("submissions=%d, prompts=%d, captures=%d", submits, prompts, captures)
			}
		})
	}
}
