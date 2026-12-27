// Package main renders the KARENET setup menus with Bubble Tea and
// Lip Gloss, styled after PalMeany/tested-cli: a warm cream→gold→caramel
// brand title, a subtle rounded neutral status card, semantic status
// colors and a gold pointer on the cursor row. The palette keeps the
// Bash side's ANSI256 conventions (accent 222, border 240, dim 246,
// good 150, warn 179, bad 173).
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// termColor mirrors tested-cli's CompleteColor convention: truecolor with
// downsampled ANSI256 and ANSI fallbacks.
func termColor(trueHex, ansi256, ansi string) lipgloss.TerminalColor {
	return lipgloss.CompleteColor{TrueColor: trueHex, ANSI256: ansi256, ANSI: ansi}
}

// palette holds the active theme. The dark palette matches the tested-cli
// dark stops; the light palette uses darker high-contrast stops so text
// stays legible on light terminals.
type palette struct {
	brand    []lipgloss.TerminalColor // cream → gold → caramel, truecolor stops
	brand256 []lipgloss.TerminalColor // same ramp as discrete ANSI256 stops
	accent   lipgloss.TerminalColor
	dim      lipgloss.TerminalColor
	border   lipgloss.TerminalColor
	good     lipgloss.TerminalColor
	warn     lipgloss.TerminalColor
	bad      lipgloss.TerminalColor
	key      lipgloss.TerminalColor // numbers, keyboard bar

}

var darkPal = palette{
	brand: []lipgloss.TerminalColor{
		termColor("#F6F2EA", "255", "15"),
		termColor("#E8C48A", "222", "3"),
		termColor("#D4A36A", "180", "3"),
	},
	brand256: []lipgloss.TerminalColor{
		lipgloss.Color("255"), lipgloss.Color("230"), lipgloss.Color("222"),
		lipgloss.Color("180"), lipgloss.Color("179"),
	},
	accent: termColor("#E8C48A", "222", "3"),
	dim:    termColor("#948B80", "246", "8"),
	border: termColor("#524940", "240", "8"),
	good:   termColor("#9FCF8F", "150", "2"),
	warn:   termColor("#E3B35F", "179", "3"),
	bad:    termColor("#E2786A", "173", "1"),
	key:    termColor("#B8AFA4", "249", "7"),
}

var lightPal = palette{
	brand: []lipgloss.TerminalColor{
		termColor("#26211C", "235", "0"),
		termColor("#A06E22", "136", "3"),
		termColor("#9A631A", "130", "3"),
	},
	brand256: []lipgloss.TerminalColor{
		lipgloss.Color("235"), lipgloss.Color("94"), lipgloss.Color("136"),
		lipgloss.Color("130"), lipgloss.Color("130"),
	},
	accent: termColor("#9A631A", "130", "3"),
	dim:    termColor("#786F65", "243", "8"),
	border: termColor("#A89F94", "248", "7"),
	good:   termColor("#2D7A3E", "28", "2"),
	warn:   termColor("#A86A08", "130", "3"),
	bad:    termColor("#B83B2E", "124", "1"),
	key:    termColor("#5C5349", "240", "8"),
}

// rend is the output-bound Lip Gloss renderer: bound to /dev/tty, with an
// explicitly chosen color profile, so no tty query ever consumes input.
var (
	rend     = lipgloss.NewRenderer(nil, termenv.WithProfile(termenv.Ascii))
	pal      = darkPal       // value copy; initRenderer/lightOrDark assign new values
	colorize = false         // false under NO_COLOR or a non-color terminal
	profile  = termenv.Ascii // recorded for brand() stop selection
)

// initRenderer binds the renderer to w (the controlling terminal) with the
// color profile from environment variables only — never from a terminal
// query. COLORFGBG selects the light palette (last field 7, 15 or 231);
// missing COLORFGBG means the dark palette and terminal-default text.
func initRenderer(w *os.File) {
	rend = lipgloss.NewRenderer(w, termenv.WithTTY(true))
	profile = rend.ColorProfile()
	colorize = profile != termenv.Ascii
	if colorize {
		pal = lightOrDark()
	} else {
		pal = darkPal // palette is unused when colors are off
	}
}

