package main

import "github.com/gdamore/tcell/v2"

// runAndPick is runPicker's Run step, factored out so tests can size the
// screen between buildPicker (which Init()s it) and Run's first draw.
func runAndPick(p *picker, _ tcell.Screen) string {
	if err := p.app.Run(); err != nil {
		return ""
	}
	if p.choice != "" {
		return p.choice
	}
	return chooseQuit
}
