package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/KARENETT/server/internal/setup"
)

func TestInstallReleasePreservesOldBinaryOnVerificationFailure(t *testing.T) {
	const asset = "setup-cli-linux-amd64"
	const payload = "new binary"
	for _, tc := range []struct {
		name, manifest, want string
		fail                 bool
	}{
		{"valid", fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(payload)), asset), payload, false},
		{"corrupt", fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("wrong")), asset), "old binary", true},
		{"missing", fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(payload)), "other"), "old binary", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/SHA256SUMS":
					fmt.Fprint(w, tc.manifest)
				case "/" + asset:
					fmt.Fprint(w, payload)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			path := filepath.Join(t.TempDir(), "setup-cli")
			if err := os.WriteFile(path, []byte("old binary"), 0755); err != nil {
				t.Fatal(err)
			}
			err := installRelease(srv.URL+"/", asset, path)
			if (err != nil) != tc.fail {
				t.Fatalf("installRelease: %v", err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.want {
				t.Fatalf("binary = %q, want %q", data, tc.want)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0755 {
				t.Fatalf("binary mode = %o", info.Mode().Perm())
			}
		})
	}
}

func TestNewer(t *testing.T) {
	for _, tc := range []struct {
		have, want string
		isNew      bool
	}{
		{"1.4.0-dev", "v1.4.0", true}, {"1.4.0", "v1.4.0", false}, {"1.4.9", "v1.4.10", true}, {"2.0.0", "v1.5.0", false},
	} {
		if got := newer(tc.have, tc.want); got != tc.isNew {
			t.Errorf("newer(%q,%q)=%t, want %t", tc.have, tc.want, got, tc.isNew)
		}
	}
}

func TestAutoUpdate(t *testing.T) {
	failure := errors.New("test failure")
	for _, tc := range []struct {
		name, tag                             string
		checkErr, installErr, restartErr      error
		wantInstall, wantRestart, wantWarning bool
	}{
		{name: "older release", tag: "v0.0.0"},
		{name: "offline", checkErr: failure, wantWarning: true},
		{name: "failed verification", tag: "v999.0.0", installErr: failure, wantInstall: true, wantWarning: true},
		{name: "update and restart", tag: "v999.0.0", wantInstall: true, wantRestart: true},
		{name: "failed restart", tag: "v999.0.0", restartErr: failure, wantInstall: true, wantRestart: true, wantWarning: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, warnings bytes.Buffer
			e := &setup.Env{Out: &out, Err: &warnings}
			installed, restarted := false, false
			autoUpdate(e, func() (string, error) {
				return tc.tag, tc.checkErr
			}, func(tag string) error {
				if tag != tc.tag {
					t.Fatalf("installing %q, want %q", tag, tc.tag)
				}
				installed = true
				return tc.installErr
			}, func() error {
				if !installed || tc.installErr != nil {
					t.Fatal("restart before successful installation")
				}
				restarted = true
				return tc.restartErr
			})
			if installed != tc.wantInstall || restarted != tc.wantRestart || (warnings.Len() != 0) != tc.wantWarning {
				t.Fatalf("installed=%v restarted=%v warnings=%q", installed, restarted, warnings.String())
			}
		})
	}
}
