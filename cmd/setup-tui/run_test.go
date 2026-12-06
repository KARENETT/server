package main

import (
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// testRenderer switches the package renderer to a profile-stable
// (colors off) renderer so View output is deterministic in tests.
func testRenderer() {
	rend = lipgloss.NewRenderer(io.Discard, termenv.WithProfile(termenv.Ascii))
	colorize = false
	pal = darkPal
}

// drive builds the picker from the standard payload, sizes it and feeds the
// key messages in order, returning the confirmed ID ("0" after quit keys,
// "" when the menu is still open).
func drive(t *testing.T, rows int, events ...tea.KeyMsg) string {
	t.Helper()
	testRenderer()
	m, err := parseMenu(strings.NewReader(validMenuPayload()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = 100, rows
	for _, e := range events {
		next, _ := p.Update(e)
		p = next.(*picker)
		if p.quit {
			break
		}
	}
	return p.choice
}

func keyPress(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestPickerEnterConfirmsHighlighted(t *testing.T) {
	// Highlight the second item with one down, confirm with Enter.
	if got := drive(t, 30, keyPress(tea.KeyDown), keyPress(tea.KeyEnter)); got != "4" {
		t.Errorf("want 4, got %q", got)
	}
}

func TestPickerArrowCycle(t *testing.T) {
	// One up from the first row wraps to the last item.
	if got := drive(t, 30, keyPress(tea.KeyUp), keyPress(tea.KeyEnter)); got != "0" {
		t.Errorf("want 0, got %q", got)
	}
}

func TestPickerDigitEnter(t *testing.T) {
	if got := drive(t, 30, runeKey('4'), keyPress(tea.KeyEnter)); got != "4" {
		t.Errorf("want 4, got %q", got)
	}
}

func TestPickerDigitAndEnterConfirmSame(t *testing.T) {
	if got := drive(t, 30, runeKey('0'), keyPress(tea.KeyEnter)); got != "0" {
		t.Errorf("want 0, got %q", got)
	}
}

func TestPickerQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		if got := drive(t, 30, keyPress(k)); got != chooseQuit {
			t.Errorf("key %v: want %q, got %q", k, chooseQuit, got)
		}
	}
	if got := drive(t, 30, runeKey('q')); got != chooseQuit {
		t.Errorf("q: want %q, got %q", chooseQuit, got)
	}
}

func TestPickerUnknownDigitKeepsMenuOpen(t *testing.T) {
	testRenderer()
	m, err := parseMenu(strings.NewReader(validMenuPayload()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = 100, 30
	p.Update(runeKey('9'))
	p.Update(keyPress(tea.KeyEnter))
	if p.quit || p.choice != "" {
		t.Fatalf("unknown digit must keep the menu open (quit=%v choice=%q)", p.quit, p.choice)
	}
	next, _ := p.Update(keyPress(tea.KeyEsc))
	p = next.(*picker)
	if p.choice != chooseQuit {
		t.Errorf("Esc after unknown digit: want %q, got %q", chooseQuit, p.choice)
	}
}

func TestPickerBackspaceEditsDigits(t *testing.T) {
	testRenderer()
	m, _ := parseMenu(strings.NewReader(validMenuPayload()))
	p := newPicker(m)
	p.width, p.height = 100, 30
	p.Update(runeKey('4'))
	p.Update(runeKey('7'))
	if !strings.Contains(p.View(), "нет пункта 47") {
		t.Errorf("typed digits must show in the keyboard bar: %s", p.View())
	}
	p.Update(keyPress(tea.KeyBackspace))
	next, _ := p.Update(keyPress(tea.KeyEnter))
	if got := next.(*picker).choice; got != "4" {
		t.Errorf("want 4 after Backspace, got %q", got)
	}
}

func TestPickerArrowsClearDigits(t *testing.T) {
	testRenderer()
	m, _ := parseMenu(strings.NewReader(validMenuPayload()))
	p := newPicker(m)
	p.width, p.height = 100, 30
	p.Update(runeKey('7')) // highlights id 7
	p.Update(keyPress(tea.KeyDown))
	next, _ := p.Update(keyPress(tea.KeyEnter))
	// Digits were cleared, so Enter confirms the row the arrow moved to.
	if got := next.(*picker).choice; got != "0" {
		t.Errorf("digits must clear on arrow keys; want 0, got %q", got)
	}
}

func TestPickerGroupedDigitsJumpTogether(t *testing.T) {
	testRenderer()
	m, err := parseMenu(strings.NewReader(nulJoin(
		frameIntro("Меню"), "prompt", "",
		"4", " 4. A", "normal",
		"20", "20. B", "normal",
		"0", " 0. Выход", "normal",
	)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = 100, 30
	next, _ := p.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("20")})
	p = next.(*picker)
	next, _ = p.Update(keyPress(tea.KeyEnter))
	if got := next.(*picker).choice; got != "20" {
		t.Errorf("grouped runes %q must confirm id 20, got %q", string([]rune("20")), got)
	}
}
