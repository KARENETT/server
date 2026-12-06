package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// maxInputSize limits how much data is read from stdin. The Bash side feeds
// the picker a full menu (intro, prompt, footer, triples); anything bigger is
// a protocol violation and must fail closed.
const maxInputSize = 64 * 1024

var sgr = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// Tones understood by the picker, produced by menu_pick from menu_colors.
const (
	toneNormal  = "normal"
	toneAccent  = "accent"
	toneWarning = "warning"
	toneDanger  = "danger"
)

var validTones = map[string]bool{
	toneNormal: true, toneAccent: true, toneWarning: true, toneDanger: true,
}

// entry is one selectable menu row. Group headers (empty ID in the protocol)
// never appear here: they are folded into the first item of their group.
type entry struct {
	id    string
	label string
	tone  string
	group string // non-empty when this item opens a group
}

// menu is the parsed stdin protocol payload.
type menu struct {
	intro  string
	prompt string
	footer string
	items  []entry
}

// chooseQuit is the ID emitted when the user backs out of the menu.
const chooseQuit = "0"

var (
	errOversize    = errors.New("protocol input exceeds 64 KiB")
	errTruncated   = errors.New("protocol input truncated: incomplete field or triple")
	errNoQuitItem  = errors.New("protocol input has no item with id 0")
	errDuplicateID = errors.New("protocol input has duplicate numeric item id")
	errBadID       = errors.New("protocol input has non-numeric item id")
	errBadTone     = errors.New("protocol input has unknown tone")
)

func errAt(field int, err error) error {
	return fmt.Errorf("%w at field %d", err, field)
}

// parseMenu reads NUL-separated fields from r:
//
//	intro \0 prompt \0 footer \0 (id \0 label \0 tone \0)*
//
// Every field, including the last tone, ends in NUL.
func parseMenu(r io.Reader) (*menu, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInputSize+1))
	if err != nil {
		return nil, fmt.Errorf("read protocol input: %w", err)
	}
	if len(data) > maxInputSize {
		return nil, errOversize
	}
	if len(data) == 0 || data[len(data)-1] != 0 {
		return nil, errTruncated
	}
	fields := bytes.Split(data[:len(data)-1], []byte{0})
	const header = 3
	if len(fields) < header {
		return nil, errTruncated
	}
	m := &menu{
		intro:  sgr.ReplaceAllString(string(fields[0]), ""),
		prompt: string(fields[1]),
		footer: sgr.ReplaceAllString(string(fields[2]), ""),
	}
	body := fields[header:]
	if len(body)%3 != 0 {
		return nil, errTruncated
	}
	seen := make(map[string]bool)
	pendingGroup := ""
	for i := 0; i < len(body); i += 3 {
		id := string(body[i])
		label := string(body[i+1])
		tone := string(body[i+2])
		field := header + i
		if tone == "" {
			tone = toneNormal
		}
		if !validTones[tone] {
			return nil, errAt(field+2, errBadTone)
		}
		if id == "" {
			// Group header: its label prefixes the next selectable item; the
			// row itself is not selectable.
			pendingGroup = label
			continue
		}
		if strings.IndexFunc(id, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return nil, errAt(field, errBadID)
		}
		if seen[id] {
			return nil, errAt(field, errDuplicateID)
		}
		seen[id] = true
		e := entry{id: id, label: label, tone: tone}
		if pendingGroup != "" {
			e.group = pendingGroup
			pendingGroup = ""
		}
		m.items = append(m.items, e)
	}
	if !seen[chooseQuit] {
		return nil, errNoQuitItem
	}
	return m, nil
}

// hasID reports whether id is one of the selectable item IDs.
func (m *menu) hasID(id string) bool {
	for _, e := range m.items {
		if e.id == id {
			return true
		}
	}
	return false
}

// statusText returns the status lines of the intro: status rows the Bash
// side renders inside the frame (below the title) plus trailing lines after
// the frame's closing border. Submenu statuses live below the frame; the
// main menu keeps its statuses inside it.
func (m *menu) statusText() string {
	_, status := m.titleAndStatus()
	return status
}

// titleAndStatus splits the Bash menu frame intro into its title line and
// the status text. A frame looks like:
//
//	╭───────╮
//	│ Title │
//	├───────┤   (optional divider)
//	│ ...   │   (optional interior status rows)
//	╰───────╯
//	<status lines, if any>
//
// Interior status rows (the main menu keeps its statuses inside the frame)
// and trailing lines (submenu statuses live below the frame) are both part
// of the status text. Without a frame, the first non-empty line is the title.
func (m *menu) titleAndStatus() (title, status string) {
	lines := strings.Split(m.intro, "\n")
	trim := func(lines []string) string {
		start, end := 0, len(lines)
		for start < end && strings.TrimSpace(lines[start]) == "" {
			start++
		}
		for end > start && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		return strings.Join(lines[start:end], "\n")
	}
	if len(lines) >= 2 && strings.HasPrefix(strings.TrimSpace(lines[0]), "╭") {
		t := strings.TrimSpace(lines[1])
		t = strings.TrimPrefix(t, "│ ")
		t = strings.TrimSuffix(t, " │")
		title = strings.TrimSpace(t)
		var interior, trailing []string
		closed, trailingStart := false, true
		for i, line := range lines {
			if i < 2 {
				continue
			}
			t := strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(t, "╰"):
				closed = true
			case closed:
				if strings.TrimSpace(line) != "" {
					trailingStart = false
				}
				if !trailingStart {
					trailing = append(trailing, line)
				}
			case strings.HasPrefix(t, "├"):
			case strings.HasPrefix(t, "│"):
				interior = append(interior, strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(t, "│ "), " │")))
			}
		}
		status = trim(append(interior, trailing...))
		return title, status
	}
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line), trim(lines[i+1:])
		}
	}
	return "", ""
}
