// Package toolcall follows the tool calls a CLI announces during one turn.
//
// It owns which start opens a lifecycle and which end closes it: an ID opens once,
// and what a turn may hold is bounded, since the IDs come from the CLI. The names,
// the outcomes and the events belong to the backend. It is made for the cursor,
// grok, antigravity, codex and claude backends.
package toolcall

import "log/slog"

const (
	// MaxOpen is the number of calls a turn follows at the same time.
	MaxOpen = 256
	// MaxSeen is the number of call IDs a turn remembers.
	MaxSeen = 4096
	// MaxIDBytes is the size of the longest call ID a turn follows.
	MaxIDBytes = 256
	// MaxNameBytes is the size of the longest tool name a turn follows.
	MaxNameBytes = 256
)

// Tracker follows the calls of one turn. The zero value is ready to use, and a new
// turn takes a new one. It is not safe for concurrent use.
type Tracker struct {
	open                map[string]string
	seen                map[string]struct{}
	isOpenBoundReported bool
	isSeenBoundReported bool
}

// Reserve takes callID for the turn, so that no later start opens it. It returns
// false for an ID that is empty, longer than [MaxIDBytes] or already seen, and once
// [MaxSeen] IDs are.
func (t *Tracker) Reserve(callID string) bool {
	if callID == "" || len(callID) > MaxIDBytes || t.IsSeen(callID) {
		return false
	}
	if len(t.seen) >= MaxSeen {
		warnOnce(&t.isSeenBoundReported, "max_seen", MaxSeen)
		return false
	}
	if t.seen == nil {
		t.seen = make(map[string]struct{})
	}
	t.seen[callID] = struct{}{}
	return true
}

// Begin reserves callID and opens a call of tool under it. It returns false when
// the start carries no lifecycle: the ID cannot be reserved, the name is empty or
// longer than [MaxNameBytes], or [MaxOpen] calls are open. An ID refused for its
// name or for the open calls stays reserved.
func (t *Tracker) Begin(callID, tool string) bool {
	if !t.Reserve(callID) || tool == "" || len(tool) > MaxNameBytes {
		return false
	}
	if len(t.open) >= MaxOpen {
		warnOnce(&t.isOpenBoundReported, "max_open", MaxOpen)
		return false
	}
	if t.open == nil {
		t.open = make(map[string]string)
	}
	t.open[callID] = tool
	return true
}

// Finish closes the open call callID and returns its tool. It returns false for a
// call that is not open.
func (t *Tracker) Finish(callID string) (string, bool) {
	tool, isOpen := t.open[callID]
	delete(t.open, callID)
	return tool, isOpen
}

// IsSeen reports whether callID was reserved in the turn, open or not.
func (t *Tracker) IsSeen(callID string) bool {
	_, isSeen := t.seen[callID]
	return isSeen
}

func warnOnce(isReported *bool, bound string, limit int) {
	if *isReported {
		return
	}
	*isReported = true
	slog.Warn("tool calls reach a bound of the turn, later starts carry no lifecycle", "bound", bound, "limit", limit)
}
