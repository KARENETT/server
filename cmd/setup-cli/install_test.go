package main

import (
	"bufio"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/KARENETT/server/internal/setup"
	"github.com/KARENETT/server/internal/ui"
)

func TestPickSetupSteps(t *testing.T) {
	for _, tc := range []struct {
		name, answers string
		want          []string
		cancel        error
	}{
		{"unknown id warns", "99\n3\n", []string{"system:packages"}, nil},
		{"highlighted row runs", "13\r", []string{"tools:docker"}, nil},
		{"marked rows run in order", "13 6\r", []string{"tools:docker", "system:ssh"}, nil},
		{"q cancels", "q", nil, ui.ErrCanceled},
		{"EOF cancels", "", nil, ui.ErrCanceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &setup.Env{In: bufio.NewReader(strings.NewReader(tc.answers)), Out: io.Discard, Err: io.Discard}
			steps, err := pickSetupSteps(e, "Полная настройка сервера")
			if !errors.Is(err, tc.cancel) {
				t.Fatalf("err = %v, want %v", err, tc.cancel)
			}
			var got []string
			for _, c := range steps {
				got = append(got, c.action)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("selected %v, want %v", got, tc.want)
			}
		})
	}
}
