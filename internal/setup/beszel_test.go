package setup

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBeszelHubAndFirewall(t *testing.T) {
	for _, tc := range []struct {
		name, input, ip string
		legacy, fail    bool
	}{
		{"default Hub and invalid address retry", "\nssh-ed25519 test\ntest-token\n192.0.2.0/24\n192.0.2.10\n", "192.0.2.10", false, false},
		{"existing credentials and IPv6", "2001:db8::42\n", "2001:db8::42", true, false},
		{"firewall failure does not start agent", "\nssh-ed25519 test\ntest-token\n192.0.2.20\n", "192.0.2.20", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := t.TempDir()
			calls := filepath.Join(bin, "calls")
			t.Setenv("PATH", bin)
			t.Setenv("CALLS", calls)
			if tc.fail {
				t.Setenv("UFW_STATUS", "1")
			} else {
				t.Setenv("UFW_STATUS", "0")
			}
			for name, script := range map[string]string{
				"docker": "#!/bin/sh\nprintf 'docker %s\\n' \"$*\" >> \"$CALLS\"\n",
				"ufw":    "#!/bin/sh\nprintf 'ufw %s\\n' \"$*\" >> \"$CALLS\"\nexit \"$UFW_STATUS\"\n",
			} {
				if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
			}
			dir := t.TempDir()
			compose := filepath.Join(dir, "docker-compose.yml")
			hub := beszelDefaultHub
			if tc.legacy {
				hub = "https://hub.example.com"
				old := strings.Replace(beszelComposeTemplate(hub, "ssh-ed25519 test", "test-token"), beszelListener, beszelLegacyListener, 1)
				if err := os.WriteFile(compose, []byte(old), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var output bytes.Buffer
			e := &Env{In: bufio.NewReader(strings.NewReader(tc.input)), Out: &output, Err: &output}
			if err := e.installBeszel(dir); (err != nil) != tc.fail {
				t.Fatalf("installBeszel: %v", err)
			}
			data, err := os.ReadFile(compose)
			if err != nil {
				t.Fatal(err)
			}
			if cfg := string(data); !strings.Contains(cfg, `LISTEN: "45876"`) ||
				!strings.Contains(cfg, "HUB_URL: '"+hub+"'") ||
				!strings.Contains(cfg, "TOKEN: 'test-token'") || strings.Contains(cfg, "DISABLE_SSH") {
				t.Fatalf("unexpected Compose settings: %s", data)
			}
			fi, err := os.Stat(compose)
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode().Perm() != 0600 {
				t.Fatalf("Compose mode: %o", fi.Mode().Perm())
			}
			trace, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			log := string(trace)
			rule := "ufw allow from " + tc.ip + " to any port 45876 proto tcp\n"
			firewall, start := strings.Index(log, rule), strings.Index(log, " up -d --wait\n")
			if strings.Count(log, "ufw ") != 1 || firewall < 0 || (tc.fail && start != -1) || (!tc.fail && start <= firewall) {
				t.Fatalf("unexpected command sequence:\n%s", log)
			}
		})
	}
}
