package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// checklistPayload is the standard checklist: a group heading, required
// items (tone normal, checked by default) and the optional Beszel item
// (tone accent, unchecked by default). No id-0 item — not required here.
func checklistPayload() string {
	return nulJoin(
		frameIntro("KARENET · Автоустановка", "Статус: ок"),
		"Отметьте компоненты",
		"",
		"", "Компоненты", "normal",
		"1", "Настройки RemnaNode", "normal",
		"4", "Beszel", "accent",
		"7", "Мониторинг", "normal",
	)
}

// openChecklist parses and builds the picker with a colorless renderer.
func openChecklist(t *testing.T, payload string) *picker {
	t.Helper()
	testRenderer()
	m, err := parseChecklist(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = 100, 30
	return p
}

// press sends a key to p, returning the advanced model.
func press(p *picker, msg tea.Msg) *picker {
	next, _ := p.Update(msg)
	return next.(*picker)
}

func TestChecklistDefaultsCheckedByTone(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	for i, e := range p.menu.items {
		if e.id == "" {
			continue
		}
		want := e.tone != toneAccent
		if p.checked[i] != want {
			t.Errorf("item %q (tone %s): want checked=%v, got %v", e.label, e.tone, want, p.checked[i])
		}
	}
}

func TestChecklistParseNeedsNoQuitItem(t *testing.T) {
	// The same triples without id 0 must parse in checklist mode (and must
	// keep failing in single-choice mode).
	if _, err := parseChecklist(strings.NewReader(checklistPayload())); err != nil {
		t.Errorf("checklist must accept a payload without id 0: %v", err)
	}
	if _, err := parseMenu(strings.NewReader(checklistPayload())); err != errNoQuitItem {
		t.Errorf("single-choice menu without id 0 must fail, got %v", err)
	}
}

func TestChecklistRejectsUnusableRows(t *testing.T) {
	for _, tt := range []struct {
		payload string
		want    error
	}{
		{nulJoin("Title", "Prompt", "", "", "Heading", "normal"), errEmptyChecklist},
		{nulJoin("Title", "Prompt", "", "0", "Quit", "normal"), errChecklistQuitID},
	} {
		if _, err := parseChecklist(strings.NewReader(tt.payload)); err != tt.want {
			t.Errorf("want %v, got %v", tt.want, err)
		}
	}
}

func TestChecklistToggleTwiceRestoresDefault(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	// Move from "1" down to the optional Beszel and toggle it on, then off.
	p = press(p, keyPress(tea.KeyDown))
	p = press(p, keyPress(tea.KeySpace))
	if !p.checked[p.sels[p.sel]] {
		t.Error("Space must check the highlighted optional item")
	}
	if got := strings.Join(p.selectedIDs(), ","); got != "1,4,7" {
		t.Errorf("after checking Beszel want 1,4,7, got %q", got)
	}
	p = press(p, keyPress(tea.KeySpace))
	if p.checked[p.sels[p.sel]] {
		t.Error("second Space must uncheck the item again")
	}
	if got := strings.Join(p.selectedIDs(), ","); got != "1,7" {
		t.Errorf("after toggling twice want 1,7, got %q", got)
	}
}

func TestChecklistEnterCollectsCheckedInOriginalOrder(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	// Uncheck 1, check 4, then jump to the end and uncheck 7: selection is
	// made out of order, the answer must still come out in item order.
	p = press(p, keyPress(tea.KeySpace)) // uncheck 1
	p = press(p, keyPress(tea.KeyDown))  // → 4
	p = press(p, keyPress(tea.KeySpace)) // check 4
	p = press(p, keyPress(tea.KeyDown))  // → 7
	p = press(p, keyPress(tea.KeySpace)) // uncheck 7
	p = press(p, keyPress(tea.KeyEnter))
	if !p.quit {
		t.Fatal("Enter must close the checklist")
	}
	if got := p.choice; got != "4" {
		t.Errorf("want the checked ids in original order, got %q", got)
	}
}

func TestChecklistEnterWithNothingChecked(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	// Uncheck every checked item in order: cursor starts on 1.
	p = press(p, keyPress(tea.KeySpace)) // uncheck 1
	p = press(p, keyPress(tea.KeyDown))  // → 4 (already unchecked)
	p = press(p, keyPress(tea.KeyDown))  // → 7
	p = press(p, keyPress(tea.KeySpace)) // uncheck 7
	p = press(p, keyPress(tea.KeyEnter))
	if !p.quit || p.choice != "" {
		t.Errorf("empty selection must still apply: quit=%v choice=%q", p.quit, p.choice)
	}
	// run() prints nothing for an empty answer; the process exits 0.
}

func TestChecklistCancelKeysReportZero(t *testing.T) {
	for _, k := range []tea.KeyType{tea.KeyEsc, tea.KeyCtrlC} {
		p := openChecklist(t, checklistPayload())
		p = press(p, keyPress(k))
		if !p.quit || p.choice != chooseQuit {
			t.Errorf("key %v: want cancel with %q, got quit=%v choice=%q", k, chooseQuit, p.quit, p.choice)
		}
	}
	p := openChecklist(t, checklistPayload())
	p = press(p, runeKey('q'))
	if !p.quit || p.choice != chooseQuit {
		t.Errorf("q: want cancel with %q, got quit=%v choice=%q", chooseQuit, p.quit, p.choice)
	}
}

func TestChecklistArrowsWrapAndSkipHeadings(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	// One up from the first item wraps to the last.
	p = press(p, keyPress(tea.KeyUp))
	if got := p.menu.items[p.sels[p.sel]].id; got != "7" {
		t.Errorf("up from first item must wrap to the last, got id %q", got)
	}
	// One down wraps back to the first, over the heading.
	p = press(p, keyPress(tea.KeyDown))
	if got := p.menu.items[p.sels[p.sel]].id; got != "1" {
		t.Errorf("down from last item must wrap to the first, got id %q", got)
	}
}

func TestChecklistRendersSquaresLeftOfLabels(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	view := stripANSI(p.View())
	if !strings.Contains(view, "▸ ■ Настройки RemnaNode") {
		t.Errorf("checked cursor row must show ▸ ■ before the label:\n%s", view)
	}
	if !strings.Contains(view, "  □ Beszel") {
		t.Errorf("unchecked optional row must show an empty square:\n%s", view)
	}
	// The heading stays nonselectable, without a checkbox.
	if !strings.Contains(view, "\nКомпоненты\n") || strings.Contains(view, "□ Компоненты") || strings.Contains(view, "■ Компоненты") {
		t.Errorf("group heading must remain a plain nonselectable row:\n%s", view)
	}
}

func TestChecklistKeyboardBarHints(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	bar := stripANSI(p.keyboardBar())
	for _, want := range []string{"Отметьте компоненты", "Space — переключить", "Enter — продолжить", "Esc/q — отмена"} {
		if !strings.Contains(bar, want) {
			t.Errorf("checklist keyboard bar missing %q: %q", want, bar)
		}
	}
}

func TestRegularPickerUnaffectedByChecklist(t *testing.T) {
	// The single-choice picker keeps its contract: one Enter, one ID.
	p := openForView(t, 100, 30, validMenuPayload())
	p = press(p, keyPress(tea.KeyDown))
	p = press(p, keyPress(tea.KeyEnter))
	if p.choice != "4" || !p.quit {
		t.Errorf("regular picker Enter must confirm a single id, got choice %q", p.choice)
	}
	if strings.ContainsAny(stripANSI(p.View()), "■□") {
		t.Error("regular picker must not render checkboxes")
	}
	if got := stripANSI(p.keyboardBar()); strings.Contains(got, "переключить") {
		t.Errorf("regular keyboard bar must keep the single-choice hints: %q", got)
	}
}

func TestChecklistClearAndResize(t *testing.T) {
	p := openChecklist(t, checklistPayload())
	if !strings.Contains(p.View(), "Выбрано 2/3") {
		t.Fatal(p.View())
	}
	press(p, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("с")})
	if !strings.Contains(p.View(), "Выбрано 0/3") || strings.Contains(p.View(), "■") {
		t.Fatal(p.View())
	}
	press(p, tea.KeyMsg{Type: tea.KeyDown})
	press(p, tea.KeyMsg{Type: tea.KeySpace})
	for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 5}, {Width: 80, Height: 24}, {Width: 24, Height: 2}} {
		press(p, size)
		view := p.View()
		if !strings.Contains(view, "▸ ■ Beszel") || lipgloss.Height(view) > size.Height || lipgloss.Width(view) > size.Width {
			t.Fatal(view)
		}
	}
	press(p, tea.KeyMsg{Type: tea.KeyEnter})
	if p.choice != "4" {
		t.Fatal(p.choice)
	}
}
