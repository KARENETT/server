package setup

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Tools runs one of the tool installers ported from scripts/modules:
// zsh, nodejs, uv, docker, xanmod, trafficguard, ds-guard, warp, psiphon.
//
// Semantics preserved from the shell modules:
//   - install when missing, no-op message when already present;
//   - external remote installers (trafficguard, ds-guard, warp) stay opt-in:
//     trafficguard and warp auto-confirm during bulk, ds-guard asks even in bulk.
func (e *Env) Tools(action string) error {
	switch action {
	case "zsh":
		return e.toolsZsh()
	case "nodejs":
		return e.toolsNodejs()
	case "uv":
		return e.toolsUv()
	case "docker":
		return e.toolsDocker()
	case "xanmod":
		return e.toolsXanmod()
	case "trafficguard":
		return e.toolsTrafficGuard()
	case "ds-guard":
		return e.toolsDsGuard()
	case "warp":
		return e.toolsWarpNative()
	case "psiphon":
		return e.toolsPsiphon()
	default:
		return fmt.Errorf("неизвестное действие Tools: %s", action)
	}
}

// ---------------------------------------------------------------- helpers

// toolsLog mirrors scripts/utils.sh log(): green timestamped line on stdout.
func (e *Env) toolsLog(msg string) {
	fmt.Fprintf(e.Out, "[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func (e *Env) toolsInfo(msg string) {
	fmt.Fprintf(e.Out, "[ИНФОРМАЦИЯ] %s\n", msg)
}

// toolsWarn mirrors warning(): goes to the same stream as log in the shell.
func (e *Env) toolsWarn(msg string) {
	fmt.Fprintf(e.Out, "[ПРЕДУПРЕЖДЕНИЕ] %s\n", msg)
}

func (e *Env) toolsError(msg string) error {
	fmt.Fprintf(e.Err, "[ОШИБКА] %s\n", msg)
	return fmt.Errorf("%s", msg)
}

// toolsOK / toolsFail mirror check_success() around the last command result.
func (e *Env) toolsOK(label string) {
	e.toolsLog("✓ " + label)
}

func (e *Env) toolsFail(label string) error {
	return e.toolsError("✗ " + label)
}

var toolsInternetOK bool // check_internet() caches the pass in bulk mode

func (e *Env) toolsCheckInternet() error {
	if e.Bulk && toolsInternetOK {
		return nil
	}
	e.toolsInfo("Проверка интернет-соединения...")
	if _, err := e.Output("ping", "-c", "1", "-W", "2", "8.8.8.8"); err != nil {
		return e.toolsError("Нет доступа к интернету")
	}
	if e.Bulk {
		toolsInternetOK = true
	}
	e.toolsLog("Интернет-соединение проверено")
	return nil
}

// toolsRetry mirrors retry_command(): 3 attempts, 5s between them.
func (e *Env) toolsRetry(name string, args ...string) error {
	const maxAttempts = 3
	const delay = 5 * time.Second
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := e.Run(name, args...); err == nil {
			return nil
		}
		if attempt < maxAttempts {
			e.toolsWarn(fmt.Sprintf("Попытка %d из %d не удалась. Повтор через %d секунд...", attempt, maxAttempts, int(delay.Seconds())))
			time.Sleep(delay)
		}
	}
	return e.toolsError(fmt.Sprintf("Команда не выполнена после %d попыток: %s %s", maxAttempts, name, strings.Join(args, " ")))
}