func lightOrDark() palette {
	c := os.Getenv("COLORFGBG")
	switch strings.TrimSpace(c[strings.LastIndexByte(c, ';')+1:]) {
	case "7", "15", "231":
		return lightPal
	}
	return darkPal
}

// style returns a new style bound to the active renderer.
func style() lipgloss.Style {
	return rend.NewStyle()
}

// brand colors the title cream → gold → caramel (bold). TrueColor and
// ANSI256 profiles each use their own discrete stops, like tested-cli:
// no interpolation, no bespoke hex blending.
func brand(s string) string {
	if !colorize {
		return s
	}
	stops := pal.brand
	if profile != termenv.TrueColor {
		stops = pal.brand256
	}
	rs := []rune(s)
	n := len(rs)
	var b strings.Builder
	for i, r := range rs {
		if r == ' ' {
			b.WriteRune(r)
			continue
		}
		t := 0.0
		if n > 1 {
			t = float64(i) / float64(n-1)
		}
		k := int(t * float64(len(stops)-1))
		if k >= len(stops) {
			k = len(stops) - 1
		}
		b.WriteString(style().Bold(true).Foreground(stops[k]).Render(string(r)))
	}
	return b.String()
}

// statusTone picks a semantic color for one status line. Translation
// statuses from the Bash side: Работает / Остановлен / Не установлен /
// Docker недоступен.
func statusTone(s string) lipgloss.TerminalColor {
	l := strings.ToLower(s)
	if strings.Contains(l, "не установлен") || strings.Contains(l, "not installed") {
		return pal.dim // neutral: absence is not an error
	}
	bad := []string{"ошиб", "недоступен", "не удалось", "fail", "error", "✗", "✖"}
	warn := []string{"остановлен", "внимание", "устарел", "обнови", "warn", "⚠"}
	good := []string{"работает", "готов", "успешн", "установлен", "ок", "ok", "✓", "✅", "done", "running"}
	for _, w := range bad {
		if strings.Contains(l, w) {
			return pal.bad
		}
	}
	for _, w := range warn {
		if strings.Contains(l, w) {
			return pal.warn
		}
	}
	for _, w := range good {
		if strings.Contains(l, w) {
			return pal.good
		}
	}
	return pal.dim
}

// picker is the Bubble Tea model of one open menu.
type picker struct {
	menu    *menu
	sels    []int        // item indices of the selectable rows
	sel     int          // highlighted position in sels
	digits  string       // typed digits awaiting Enter
	choice  string       // ID confirmed with Enter, empty until then
	checked map[int]bool // checklist mode: item index → checked
	quit    bool
	width   int
	height  int
	idWidth int
	layout  menuLayout
}

// Cache only the current terminal size. Each row has at most four
// variants (focused/unfocused and checked/unchecked).
type menuLayout struct {
	width, height             int
	title, card, footer, keys string
	rows                      map[rowState]string
}

type rowState struct {
	index            int
	focused, checked bool
}

// newPicker builds the model for menu m; the renderer must already be
// initialized (initRenderer or a test renderer).
func newPicker(m *menu) *picker {
	p := &picker{menu: m}
	for i, e := range m.items {
		if e.id != "" {
			p.sels = append(p.sels, i)
			p.idWidth = max(p.idWidth, len(e.id))
		}
	}
	if m.checklist {
		// normal is checked by default; accent marks the optional item,
		// unchecked until Space toggles it.
		p.checked = make(map[int]bool)
		for i, e := range m.items {
			if e.id != "" && e.tone != toneAccent {
				p.checked[i] = true
			}
		}
	}
	return p
}

// Init does nothing; the initial WindowSizeMsg carries the real terminal
// size, and until then the picker renders nothing.
func (p *picker) Init() tea.Cmd { return nil }

func (p *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width, p.height = msg.Width, msg.Height
	case tea.KeyMsg:
		p.key(msg)
	}
	if p.quit {
		return p, tea.Quit
	}
	return p, nil
}

