// Package ui provides the terminal interface for the setup CLI: boxed,
// color-aware menus driven by the keyboard in a real terminal, and plain,
// pipe-friendly output otherwise.
package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// ErrCanceled is returned by Pick and PickMany on q or Ctrl+C.
var ErrCanceled = errors.New("выбор отменён")

// Item is one selectable entry of a menu.
type Item struct {
	ID    string
	Label string
	Group string
}

type mode int

const (
	modePlain mode = iota // piped output: no boxes, no colors
	modeBoxed             // terminal, but NO_COLOR set: boxes, no colors
	modeColor             // terminal with colors
)

func detect(out io.Writer) (mode, int) {
	f, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return modePlain, 80
	}
	m := modeColor
	if _, set := os.LookupEnv("NO_COLOR"); set {
		m = modeBoxed
	}
	width, _, err := term.GetSize(int(f.Fd()))
	if err != nil || width <= 0 {
		width = 80
	}
	return m, width
}

// Pick renders a menu of items and returns the chosen item's ID.
// In a real terminal the user moves with arrows or j/k and selects an ID
// with digits and Enter. With piped input the same IDs are read line by line.
func Pick(in *bufio.Reader, out io.Writer, title, subtitle string, items []Item) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("нет доступных пунктов")
	}
	m, width := detect(out)
	if m == modePlain || in == nil {
		return pickPrompt(in, out, title, subtitle, items)
	}
	// Raw keyboard mode only when both stdin and stdout are real TTYs;
	// otherwise fall back to the numbered prompt on the passed reader.
	if inTTY(os.Stdin) && outTTY(out) {
		return pickKeyboard(in, out, m, width, title, subtitle, items)
	}
	return pickPrompt(in, out, title, subtitle, items)
}

// Clear wipes the visible screen for menu transitions. It only acts on a real
// terminal (piped output is left untouched) and never erases scrollback.
func Clear(out io.Writer) {
	if !outTTY(out) {
		return
	}
	fmt.Fprint(out, "\x1b[H\x1b[2J")
}

func inTTY(f *os.File) bool {
	return f != nil && term.IsTerminal(int(f.Fd()))
}

func outTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func pickPrompt(in *bufio.Reader, out io.Writer, title, subtitle string, items []Item) (string, error) {
	m, width := detect(out)
	if m == modePlain {
		fmt.Fprintln(out, title)
		if subtitle != "" {
			fmt.Fprintln(out, subtitle)
		}
		fmt.Fprintln(out)
		for i, it := range items {
			if i == 0 || items[i-1].Group != it.Group {
				if it.Group != "" {
					fmt.Fprintf(out, "%s:\n", it.Group)
				}
			}
			fmt.Fprintf(out, "  %s) %s\n", it.ID, it.Label)
		}
		fmt.Fprintln(out)
	} else {
		// Terminal output but line-based input: show the same boxed cards.
		fmt.Fprint(out, renderMenu(m, width, title, subtitle, items, 0, ""))
	}
	for {
		if in == nil {
			return "", fmt.Errorf("нет источника ввода")
		}
		line, err := in.ReadString('\n')
		if errors.Is(err, io.EOF) && strings.TrimSpace(line) != "" {
			err = nil
		}
		if err != nil {
			return "", err
		}
		id := strings.TrimSpace(line)
		for _, it := range items {
			if it.ID == id {
				return it.ID, nil
			}
		}
		fmt.Fprintf(out, "Введите ID из списка (например %s): ", items[0].ID)
	}
}

// --- keyboard picking -------------------------------------------------------

var (
	positiveColor  = lipgloss.AdaptiveColor{Light: "28", Dark: "114"}
	attentionColor = lipgloss.AdaptiveColor{Light: "94", Dark: "221"}

	borderNormal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "245", Dark: "238"}).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().Bold(true)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "244"})

	groupStyle = lipgloss.NewStyle().
			Foreground(positiveColor)

	markStyle = lipgloss.NewStyle().
			Foreground(attentionColor).
			Bold(true)

	// markedStyle tints checked rows green so the mark set reads at a glance;
	// under NO_COLOR it renders as plain text like every other style.
	markedStyle = lipgloss.NewStyle().
			Foreground(positiveColor)
)