// toolsHasBin is command -v.
func toolsHasBin(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// toolsRunIgnore is "... || true": run, never propagate the error.
func (e *Env) toolsRunIgnore(name string, args ...string) {
	_ = e.Run(name, args...)
}

func (e *Env) toolsSudoUser() string {
	if v := os.Getenv("SUDO_USER"); v != "" {
		return v
	}
	if v := os.Getenv("USER"); v != "" {
		return v
	}
	v, _ := e.Output("whoami")
	return strings.TrimSpace(v)
}

// toolsTempFile creates /tmp/<pattern> like mktemp.
func toolsTempFile(pattern string) (string, func(), error) {
	f, err := os.CreateTemp("/tmp", pattern)
	if err != nil {
		return "", nil, err
	}
	path := f.Name()
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	return path, func() { _ = os.Remove(path) }, nil
}

// toolsWrite writes a file, ignoring errors like a shell redirect would not.
func toolsWrite(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

// ---------------------------------------------------------------- zsh

const toolsZshrc = `# Oh My Zsh configuration
export ZSH="$HOME/.oh-my-zsh"
ZSH_THEME=""

# Plugins
plugins=(
    git zsh-autosuggestions docker npm node python rust sudo command-not-found
)

# Загрузка Oh My Zsh
if [ -f "$ZSH/oh-my-zsh.sh" ]; then
    source "$ZSH/oh-my-zsh.sh"
fi

# Syntax highlighting
if [ -f "$HOME/.zsh-syntax-highlighting/zsh-syntax-highlighting.zsh" ]; then
    source "$HOME/.zsh-syntax-highlighting/zsh-syntax-highlighting.zsh"
fi

# Starship prompt
if command -v starship &> /dev/null; then
    eval "$(starship init zsh)"
fi

# Aliases
alias c='clear'

# Environment variables
export EDITOR=micro
export VISUAL=micro
export PATH="$HOME/.local/bin:$PATH"

# History
HISTSIZE=10000
SAVEHIST=10000
HISTFILE="$HOME/.zsh_history"
setopt SHARE_HISTORY HIST_IGNORE_ALL_DUPS HIST_FIND_NO_DUPS
ZSHRC_EOF
`

func (e *Env) toolsZsh() error {
	e.toolsLog("==========================================")
	e.toolsLog("Установка и настройка ZSH + Oh My Zsh") // t zsh_title
	e.toolsLog("==========================================")

	if err := e.toolsCheckInternet(); err != nil {
		return err
	}

	// Установка ZSH
	e.toolsLog("Установка ZSH...") // t zsh_installing
	if !toolsHasBin("zsh") {
		if err := e.toolsRetry("apt", "install", "-y", "zsh"); err == nil {
			e.toolsOK("ZSH установлен")
		}
	} else {
		e.toolsInfo("ZSH уже установлен") // t zsh_already
	}

	if !toolsHasBin("zsh") {
		return e.toolsError("ZSH не установлен, прерывание") // t zsh_not_installed
	}
	zshPath, _ := exec.LookPath("zsh")

	// Установка Starship
	e.toolsLog("Установка Starship...") // t starship_installing
	if !toolsHasBin("starship") {
		if tmp, cleanup, err := toolsTempFile("starship-install."); err == nil {
			out, derr := e.Output("curl", "-sS", "https://starship.rs/install.sh")
			if derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil && e.toolsRetry("sh", tmp, "-y") == nil {
				e.toolsOK("Starship установлен")
			}
			cleanup()
		}
	} else {
		e.toolsInfo("Starship уже установлен") // t starship_already
	}

	// Установка плагинов ZSH
	e.toolsLog("Установка плагинов ZSH...") // t zsh_plugins_installing
	e.toolsZshUsers(zshPath)

	e.toolsRunIgnore("usermod", "-D", "-s", zshPath)
	e.toolsOK("ZSH настроен для всех пользователей; shell по умолчанию обновлен")

	e.toolsLog("ZSH и Oh My Zsh успешно настроены") // t zsh_done
	return nil
}

// toolsZshUsers is setup_zsh_user() applied to every interactive account.
func (e *Env) toolsZshUsers(zshPath string) {
	passwd, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(passwd), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 7 {
			continue
		}
		username, uid, home, shell := fields[0], fields[2], fields[5], fields[6]
		if username == "root" {
			// allowed
		} else {
			var uidNum int
			if _, err := fmt.Sscanf(uid, "%d", &uidNum); err != nil || uidNum < 1000 {
				continue
			}
		}
		if home == "" {
			continue
		}
		if st, err := os.Stat(home); err != nil || !st.IsDir() {
			continue
		}
		if strings.Contains(shell, "nologin") || strings.Contains(shell, "false") {
			continue
		}
		e.toolsZshUser(username, home, zshPath)
	}
}

func (e *Env) toolsZshUser(username, home, zshPath string) {
	e.toolsLog("Настройка ZSH для пользователя: " + username)

	clone := func(url, dest string) {
		if _, err := os.Stat(dest); err == nil {
			return
		}
		e.toolsRunIgnore("runuser", "-u", username, "--", "git", "clone", "--depth", "1", url, dest)
	}
	clone("https://github.com/ohmyzsh/ohmyzsh.git", filepath.Join(home, ".oh-my-zsh"))
	clone("https://github.com/zsh-users/zsh-syntax-highlighting.git", filepath.Join(home, ".zsh-syntax-highlighting"))
	clone("https://github.com/zsh-users/zsh-autosuggestions.git", filepath.Join(home, ".oh-my-zsh/custom/plugins/zsh-autosuggestions"))

	rc := filepath.Join(home, ".zshrc")
	if err := toolsWrite(rc, toolsZshrc); err == nil {
		e.toolsRunIgnore("chown", username+":"+username, rc)
	}
	e.toolsRunIgnore("usermod", "-s", zshPath, username)
}

// ---------------------------------------------------------------- nodejs

func (e *Env) toolsNodejs() error {
	e.toolsLog("==========================================")
	e.toolsLog("Установка Node.js, Bun и PM2") // t node_title
	e.toolsLog("==========================================")

	if err := e.toolsCheckInternet(); err != nil {
		return err
	}

	e.toolsLog("Установка Node.js...") // t node_installing
	if !toolsHasBin("node") {
		if tmp, cleanup, err := toolsTempFile("nodesource-setup."); err == nil {
			if out, derr := e.Output("curl", "-fsSL", "https://deb.nodesource.com/setup_lts.x"); derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil {
				if err := e.toolsRetry("bash", tmp); err == nil {
					if err := e.toolsRetry("apt-get", "install", "-y", "nodejs"); err == nil {
						e.toolsOK("Node.js установлен")
					}
				}
			}
			cleanup()
		}
	} else {
		version, _ := e.Output("node", "--version")
		e.toolsInfo("Node.js уже установлен (" + strings.TrimSpace(version) + ")")
	}

	if toolsHasBin("npm") {
		e.toolsLog("Установка PM2 и Yarn...") // t node_pm2_yarn
		if err := e.toolsRetry("npm", "install", "-g", "pm2", "yarn"); err == nil {
			e.toolsOK("PM2 и Yarn установлены")
		}
	}

	e.toolsLog("Установка Bun...") // t bun_installing
	if !toolsHasBin("bun") {
		if tmp, cleanup, err := toolsTempFile("bun-install."); err == nil {
			if out, derr := e.Output("curl", "-fsSL", "https://bun.sh/install"); derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil && e.toolsRetry("bash", tmp) == nil {
				e.toolsOK("Bun установлен")
			}
			cleanup()
		}
		bunInstall := filepath.Join(e.Home, ".bun")
		_ = os.MkdirAll(bunInstall, 0o755)
		_ = os.Setenv("BUN_INSTALL", bunInstall)
		_ = os.Setenv("PATH", bunInstall+"/bin:"+os.Getenv("PATH"))
	} else {
		version, _ := e.Output("bun", "--version")
		e.toolsInfo("Bun уже установлен (" + strings.TrimSpace(version) + ")")
	}

	e.toolsLog("Node.js, Bun и PM2 установлены") // t node_done
	return nil
}

// ---------------------------------------------------------------- uv

func (e *Env) toolsUv() error {
	e.toolsLog("==========================================")
	e.toolsLog("Установка uv") // t uv_title
	e.toolsLog("==========================================")

	if err := e.toolsCheckInternet(); err != nil {
		return err
	}

	e.toolsLog("Установка uv...") // t uv_installing
	if !toolsHasBin("uv") {
		if tmp, cleanup, err := toolsTempFile("uv-install."); err == nil {
			if out, derr := e.Output("curl", "-LsSf", "https://astral.sh/uv/install.sh"); derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil && e.toolsRetry("sh", tmp) == nil {
				e.toolsOK("uv установлен")
			}
			cleanup()
		}
	} else {
		e.toolsInfo("uv уже установлен")
	}

	e.toolsLog("uv успешно установлен") // t uv_done
	return nil
}

// ---------------------------------------------------------------- docker

func (e *Env) toolsDocker() error {
	e.toolsLog("==========================================")
	e.toolsLog("Установка Docker") // t docker_title
	e.toolsLog("==========================================")

	if err := e.toolsCheckInternet(); err != nil {
		return err
	}

	e.toolsLog("Установка Docker...") // t docker_installing
	if !toolsHasBin("docker") {
		for _, pkg := range []string{"docker", "docker-engine", "docker.io", "containerd", "runc"} {
			e.toolsRunIgnore("apt-get", "remove", "-y", pkg)
		}
		if err := e.toolsRetry("apt-get", "install", "-y", "apt-transport-https", "ca-certificates", "curl", "gnupg", "lsb-release"); err != nil {
			return err
		}

		_ = os.MkdirAll("/etc/apt/keyrings", 0o755)
		if out, err := e.Output("curl", "-fsSL", "https://download.docker.com/linux/ubuntu/gpg"); err != nil {
			return err
		} else if tmp, cleanup, terr := toolsTempFile("docker-gpg."); terr != nil {
			return terr
		} else {
			if werr := os.WriteFile(tmp, []byte(out), 0o644); werr != nil {
				cleanup()
				return werr
			}
			if err := e.Run("gpg", "--dearmor", "-o", "/usr/share/keyrings/docker-archive-keyring.gpg", tmp); err != nil {
				cleanup()
				return err
			}
			cleanup()
		}

		arch, _ := e.Output("dpkg", "--print-architecture")
		codename, _ := e.Output("lsb_release", "-cs")
		list := fmt.Sprintf("deb [arch=%s signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu %s stable\n", strings.TrimSpace(arch), strings.TrimSpace(codename))
		if err := toolsWrite("/etc/apt/sources.list.d/docker.list", list); err != nil {
			return err
		}

		e.toolsRunIgnore("apt-get", "update")
		if err := e.toolsRetry("apt-get", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin"); err != nil {
			return err
		}
		e.toolsOK("Docker установлен")

		e.toolsRunIgnore("usermod", "-aG", "docker", e.toolsSudoUser())
		e.toolsOK("Пользователь добавлен в группу docker")
		e.toolsRunIgnore("systemctl", "start", "docker")
		if err := e.Run("systemctl", "enable", "docker"); err == nil {
			e.toolsOK("Docker запущен и добавлен в автозагрузку")
		}
	} else {
		version, _ := e.Output("docker", "--version")
		e.toolsInfo("Docker уже установлен (" + strings.TrimSpace(version) + ")")
	}

	e.toolsLog("Docker успешно установлен") // t docker_done
	return nil
}

// ---------------------------------------------------------------- xanmod

func (e *Env) toolsXanmod() error {
	const keyURL = "https://dl.xanmod.org/archive.key"
	const keyringPath = "/etc/apt/keyrings/xanmod-archive-keyring.gpg"

	skip := func(msg string) error {
		e.toolsWarn(msg)
		return nil
	}

	e.toolsLog("==========================================")
	e.toolsLog("Установка ядра XanMod") // t xanmod_title
	e.toolsLog("==========================================")

	if err := e.toolsCheckInternet(); err != nil {
		return err
	}

	if !toolsHasBin("apt-get") {
		return e.toolsError("Установка XanMod этим модулем поддерживается только в системах на основе apt") // t xanmod_apt_only
	}

	release, _ := e.Output("uname", "-r")
	if strings.Contains(strings.TrimSpace(release), "xanmod") {
		e.toolsInfo("XanMod уже используется (" + strings.TrimSpace(release) + ")")
		return nil
	}

	pkg, err := e.toolsXanmodPackage()
	if err != nil {
		return err
	}

	var codename string
	if toolsHasBin("lsb_release") {
		codename, _ = e.Output("lsb_release", "-sc")
	} else if b, rerr := os.ReadFile("/etc/os-release"); rerr == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "VERSION_CODENAME=") {
				codename = strings.Trim(strings.TrimPrefix(line, "VERSION_CODENAME="), `"`)
				break
			}
		}
	}
	codename = strings.TrimSpace(codename)
	if codename == "" {
		return e.toolsError("Не удалось определить кодовое имя дистрибутива") // t xanmod_codename_error
	}

	if status, err := e.Output("dpkg-query", "-W", "-f=${Status}", pkg); err == nil && status == "install ok installed" {
		e.toolsInfo("Пакет " + pkg + " уже установлен")
		e.toolsWarn("Для активации ядра может потребоваться выбрать его в GRUB и перезагрузить систему") // t xanmod_grub_hint
		return nil
	}

	e.toolsInfo("Будет установлен пакет: " + pkg)
	e.toolsInfo("Кодовое имя системы: " + codename)
	e.toolsWarn("После установки ядра потребуется перезагрузка") // t xanmod_reboot_required
	if !e.Bulk && !e.Confirm("Установить XanMod? [д/н; по умолчанию — да]:", true) {
		e.toolsWarn("Установка XanMod отменена") // t xanmod_cancelled
		return nil
	}

	_ = os.MkdirAll("/etc/apt/keyrings", 0o755)
	keyTmp, cleanupKey, terr := toolsTempFile("xanmod-key.")
	if terr != nil {
		return terr
	}
	defer cleanupKey()

	if toolsHasBin("wget") {
		if err := e.Run("wget", "-qO", keyTmp, keyURL); err != nil {
			return skip("Не удалось загрузить ключ XanMod, пропускаем установку XanMod")
		}
	} else {
		if err := e.Run("curl", "-fsSLA", "Mozilla/5.0", keyURL, "-o", keyTmp); err != nil {
			return skip("Не удалось загрузить ключ XanMod, пропускаем установку XanMod")
		}
	}

	if st, serr := os.Stat(keyTmp); serr != nil || st.Size() == 0 || e.Run("gpg", "--batch", "--yes", "--dearmor", "-o", keyringPath, keyTmp) != nil {
		_ = os.Remove(keyringPath)
		return skip("Не удалось загрузить или обработать ключ XanMod, пропускаем установку XanMod")
	}
	_ = os.Chmod(keyringPath, 0o644)
	e.toolsOK("Ключ XanMod добавлен")
	_ = os.Remove(keyTmp)

	if err := toolsWrite("/etc/apt/sources.list.d/xanmod-release.list", "deb [signed-by="+keyringPath+"] http://deb.xanmod.org "+codename+" main\n"); err != nil {
		return skip("Не удалось добавить репозиторий XanMod, пропускаем установку XanMod")
	}
	e.toolsOK("Репозиторий XanMod добавлен")

	if e.toolsRetry("apt", "update") != nil {
		return skip("Не удалось обновить список пакетов, пропускаем установку XanMod")
	}
	if e.toolsRetry("env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", pkg) != nil {
		return skip("Не удалось установить XanMod, пропускаем без ошибки")
	}

	e.toolsOK("XanMod kernel установлен")
	e.toolsInfo("Проверьте новый пункт в GRUB после перезагрузки") // t xanmod_grub_check
	e.toolsLog("Установка XanMod завершена")                       // t xanmod_done
	return nil
}

