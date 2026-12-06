package main

import (
	"errors"
	"strings"
	"testing"
)

const nul = "\x00"

func nulJoin(fields ...string) string {
	out := make([]string, len(fields))
	copy(out, fields)
	return strings.Join(out, nul) + nul
}

func frameIntro(title string, status ...string) string {
	out := "╭──────╮\n│ " + title + " │\n╰──────╯"
	if len(status) > 0 {
		out += "\n\n" + strings.Join(status, "\n")
	}
	return out
}

func validMenuPayload() string {
	return nulJoin(
		frameIntro("\x1b[1mKARENET · v2.1.0 — Меню\x1b[0m", "\x1b[32mСтатус: ок\x1b[0m"),
		"Выберите пункт",
		"\x1b[1;92mподвал\x1b[0m",
		"", "Сервер", "normal",
		"1", " 1. Настройки", "normal",
		"4", " 4. Beszel", "accent",
		"7", " 7. Обновить", "warning",
		"0", " 0. Выход", "normal",
	)
}

func TestParseMenuValid(t *testing.T) {
	m, err := parseMenu(strings.NewReader(validMenuPayload()))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if m.prompt != "Выберите пункт" || m.footer != "подвал" {
		t.Errorf("prompt/footer mismatch: %q %q", m.prompt, m.footer)
	}
	if title, status := m.titleAndStatus(); title != "KARENET · v2.1.0 — Меню" || status != "Статус: ок" {
		t.Errorf("title/status mismatch: %q %q", title, status)
	}
	if len(m.items) != 4 {
		t.Fatalf("want 4 selectable items, got %d", len(m.items))
	}
	// The group header folds into the first item of the group.
	if m.items[0].group != "Сервер" {
		t.Errorf("first item should carry group prefix, got %q", m.items[0].group)
	}
	if m.items[1].group != "" {
		t.Errorf("later items must not inherit the group, got %q", m.items[1].group)
	}
	for _, e := range m.items {
		if !m.hasID(e.id) {
			t.Errorf("hasID(%q) false", e.id)
		}
	}
	if m.hasID("9") {
		t.Error("hasID(9) should be false")
	}
}

func TestParseMenuErrors(t *testing.T) {
	cases := []struct {
		name string
		data string
		want error
	}{
		{"empty", "", errTruncated},
		{"header only", nulJoin("intro", "prompt", "footer"), errNoQuitItem},
		{"two fields", "intro" + nul + "prompt" + nul, errTruncated},
		{"odd tail", nulJoin("i", "p", "f", "0", " 0. Выход", "normal", "1"), errTruncated},
		{"missing terminator", strings.TrimSuffix(validMenuPayload(), nul), errTruncated},
		{"signed id", nulJoin("i", "p", "f", "0", " 0", "normal", "+1", " +1", "normal"), errBadID},
		{"duplicate id", nulJoin("i", "p", "f", "0", " 0", "normal", "0", " 0 again", "normal"), errDuplicateID},
		{"no zero", nulJoin("i", "p", "f", "1", " 1", "normal", "2", " 2", "normal"), errNoQuitItem},
		{"bad id", nulJoin("i", "p", "f", "0", " 0", "normal", "x", " x item", "normal"), errBadID},
		{"bad tone", nulJoin("i", "p", "f", "0", " 0", "normal", "1", " 1", "purple"), errBadTone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseMenu(strings.NewReader(tc.data))
			if !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func TestParseMenuOversize(t *testing.T) {
	payload := validMenuPayload() + strings.Repeat("x", maxInputSize)
	_, err := parseMenu(strings.NewReader(payload))
	if !errors.Is(err, errOversize) {
		t.Fatalf("want errOversize, got %v", err)
	}
}

func TestParseMenuEmptyToneIsNormal(t *testing.T) {
	m, err := parseMenu(strings.NewReader(nulJoin("i", "p", "f", "0", " 0", "")))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if m.items[0].tone != toneNormal {
		t.Errorf("want %q tone, got %q", toneNormal, m.items[0].tone)
	}
}

func TestTitleAndStatus(t *testing.T) {
	cases := []struct {
		name, intro, title, status string
	}{
		{"framed", frameIntro("Заголовок", "Статус: ок"), "Заголовок", "Статус: ок"},
		{"framed no status", frameIntro("Заголовок"), "Заголовок", ""},
		{"plain", "Просто заголовок\nи хвост", "Просто заголовок", "и хвост"},
		{"empty", "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &menu{intro: tc.intro}
			title, status := m.titleAndStatus()
			if title != tc.title || status != tc.status {
				t.Errorf("want (%q, %q), got (%q, %q)", tc.title, tc.status, title, status)
			}
		})
	}
}
