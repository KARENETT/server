package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
)

// interiorIntro adds an interior status row inside the frame.
func interiorIntro(title, inside string, status ...string) string {
	out := "╭──────╮\n│ " + title + " │\n├──────┤\n│ " + inside + " │\n╰──────╯"
	if len(status) > 0 {
		out += "\n\n" + strings.Join(status, "\n")
	}
	return out
}

// payloadFor builds a menu payload with the given intro and footer.
func payloadFor(intro, footer string) string {
	return nulJoin(
		intro,
		"Выберите пункт",
		footer,
		"", "Сервер", "normal",
		"1", "Настройки", "normal",
		"4", "Beszel", "accent",
		"7", "Обновить", "warning",
		"0", "Выход", "danger",
	)
}

// manyItemsPayload builds a menu with count numbered items 1..count, the
// last being the quit id "0".
func manyItemsPayload(count int) string {
	fields := []string{frameIntro("Меню"), "prompt", ""}
	for i := 1; i <= count; i++ {
		fields = append(fields, fmt.Sprint(i), fmt.Sprintf("Пункт %d", i), "normal")
	}
	fields = append(fields, "0", "Выход", "normal")
	return nulJoin(fields...)
}

// openForView builds the picker at the given size with a colorless renderer.
func openForView(t *testing.T, width, height int, payload string) *picker {
	t.Helper()
	testRenderer()
	m, err := parseMenu(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = width, height
	return p
}

func TestPickerTallScreenShowsStatusAndFooter(t *testing.T) {
	p := openForView(t, 100, 30, payloadFor(frameIntro("KARENET · Меню", "Статус: ок"), "быстрый запуск"))
	view := p.View()
	if !strings.Contains(view, "KARENET") {
		t.Error("title should be rendered")
	}
	if !strings.Contains(view, "Статус: ок") {
		t.Error("status should be visible on a tall screen")
	}
	if !strings.Contains(view, "быстрый запуск") {
		t.Error("footer should be rendered")
	}
	if !strings.Contains(view, "▸") {
		t.Error("cursor pointer should be visible")
	}
	if strings.Contains(view, "│ KARENET") {
		t.Error("Bash frame borders must not be rendered twice")
	}
}

func TestPickerStatusCardIncludesInteriorRows(t *testing.T) {
	m, err := parseMenu(strings.NewReader(nulJoin(
		interiorIntro("KARENET · Меню", "Статус: Работает", "Docker недоступен"),
		"Выберите пункт", "",
		"0", " 0. Выход", "normal",
	)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := m.statusText(); got != "Статус: Работает\nDocker недоступен" {
		t.Errorf("interior and trailing statuses must merge, got %q", got)
	}
}

func TestPickerSmallScreenDropsStatusAndFooter(t *testing.T) {
	p := openForView(t, 100, 12, payloadFor(frameIntro("KARENET · Меню", "Статус: ок"), "быстрый запуск"))
	view := p.View()
	if !strings.Contains(view, "KARENET") {
		t.Error("title should stay on a small screen")
	}
	if strings.Contains(view, "Статус") || strings.Contains(view, "быстрый запуск") {
		t.Error("status card and footer should be dropped on a small screen")
	}
}

func TestPickerKeyboardBarHasHints(t *testing.T) {
	p := openForView(t, 100, 30, payloadFor(frameIntro("Меню"), ""))
	if got := p.keyboardBar(); !strings.Contains(got, "↑/↓") || !strings.Contains(got, "Выберите пункт") {
		t.Errorf("keyboard bar missing prompt or hints: %q", got)
	}
}

func TestPickerNarrowScreenTruncates(t *testing.T) {
	p := openForView(t, 40, 30, payloadFor(frameIntro("Очень длинный заголовок меню установщика KARENET"), ""))
	for _, line := range strings.Split(p.View(), "\n") {
		if w := lipgloss.Width(line); w > 40 {
			t.Errorf("line %q is %d cells wide on a 40-column terminal", stripANSI(line), w)
		}
	}
}

func TestPickerPageWindowFollowsSelection(t *testing.T) {
	p := openForView(t, 100, 14, manyItemsPayload(30))
	top := stripANSI(p.View())
	if !strings.Contains(top, "Пункт 1") || strings.Contains(top, "Пункт 25") {
		t.Errorf("small screen must show a page window, not all items:\n%s", top)
	}
	for range 29 {
		next, _ := p.Update(keyPress(tea.KeyDown))
		p = next.(*picker)
	}
	bottom := stripANSI(p.View())
	if !strings.Contains(bottom, "Пункт 30") {
		t.Errorf("window must follow the selection to the last item:\n%s", bottom)
	}
	if strings.Contains(bottom, "Пункт 1") {
		t.Errorf("first item should scroll off when the cursor reaches the bottom:\n%s", bottom)
	}
}

// groupedPayload builds a menu with two groups; group 2's items overflow a
// short page so the window must scroll past the headings.
func groupedPayload() string {
	fields := []string{frameIntro("Меню"), "prompt", "",
		"", "Управление", "normal",
		"1", "Один", "normal",
		"2", "Два", "normal",
		"", "Диагностика", "normal",
		"5", "Пять", "normal",
		"6", "Шесть", "normal",
		"7", "Семь", "normal",
		"8", "Восемь", "normal",
		"9", "Девять", "normal",
		"10", "Десять", "normal",
		"0", "Выход", "normal",
	}
	return nulJoin(fields...)
}

func TestPickerHeadingIsStandaloneRow(t *testing.T) {
	p := openForView(t, 100, 30, payloadFor(frameIntro("Меню"), ""))
	view := stripANSI(p.View())
	if !strings.Contains(view, "\nСервер\n") {
		t.Errorf("group heading must render as its own row above the items:\n%s", view)
	}
	if strings.Contains(view, "Сервер ·") {
		t.Errorf("heading must not be folded into the first item:\n%s", view)
	}
}

func TestPickerArrowsSkipHeadings(t *testing.T) {
	testRenderer()
	m, err := parseMenu(strings.NewReader(groupedPayload()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := newPicker(m)
	p.width, p.height = 100, 30
	// One down from item 1 lands on item 2, not on the Диагностика heading.
	next, _ := p.Update(keyPress(tea.KeyDown))
	p = next.(*picker)
	if got := p.menu.items[p.sels[p.sel]].id; got != "2" {
		t.Errorf("down from first item must stay selectable, got id %q", got)
	}
	// One up from the first item wraps to the quit item.
	q := newPicker(m)
	q.width, q.height = 100, 30
	next, _ = q.Update(keyPress(tea.KeyUp))
	q = next.(*picker)
	if got := q.menu.items[q.sels[q.sel]].id; got != "0" {
		t.Errorf("up from first item must wrap to the quit item, got id %q", got)
	}
}

func TestPickerTightRowFormat(t *testing.T) {
	p := openForView(t, 100, 30, payloadFor(frameIntro("Меню"), ""))
	rows := strings.Split(stripANSI(p.View()), "\n")
	for _, r := range rows {
		switch {
		case strings.Contains(r, "Настройки"):
			if r != "▸ 1 Настройки" {
				t.Errorf("selected row format: got %q", r)
			}
		case strings.Contains(r, "Beszel"):
			if r != "  4 Beszel" {
				t.Errorf("unselected row format: got %q", r)
			}
		case strings.Contains(r, "Десять"):
			if r != "  10 Десять" {
				t.Errorf("two-digit row keeps one space: got %q", r)
			}
		}
	}
}

func TestPickerShortScreenKeepsSelectionVisible(t *testing.T) {
	testRenderer()
	m, _ := parseMenu(strings.NewReader(groupedPayload()))
	p := newPicker(m)
	p.width, p.height = 100, 8
	// Jump to the last selectable item, then look at the window.
	for i, s := range p.sels {
		if p.menu.items[s].id == "0" {
			p.sel = i
		}
	}
	start, end := p.itemWindow(2)
	target := p.sels[p.sel]
	if !(start <= target && target < end) {
		t.Errorf("selection must stay in a 2-row window, got [%d,%d) target %d", start, end, target)
	}
	view := stripANSI(p.View())
	if !strings.Contains(view, "Выход") {
		t.Errorf("selected action must stay visible on a short screen:\n%s", view)
	}
}

// stripANSI removes escape sequences for content assertions.
func stripANSI(s string) string {
	var b strings.Builder
	inEsc := false
	for _, r := range s {
		switch {
		case r == '\x1b':
			inEsc = true
		case inEsc:
			if r == 'm' {
				inEsc = false
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
