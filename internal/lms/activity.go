package lms

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	TestCode          = "03"
	QuestionnaireCode = "04"
)

// Activity retains the course row even when the introductory page has no deadline.
type Activity struct {
	CourseItem
	CourseID  string     `json:"course_id"`
	Section   string     `json:"section"`
	Period    string     `json:"period,omitempty"`
	Deadline  *time.Time `json:"deadline"`
	Content   string     `json:"content,omitempty"`
	TimeLimit string     `json:"time_limit,omitempty"`
	Attempts  string     `json:"attempts,omitempty"`
}

// Activities reads only the lesson table. The returned page supplies the form
// for an explicit detail request without fetching the course again.
func (c *Client) Activities(course, code string) ([]Activity, Page, error) {
	if code != TestCode && code != QuestionnaireCode {
		return nil, Page{}, ErrStructure
	}
	p, summary, err := c.coursePage(course)
	if err != nil {
		return nil, Page{}, err
	}
	d, err := ParseCoursePage(p.Body, summary)
	if err != nil {
		return nil, Page{}, err
	}
	out := []Activity{}
	for _, lesson := range d.Lessons {
		for _, item := range lesson.Items {
			if item.TypeCode == code {
				out = append(out, Activity{CourseItem: item, CourseID: course, Section: lesson.Name})
			}
		}
	}
	return out, p, nil
}

// ReadActivity follows only the course title link. Never follow controls,
// loadBlock calls or attempt forms found on the resulting page.
func (c *Client) ReadActivity(p Page, item Activity) (*Activity, error) {
	link := first(document(p.Body), func(n *html.Node) bool {
		if n.Data != "a" {
			return false
		}
		args := arguments(attr(n, "onclick"), "kyozaiTitleLink")
		return len(args) == 2 && args[0] == item.ID && args[1] == item.TypeCode
	})
	nav, err := navigationFor(p, link)
	if err != nil {
		return nil, err
	}
	u := mustURL(nav.url)
	if !sameOrigin(u, mustURL(c.lmsOrigin)) || strings.SplitN(u.Path, ";", 2)[0] != "/lms/corsColl/linkKyozaiTitle" || nav.method != "POST" || nav.values.Get("kyozaiId") != item.ID || nav.values.Get("kyozaiSyCdHidden") != item.TypeCode {
		return nil, ErrStructure
	}
	hc := *c.httpClient
	hc.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) == 1 && r.Method == "GET" && sameOrigin(u, r.URL) && r.URL.User == nil && strings.SplitN(r.URL.Path, ";", 2)[0] == "/lms/corsColl/doLinkKyozaiTitle" {
			return nil
		}
		return http.ErrUseLastResponse
	}
	resp, body, err := c.doRequest(&hc, nav.method, nav.url, nil, strings.NewReader(nav.values.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		if target, e := resp.Location(); e == nil && (strings.Contains(target.Path, "/lginLgir/") || sameOrigin(target, mustURL(c.idpOrigin))) {
			return nil, ErrAuth
		}
		return nil, fmt.Errorf("%w: unexpected activity redirect", ErrStructure)
	}
	detail, err := c.readHTMLResponse(resp, body, false, true)
	if err != nil {
		return nil, err
	}
	return parseActivity(detail.Body, item)
}

func parseActivity(body string, item Activity) (*Activity, error) {
	doc := document(body)
	cells := labeledCells(doc)
	period := cellValue(cells, "実施期間", "受験期間", "回答期間", "解答期間", "受付期間", "テスト期間", "アンケート期間", "Test period", "Response period")
	end := cellValue(cells, "実施期限", "回答期限", "受験期限", "解答期限", "実施終了日時", "回答終了日時", "受験終了日時", "Deadline", "Due date")
	status := cellValue(cells, "実施状況", "受験状況", "回答状況", "解答状況", "状況", "Status", "Response status", "Test status")
	instructions := cellValue(cells, "説明", "説明文", "概要", "注意事項", "テスト説明", "アンケート説明", "テスト内容", "アンケート内容", "Instructions", "Description", "Content")
	item.TimeLimit = text(cellValue(cells, "制限時間", "試験時間", "解答時間", "Time limit"))
	item.Attempts = text(cellValue(cells, "受験回数", "実施回数", "解答回数", "回答回数", "Attempts", "Number of attempts"))
	if end == nil && period == nil && instructions == nil && status == nil && item.TimeLimit == "" && item.Attempts == "" {
		return nil, fmt.Errorf("%w: activity overview fields are missing", ErrStructure)
	}
	if s := text(status); s != "" {
		item.Status = s
	}
	item.Period = text(period)
	dates := datePattern.FindAllString(item.Period, -1)
	if end != nil {
		item.Deadline = parseDate(text(end))
		if item.Period == "" {
			item.Period = text(end)
		}
	} else if len(dates) > 1 || len(dates) == 1 && (strings.Contains(item.Period, "まで") || strings.HasPrefix(strings.ToLower(item.Period), "until")) {
		item.Deadline = parseDate(dates[len(dates)-1])
	}
	item.Content = paragraphText(instructions)
	return &item, nil
}
