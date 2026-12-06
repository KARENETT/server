package setup

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToolsBunAlreadyInstalled(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho 1.2.3\n"
	if err := os.WriteFile(filepath.Join(bin, "bun"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	e := &Env{In: bufio.NewReader(strings.NewReader("")), Out: io.Discard, Err: io.Discard, Home: t.TempDir()}
	var buf strings.Builder
	e.Out = &buf
	if err := e.Tools("nodejs"); err != nil {
		t.Fatalf("Tools(nodejs) with bun present: %v", err)
	}
	if !strings.Contains(buf.String(), "Bun уже установлен (1.2.3)") {
		t.Fatalf("expected already-installed notice, got %q", buf.String())
	}
}

func TestToolsUnknownAction(t *testing.T) {
	e := &Env{In: bufio.NewReader(strings.NewReader("")), Out: io.Discard, Err: io.Discard}
	if err := e.Tools("node"); err == nil {
		t.Fatal("expected error for removed node action")
	}
}
