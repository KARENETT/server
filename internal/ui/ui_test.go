package ui

import (
	"bytes"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func menuItems(ids ...string) []Item {
	items := make([]Item, len(ids))
	for i, id := range ids {
		items[i] = Item{ID: id, Label: "пункт " + id}
	}
	return items
}

func TestParseIDsOrderDuplicatesAndRanges(t *testing.T) {
	items := menuItems("3", "4", "5", "6", "7", "10", "26")
	ids, warnings := parseIDs(items, "10 3 5-3 10")
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	want := []string{"10", "3", "5", "4"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}

func TestParseIDsClampsRangesToOfferedSpan(t *testing.T) {
	items := menuItems("3", "4", "5", "25", "26")
	ids, warnings := parseIDs(items, "1-999999999")
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	want := []string{"3", "4", "5", "25", "26"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}

func TestParseIDsInvalidTokensDoNotRunWrongItems(t *testing.T) {
	items := menuItems("3", "4", "5")
	ids, warnings := parseIDs(items, "abc 0 6 3--2 4 25-26")
	if !reflect.DeepEqual(ids, []string{"4"}) {
		t.Fatalf("ids = %v, want [4]", ids)
	}
	if len(warnings) != 5 {
		t.Fatalf("warnings = %v, want 5 entries", warnings)
	}
	for _, w := range warnings {
		if !strings.Contains(w, "abc") && !strings.Contains(w, "0") &&
			!strings.Contains(w, "6") && !strings.Contains(w, "3--2") && !strings.Contains(w, "25-26") {
			t.Fatalf("warning %q does not name the bad token", w)
		}
	}
}

func TestFitViewportAccountsGroupsAndBounds(t *testing.T) {
	items := []Item{
		{ID: "1", Label: "a", Group: "g1"},
		{ID: "2", Label: "b", Group: "g1"},
		{ID: "3", Label: "c", Group: "g2"},
		{ID: "4", Label: "d", Group: "g2"},
	}
	// Four rows: two groups plus two items is all that fits.
	if v := fitViewport(items, 0, 4); v != 2 {
		t.Fatalf("fitViewport = %d, want 2", v)
	}
	// Window slides to the end while staying inside the budget.
	v, first := (&keyboardSession{avail: 3}).scroll(items, 3, 0)
	if v < 1 || first+max(v, 1) <= 3 {
		t.Fatalf("scroll did not reach item 4: v=%d first=%d", v, first)
	}
	if v+groupHeaders(items[first:first+v]) > 3 {
		t.Fatalf("window overflows budget: v=%d first=%d", v, first)
	}
}

func TestRenderMenuManyMarksAndHints(t *testing.T) {
	items := menuItems("3", "4", "5")
	out := renderMenuMany(modeBoxed, 80, "Т", "", items[1:], 0, map[string]bool{"5": true}, "")
	if !strings.Contains(out, "[x] 5.") || !strings.Contains(out, "[ ] 4.") {
		t.Fatalf("checkbox marks missing:\n%s", out)
	}
	if !strings.Contains(out, manyHelpText) {
		t.Fatalf("multi-select hint missing under NO_COLOR:\n%s", out)
	}
	if strings.Contains(out, titleHelpText) {
		t.Fatalf("single-select hint leaked into multi menu:\n%s", out)
	}
}

func TestRenderMenuManyColorsMarkedRows(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	defer lipgloss.SetColorProfile(termenv.Ascii)

	items := menuItems("3", "4", "5")
	out := renderMenuMany(modeColor, 80, "Т", "", items, 0, map[string]bool{"3": true, "4": true}, "")
	if !strings.Contains(out, "[x] 4.") || !strings.Contains(out, "[ ] 5.") {
		t.Fatalf("checkbox marks missing:\n%s", out)
	}
	focusedMarked := rowOf(t, out, "▸ [x] 3")
	// Bold may merge with the color into one escape ("\x1b[1;38;5;…m").
	if !strings.Contains(focusedMarked, "\x1b[1") {
		t.Fatalf("focused marked row lost the cursor emphasis:\n%s", focusedMarked)
	}
	marked := rowOf(t, out, "[x] 4.")
	if colorSeq(marked) == "" || colorSeq(marked) != colorSeq(focusedMarked) {
		t.Fatalf("marked rows are not one green: focused %q, other %q",
			colorSeq(focusedMarked), colorSeq(marked))
	}
	// Border escapes share the row line, so only look at the row's own text.
	unmarked := rowOf(t, out, "[ ] 5.")
	unmarked = unmarked[strings.Index(unmarked, "[ ] 5."):]
	if j := strings.Index(unmarked, "\x1b"); j >= 0 {
		unmarked = unmarked[:j] // stop before the closing border escape
	}
	if c := colorSeq(unmarked); c != "" {
		t.Fatalf("unmarked row unexpectedly colored %q", c)
	}
}

func TestRenderMenuManyStaysLegibleWithoutColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.Ascii)

	out := renderMenuMany(modeBoxed, 80, "Т", "", menuItems("3", "4"), 0,
		map[string]bool{"3": true, "4": true}, "")
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("NO_COLOR menu emitted escape codes:\n%s", out)
	}
	if !strings.Contains(out, "[x] 4.") {
		t.Fatalf("checkbox mark missing under NO_COLOR:\n%s", out)
	}
}

// rowOf returns the rendered line containing the given checkbox prefix.
func rowOf(t *testing.T, out, want string) string {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, want) {
			return line
		}
	}
	t.Fatalf("no row contains %q in:\n%s", want, out)
	return ""
}

// colorSeq extracts the first foreground-color escape of a line, if any.
func colorSeq(line string) string {
	m := colorSeqRe.FindString(line)
	return m
}

var colorSeqRe = regexp.MustCompile(`\x1b\[38;[0-9;]*m`)

func TestClearNonTTYIsNoop(t *testing.T) {
	var buf bytes.Buffer
	Clear(&buf)
	if buf.Len() != 0 {
		t.Fatalf("Clear wrote %q to non-tty output", buf.String())
	}
}

func TestCheckedIDsMenuOrder(t *testing.T) {
	items := menuItems("3", "4", "5")
	ids := checkedIDs(items, map[string]bool{"5": true, "3": true})
	if !reflect.DeepEqual(ids, []string{"3", "5"}) {
		t.Fatalf("checkedIDs = %v", ids)
	}
}
