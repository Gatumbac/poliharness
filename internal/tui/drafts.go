package tui

import "github.com/Gatumbac/poliharness/internal/interaction"

// The working directory is fixed for the lifetime of this model.
type draftKey struct{ source, account, mode, course, task string }
type editorDraft struct {
	text   string
	cursor int
}

func (m *model) draftKey(q interaction.Request) draftKey {
	r := q.Review
	return draftKey{m.data.Identity.Source, m.data.Identity.Account, string(r.Mode), r.Course, r.Assignment}
}
func (m *model) saveDraft() {
	c := &m.chat
	if c.manual || c.draft == "" {
		return
	}
	if m.drafts == nil {
		m.drafts = make(map[draftKey]editorDraft)
	}
	m.drafts[m.draftKey(c.request())] = editorDraft{c.draft, c.cursor}
}
func (m *model) restoreDraft() {
	k := m.draftKey(m.chat.request())
	if d, ok := m.drafts[k]; ok {
		m.chat.draft, m.chat.cursor = d.text, d.cursor
		delete(m.drafts, k)
	}
}