const (
	minCardWidth  = 24
	maxCardWidth  = 72
	titleHelpText = "↑/↓ · номер + Enter · q — назад"
	manyHelpText  = "↑/↓ · пробел — отметить · Enter — выполнить · q — отмена"
)

func truncateLabel(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	if limit <= 1 {
		return string(r[:1])
	}
	return string(r[:limit-1]) + "…"
}

func renderMenu(m mode, width int, title, subtitle string, items []Item, sel int, typed string) string {
	return renderCard(m, width, title, subtitle, items, sel, nil, typed, titleHelpText)
}

// renderMenuMany draws the same card with toggle marks keyed by item ID.
func renderMenuMany(m mode, width int, title, subtitle string, items []Item, sel int, checked map[string]bool, typed string) string {
	return renderCard(m, width, title, subtitle, items, sel, checked, typed, manyHelpText)
}

func renderCard(m mode, width int, title, subtitle string, items []Item, sel int, checked map[string]bool, typed, help string) string {
	inner := max(1, min(width-5, maxCardWidth-4))
	var body strings.Builder
	prevGroup := ""
	for i, it := range items {
		if it.Group != "" && it.Group != prevGroup {
			body.WriteString(groupStyle.Render(truncateLabel("◇ "+it.Group, inner)))
			body.WriteByte('\n')
		}
		prevGroup = it.Group
		text := truncateLabel(itemMark(i == sel, checked != nil, checked[it.ID])+it.ID+". "+it.Label, inner)
		if i == sel {
			// A focused marked row stays green, with the bold cursor style on
			// top so the arrow row remains unmistakable.
			if checked != nil && checked[it.ID] {
				text = markStyle.Foreground(positiveColor).Render(text)
			} else {
				text = markStyle.Render(text)
			}
		} else if checked != nil && checked[it.ID] {
			text = markedStyle.Render(text)
		}
		body.WriteString(text)
		body.WriteByte('\n')
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(truncateLabel("◆ "+title, inner)))
	b.WriteByte('\n')
	if subtitle != "" {
		b.WriteString(subtitleStyle.Render(truncateLabel(subtitle, inner)))
		b.WriteByte('\n')
	}
	b.WriteString(borderNormal.Width(inner).Render(strings.TrimSuffix(body.String(), "\n")))
	b.WriteByte('\n')
	if m != modePlain {
		if typed != "" {
			b.WriteString(markStyle.Render(truncateLabel("ввод: "+typed, inner)))
		} else {
			b.WriteString(subtitleStyle.Render(truncateLabel(help, inner)))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// itemMark prefixes an item line: an arrow on the selected row and, in
// multi-select mode, a checkbox with its current state.
func itemMark(selected, multi, checked bool) string {
	box := ""
	if multi {
		if checked {
			box = "[x] "
		} else {
			box = "[ ] "
		}
	}
	if selected {
		return "▸ " + box
	}
	return "  " + box
}

// groupHeaders counts the group caption rows a rendered window will add.
func groupHeaders(items []Item) int {
	n, prev := 0, ""
	for _, it := range items {
		if it.Group != "" && it.Group != prev {
			n++
		}
		prev = it.Group
	}
	return n
}

// frameRows counts the non-scrolling card rows: title, subtitle, the two
// border rows and the hint line (hints stay visible under NO_COLOR too).
func frameRows(subtitle string) int {
	n := 4
	if subtitle != "" {
		n++
	}
	return n
}

// fitViewport sizes the visible window so items plus their group captions fit
// the rows left over below the frame; the caller keeps the selection inside.
func fitViewport(items []Item, first, avail int) int {
	v := min(len(items)-first, max(1, avail))
	for v > 1 && v+groupHeaders(items[first:first+v]) > avail {
		v--
	}
	return v
}

// readKey normalizes one raw keypress: arrow sequences become j/k, control
// bytes and letters pass through, ignored bytes come back as 0.
func readKey(in *bufio.Reader) (byte, error) {
	b, err := in.ReadByte()
	if err != nil {
		return 0, err
	}
	if b != 27 {
		return b, nil
	}
	if b, err = in.ReadByte(); err != nil {
		return 0, err
	}
	if b != '[' && b != 'O' {
		return b, nil
	}
	if b, err = in.ReadByte(); err != nil {
		return 0, err
	}
	switch b {
	case 'A', 'D':
		return 'k', nil
	case 'B', 'C':
		return 'j', nil
	default:
		return 0, nil
	}
}

// redraw replaces the previously drawn frame in place, without touching
// scrollback.
func redraw(out io.Writer, frame string, lines *int) {
	if *lines != 0 {
		fmt.Fprintf(out, "\x1b[%dA\x1b[J", *lines)
	}
	fmt.Fprint(out, strings.ReplaceAll(frame, "\n", "\r\n"))
	*lines = strings.Count(frame, "\n")
}

// keyboardSession holds the raw-mode state and the viewport budget shared by
// Pick and PickMany; close restores the terminal and the cursor.
type keyboardSession struct {
	out    io.Writer
	fd     int
	old    *term.State
	avail  int
}

func startKeyboard(out io.Writer, subtitle string) (*keyboardSession, error) {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	fmt.Fprint(out, "\x1b[?25l")
	height := 24
	if _, h, err := term.GetSize(fd); err == nil && h > 0 {
		height = h
	}
	return &keyboardSession{out: out, fd: fd, old: old,
		avail: max(1, height-frameRows(subtitle)-1)}, nil
}

func (k *keyboardSession) close() {
	fmt.Fprint(k.out, "\x1b[?25h")
	term.Restore(k.fd, k.old)
}

// scroll slides the window so selected stays visible and reports its bounds.
func (k *keyboardSession) scroll(items []Item, selected, first int) (visible, newFirst int) {
	first = min(first, selected)
	for {
		visible = fitViewport(items, first, k.avail)
		if selected < first+visible {
			return visible, first
		}
		first++
	}
}

func pickKeyboard(in *bufio.Reader, out io.Writer, m mode, width int, title, subtitle string, items []Item) (string, error) {
	kb, err := startKeyboard(out, subtitle)
	if err != nil {
		return pickPrompt(in, out, title, subtitle, items)
	}
	defer kb.close()
	lines, first, selected, typed := 0, 0, 0, ""
	render := func() {
		visible, f := kb.scroll(items, selected, first)
		first = f
		frame := renderMenu(m, width, title, subtitle, items[first:first+visible], selected-first, typed)
		redraw(out, frame, &lines)
	}
	render()
	for {
		key, err := readKey(in)
		if err != nil {
			return "", err
		}
		switch {
		case key == '\r' || key == '\n':
			if typed == "" {
				return items[selected].ID, nil
			}
			for _, it := range items {
				if it.ID == typed {
					return it.ID, nil
				}
			}
			typed = ""
		case key == 'q' || key == 'Q' || key == 3:
			return "", ErrCanceled
		case (key == 127 || key == 8) && typed != "":
			typed = typed[:len(typed)-1]
		case key >= '0' && key <= '9' && len(typed) < 4:
			typed += string(key)
		case key == 'j':
			typed = ""
			selected = (selected + 1) % len(items)
		case key == 'k':
			typed = ""
			selected = (selected - 1 + len(items)) % len(items)
		default:
			continue
		}
		render()
	}
}

// --- multi-select picking ----------------------------------------------------

// PickMany renders a multi-select menu and returns the chosen item IDs.
// In a real terminal the user moves with ↑/↓ or j/k, toggles rows with Space,
// and confirms with Enter. Typed numbers and ranges are added to any marked
// rows on confirmation. With piped input, one line of numbers is enough.
// In both modes q cancels without applying anything.
func PickMany(in *bufio.Reader, out io.Writer, title, subtitle string, items []Item) ([]string, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("нет доступных пунктов")
	}
	m, width := detect(out)
	if m == modePlain || in == nil {
		return pickPromptMany(in, out, title, subtitle, items)
	}
	// Raw keyboard mode only when both stdin and stdout are real TTYs;
	// otherwise fall back to the line prompt on the passed reader.
	if inTTY(os.Stdin) && outTTY(out) {
		return pickKeyboardMany(in, out, m, width, title, subtitle, items)
	}
	return pickPromptMany(in, out, title, subtitle, items)
}

// checkedIDs collects marked items in menu order.
func checkedIDs(items []Item, checked map[string]bool) []string {
	ids := make([]string, 0, len(checked))
	for _, it := range items {
		if checked[it.ID] {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

func pickKeyboardMany(in *bufio.Reader, out io.Writer, m mode, width int, title, subtitle string, items []Item) ([]string, error) {
	kb, err := startKeyboard(out, subtitle)
	if err != nil {
		return pickPromptMany(in, out, title, subtitle, items)
	}
	defer kb.close()
	lines, first, selected := 0, 0, 0
	checked := make(map[string]bool)
	typed := ""
	render := func() {
		visible, f := kb.scroll(items, selected, first)
		first = f
		frame := renderMenuMany(m, width, title, subtitle, items[first:first+visible], selected-first, checked, typed)
		redraw(out, frame, &lines)
	}
	render()
	for {
		key, err := readKey(in)
		if err != nil {
			return nil, err
		}
		switch {
		case key == '\r' || key == '\n':
			if typed != "" {
				ids, warnings := parseIDs(items, typed)
				if len(ids) == 0 || len(warnings) > 0 {
					continue
				}
				for _, id := range checkedIDs(items, checked) {
					if !slices.Contains(ids, id) {
						ids = append(ids, id)
					}
				}
				return ids, nil
			} else if ids := checkedIDs(items, checked); len(ids) > 0 {
				return ids, nil
			} else {
				continue
			}
		case key == 'q' || key == 'Q' || key == 3:
			return nil, ErrCanceled
		case key == ' ':
			if typed == "" {
				id := items[selected].ID
				if checked[id] {
					delete(checked, id)
				} else {
					checked[id] = true
				}
			} else if len(typed) < 80 && !strings.HasSuffix(typed, " ") {
				typed += " "
			}
		case (key == 127 || key == 8) && typed != "":
			typed = typed[:len(typed)-1]
		case len(typed) < 80 && (key >= '0' && key <= '9' || key == '-' && typed != ""):
			typed += string(key)
		case key == 'j':
			typed = ""
			selected = (selected + 1) % len(items)
		case key == 'k':
			typed = ""
			selected = (selected - 1 + len(items)) % len(items)
		default:
			continue
		}
		render()
	}
}

func pickPromptMany(in *bufio.Reader, out io.Writer, title, subtitle string, items []Item) ([]string, error) {
	m, width := detect(out)
	if m == modePlain {
		fmt.Fprintln(out, title)
		if subtitle != "" {
			fmt.Fprintln(out, subtitle)
		}
		fmt.Fprintln(out)
		for i, it := range items {
			if i == 0 || items[i-1].Group != it.Group {
				if it.Group != "" {
					fmt.Fprintf(out, "%s:\n", it.Group)
				}
			}
			fmt.Fprintf(out, "  %s) %s\n", it.ID, it.Label)
		}
		fmt.Fprintln(out)
	} else {
		// Terminal output but line-based input: show the same boxed card.
		fmt.Fprint(out, renderMenuMany(m, width, title, subtitle, items, -1, nil, ""))
	}
	for {
		if in == nil {
			return nil, fmt.Errorf("нет источника ввода")
		}
		line, err := in.ReadString('\n')
		if errors.Is(err, io.EOF) && strings.TrimSpace(line) != "" {
			err = nil
		}
		if err != nil {
			return nil, ErrCanceled
		}
		if strings.EqualFold(strings.TrimSpace(line), "q") {
			return nil, ErrCanceled
		}
		ids, warnings := parseIDs(items, line)
		for _, w := range warnings {
			fmt.Fprintln(out, w)
		}
		if len(ids) > 0 {
			return ids, nil
		}
		fmt.Fprint(out, "Введите номера или диапазоны (3 5-7): ")
	}
}

// parseNum accepts plain digit strings only, so negatives and signs like
// "3--2" never resolve into unexpected items.
func parseNum(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// parseIDs expands one prompt line into item IDs: numeric IDs and a-b ranges
// clamped to the offered span. Input order is preserved, duplicates ignored,
// and unrecognized tokens are reported instead of resolving to other items.
func parseIDs(items []Item, line string) (ids []string, warnings []string) {
	byID := make(map[string]int, len(items))
	lo, hi := 0, 0
	for i, it := range items {
		byID[it.ID] = i
		if n, ok := parseNum(it.ID); ok {
			if lo == 0 || n < lo {
				lo = n
			}
			if n > hi {
				hi = n
			}
		}
	}
	add := func(id string) bool {
		if _, ok := byID[id]; !ok {
			return false
		}
		for _, seen := range ids {
			if seen == id {
				return true
			}
		}
		ids = append(ids, id)
		return true
	}
	for _, part := range strings.Fields(line) {
		if _, ok := parseNum(part); ok {
			if !add(part) {
				warnings = append(warnings, "Нет пункта: "+part)
			}
			continue
		}
		first, last, isRange := strings.Cut(part, "-")
		a, okA := parseNum(first)
		b, okB := parseNum(last)
		if !isRange || !okA || !okB {
			warnings = append(warnings, "Неверный номер: "+part)
			continue
		}
		descending := a > b
		start, end := max(lo, min(a, b)), min(hi, max(a, b))
		found := false
		for i := start; i <= end; i++ {
			n := i
			if descending {
				n = end - (i - start)
			}
			found = add(strconv.Itoa(n)) || found
			if i == end {
				break
			}
		}
		if !found {
			warnings = append(warnings, "Нет пунктов: "+part)
		}
	}
	return ids, warnings
}

// --- status rendering -------------------------------------------------------

func Status(out io.Writer, title string, rows [][2]string) {
	m, width := detect(out)
	if m == modePlain {
		fmt.Fprintln(out, title)
		w := 0
		for _, r := range rows {
			if len(r[0]) > w {
				w = len(r[0])
			}
		}
		for _, r := range rows {
			fmt.Fprintf(out, "  %-*s  %s\n", w, r[0], r[1])
		}
		return
	}

	inner := width - 8
	if inner < minCardWidth {
		inner = minCardWidth
	}
	if inner > maxCardWidth {
		inner = maxCardWidth
	}
	labelWidth := 0
	for _, r := range rows {
		if l := lipgloss.Width(r[0]); l > labelWidth {
			labelWidth = l
		}
	}
	valueLimit := inner - labelWidth - 4

	var body strings.Builder
	for _, r := range rows {
		label := subtitleStyle.Render(fmt.Sprintf("%-*s", labelWidth, truncateLabel(r[0], labelWidth)))
		value := truncateLabel(r[1], valueLimit)
		if m == modeColor {
			value = colorValue(r[1], value)
		}
		body.WriteString(label + "  " + value + "\n")
	}

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.AdaptiveColor{Light: "245", Dark: "238"}).
		Padding(0, 1).
		Render(titleStyle.Render(title) + "\n" + body.String())
	fmt.Fprintln(out, card)
}

// colorValue tints obviously positive or negative statuses so results read at
// a glance; anything else stays default.
func colorValue(v, rendered string) string {
	neg := []string{"нет", "ошибка", "не установлен", "отсутствует", "остановлен", "fail", "failed", "error"}
	pos := []string{"да", "установлен", "готово", "работает", "ok", "done", "успешно"}
	lower := strings.ToLower(strings.TrimLeft(v, "●○↻ "))
	for _, s := range neg {
		if strings.HasPrefix(lower, s) {
			return lipgloss.NewStyle().
				Foreground(attentionColor).
				Render(rendered)
		}
	}
	for _, s := range pos {
		if strings.HasPrefix(lower, s) {
			return lipgloss.NewStyle().
				Foreground(positiveColor).
				Render(rendered)
		}
	}
	return rendered
}

// --- step execution ---------------------------------------------------------

// Step renders label, runs run, and reports the outcome on one legible line.
func Step(out io.Writer, label string, run func() error) error {
	m, _ := detect(out)
	if m == modePlain {
		fmt.Fprintf(out, "%s ... ", label)
		err := run()
		if err != nil {
			fmt.Fprintf(out, "ошибка: %v\n", err)
			return err
		}
		fmt.Fprintln(out, "готово")
		return nil
	}

	fmt.Fprintf(out, "▸ %s …\n", label)
	err := run()
	status := "✓ готово"
	style := lipgloss.NewStyle().Foreground(positiveColor).Bold(true)
	if err != nil {
		status = fmt.Sprintf("✗ ошибка: %v", err)
		style = lipgloss.NewStyle().Foreground(attentionColor).Bold(true)
	}
	if m == modeColor {
		status = style.Render(status)
	}
	fmt.Fprintln(out, status)
	return err
}
