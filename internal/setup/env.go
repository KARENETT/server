package setup

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/term"
)

type Env struct {
	In       *bufio.Reader
	Out, Err io.Writer
	Home     string
	Bulk     bool
	SSHPort  int
	Input    *os.File
}

func (e *Env) command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	if e.Bulk {
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	}
	return cmd
}

func (e *Env) Run(name string, args ...string) error {
	cmd := e.command(name, args...)
	if !e.Bulk && e.Input != nil {
		cmd.Stdin = e.Input
	}
	cmd.Stdout, cmd.Stderr = e.Out, e.Err
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (e *Env) Output(name string, args ...string) (string, error) {
	data, err := e.command(name, args...).Output()
	return string(data), err
}

func (e *Env) logLine(msg string) {
	fmt.Fprintf(e.Out, "[%s] %s\n", time.Now().Format(time.TimeOnly), msg)
}
func (e *Env) infoLine(msg string)  { fmt.Fprintln(e.Out, "[ИНФОРМАЦИЯ]", msg) }
func (e *Env) warnLine(msg string)  { fmt.Fprintln(e.Err, "[ПРЕДУПРЕЖДЕНИЕ]", msg) }
func (e *Env) errorLine(msg string) { fmt.Fprintln(e.Err, "[ОШИБКА]", msg) }

func (e *Env) readLine() (string, error) {
	if e.In == nil {
		e.In = bufio.NewReader(os.Stdin)
	}
	line, err := e.In.ReadString('\n')
	if len(line) == 0 && err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (e *Env) Prompt(label string) (string, error) {
	fmt.Fprintf(e.Err, "? %s ", label)
	return e.readLine()
}

func (e *Env) Secret(label string) (string, error) {
	if e.Input == nil || !term.IsTerminal(int(e.Input.Fd())) {
		return e.Prompt(label)
	}
	fmt.Fprintf(e.Err, "? %s ", label)
	line, err := term.ReadPassword(int(e.Input.Fd()))
	fmt.Fprintln(e.Err)
	return string(line), err
}

func (e *Env) Confirm(label string, defaultYes bool) bool {
	return e.Bulk || e.ConfirmInteractive(label, defaultYes)
}

func (e *Env) ConfirmInteractive(label string, defaultYes bool) bool {
	if !strings.HasSuffix(label, "]") {
		if defaultYes {
			label += " [Y/n]"
		} else {
			label += " [y/N]"
		}
	}
	answer, err := e.Prompt(label)
	return err == nil && isYesAnswer(answer, defaultYes)
}

func isYesAnswer(answer string, defaultYes bool) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "":
		return defaultYes
	case "y", "yes", "д", "да":
		return true
	default:
		return false
	}
}