// key preserves the Bash menu's keyboard behavior: digits jump to an exact
// ID, Backspace edits them, Enter confirms the typed ID or the highlighted
// row, arrows cycle through the selectable items with wrap-around and clear
// typed digits, Esc/q/Ctrl+C back out. Group headings are skipped.
func (p *picker) key(msg tea.KeyMsg) {
	if p.menu.checklist {
		p.checklistKey(msg)
		return
	}
	switch msg.Type {
	case tea.KeyRunes:
		// A PTY may deliver several runes at once (typed or pasted IDs,
		// grouped writes like "99").
		allDigits := len(msg.Runes) > 0
		for _, r := range msg.Runes {
			if r < '0' || r > '9' {
				allDigits = false
				break
			}
		}
		switch {
		case allDigits:
			p.digits += string(msg.Runes)
			p.jumpToTyped()
		case msg.String() == "q":
			p.stop(true)
		}
	case tea.KeyBackspace:
		if p.digits != "" {
			p.digits = p.digits[:len(p.digits)-1]
			p.jumpToTyped()
		}
	case tea.KeyUp:
		if n := len(p.sels); n > 0 {
			p.digits = ""
			p.sel = (p.sel - 1 + n) % n
		}
	case tea.KeyDown:
		if n := len(p.sels); n > 0 {
			p.digits = ""
			p.sel = (p.sel + 1) % n
		}
	case tea.KeyEnter:
		if p.digits != "" {
			p.confirm(p.digits)
		} else {
			p.confirm(p.menu.items[p.sels[p.sel]].id)
		}
	case tea.KeyEsc, tea.KeyCtrlC:
		p.stop(true)
	}
}

// checklistKey handles the multi-select menu: arrows move the cursor with
// wrap-around (headings skipped), Space toggles the highlighted row without
// leaving, Enter applies the checked IDs and closes, Esc/q/Ctrl+C cancel.
// Digits do nothing here — the answer is a set, not a single ID.
func (p *picker) checklistKey(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyRunes:
		runes := string(msg.Runes)
		switch runes {
		case "c", "C", "с", "С":
			clear(p.checked)
		case "q":
			p.stop(true)
		case " ":
			p.toggleCurrent()
		}
	case tea.KeySpace:
		p.toggleCurrent()
	case tea.KeyUp:
		if n := len(p.sels); n > 0 {
			p.sel = (p.sel - 1 + n) % n
		}
	case tea.KeyDown:
		if n := len(p.sels); n > 0 {
			p.sel = (p.sel + 1) % n
		}
	case tea.KeyEnter:
		p.choice = strings.Join(p.selectedIDs(), "\n")
		p.stop(false)
	case tea.KeyEsc, tea.KeyCtrlC:
		p.stop(true)
	}
}

// toggleCurrent flips the checkbox of the highlighted selectable row.
func (p *picker) toggleCurrent() {
	if n := len(p.sels); n > 0 {
		i := p.sels[p.sel]
		p.checked[i] = !p.checked[i]
	}
}

// selectedIDs lists the checked IDs in the original item order.
func (p *picker) selectedIDs() []string {
	var ids []string
	for i, e := range p.menu.items {
		if e.id != "" && p.checked[i] {
			ids = append(ids, e.id)
		}
	}
	return ids
}

// jumpToTyped highlights the exact item matching the typed digits, if any.
func (p *picker) jumpToTyped() {
	if p.digits == "" || !p.menu.hasID(p.digits) {
		return
	}
	for i, item := range p.sels {
		if p.menu.items[item].id == p.digits {
			p.sel = i
			return
		}
	}
}

// confirm accepts an ID if it is one of the selectable items and closes the
// menu; an unknown ID leaves the menu open with a hint.
func (p *picker) confirm(id string) {
	if !p.menu.hasID(id) {
		return
	}
	p.choice = id
	p.stop(false)
}

// stop closes the picker. quit is true when the user backed out without
// choosing, in which case the picker reports the quit ID "0".
func (p *picker) stop(quit bool) {
	if quit {
		p.choice = chooseQuit
	}
	p.quit = true
}

// compactRows is the height under which the status card, the footer and
// frame extras are dropped, leaving only title, list and keyboard bar.
const compactRows = 14

