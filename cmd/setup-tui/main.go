// Command setup-tui renders KARENET setup menus while the user picks an
// item. The Bash installer feeds the menu over stdin, the picker prints the
// chosen ID to stdout, and the Bash side then performs the actual action.
// Nothing else — installs, statuses, updates — happens in Go, and the Go
// process is gone by the time Bash runs the action.
package main

import (
	"fmt"
	"os"
)

func main() {
	// --checklist switches the picker to multi-select mode: the answer is
	// the checked IDs, one per line, and canceling reports "0".
	checklist := len(os.Args) > 1 && os.Args[1] == "--checklist"
	if err := run(os.Stdin, os.Stdout, checklist); err != nil {
		// Protocol or terminal failure: Bash falls back to the menu it
		// renders itself, so exit non-zero with empty stdout.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run wires stdin to the protocol parser and stdout to the answer: the
// single chosen ID, or in checklist mode the checked IDs one per line
// (possibly none). The screen and keyboard live on the controlling
// terminal (/dev/tty) because stdout belongs to the protocol answer.
func run(in *os.File, out *os.File, checklist bool) error {
	parse := parseMenu
	if checklist {
		parse = parseChecklist
	}
	m, err := parse(in)
	if err != nil {
		return err
	}
	answer, ok := runPicker(m)
	if !ok {
		return fmt.Errorf("picker failed")
	}
	if answer != "" {
		_, err = fmt.Fprintln(out, answer)
	}
	return err
}
