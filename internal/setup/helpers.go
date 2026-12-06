package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Paths and defaults shared by the RemnaNode/self-steal modules (scripts/config.sh).
const (
	remnanodeDir         = "/opt/remnanode"
	remnanodeNodePortDef = "30100"
	remnanodePanelIPFile = remnanodeDir + "/panel-ip"
	remnanodeRuleFile    = remnanodeDir + "/panel-access"
	remnanodeEnvFile     = remnanodeDir + "/.env"
	remnanodeComposeFile = remnanodeDir + "/docker-compose.yml"
	selfstealWebDir      = remnanodeDir + "/web"
	setupVersion         = "1.3.1"
)

var hostnamePattern = regexp.MustCompile(
	`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)+$`)

// validIPAddress checks an IPv4/IPv6 literal.
func validIPAddress(address string) bool {
	return net.ParseIP(address) != nil
}

// validTCPPort checks a numeric port in 1..65535.
func validTCPPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}

// validSelfstealDomain mirrors is_valid_selfsteal_domain().
func validSelfstealDomain(domain string) bool {
	return len(domain) <= 253 && hostnamePattern.MatchString(domain)
}

// hasCommand reports whether an executable is on PATH.
func (e *Env) hasCommand(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// dockerDaemonOK reports whether the Docker daemon answers.
func (e *Env) dockerDaemonOK() bool {
	_, err := e.Output("docker", "info")
	return err == nil
}

// dockerComposeV2OK reports whether Docker Compose v2 is present.
func (e *Env) dockerComposeV2OK() bool {
	_, err := e.Output("docker", "compose", "version")
	return err == nil
}

// dockerInspectField returns a trimmed docker inspect field, or "" on failure.
func (e *Env) dockerInspectField(container, format string) string {
	out, err := e.Output("docker", "inspect", "--format", format, container)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// dockerRunning reports whether the container is running.
func (e *Env) dockerRunning(container string) bool {
	return e.dockerInspectField(container, "{{.State.Running}}") == "true"
}

// dockerState returns the container state (running/restarting/exited/…, "" if absent).
func (e *Env) dockerState(container string) string {
	return e.dockerInspectField(container, "{{.State.Status}}")
}

// dockerProject returns the container's compose project label.
func (e *Env) dockerProject(container string) string {
	return e.dockerInspectField(container, `{{ index .Config.Labels "com.docker.compose.project" }}`)
}

// ssListener reports whether ss -lntH matches the given filter expression.
func (e *Env) ssListener(filter string) bool {
	out, err := e.Output("ss", "-lntH", filter)
	return err == nil && strings.TrimSpace(out) != ""
}

// writeFileAtomic writes data to target with the given mode via a temp file
// and rename, mirroring write_file_atomically().
func writeFileAtomic(target string, mode os.FileMode, data []byte) error {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, filepath.Base(target)+".XXXXXX")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, target)
}

// copyFilePreserving copies src to dst keeping mode, like cp -p.
func copyFilePreserving(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if src == dst {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".XXXXXX")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, info.Mode().Perm()); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, dst)
}

// managedFileSidecar mirrors managed_file_sidecar().
func managedFileSidecar(target string) string {
	return target + ".karenet.sha256"
}

// fileSHA256 mirrors managed_file_sha256().
func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// managedFileIsSafe mirrors managed_file_is_safe(): an existing target may be
// overwritten only when the candidate is identical or the sidecar hash matches.
func managedFileIsSafe(target string, candidate []byte) (safe bool, err error) {
	current, serr := os.ReadFile(target)
	if os.IsNotExist(serr) {
		return true, nil
	} else if serr != nil {
		return false, serr
	}
	if string(current) == string(candidate) {
		return true, nil
	}
	sidecar, err := os.ReadFile(managedFileSidecar(target))
	if err != nil {
		return false, nil
	}
	expected := strings.TrimSpace(string(sidecar))
	actual, err := fileSHA256(target)
	if err != nil {
		return false, nil
	}
	return expected != "" && expected == actual, nil
}