// runPicker drives the model on a real program. ok is false only on a
// terminal error. Otherwise the answer is printed to stdout: the confirmed
// ID, or "0" after Esc/q/Ctrl+C; in checklist mode the checked IDs joined
// by newlines — empty when the user confirmed without any checked item.
func runPicker(m *menu) (answer string, ok bool) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", false
	}
	defer tty.Close()
	initRenderer(tty)
	p := newPicker(m)
	prog := tea.NewProgram(p,
		tea.WithInput(tty),
		tea.WithOutput(tty),
		tea.WithAltScreen(),
	)
	if _, err := prog.Run(); err != nil {
		return "", false
	}
	if p.choice == "" && !p.quit {
		return "", false // program ended without a decision
	}
	return p.choice, true
}

// truncated cuts rendered content to width cells per line (multi-line
// blocks stay intact), keeping escape sequences.
func truncated(s string, width int) string {
	if width <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, width, "")
	}
	return strings.Join(lines, "\n")
}

func (p *picker) row(i int) string {
	key := rowState{i, i == p.sels[p.sel], p.checked[i]}
	if line, ok := p.layout.rows[key]; ok {
		return line
	}
	e := p.menu.items[i]
	var line string
	if e.id == "" {
		line = style().Bold(true).Foreground(pal.key).Render(e.label)
	} else {
		marker := e.id
		color := pal.key
		if p.menu.checklist {
			marker, color = "□", pal.dim
			if key.checked {
				marker, color = "■", pal.good
			}
		} else {
			marker = strings.Repeat(" ", p.idWidth-len(marker)) + marker
		}
		label := p.toneStyle(e.tone)
		if key.focused {
			cursor := style().Bold(true).Foreground(pal.accent)
			if colorize {
				cursor = cursor.Reverse(true)
			}
			line = cursor.Render("▸ "+marker+" ") + label.Bold(true).Render(e.label)
		} else {
			line = "  " + style().Foreground(color).Render(marker) + " " + label.Render(e.label)
		}
	}
	line = ansi.Truncate(line, p.width, "…")
	p.layout.rows[key] = line
	return line
}

// toneStyle colors text per the protocol tone.
func (p *picker) toneStyle(tone string) lipgloss.Style {
	st := style()
	switch tone {
	case toneAccent:
		return st.Foreground(pal.accent)
	case toneWarning:
		return st.Foreground(pal.warn)
	case toneDanger:
		return st.Foreground(pal.bad)
	}
	return st
}

// Keep the action and cancel keys visible even on narrow terminals.
func (p *picker) keyboardBar() string {
	hints := "↑/↓ или номер · Enter — выбрать · Esc/q — выход"
	short := "↑/↓  Enter выбор  Esc назад"
	if p.menu.checklist {
		hints = "↑↓ · Space — переключить · C снять все · Enter — продолжить · Esc/q — отмена"
		short = "↑/↓  Пробел выбор  C снять все  Enter далее  Esc отмена"
		if p.width < lipgloss.Width(short) {
			short = "↑↓ Space C Enter Esc"
		}
	}
	prefix := p.menu.prompt + " · "
	if p.digits != "" {
		prefix = p.digits + " · "
		if !p.menu.hasID(p.digits) {
			prefix = style().Foreground(pal.bad).Render("нет пункта "+p.digits) + " · "
		}
	}
	if lipgloss.Width(prefix+hints) > p.width && p.digits == "" {
		prefix = ""
	}
	if lipgloss.Width(prefix+hints) > p.width {
		hints = short
	}
	keys := strings.Split(hints, " · ")
	for i, hint := range keys {
		key, action, _ := strings.Cut(hint, " ")
		keys[i] = style().Bold(true).Foreground(pal.accent).Render(key)
		if action != "" {
			keys[i] += " " + style().Foreground(pal.key).Render(action)
		}
	}
	return truncated(prefix+strings.Join(keys, style().Foreground(pal.dim).Render(" · ")), p.width)
}

// statusCard renders the status lines in a subtle rounded neutral card,
// each line in its semantic color.
func (p *picker) statusCard(status string) string {
	lines := strings.Split(status, "\n")
	var body []string
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			body = append(body, "")
			continue
		}
		body = append(body, style().Foreground(statusTone(l)).Render(l))
	}
	card := style().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(pal.border).
		Padding(0, 1)
	w := 0
	for _, l := range lines {
		if n := lipgloss.Width(l); n > w {
			w = n
		}
	}
	if p.width > 4 && w > p.width-4 {
		// Keep the card inside narrow terminals: clip the widest rows.
		w = p.width - 4
		for i, l := range body {
			body[i] = truncated(l, w)
		}
	}
	if w > 0 {
		card = card.Width(w + 2)
	}
	return card.Render(strings.Join(body, "\n"))
}