// toolsXanmodPackage is detect_xanmod_package().
func (e *Env) toolsXanmodPackage() (string, error) {
	arch, _ := e.Output("dpkg", "--print-architecture")
	if strings.TrimSpace(arch) != "amd64" {
		return "", e.toolsError("XanMod поддерживается этим скриптом только на amd64") // t xanmod_amd64_only
	}

	cpuinfo, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "", e.toolsError("Не удалось определить флаги процессора") // t xanmod_cpu_flags_error
	}
	var flags string
	for _, line := range strings.Split(string(cpuinfo), "\n") {
		if strings.HasPrefix(line, "flags") {
			flags = line
			break
		}
	}
	if strings.TrimSpace(flags) == "" {
		return "", e.toolsError("Не удалось определить флаги процессора") // t xanmod_cpu_flags_error
	}
	have := map[string]bool{}
	for _, f := range strings.Fields(flags) {
		have[f] = true
	}
	for _, req := range []string{"avx2", "bmi1", "bmi2", "fma", "movbe"} {
		if !have[req] {
			return "linux-xanmod-x64v2", nil
		}
	}
	return "linux-xanmod-x64v3", nil
}

// ---------------------------------------------------------------- trafficguard

func (e *Env) toolsTrafficGuard() error {
	const installerURL = "https://raw.githubusercontent.com/KARENETT/TrafficGuard-auto/refs/heads/main/install-trafficguard.sh"

	if !toolsHasBin("curl") {
		return e.toolsError("curl не найден") // t curl_not_found
	}

	// Opt-in: only auto-confirmed in bulk mode.
	if !e.Bulk && !e.Confirm("Подтвердите запуск внешнего установщика для TrafficGuard? [да/нет; по умолчанию — нет]", false) {
		e.toolsWarn("Установка отменена") // t remote_install_cancelled
		return nil
	}

	e.toolsInfo("Адрес установщика: " + installerURL)
	e.toolsLog("Установка защиты от сканеров (TrafficGuard)...")

	if tmp, cleanup, err := toolsTempFile("trafficguard-install."); err == nil {
		if out, derr := e.Output("curl", "-fsSL", installerURL); derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil && e.Run("bash", tmp) == nil {
			e.toolsOK("TrafficGuard установлен")
		} else {
			cleanup()
			return e.toolsError("Не удалось установить TrafficGuard")
		}
		cleanup()
	} else {
		return e.toolsError("Не удалось установить TrafficGuard")
	}
	return nil
}

