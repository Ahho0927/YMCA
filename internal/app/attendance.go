package app

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"ymca/internal/lms"
)

func (a *App) attendanceCommand(selector string) *cobra.Command {
	return &cobra.Command{
		Use:   "attendance",
		Short: "Register attendance with the course attendance password",
		Long:  "Open the LMS attendance dialog for this course and submit the password entered at the hidden prompt.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if selector == "*" {
				return usageError{errors.New("attendance requires one course ID or lecture code")}
			}
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return errors.New("attendance requires an interactive terminal")
			}
			var course lms.Course
			err := a.withClient(cmd.Context(), func(c *lms.Client) error {
				id, err := c.ResolveCourse(selector, func(s string) { fmt.Fprintln(a.err, safeText(s)) })
				if err != nil {
					return err
				}
				return c.SubmitAttendance(id, func(current lms.Course) (string, error) {
					course = current
					fmt.Fprintf(a.err, "Course: %s [%s]\n", safeText(course.Name), safeText(course.ID))
					return a.secret("Attendance password: ")
				})
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.print(map[string]any{"registered": true, "course_id": course.ID})
			}
			a.line("Attendance registered for %s [%s].", course.Name, course.ID)
			return nil
		},
	}
}
