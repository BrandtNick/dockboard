package logs

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSearchFindsAndCounts(t *testing.T) {
	h := open(t)
	h.send("GET /health 200", "POST /login 500", "GET /health 200", "error: db down")

	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	if !h.m.CapturingInput() {
		t.Fatal("search box should capture keys")
	}
	h.typeText("HEALTH")
	h.keys(enter)

	if len(h.m.matches) != 2 {
		t.Fatalf("matches = %v, want 2 lines", h.m.matches)
	}
	// Enter picks the last match above the bottom of the screen.
	if got := h.m.currentLine(); got != 2 {
		t.Fatalf("current match on line %d, want 2", got)
	}
	if !strings.Contains(h.screen(), "/HEALTH 2 of 2") {
		t.Fatalf("status missing match summary:\n%s", h.screen())
	}
	if h.m.follow {
		t.Fatal("jumping to a match should pause follow")
	}
}

// markedLines returns the screen lines that carry the current-match marker.
func markedLines(h *harness) []string {
	var marked []string
	for _, line := range strings.Split(h.screen(), "\n") {
		if strings.HasPrefix(line, "▶") {
			marked = append(marked, strings.TrimRight(line, " "))
		}
	}
	return marked
}

func TestCurrentMatchLineMarked(t *testing.T) {
	h := open(t)
	h.send("alpha", "beta", "alpha again")
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("alpha")
	h.keys(enter) // current: "alpha again"
	if m := markedLines(h); len(m) != 1 || !strings.HasSuffix(m[0], "alpha again") {
		t.Fatalf("want only the current match's line marked, got %q", m)
	}
	h.keys(tea.KeyPressMsg{Code: 'n', Text: "n"}) // wraps to "alpha"
	if m := markedLines(h); len(m) != 1 || !strings.HasSuffix(m[0], " alpha") {
		t.Fatalf("marker should move with n, got %q", m)
	}
}

func TestHighlightsWhileTyping(t *testing.T) {
	h := open(t)
	h.send("GET /health", "POST /login", "GET /health")
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("heal")
	if len(h.m.matches) != 2 {
		t.Fatalf("matches while typing = %v, want 2 before enter", h.m.matches)
	}
	if !strings.Contains(h.screen(), "2 matches") {
		t.Fatalf("live count missing:\n%s", h.screen())
	}
	if !strings.Contains(h.m.rendered[0], "\x1b[") || !strings.Contains(ansi.Strip(h.m.rendered[0]), "GET /health") {
		t.Fatal("matching line should already be highlighted")
	}
	h.typeText("zzz")
	if !strings.Contains(h.screen(), "no matches") {
		t.Fatalf("expected no matches:\n%s", h.screen())
	}
	h.keys(esc)
	if h.m.query != "" || len(h.m.matches) != 0 {
		t.Fatal("esc while typing should clear the search")
	}
}

func TestNextPrevWrapAround(t *testing.T) {
	h := open(t)
	h.send("a x", "b", "c x", "d x")
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("x")
	h.keys(enter) // line 3, match 3 of 3

	h.keys(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if got := h.m.currentLine(); got != 0 {
		t.Fatalf("n from the last match gave line %d, want wrap to 0", got)
	}
	h.keys(tea.KeyPressMsg{Code: 'N', Text: "N"})
	if got := h.m.currentLine(); got != 3 {
		t.Fatalf("N gave line %d, want 3", got)
	}
}

func TestNewLinesAddMatches(t *testing.T) {
	h := open(t)
	h.send("warn one")
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("warn")
	h.keys(enter)
	h.send("info", "WARN two")
	if len(h.m.matches) != 2 || h.m.matches[1] != 2 {
		t.Fatalf("matches = %v, want [0 2]", h.m.matches)
	}
}

func TestMatchesShiftWhenOldLinesDrop(t *testing.T) {
	h := open(t)
	h.m.query = "needle"
	h.send("needle")
	lines := numbered(maxBatch)
	for range 5 {
		h.send(lines...)
	}
	h.send("needle again")
	// The first needle was dropped; only the newest remains, at the end.
	if len(h.m.matches) != 1 || h.m.matches[0] != maxLines-1 {
		t.Fatalf("matches = %v, want [%d]", h.m.matches, maxLines-1)
	}
}

func TestEscClearsSearch(t *testing.T) {
	h := open(t)
	h.send("abc")
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("b")
	h.keys(enter)
	if !h.m.WantsEsc() {
		t.Fatal("an active search should claim esc")
	}
	h.m.ClearSearch()
	if h.m.WantsEsc() || h.m.query != "" || len(h.m.matches) != 0 {
		t.Fatal("ClearSearch should reset the search")
	}

	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("zzz")
	h.keys(esc)
	if h.m.CapturingInput() || h.m.query != "" {
		t.Fatal("esc in the search box should close it without searching")
	}
}

func TestHighlightMarksEveryOccurrence(t *testing.T) {
	h := open(t)
	h.m.query = "ab"
	plain := []rune(ansi.Strip(h.m.highlight("xAbyab", false)))
	if string(plain) != "xAbyab" {
		t.Fatalf("highlight changed the text: %q", string(plain))
	}
	if n := strings.Count(h.m.highlight("xAbyab", false), "\x1b["); n < 3 {
		t.Fatalf("expected styled segments for both matches, got %d escapes", n)
	}
}

func TestSearchWithWrapJumpsToRightRow(t *testing.T) {
	h := open(t)
	long := strings.Repeat("y", 150) // wraps to 3 rows at width 60
	h.send(long, long, long, long, "target", "z", "z", "z", "z", "z", "z", "z", "z")
	h.keys(tea.KeyPressMsg{Code: 'w', Text: "w"})
	h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
	h.typeText("target")
	h.keys(enter)
	if !strings.Contains(h.screen(), "target") {
		t.Fatalf("wrapped view should scroll to the match:\n%s", h.screen())
	}
}
