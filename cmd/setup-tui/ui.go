package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// toneTag maps the protocol tones to tview color tags. The picker keeps the
// Bash palette: green accent, yellow for updates, red for destructive rows.
var toneTag = map[string]string{
	toneAccent:  "[green]",
	toneWarning: "[yellow]",
	toneDanger:  "[red]",
}

// picker holds the widgets and state of one open menu.
type picker struct {
	app       *tview.Application
	intro     *tview.TextView // full Bash frame on tall screens
	introFull string          // complete intro, restored when growing
	title     string          // first line only, for small screens
	compact   bool
	status    *tview.TextView
	body      *tview.Flex
	list      *tview.List
	footer    *tview.TextView
	hint      *tview.TextView
	menu      *menu
	ids       []string // list row index -> item ID
	digits    string   // typed digits awaiting Enter
	choice    string   // ID confirmed with Enter, empty until then
	colorize  bool     // false under NO_COLOR
}

// runPicker opens the menu and blocks until the user confirms an ID or backs
// out. The returned string is the ID to print to stdout: the confirmed ID, or
// "0" after Esc/q/Ctrl+C, or "" on a terminal error.
func runPicker(screen tcell.Screen, m *menu) string {
	p := buildPicker(screen, m)
	if checked, ok := screen.(*checkedScreen); ok && checked.initErr != nil {
		return ""
	}
	if err := p.app.Run(); err != nil {
		return ""
	}
	if p.choice != "" {
		return p.choice
	}
	return chooseQuit
}

// itemText colors the Bash label with its tone. Labels are escaped first so
// brackets in translated text never read as tview markup.
func (p *picker) itemText(e entry) string {
	text := e.label
	if e.group != "" {
		text = e.group + " ·" + text
	}
	if !p.colorize {
		return text
	}
	text = tview.Escape(text)
	if tag := toneTag[e.tone]; tag != "" {
		return tag + text + "[-]"
	}
	return text
}

// buildPicker assembles the application widgets for menu m. It also installs
// the screen on the application, which Init()s it; size the screen after
// this returns and before Run's first draw. Small screens (fewer than 14
// rows) keep only the title line, the list and the hint.
func buildPicker(screen tcell.Screen, m *menu) *picker {
	p := &picker{menu: m, colorize: os.Getenv("NO_COLOR") == ""}
	p.title, _ = m.titleAndStatus()
	p.introFull = m.frameText()
	p.intro = tview.NewTextView().SetDynamicColors(false).SetWrap(false)
	p.intro.SetText(p.introFull)

	if status := m.statusText(); status != "" {
		p.status = tview.NewTextView().SetDynamicColors(false).SetWrap(false)
		p.status.SetText(status)
	}

	p.list = tview.NewList()
	p.list.ShowSecondaryText(false)
	p.list.SetWrapAround(true)
	p.list.SetMainTextColor(tcell.ColorDefault)
	p.list.SetShortcutColor(tcell.ColorDefault)
	p.list.SetDoneFunc(func() { p.stop(true) })
	for _, e := range m.items {
		p.ids = append(p.ids, e.id)
		p.list.AddItem(p.itemText(e), "", 0, func() {
			p.confirm(e.id)
		})
	}
	if p.colorize {
		p.list.SetSelectedBackgroundColor(toneTagBG)
		p.list.SetSelectedTextColor(tcell.ColorBlack)
	} else {
		// Reverse video keeps the cursor visible without any color choice.
		p.list.SetUseStyleTags(false, false)
		p.list.SetSelectedStyle(tcell.StyleDefault.Reverse(true))
	}

	p.hint = tview.NewTextView().SetDynamicColors(false).SetWrap(false)
	p.updateHint()

	body := tview.NewFlex().SetDirection(tview.FlexRow)
	body.AddItem(p.intro, strings.Count(m.frameText(), "\n")+1, 0, false)
	if p.status != nil {
		body.AddItem(p.status, 0, 1, false)
	}
	body.AddItem(p.list, 0, 4, true)
	body.AddItem(nil, 1, 0, false)

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true)
	if m.footer != "" {
		p.footer = tview.NewTextView().SetDynamicColors(false).SetWrap(false)
		p.footer.SetText(m.footer)
		root.AddItem(p.footer, 1, 0, false)
	}
	root.AddItem(p.hint, 1, 0, false)
	if !p.colorize {
		root.SetBackgroundColor(tcell.ColorDefault)
		body.SetBackgroundColor(tcell.ColorDefault)
		p.list.SetBackgroundColor(tcell.ColorDefault)
		for _, view := range []*tview.TextView{p.intro, p.status, p.footer, p.hint} {
			if view != nil {
				view.SetBackgroundColor(tcell.ColorDefault)
				view.SetTextColor(tcell.ColorDefault)
			}
		}
	}
	p.body = body

	p.app = tview.NewApplication().SetScreen(screen).SetInputCapture(p.input)
	p.app.SetRoot(root, true)
	p.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		_, h := screen.Size()
		p.resizeFor(h)
		return false
	})
	return p
}