func (p *picker) prepareLayout() {
	title, status := p.menu.titleAndStatus()
	l := menuLayout{width: p.width, height: p.height, rows: make(map[rowState]string)}
	titleWidth := p.width
	if p.menu.checklist {
		titleWidth -= lipgloss.Width(fmt.Sprintf("  ·  Выбрано %d/%d", len(p.sels), len(p.sels)))
	}
	if lipgloss.Width(title) > titleWidth {
		if _, section, ok := strings.Cut(title, " — "); ok {
			title = section
		}
	}
	l.title = brand(ansi.Truncate(title, p.width, "…"))
	if p.height >= compactRows {
		if status != "" && p.width > 4 {
			card := p.statusCard(status)
			if lipgloss.Height(card) <= p.height-6 {
				l.card = card
			}
		}
		if p.menu.footer != "" {
			l.footer = style().Foreground(pal.dim).Render(truncated(p.menu.footer, p.width))
		}
	}
	if p.digits == "" {
		l.keys = p.keyboardBar()
	}
	p.layout = l
}

func (p *picker) View() string {
	if p.width < 1 || p.height < 1 {
		return ""
	}
	if p.layout.width != p.width || p.layout.height != p.height {
		p.prepareLayout()
	}
	l := &p.layout
	if p.height == 1 {
		return p.row(p.sels[p.sel])
	}
	title := l.title
	if p.menu.checklist {
		n := 0
		for _, checked := range p.checked {
			if checked {
				n++
			}
		}
		count := fmt.Sprintf("  ·  Выбрано %d/%d", n, len(p.sels))
		space := p.width - lipgloss.Width(count)
		if space > 0 {

			title = ansi.Truncate(title, space, "…") + style().Foreground(pal.accent).Render(count)
		}
	}
	lines := make([]string, 0, len(p.menu.items)+8)
	page := p.height - 1 // reserve the last line for keyboard hints
	if p.height >= 3 {
		lines = append(lines, title)
		page--
	}
	if l.card != "" {
		lines = append(lines, l.card)
		page -= lipgloss.Height(l.card)
	}
	footer := l.footer
	if footer != "" && page >= lipgloss.Height(footer)+3 {
		page -= lipgloss.Height(footer) + 1
	} else {
		footer = ""
	}
	gap := page >= 7 && page != len(p.menu.items)
	if gap {
		page--
	}
	start, end := p.itemWindow(page)
	extra := page - (end - start)
	groups := len(p.menu.items) - len(p.sels)
	for i := start; i < end; i++ {
		if extra >= groups && p.menu.items[i].id == "" {
			lines = append(lines, "")
		}
		lines = append(lines, p.row(i))
	}
	if footer != "" {
		lines = append(lines, "", footer)
	}
	if gap {
		lines = append(lines, "")
	}
	keys := l.keys
	if keys == "" || p.digits != "" {
		keys = p.keyboardBar()
	}
	return strings.Join(append(lines, keys), "\n")
}

// itemWindow keeps the highlighted selectable row visible within a page of
// rows, like the Bash pager does. The page counts every row, group headings
// included, so the highlighted action stays on screen on short PTYs; when
// room allows, the heading above the selection joins the window.
func (p *picker) itemWindow(page int) (start, end int) {
	rows := len(p.menu.items)
	if page > rows {
		page = rows
	}
	if p.sel >= len(p.sels) {
		p.sel = len(p.sels) - 1
	}
	if p.sel < 0 {
		p.sel = 0
	}
	if len(p.sels) == 0 {
		return 0, rows
	}
	target := p.sels[p.sel]
	start = 0
	if target >= page {
		start = target - page + 1
	}
	if start > 0 && start <= target && p.menu.items[start-1].id == "" && target-start < page-1 {
		start-- // keep the selection's group heading in view
	}
	end = start + page
	if end > rows {
		end = rows
	}
	return start, end
}
