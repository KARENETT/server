// Command setup-tui renders KARENET setup menus while the user picks an
// item. The Bash installer feeds the menu over stdin, the picker prints the
// chosen ID to stdout, and the Bash side then performs the actual action.
// Nothing else — installs, statuses, updates — happens in Go, and the Go
// process is gone by the time Bash runs the action.
package main

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		// Protocol or terminal failure: Bash falls back to the menu it
		// renders itself, so exit non-zero with empty stdout.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run wires stdin to the protocol parser and stdout to the single-ID answer.
// The screen and keyboard live on the controlling terminal (/dev/tty)
// because stdout belongs to the protocol answer.
func run(in *os.File, out *os.File) error {
	m, err := parseMenu(in)
	if err != nil {
		return err
	}
	choice := runPicker(m)
	if choice == "" {
		return fmt.Errorf("picker failed")
	}
	_, err = fmt.Fprintln(out, choice)
	return err
}

// ttyFlushInput discards unread input bytes from the terminal so typed-ahead
// keys never surface in the Bash prompt after the picker exits.
func ttyFlushInput(tty *os.File) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, tty.Fd(), unix.TCIFLUSH, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
