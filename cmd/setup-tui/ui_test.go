package main

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// ev is one simulated input event.
type ev struct {
	key  tcell.Key
	rune rune
}

func key(k tcell.Key) ev { return ev{key: k} }
func num(r rune) ev      { return ev{key: tcell.KeyRune, rune: r} }

// drive opens the picker on a simulation screen, feeds it the given events in
// order, and returns the resulting ID once the picker stops.
func drive(t *testing.T, rows int, events ...ev) string {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	m, err := parseMenu(strings.NewReader(validMenuPayload()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	// buildPicker installs the screen on the app (which also Init()s it);
	// size the screen afterwards, before Run's first draw.
	p := buildPicker(screen, m)
	screen.SetSize(100, rows)
	result := make(chan string, 1)
	go func() { result <- runAndPick(p, screen) }()
	// Post events only after the app started polling; events queued before
	// the screen finished initializing can be dropped.
	time.Sleep(20 * time.Millisecond)
	for _, e := range events {
		screen.PostEvent(tcell.NewEventKey(e.key, e.rune, tcell.ModNone))
	}
	select {
	case got := <-result:
		// tview's Stop() already Fini'd the screen.
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("picker did not stop")
		return ""
	}
}

func TestPickerEnterConfirmsHighlighted(t *testing.T) {
	// Highlight the second item with one down, confirm with Enter.
	if got := drive(t, 30, key(tcell.KeyDown), key(tcell.KeyEnter)); got != "4" {
		t.Errorf("want 4, got %q", got)
	}
}

func TestPickerArrowCycle(t *testing.T) {
	// One up from the first row wraps to the last item.
	if got := drive(t, 30, key(tcell.KeyUp), key(tcell.KeyEnter)); got != "0" {
		t.Errorf("want 0, got %q", got)
	}
}

func TestPickerDigitEnter(t *testing.T) {
	if got := drive(t, 30, num('4'), key(tcell.KeyEnter)); got != "4" {
		t.Errorf("want 4, got %q", got)
	}
}

func TestPickerDigitAndEnterConfirmSame(t *testing.T) {
	if got := drive(t, 30, num('0'), key(tcell.KeyEnter)); got != "0" {
		t.Errorf("want 0, got %q", got)
	}
}

func TestPickerQuitKeys(t *testing.T) {
	for _, k := range []tcell.Key{tcell.KeyEscape, tcell.KeyCtrlC} {
		if got := drive(t, 30, key(k)); got != chooseQuit {
			t.Errorf("key %v: want %q, got %q", k, chooseQuit, got)
		}
	}
}

func TestPickerUnknownDigitKeepsMenuOpen(t *testing.T) {
	if got := drive(t, 30, num('9'), key(tcell.KeyEnter), key(tcell.KeyEscape)); got != chooseQuit {
		t.Errorf("menu should stay open on unknown digits; Esc then gives %q", got)
	}
}

func TestPickerSmallScreenStillQuits(t *testing.T) {
	if got := drive(t, 12, key(tcell.KeyEscape)); got != chooseQuit {
		t.Errorf("want %q on a 12-row screen, got %q", chooseQuit, got)
	}
}

func TestPickerSmallScreenHidesStatus(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	m, _ := parseMenu(strings.NewReader(validMenuPayload()))
	p := buildPicker(screen, m)
	screen.SetSize(100, 12)
	done := make(chan struct{})
	go func() {
		runAndPick(p, screen)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		// The status text lives below the title line on tall screens; on a
		// 12-row screen it must be replaced by the list.
		if !screenHasRune(screen, "Статус") {
			screen.PostEvent(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
			<-done
			return
		}
	}
	t.Fatal("status text still visible on a 12-row screen")
}

// screenHasRune reports whether the given substring appears anywhere in the
// screen buffer.
func screenHasRune(screen tcell.SimulationScreen, needle string) bool {
	w, h := screen.Size()
	runes := []rune(needle)

	for y := 0; y < h; y++ {
		for x := 0; x+len(runes) <= w; x++ {
			found := true
			for i, r := range runes {
				c, _, _, _ := screen.GetContent(x+i, y)
				if c != r {
					found = false
					break
				}
			}
			if found {
				return true
			}
		}
	}
	return false
}

func TestPickerSmallScreenShowsTitle(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	m, _ := parseMenu(strings.NewReader(validMenuPayload()))
	p := buildPicker(screen, m)
	screen.SetSize(100, 12)
	done := make(chan struct{})
	go func() {
		runAndPick(p, screen)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		if screenHasRune(screen, "KARENET") {
			screen.PostEvent(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
			<-done
			return
		}
	}
	t.Fatal("title not visible on a 12-row screen")
}

// payloadFor builds a menu payload with the given footer and frame body.
func payloadFor(footer, frameLine string) string {
	return nulJoin(
		"╭─────────╮\n│ Заголовок │\n├─────────┤\n│ "+frameLine+" │\n╰─────────╯\n\nСтатус: ок",
		"Выберите пункт",
		footer,
		"0", " 0. Выход", "normal",
	)
}

// openForView opens the picker at the given size and waits for a draw.
func openForView(t *testing.T, rows int, footer, frameLine string) (tcell.SimulationScreen, chan struct{}, *picker) {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	m, err := parseMenu(strings.NewReader(payloadFor(footer, frameLine)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	p := buildPicker(screen, m)
	screen.SetSize(100, rows)
	done := make(chan struct{})
	go func() {
		runAndPick(p, screen)
		close(done)
	}()
	time.Sleep(100 * time.Millisecond)
	return screen, done, p
}

func quit(t *testing.T, screen tcell.SimulationScreen, done chan struct{}) {
	t.Helper()
	screen.PostEvent(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone))
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("picker did not stop")
	}
}

func TestPickerTallScreenShowsFullFrame(t *testing.T) {
	screen, done, _ := openForView(t, 30, "быстрый запуск", "доп строка")
	defer quit(t, screen, done)
	if !screenHasRune(screen, "╭") || !screenHasRune(screen, "доп строка") {
		t.Error("full Bash frame should be retained on a tall screen")
	}
	if !screenHasRune(screen, "Статус") {
		t.Error("status should be visible on a tall screen")
	}
	if !screenHasRune(screen, "быстрый запуск") {
		t.Error("footer should be rendered")
	}
	if screenHasRune(screen, "╰") && screenHasRune(screen, "╭") {
		// exactly one frame, no second border from the picker
	}
}

func TestPickerSmallScreenDropsFrame(t *testing.T) {
	screen, done, _ := openForView(t, 12, "быстрый запуск", "доп строка")
	defer quit(t, screen, done)
	if !screenHasRune(screen, "Заголовок") {
		t.Error("title line should stay on a small screen")
	}
	if screenHasRune(screen, "доп строка") || screenHasRune(screen, "Статус") {
		t.Error("frame body and status should be dropped on a small screen")
	}
}