// managedFileSaveCandidate mirrors managed_file_save_candidate().
func (e *Env) managedFileSaveCandidate(target string, candidate []byte, mode os.FileMode) error {
	newFile := fmt.Sprintf("%s.new-%s", target, setupVersion)
	if err := writeFileAtomic(newFile, mode, candidate); err != nil {
		e.errorLine("Не удалось сохранить новый вариант конфигурации: " + newFile)
		return err
	}
	e.warnLine("Обнаружены ручные изменения конфигурации; файл не перезаписан: " + target)
	if out, err := e.Output("diff", "-u", target, newFile); err == nil && out != "" {
		fmt.Fprint(e.Out, out)
	}
	e.infoLine("Новый вариант сохранён: " + newFile)
	return nil
}

// managedFileCommit mirrors managed_file_commit(): backup differing targets,
// write the candidate atomically and refresh the sidecar hash.
func managedFileCommit(target string, mode os.FileMode, candidate []byte) error {
	current, err := os.ReadFile(target)
	if err == nil && string(current) != string(candidate) {
		if err := copyFilePreserving(target, target+".bak"); err != nil {
			return err
		}
	}
	if err := writeFileAtomic(target, mode, candidate); err != nil {
		return err
	}
	hash, err := fileSHA256(target)
	if err != nil {
		return err
	}
	return writeFileAtomic(managedFileSidecar(target), 0o644, []byte(hash+"\n"))
}

// snapshotManagedFiles mirrors managed_files_snapshot(): copies every target
// and its sidecar into snapshotDir with present/missing markers.
func snapshotManagedFiles(snapshotDir string, targets ...string) error {
	if err := os.MkdirAll(snapshotDir, 0o700); err != nil {
		return err
	}
	index := 0
	for _, target := range targets {
		for _, file := range []string{target, managedFileSidecar(target)} {
			index++
			if _, err := os.Stat(file); err == nil {
				if err := copyFilePreserving(file, filepath.Join(snapshotDir, strconv.Itoa(index))); err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(snapshotDir, strconv.Itoa(index)+".present"), nil, 0o600); err != nil {
					return err
				}
			} else if err := os.WriteFile(filepath.Join(snapshotDir, strconv.Itoa(index)+".missing"), nil, 0o600); err != nil {
				return err
			}
		}
	}
	return nil
}

// restoreManagedFiles mirrors managed_files_restore().
func restoreManagedFiles(snapshotDir string, targets ...string) error {
	index := 0
	for _, target := range targets {
		for _, file := range []string{target, managedFileSidecar(target)} {
			index++
			if _, err := os.Stat(filepath.Join(snapshotDir, strconv.Itoa(index)+".present")); err == nil {
				if err := copyFilePreserving(filepath.Join(snapshotDir, strconv.Itoa(index)), file); err != nil {
					return err
				}
			} else if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

// installDirs mirrors install -d -o root -g root -m 755.
func installDirs(paths ...string) error {
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
		if err := os.Chmod(path, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// readEnvValue extracts KEY from a KEY=VALUE env file, stripping matching quotes.
func readEnvValue(envFile, key string) string {
	data, err := os.ReadFile(envFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, key+"=") {
			continue
		}
		value := line[len(key)+1:]
		if len(value) >= 2 {
			first, last := value[0], value[len(value)-1]
			if (first == '\'' && last == '\'') || (first == '"' && last == '"') {
				value = value[1 : len(value)-1]
			}
		}
		return value
	}
	return ""
}

// composeSingleQuote mirrors beszel_compose_value(): single-quoted compose value.
func composeSingleQuote(value string) string {
	escaped := strings.ReplaceAll(value, "$", "$$")
	escaped = strings.ReplaceAll(escaped, "'", "''")
	return "'" + escaped + "'"
}

// filteredEnv returns the process environment without the named variables.
func filteredEnv(names ...string) []string {
	drop := make(map[string]struct{}, len(names))
	for _, n := range names {
		drop[n] = struct{}{}
	}
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if _, ok := drop[key]; !ok {
			out = append(out, kv)
		}
	}
	return out
}
