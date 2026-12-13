package lms

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func attendanceAction(p Page, form *formData, endpoint string) (string, error) {
	if form == nil || !strings.EqualFold(form.attrs["method"], "post") {
		return "", ErrStructure
	}
	base := mustURL(p.URL)
	target, err := url.Parse(form.attrs["action"])
	if err != nil || base == nil {
		return "", ErrStructure
	}
	target = base.ResolveReference(target)
	if !sameOrigin(base, target) || target.User != nil || strings.SplitN(target.Path, ";", 2)[0] != endpoint {
		return "", ErrStructure
	}
	return target.String(), nil
}

// SubmitAttendance opens the course's attendance dialog and sends the entered
// password only to the verified student attendance form. It never retries.
func (c *Client) SubmitAttendance(course string, prompt func(Course) (string, error)) error {
	p, summary, err := c.courseEntry(course)
	if err != nil {
		return err
	}
	doc := document(p.Body)
	button := first(byClass(doc, "courseControls"), func(n *html.Node) bool {
		return (n.Data == "input" || n.Data == "button") && !hasAttr(n, "disabled") && strings.TrimSpace(attr(n, "onclick")) == "syussekiSentakuAdd();"
	})
	if button == nil {
		return errors.New("LMS is not accepting password attendance for this course right now")
	}
	popup := byID(doc, "iframeCosa")
	if popup == nil {
		return ErrStructure
	}
	forms := collectForms(p.Body)
	form := findForm(forms, "name", "corsCosaActionForm")
	action, err := attendanceAction(p, form, "/lms/corsCosa/")
	if err != nil {
		return err
	}
	if first(popup, func(n *html.Node) bool {
		return n.Data == "form" && attr(n, "name") == "corsCosaActionForm" && attr(n, "action") == form.attrs["action"]
	}) == nil {
		return ErrStructure
	}
	p, err = c.readHTML("POST", action, formValues(form), true)
	if err != nil {
		return err
	}
	popupDoc := document(p.Body)
	entry := byID(popupDoc, "entryform")
	if attr(entry, "name") != "corsCoaeActionForm" || first(entry, func(n *html.Node) bool {
		return n.Data == "input" && attr(n, "name") == "password" && attr(n, "type") == "password" && !hasAttr(n, "disabled")
	}) == nil {
		return errors.New("LMS did not open a single attendance password form; if it offers multiple lessons, select the lesson in the browser")
	}
	forms = collectForms(p.Body)
	form = findForm(forms, "id", "entryform")
	action, err = attendanceAction(p, form, "/lms/corsCoae/entry")
	if err != nil || !sameOrigin(mustURL(action), mustURL(c.lmsOrigin)) {
		return ErrStructure
	}
	values := formValues(form)
	if values.Get("TOKEN") == "" || values.Get("jyugyoHiddenId") == "" || !strings.EqualFold(form.attrs["enctype"], "multipart/form-data") {
		return ErrStructure
	}

	password, err := prompt(summary)
	if err != nil {
		return err
	}
	if password == "" {
		return errors.New("attendance password is empty")
	}
	values.Set("password", password)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, fields := range values {
		for _, value := range fields {
			if err := writer.WriteField(key, value); err != nil {
				return err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}
	payload := body.Bytes()
	defer clear(payload)
	// Keep the password POST on its verified endpoint and avoid replaying it on
	// a redirect. The response can contain the entered password, so skip capture.
	client := *c.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, response, err := c.doRequest(&client, "POST", action, nil, bytes.NewReader(payload), writer.FormDataContentType())
	if err != nil {
		return errors.New("could not confirm attendance after submitting; check the LMS before retrying")
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		if location, err := resp.Location(); err == nil && (strings.Contains(location.Path, "/lginLgir/") ||
			(sameOrigin(location, mustURL(c.idpOrigin)) && !sameOrigin(location, mustURL(c.lmsOrigin)))) {
			return ErrAuth
		}
		return errors.New("LMS redirected after submitting attendance; check your attendance in the browser")
	}
	result, err := c.readHTMLResponse(resp, response, true, false)
	if err != nil {
		return err
	}
	return attendanceResult(result.Body)
}

func attendanceResult(body string) error {
	doc := document(body)
	if first(doc, func(n *html.Node) bool {
		return n.Data == "input" && attr(n, "name") == "password"
	}) != nil {
		return errors.New("LMS did not accept the attendance password; check the password and attendance window")
	}
	for _, block := range nodes(doc, func(n *html.Node) bool { return n.Data == "h2" || class(n, "messageArea") }) {
		message := strings.TrimSpace(text(block))
		switch strings.TrimRight(message, "。.!") {
		case "出席を登録しました", "出席が登録されました", "出席登録が完了しました", "出席の登録が完了しました", "出席登録しました",
			"出席登録を完了しました", "出席登録が完了", "出席を受け付けました",
			"Attendance registered", "Attendance has been registered":
			return nil
		case "既に出席登録されています", "すでに出席登録されています", "Attendance already registered":
			return errors.New("LMS reports that attendance is already registered")
		}
	}
	return errors.New("LMS did not confirm attendance registration; check your attendance in the browser")
}