// ---------------------------------------------------------------- ds-guard

const (
	toolsDsGuardURL    = "https://doubleservers.com/6eaygszz4o2yjlwfqs7lu5iw/k3coxnqhumw4fhcyzoh334hj"
	toolsDsGuardMarker = "/var/lib/karenet-setup/ds-guard.installed"
)

func (e *Env) toolsDsGuard() error {
	// Bulk installation confirms this step before dispatch.
	if !e.Bulk && !e.Confirm("Установить блокировку торрентов от DS (ds-guard)? [да/нет; по умолчанию — нет]:", false) {
		e.toolsWarn("Установка отменена") // t remote_install_cancelled
		return nil
	}

	if !toolsHasBin("curl") {
		return e.toolsError("curl не найден") // t curl_not_found
	}

	tmpDir, err := os.MkdirTemp("/tmp", "ds-guard.")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	dsGuardBin := filepath.Join(tmpDir, "ds-guard")

	e.toolsInfo("Адрес установщика: " + toolsDsGuardURL)
	e.toolsLog("Установка блокировки торрентов (ds-guard)...") // t ds_guard_installing

	if err := e.Run("curl", "-fsSL", toolsDsGuardURL, "-o", dsGuardBin); err == nil {
		if err := os.Chmod(dsGuardBin, 0o755); err == nil {
			if err := e.Run(dsGuardBin); err == nil {
				_ = os.MkdirAll(filepath.Dir(toolsDsGuardMarker), 0o755)
				_, _ = os.Create(toolsDsGuardMarker)
				e.toolsOK("Блокировка торрентов установлена") // t ds_guard_done
				return nil
			}
		}
	}
	return e.toolsError("Не удалось установить блокировку торрентов") // t ds_guard_failed
}

