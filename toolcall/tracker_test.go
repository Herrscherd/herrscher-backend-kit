package toolcall_test

import (
	"bytes"
	"log/slog"
	"strconv"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/toolcall"
)

func callID(index int) string {
	return "call-" + strconv.Itoa(index)
}

func TestACallOpensAndClosesOnce(t *testing.T) {
	var calls toolcall.Tracker
	if !calls.Begin("a", "Bash") {
		t.Fatal("the first start opened nothing")
	}
	if calls.Begin("a", "Read") {
		t.Fatal("a second start opened an ID already open")
	}
	if tool, isOpen := calls.Finish("a"); !isOpen || tool != "Bash" {
		t.Fatalf("Finish = %q, %v, want the tool of the first start", tool, isOpen)
	}
	if _, isOpen := calls.Finish("a"); isOpen {
		t.Fatal("a second end closed a call already closed")
	}
	if calls.Begin("a", "Bash") {
		t.Fatal("a start opened an ID already closed")
	}
}

func TestAStartThatCarriesNoLifecycle(t *testing.T) {
	for name, tc := range map[string]struct {
		callID, tool string
		isReserved   bool
	}{
		"no ID":     {"", "Bash", false},
		"long ID":   {strings.Repeat("a", toolcall.MaxIDBytes+1), "Bash", false},
		"no name":   {"a", "", true},
		"long name": {"a", strings.Repeat("b", toolcall.MaxNameBytes+1), true},
	} {
		t.Run(name, func(t *testing.T) {
			var calls toolcall.Tracker
			if calls.Begin(tc.callID, tc.tool) {
				t.Fatal("Begin = true, want no lifecycle")
			}
			if got := calls.IsSeen(tc.callID); got != tc.isReserved {
				t.Fatalf("IsSeen = %v, want %v", got, tc.isReserved)
			}
			if _, isOpen := calls.Finish(tc.callID); isOpen {
				t.Fatal("the refused start left an open call")
			}
		})
	}
}

func TestTheLongestIDAndNameAreFollowed(t *testing.T) {
	var calls toolcall.Tracker
	if !calls.Begin(strings.Repeat("a", toolcall.MaxIDBytes), strings.Repeat("b", toolcall.MaxNameBytes)) {
		t.Fatal("Begin = false at the limits")
	}
}

func TestAReservedIDNeverOpens(t *testing.T) {
	var calls toolcall.Tracker
	if !calls.Reserve("a") || calls.Reserve("a") {
		t.Fatal("an ID must be reserved once")
	}
	if calls.Begin("a", "Bash") {
		t.Fatal("a start opened a reserved ID")
	}
}

func TestOpenCallsAreBounded(t *testing.T) {
	logs := captureLogs(t)
	var calls toolcall.Tracker
	for index := range toolcall.MaxOpen {
		if !calls.Begin(callID(index), "Bash") {
			t.Fatalf("call %d was refused under the bound", index)
		}
	}
	for index := range 2 {
		if calls.Begin(callID(toolcall.MaxOpen+index), "Bash") {
			t.Fatal("a call opened past the bound")
		}
	}
	assertWarnedOnce(t, logs, "bound=max_open limit=256")
	calls.Finish(callID(0))
	if calls.Begin(callID(toolcall.MaxOpen), "Bash") {
		t.Fatal("a refused ID opened once a place was free")
	}
	if !calls.Begin("fresh", "Bash") {
		t.Fatal("a new ID was refused while a place was free")
	}
}

func TestSeenIDsAreBounded(t *testing.T) {
	logs := captureLogs(t)
	var calls toolcall.Tracker
	for index := range toolcall.MaxSeen {
		if !calls.Begin(callID(index), "Bash") {
			t.Fatalf("call %d was refused under the bound", index)
		}
		calls.Finish(callID(index))
	}
	for index := range 2 {
		if calls.Begin(callID(toolcall.MaxSeen+index), "Bash") {
			t.Fatal("a call opened past the bound")
		}
	}
	assertWarnedOnce(t, logs, "bound=max_seen limit=4096")
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	return &logs
}

func assertWarnedOnce(t *testing.T, logs *bytes.Buffer, bound string) {
	t.Helper()
	if got := logs.String(); strings.Count(got, "level=WARN") != 1 || !strings.Contains(got, bound) {
		t.Fatalf("logs = %q, want one warning with %q", got, bound)
	}
}
