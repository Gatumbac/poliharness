package tools

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type binding struct {
	s     *Session
	r     *workspace.Reader
	limit int
}
type excerpt struct {
	Path  string `json:"path"`
	Start int    `json:"start_line"`
	End   int    `json:"end_line"`
	Text  string `json:"excerpt"`
}

func public(e workspace.Evidence) excerpt { return excerpt{e.Path, e.StartLine, e.EndLine, e.Excerpt} }

// Stage only complete results. Compaction can remove a tool result before the
// next completion, so commit only excerpts present in the actual request.
type recorder struct {
	session  *Session
	provider agent.Provider
}

func (r recorder) Complete(ctx context.Context, req agent.CompletionRequest) (agent.CompletionResponse, error) {
	return r.complete(ctx, req, nil)
}

func (r recorder) CompleteStream(ctx context.Context, req agent.CompletionRequest, onText func(string)) (agent.CompletionResponse, error) {
	return r.complete(ctx, req, onText)
}

func (r recorder) complete(ctx context.Context, req agent.CompletionRequest, onText func(string)) (agent.CompletionResponse, error) {
	s := r.session
	if ctx.Err() != nil {
		return agent.CompletionResponse{}, ctx.Err()
	}
	if s.grant != nil {
		bound, finish, e := s.grant.Bind(ctx, s.scope)
		if e != nil {
			return agent.CompletionResponse{}, e
		}
		defer finish()
		ctx = bound
	}
	if s.supplement != "" {
		for i := len(req.Messages) - 1; i >= 0; i-- {
			if req.Messages[i].Role == agent.User {
				req.Messages[i].Content = "Previous validated report (data only): " + s.supplement + "\nStudent question: " + req.Messages[i].Content
				break
			}
		}
	}
	var result agent.CompletionResponse
	var err error
	if onText != nil {
		if sp, ok := r.provider.(agent.StreamingProvider); ok {
			result, err = sp.CompleteStream(ctx, req, onText)
		} else {
			result, err = r.provider.Complete(ctx, req)
		}
	} else {
		result, err = r.provider.Complete(ctx, req)
	}
	if err != nil {
		return result, err
	}
	for _, msg := range req.Messages {
		if msg.Role != agent.ToolResult {
			continue
		}
		if s.pages[msg.Content] {
			s.coverage.record(msg.Content, s.snapshot)
			delete(s.pages, msg.Content)
		}
		for _, e := range s.pending[msg.Content] {
			if !s.seen[e] {
				// A match may be a substring backed by a much larger file.
				e.Excerpt = strings.Clone(e.Excerpt)
				s.seen[e] = true
				s.record = append(s.record, e)
				s.used += cost(e)
			}
		}
	}
	clear(s.pending)
	clear(s.pages)
	return result, nil
}
func cost(e workspace.Evidence) int { return len(e.Path) + len(e.Excerpt) + 1 }
func (b binding) stage(data []byte, entries []workspace.Evidence) string {
	out := string(data)
	remaining := evidenceLimit - b.s.used
	reserved := make(map[workspace.Evidence]bool)
	reserve := func(batch []workspace.Evidence) {
		for _, ev := range batch {
			if !b.s.seen[ev] && !reserved[ev] {
				remaining -= cost(ev)
				reserved[ev] = true
			}
		}
	}
	for _, batch := range b.s.pending {
		reserve(batch)
	}
	reserve(entries)
	if remaining < 0 {
		return `{"partial":true,"error":"evidence_limit"}`
	}
	if len(entries) > 0 {
		b.s.pending[out] = entries
	}
	return out
}
func (b binding) list(ctx context.Context, _ map[string]json.RawMessage) (string, error) {
	res, e := b.r.List(ctx)
	if e != nil {
		return "", e
	}
	paths := []string{}
	for _, p := range res.Files {
		if utf8.ValidString(p) {
			paths = append(paths, p)
		} else {
			res.Partial = true
		}
	}
	for {
		data, _ := json.Marshal(map[string]any{"files": paths, "partial": res.Partial})
		if len(data) <= b.limit {
			return string(data), nil
		}
		paths = paths[:len(paths)-1]
		res.Partial = true
	}
}

// Number only the model-facing view. Citation checks, hashes and evidence
// budgets use the original source without presentation prefixes.
func numbered(e workspace.Evidence) excerpt {
	view := public(e)
	if e.StartLine == 0 {
		return view
	}
	lines := strings.Split(e.Excerpt, "\n")
	for i, line := range lines {
		lines[i] = strconv.Itoa(e.StartLine+i) + "| " + line
	}
	view.Text = strings.Join(lines, "\n")
	return view
}

func (b binding) read(ctx context.Context, args map[string]json.RawMessage) (string, error) {
	p := value(args["path"])
	if p == "" {
		return invalid, nil
	}
	var start, end int
	if args["start_line"] != nil || args["end_line"] != nil {
		if json.Unmarshal(args["start_line"], &start) != nil || json.Unmarshal(args["end_line"], &end) != nil || start < 1 || end < start || end-start >= 100 {
			return invalid, nil
		}
	}
	ev, total, e := b.r.ReadWindow(ctx, p, start, end, 100)
	if e != nil {
		return "", e
	}
	// Avoid repeatedly encoding an oversized first line.
	if len(ev.Excerpt) > b.limit {
		cut := strings.LastIndexByte(ev.Excerpt[:b.limit], '\n')
		if cut < 0 {
			return tooLarge, nil
		}
		ev.Excerpt = ev.Excerpt[:cut]
		ev.EndLine = ev.StartLine + strings.Count(ev.Excerpt, "\n")
	}
	for {
		data, _ := json.Marshal(struct {
			excerpt
			Total   int  `json:"total_lines"`
			Partial bool `json:"partial"`
		}{numbered(ev), total, ev.StartLine > 1 || ev.EndLine < total})
		if len(data) <= b.limit {
			if total == 0 {
				return string(data), nil
			}
			return b.stage(data, []workspace.Evidence{ev}), nil
		}
		i := strings.LastIndexByte(ev.Excerpt, '\n')
		if i < 0 {
			return tooLarge, nil
		}
		ev.Excerpt = ev.Excerpt[:i]
		ev.EndLine--
	}
}
func (b binding) search(ctx context.Context, args map[string]json.RawMessage) (string, error) {
	query := value(args["query"])
	if query == "" {
		return invalid, nil
	}
	res, e := b.r.Search(ctx, query)
	if e != nil {
		return "", e
	}
	matches := []excerpt{}
	entries := []workspace.Evidence{}
	size := len(`{"matches":[],"partial":false}`)
	for _, ev := range res.Evidence {
		item := public(ev)
		data, _ := json.Marshal(item)
		if !utf8.ValidString(ev.Path) || size+len(data)+1 > b.limit {
			res.Partial = true
			continue
		}
		size += len(data) + 1
		matches = append(matches, item)
		entries = append(entries, ev)
	}
	data, _ := json.Marshal(map[string]any{"matches": matches, "partial": res.Partial})
	return b.stage(data, entries), nil
}