// ---------------------------------------------------------------- warp (native)

func (e *Env) toolsWarpNative() error {
	const installerURL = "https://raw.githubusercontent.com/distillium/warp-native/main/install.sh"

	if !toolsHasBin("curl") {
		return e.toolsError("curl не найден") // t curl_not_found
	}

	// Opt-in: only auto-confirmed in bulk mode.
	if !e.Bulk && !e.Confirm("Подтвердите запуск внешнего установщика для WARP NATIVE? [да/нет; по умолчанию — нет]", false) {
		e.toolsWarn("Установка отменена") // t remote_install_cancelled
		return nil
	}

	e.toolsInfo("Адрес установщика: " + installerURL)
	e.toolsLog("Установка WARP NATIVE от distillium...")

	if tmp, cleanup, err := toolsTempFile("warp-native-install."); err == nil {
		if out, derr := e.Output("curl", "-fsSL", installerURL); derr == nil && os.WriteFile(tmp, []byte(out), 0o755) == nil && e.Run("bash", tmp) == nil {
			e.toolsOK("WARP NATIVE установлен")
			cleanup()
			return nil
		}
		cleanup()
	}
	return e.toolsError("Не удалось установить WARP NATIVE")
}

// ---------------------------------------------------------------- psiphon

func (e *Env) toolsPsiphon() error {
	const installerURL = "https://raw.githubusercontent.com/Chara-Freedom/vps-psiphon/main/psiphon_install.sh"

	if !toolsHasBin("curl") {
		return e.toolsError("curl не найден") // t curl_not_found
	}

	installer, cleanup, err := toolsTempFile("psiphon-install.")
	if err != nil {
		return e.toolsError("Не удалось создать временный файл установщика Psiphon") // t psiphon_temp_failed
	}
	defer cleanup()

	e.toolsLog("Установка Psiphon (регион DE)...") // t psiphon_installing
	if err := e.Run("curl", "-fsSL", installerURL, "-o", installer); err != nil {
		return e.toolsError("Не удалось скачать установщик Psiphon") // t psiphon_download_failed
	}

	if err := e.Run("bash", installer, "--region", "DE"); err != nil {
		return e.toolsError("Установщик Psiphon завершился с ошибкой") // t psiphon_failed
	}
	e.toolsLog("Psiphon (регион DE) установлен.") // t psiphon_done
	return nil
}

// toolsWarpNativeInstalled / toolsTrafficGuardInstalled / toolsDsGuardInstalled
// mirror the is_*_installed() helpers; bulk callers use them to no-op.
func (e *Env) toolsTrafficGuardInstalled() bool {
	if toolsHasBin("trafficguard") {
		return true
	}
	_, err := e.Output("systemctl", "is-enabled", "--quiet", "trafficguard")
	return err == nil
}

func (e *Env) toolsDsGuardInstalled() bool {
	if _, err := os.Stat(toolsDsGuardMarker); err == nil {
		return true
	}
	if toolsHasBin("ds-guard") {
		return true
	}
	if _, err := e.Output("systemctl", "is-enabled", "--quiet", "ds-guard"); err == nil {
		return true
	}
	_, err := e.Output("systemctl", "is-active", "--quiet", "ds-guard")
	return err == nil
}

func (e *Env) toolsWarpNativeInstalled() bool {
	if toolsHasBin("warp") || toolsHasBin("warp-cli") {
		return true
	}
	units, err := e.Output("systemctl", "list-unit-files")
	if err != nil {
		return false
	}
	re := regexp.MustCompile(`(?m)^warp-`)
	return re.MatchString(units)
}
