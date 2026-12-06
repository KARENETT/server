// Command setup-tui renders KARENET setup menus while the user picks an
// item. The Bash installer feeds the menu over stdin, the picker prints the
// chosen ID to stdout, and the Bash side then performs the actual action.
// Nothing else — installs, statuses, updates — happens in Go, and the Go
// process is gone by the time Bash runs the action.
package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		// Protocol or terminal failure: Bash falls back to the menu it
		// renders itself, so exit non-zero with empty stdout.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// tview.SetScreen calls Init synchronously but discards its error.
type checkedScreen struct {
	tcell.Screen
	initErr error
}

func (s *checkedScreen) Init() error {
	s.initErr = s.Screen.Init()
	return s.initErr
}

// run wires stdin to the protocol parser and stdout to the single-ID answer.
// The screen is opened on the controlling terminal (/dev/tty) because stdout
// belongs to the protocol answer.
func run(in *os.File, out *os.File) error {
	m, err := parseMenu(in)
	if err != nil {
		return err
	}

	tty, err := tcell.NewDevTty()
	if err != nil {
		return fmt.Errorf("open controlling terminal: %w", err)
	}
	screen, err := tcell.NewTerminfoScreenFromTty(tty)
	if err != nil {
		_ = tty.Close()
		return fmt.Errorf("initialize terminal screen: %w", err)
	}
	// Once the screen is on the app, tview owns its lifecycle: Stop() Fini's
	// it, and tcell's finalize() restores the terminal and closes the tty.
	checked := &checkedScreen{Screen: screen}
	choice := runPicker(checked, m)
	if checked.initErr != nil {
		_ = tty.Close()
		return fmt.Errorf("initialize terminal screen: %w", checked.initErr)
	}
	if choice == "" {
		return fmt.Errorf("picker failed")
	}
	_, err = fmt.Fprintln(out, choice)
	return err
}
