package main

import (
	"bufio"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/KARENETT/server/internal/setup"
)

func TestInstallAllOptionalTools(t *testing.T) {
	for _, tc := range []struct {
		name, answers string
		want          []string
	}{
		{"default skips", "\n\n\n", nil},
		{"only XanMod", "да\nнет\nнет\n", []string{"tools:xanmod"}},
		{"only TrafficGuard", "нет\nда\nнет\n", []string{"tools:trafficguard"}},
		{"only DS-Guard", "нет\nнет\nда\n", []string{"tools:ds-guard"}},
		{"closed input skips", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &setup.Env{Bulk: true, In: bufio.NewReader(strings.NewReader(tc.answers)), Out: io.Discard, Err: io.Discard}
			var installed []string
			var reachedSysctl bool
			err := installAllSteps(e, func(_ *setup.Env, action string) error {
				switch action {
				case "tools:xanmod", "tools:trafficguard", "tools:ds-guard":
					installed = append(installed, action)
				case "system:sysctl":
					reachedSysctl = true
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(installed, tc.want) {
				t.Fatalf("installed %v, want %v", installed, tc.want)
			}
			if !reachedSysctl {
				t.Fatal("installation did not continue to sysctl")
			}
		})
	}
}
