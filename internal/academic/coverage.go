package academic

import "errors"

var ErrUnavailable = errors.New("academic data unavailable")

type CourseIssue struct {
	CourseID string `json:"courseId"`
	Reason   string `json:"reason"`
}

type Coverage struct {
	Total  int           `json:"totalCourses"`
	Loaded int           `json:"loadedCourses"`
	Issues []CourseIssue `json:"issues"`
}

func (c Coverage) Partial() bool { return c.Loaded > 0 && c.Loaded < c.Total }
func (c Coverage) Reason(id string) string {
	for _, issue := range c.Issues {
		if issue.CourseID == id {
			return issue.Reason
		}
	}
	return ""
}

type TaskResult struct {
	Tasks    []Assignment
	Coverage Coverage
}

func issueReason(err error) string {
	switch {
	case errors.Is(err, ErrForbidden):
		return "forbidden"
	case errors.Is(err, ErrNotFound):
		return "not_found"
	default:
		return "unavailable"
	}
}
