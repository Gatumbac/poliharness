package academic_test

import (
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
	"github.com/Gatumbac/poliharness/internal/demo"
)

func TestReaders(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	t.Run("demo", func(t *testing.T) {
		at.RunReaderContract(t, func(*testing.T) a.Source { return demo.NewCoursework(now) }, at.Inventory{"research": {"proposal-01", "draft"}, "programming": {"inventory-01", "draft", "tests"}, "information": {"analysis", "diagram"}})
	})
	t.Run("synthetic", func(t *testing.T) {
		at.RunReaderContract(t, func(*testing.T) a.Source { return at.New(now) }, at.Inventory{"history": {"report"}, "biology": {"report", "notes"}, "statistics": {"revision"}, "literature": {"9007199254740993"}, "communication": {"talk"}, "ethics": {}})
	})
}
