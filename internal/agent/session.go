package agent

// Session is owned by one sequential conversation.
type Session struct {
	agent   *Agent
	history []Message
	stats   Stats
}

func (a *Agent) NewSession() *Session  { return &Session{agent: a} }
func (s *Session) Reset()              { s.history = nil; s.stats = Stats{} }
func (s *Session) Messages() []Message { return clone(s.history) }
func (s *Session) Stats() Stats {
	v := s.stats
	if v.Usage != nil {
		u := *v.Usage
		v.Usage = &u
	}
	if v.CostUSD != nil {
		c := *v.CostUSD
		v.CostUSD = &c
	}
	return v
}

// The byte threshold is advisory. Preserve protocol metadata and recent context.
func compact(ms []Message, budget int) bool {
	const marker = "[compacted]"
	for _, m := range ms {
		budget -= len(m.Content)
		for _, c := range m.Calls {
			budget -= len(c.Arguments)
		}
	}
	changed := false
	for i := 0; i < len(ms)-4 && budget < 0; i++ {
		m := &ms[i]
		if m.Role == ToolResult && len(m.Content) > len(marker) {
			budget += len(m.Content) - len(marker)
			m.Content = marker
			changed = true
		}
	}
	return changed
}