// resizeFor drops the status block and everything but the title line on
// screens shorter than 14 rows, and restores the full Bash frame and status
// again once the screen grows.
func (p *picker) resizeFor(h int) {
	compact := h < 14
	if compact == p.compact {
		return
	}
	p.compact = compact
	body := p.body
	if compact {
		p.intro.SetText(p.title)
		body.ResizeItem(p.intro, 1, 0)
		if p.status != nil {
			body.ResizeItem(p.status, 0, 0)
		}
		return
	}
	p.intro.SetText(p.introFull)
	body.ResizeItem(p.intro, strings.Count(p.introFull, "\n")+1, 0)
	if p.status != nil {
		body.ResizeItem(p.status, 0, 1)
	}
}

// toneTagBG is the accent green used for the cursor row.
const toneTagBG = tcell.ColorGreen

// confirm accepts an ID if it is one of the selectable items and closes the
// TUI; an unknown ID leaves the menu open with a hint.
func (p *picker) confirm(id string) {
	if !p.menu.hasID(id) {
		p.updateHint()
		return
	}
	p.choice = id
	p.stop(false)
}

// stop closes the TUI. quit is true when the user backed out without
// choosing, in which case the picker reports the quit ID "0".
func (p *picker) stop(quit bool) {
	if quit {
		p.choice = chooseQuit
	}
	p.app.Stop()
}

// input handles the keys tview List does not: digits (jump to an exact ID),
// Backspace, Enter with typed digits, Esc, q and Ctrl+C. Arrow keys pass
// through but clear typed digits, like the Bash menu does.
func (p *picker) input(event *tcell.EventKey) *tcell.EventKey {
	switch key := event.Key(); key {
	case tcell.KeyRune:
		switch r := event.Rune(); {
		case r >= '0' && r <= '9':
			p.digits += string(r)
			p.jumpToTyped()
			p.updateHint()
		case r == 'q':
			p.stop(true)
		}
		return nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if p.digits != "" {
			p.digits = p.digits[:len(p.digits)-1]
			p.jumpToTyped()
			p.updateHint()
		}
		return nil
	case tcell.KeyUp, tcell.KeyDown:
		if p.digits != "" {
			p.digits = ""
			p.updateHint()
		}
		return event
	case tcell.KeyEnter:
		if p.digits != "" {
			p.confirm(p.digits)
			return nil
		}
		// Pass through so the List's own handler confirms the row.
		return event
	case tcell.KeyEscape:
		p.stop(true)
		return nil
	case tcell.KeyCtrlC:
		p.stop(true)
		return nil
	}
	return event
}

// jumpToTyped highlights the exact item matching the typed digits, if any.
func (p *picker) jumpToTyped() {
	if p.digits == "" || !p.menu.hasID(p.digits) {
		return
	}
	for i, id := range p.ids {
		if id == p.digits {
			p.list.SetCurrentItem(i)
			return
		}
	}
}

// updateHint renders the prompt line: the Bash prompt plus typed digits, or
// a notice when the typed number matches no item.
func (p *picker) updateHint() {
	text := p.menu.prompt
	if p.digits != "" {
		if p.menu.hasID(p.digits) {
			text += " · " + p.digits
		} else {
			text += fmt.Sprintf(" · нет пункта %s", p.digits)
		}
	}
	p.hint.SetText(text)
}
