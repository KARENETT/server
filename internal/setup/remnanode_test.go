package setup

import (
	"os"
	"path/filepath"
	"testing"
)

// TestWriteRemnanodePanelRule covers the save contract and the fresh-node
// regression: writing the rule file must succeed even when the legacy
// panel-ip file (removed after the rule file gains "ip|port") does not exist.
func TestWriteRemnanodePanelRule(t *testing.T) {
	dir := t.TempDir()
	ruleFile := filepath.Join(dir, "panel-access")
	legacyFile := filepath.Join(dir, "panel-ip")

	write := func(rulePath, legacyPath, ip, port string) error {
		if err := writeFileAtomic(rulePath, 0o600, []byte(ip+"|"+port+"\n")); err != nil {
			return err
		}
		_ = os.Remove(legacyPath)
		return nil
	}

	if err := write(ruleFile, legacyFile, "203.0.113.7", "2222"); err != nil {
		t.Fatalf("fresh node: %v", err)
	}
	data, err := os.ReadFile(ruleFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "203.0.113.7|2222\n" {
		t.Fatalf("rule file = %q", data)
	}
	if fi, err := os.Stat(ruleFile); err != nil || fi.Mode().Perm() != 0600 {
		t.Fatalf("mode = %v, err = %v", fi, err)
	}

	if err := os.WriteFile(legacyFile, []byte("203.0.113.9\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := write(ruleFile, legacyFile, "203.0.113.8", "30100"); err != nil {
		t.Fatalf("legacy cleanup: %v", err)
	}
	if _, err := os.Stat(legacyFile); !os.IsNotExist(err) {
		t.Fatalf("legacy file still exists: %v", err)
	}
	data, err = os.ReadFile(ruleFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "203.0.113.8|30100\n" {
		t.Fatalf("rule file after update = %q", data)
	}
}
