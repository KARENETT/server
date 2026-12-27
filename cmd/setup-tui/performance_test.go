package main

import (
	"fmt"
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func BenchmarkPickerMove(b *testing.B) {
	defer testRenderer()
	rend = lipgloss.NewRenderer(io.Discard, termenv.WithProfile(termenv.ANSI256))
	colorize, profile = true, termenv.ANSI256
	for _, checklist := range []bool{false, true} {
		fields := []string{frameIntro("KARENET · v2.4.0 — Установка"), "Выберите компоненты", ""}
		if !checklist {
			fields[0] = frameIntro("KARENET · Главное меню", "RemnaNode   Работает", "Caddy       Остановлен", "Nginx       Не установлен")
		}
		for i := 1; i <= 17; i++ {
			fields = append(fields, fmt.Sprint(i), "Настроить компонент сервера", "normal")
		}
		if !checklist {
			fields = append(fields, "0", "Выход", "normal")
		}
		m, err := parseMenuMode(strings.NewReader(nulJoin(fields...)), checklist)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("checklist=%t", checklist), func(b *testing.B) {
			p := newPicker(m)
			p.width, p.height = 80, 24
			b.ReportAllocs()
			for b.Loop() {
				p.key(tea.KeyMsg{Type: tea.KeyDown})
				p.View()
			}
		})
	}
}
