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
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// ErrCanceled is returned by Pick on q or Ctrl+C.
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
	borderNormal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "245", Dark: "238"}).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().Bold(true)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "245", Dark: "244"})

	groupStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "61", Dark: "99"})

	markStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "5", Dark: "212"}).
			Bold(true)
)

const (
	minCardWidth  = 24
	maxCardWidth  = 72
	titleHelpText = "↑/↓ · номер + Enter · q — назад"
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
	inner := max(1, min(width-5, maxCardWidth-4))
	var body strings.Builder
	prevGroup := ""
	for i, it := range items {
		if it.Group != "" && it.Group != prevGroup {
			body.WriteString(groupStyle.Render(truncateLabel("◇ "+it.Group, inner)))
			body.WriteByte('\n')
		}
		prevGroup = it.Group
		mark := "  "
		if i == sel {
			mark = "▸ "
		}
		text := truncateLabel(mark+it.ID+". "+it.Label, inner)
		if i == sel {
			text = markStyle.Render(text)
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
	if m == modeColor {
		if typed != "" {
			b.WriteString(markStyle.Render(truncateLabel("ввод: "+typed, inner)))
		} else {
			b.WriteString(subtitleStyle.Render(truncateLabel(titleHelpText, inner)))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func pickKeyboard(in *bufio.Reader, out io.Writer, m mode, width int, title, subtitle string, items []Item) (string, error) {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return pickPrompt(in, out, title, subtitle, items)
	}
	defer term.Restore(fd, old)
	fmt.Fprint(out, "\x1b[?25l")
	defer fmt.Fprint(out, "\x1b[?25h")

	height := 24
	if _, h, err := term.GetSize(fd); err == nil && h > 0 {
		height = h
	}
	visible := min(len(items), max(1, (height-7)/2))
	selected, first, lines := 0, 0, 0
	typed := ""
	render := func() {
		if selected < first {
			first = selected
		} else if selected >= first+visible {
			first = selected - visible + 1
		}
		frame := renderMenu(m, width, title, subtitle, items[first:first+visible], selected-first, typed)
		if lines != 0 {
			fmt.Fprintf(out, "\x1b[%dA\x1b[J", lines)
		}
		fmt.Fprint(out, strings.ReplaceAll(frame, "\n", "\r\n"))
		lines = strings.Count(frame, "\n")
	}
	render()
	escape := 0
	for {
		key, err := in.ReadByte()
		if err != nil {
			return "", err
		}
		if escape == 1 {
			escape = 0
			if key == '[' || key == 'O' {
				escape = 2
				continue
			}
		} else if escape == 2 {
			escape = 0
			switch key {
			case 'A', 'D':
				key = 'k'
			case 'B', 'C':
				key = 'j'
			default:
				continue
			}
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
		case key == 27:
			escape = 1
			continue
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
				Foreground(lipgloss.AdaptiveColor{Light: "1", Dark: "203"}).
				Render(rendered)
		}
	}
	for _, s := range pos {
		if strings.HasPrefix(lower, s) {
			return lipgloss.NewStyle().
				Foreground(lipgloss.AdaptiveColor{Light: "2", Dark: "114"}).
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
	style := lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "2", Dark: "114"}).Bold(true)
	if err != nil {
		status = fmt.Sprintf("✗ ошибка: %v", err)
		style = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "1", Dark: "203"}).Bold(true)
	}
	if m == modeColor {
		status = style.Render(status)
	}
	fmt.Fprintln(out, status)
	return err
}
