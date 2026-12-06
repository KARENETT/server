package setup

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	limitsConfPath     = "/etc/security/limits.d/99-server-opt.conf"
	swapFilePath       = "/swapfile"
	swapFstabLine      = "/swapfile none swap sw 0 0"
	ufwBeforeRulesPath = "/etc/ufw/before.rules"
	sshdConfigPath     = "/etc/ssh/sshd_config"
	sysctlConfPath     = "/etc/sysctl.conf"
	fail2banJailPath   = "/etc/fail2ban/jail.local"
	fail2banLocalPath  = "/etc/fail2ban/fail2ban.local"

	remnanodeNodePortDefault = 30100
	remnanodeRulePrefix      = "remnanode: только панель"

	defaultSSHPort = 33556
)

// System runs the requested system module: user, update, swap, ulimits,
// packages, ssh, firewall, firewall-status, sysctl.
func (e *Env) System(action string) error {
	switch action {
	case "user":
		return e.addUser()
	case "update":
		return e.updateSystem()
	case "swap":
		return e.setupSwap()
	case "ulimits":
		return e.setupUlimits()
	case "packages":
		return e.installPackages()
	case "ssh":
		return e.setupSSH()
	case "firewall":
		return e.setupFirewall()
	case "firewall-status":
		return e.firewallStatus()
	case "sysctl":
		return e.setupSysctlHardening()
	default:
		return fmt.Errorf("неизвестное действие System: %s", action)
	}
}

// SystemToggle flips a module between enabled and disabled, like the
// legacy menu toggles for swap, ulimits, firewall and sysctl.
func (e *Env) SystemToggle(action string) error {
	switch action {
	case "swap":
		if e.SwapEnabled() {
			return e.disableSwap()
		}
		return e.setupSwap()
	case "ulimits":
		if e.UlimitsEnabled() {
			return e.disableUlimits()
		}
		return e.setupUlimits()
	case "firewall":
		if e.FirewallEnabled() {
			return e.disableFirewall()
		}
		return e.setupFirewall()
	case "sysctl":
		if e.SysctlHardeningEnabled() {
			return e.disableSysctlHardening()
		}
		return e.setupSysctlHardening()
	default:
		return fmt.Errorf("действие %s не поддерживает переключение", action)
	}
}

func (e *Env) SwapEnabled() bool {
	out, err := e.Output("swapon", "--show")
	if err != nil {
		return false
	}
	lines := strings.Split(out, "\n")
	return len(lines) > 1 && strings.TrimSpace(strings.Join(lines[1:], "")) != ""
}

func (e *Env) UlimitsEnabled() bool {
	_, err := os.Stat(limitsConfPath)
	return err == nil
}

func (e *Env) FirewallEnabled() bool {
	if out, err := e.Output("ufw", "status"); err == nil && strings.Contains(strings.ToLower(out), "status: active") {
		return true
	}
	return exec.Command("systemctl", "is-active", "--quiet", "fail2ban").Run() == nil
}

func (e *Env) SysctlHardeningEnabled() bool {
	data, err := os.ReadFile(sysctlConfPath)
	if err != nil {
		return false
	}
	for _, line := range []string{"net.core.default_qdisc=fq", "net.ipv4.tcp_congestion_control=bbr"} {
		found := false
		for _, l := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(l) == line {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// ---------- shared helpers (system modules) ----------

func (e *Env) sysLog(format string, a ...any) { e.logLine(fmt.Sprintf(format, a...)) }

func (e *Env) sysOK(format string, a ...any) { e.logLine("✓ " + fmt.Sprintf(format, a...)) }

func (e *Env) sysInfo(format string, a ...any) { e.infoLine(fmt.Sprintf(format, a...)) }

func (e *Env) sysWarn(format string, a ...any) { e.warnLine(fmt.Sprintf(format, a...)) }

func (e *Env) sysError(format string, a ...any) error {
	msg := fmt.Sprintf(format, a...)
	e.errorLine(msg)
	return errors.New(msg)
}

// runRetry mirrors legacy retry_command: 3 attempts with a 5s pause.
func (e *Env) runRetry(name string, args ...string) error {
	const maxAttempts, delay = 3, 5 * time.Second
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = e.Run(name, args...); err == nil {
			return nil
		}
		if attempt < maxAttempts {
			e.sysWarn("Попытка %d из %d не удалась. Повтор через %d секунд...", attempt, maxAttempts, int(delay.Seconds()))
			time.Sleep(delay)
		}
	}
	return fmt.Errorf("команда не выполнена после %d попыток: %s: %w", maxAttempts, name, err)
}

func (e *Env) checkInternet() error {
	e.sysInfo("Проверка интернет-соединения...")
	if err := e.Run("ping", "-c", "1", "-W", "2", "8.8.8.8"); err != nil {
		return e.sysError("Нет доступа к интернету")
	}
	e.sysLog("Интернет-соединение проверено")
	return nil
}

// promptSSHPort asks for the SSH port until a valid value >= 1024 is entered
// and records it in Env.SSHPort.
func (e *Env) promptSSHPort() (int, error) {
	for {
		answer, err := e.Prompt(fmt.Sprintf("Порт SSH от 1024 до 65535 (по умолчанию %d):", defaultSSHPort))
		if err != nil {
			return 0, err
		}
		if answer == "" {
			answer = strconv.Itoa(defaultSSHPort)
		}
		port, perr := strconv.Atoi(answer)
		if perr == nil && port >= 1024 && port <= 65535 {
			e.SSHPort = port
			return port, nil
		}
		e.sysWarn("Неверный порт. Используется %d", defaultSSHPort)
	}
}

// configuredSSHPort returns Env.SSHPort or prompts for it interactively.
func (e *Env) configuredSSHPort() (int, error) {
	if e.SSHPort >= 1 && e.SSHPort <= 65535 {
		return e.SSHPort, nil
	}
	if e.Bulk {
		return 0, e.sysError("Порт SSH не настроен (Env.SSHPort), а bulk-режим не спрашивает")
	}
	return e.promptSSHPort()
}

// ---------- user ----------

func (e *Env) addUser() error {
	username, err := e.Prompt("1) Введите имя пользователя:")
	if err != nil {
		return err
	}
	if username == "" {
		return e.sysError("Имя пользователя не может быть пустым")
	}
	if _, err := e.Output("id", username); err == nil {
		return e.sysError("Пользователь %s уже существует", username)
	}

	password, err := e.Secret("2) Введите пароль:")
	if err != nil {
		return err
	}
	confirm, err := e.Secret("3) Подтвердите пароль:")
	if err != nil {
		return err
	}
	if password == "" {
		return e.sysError("Пароль не может быть пустым")
	}
	if password != confirm {
		return e.sysError("Пароли не совпадают")
	}

	e.sysLog("Создание пользователя %s...", username)
	if err := e.Run("useradd", "-m", "-s", "/bin/bash", "-G", "users", username); err != nil {
		return err
	}
	e.sysOK("Пользователь %s создан", username)

	if _, err := e.Output("getent", "group", "docker"); err == nil {
		if err := e.Run("usermod", "-aG", "docker", username); err != nil {
			return err
		}
		e.sysOK("Пользователь %s добавлен в группу docker", username)
	}

	e.sysLog("Установка пароля для пользователя %s...", username)
	if err := e.chpasswd(username, password); err != nil {
		return err
	}
	e.sysOK("Пароль установлен")

	if e.Confirm("4) Выдать права sudo (да/нет):", false) {
		if err := e.Run("usermod", "-a", "-G", "sudo", username); err != nil {
			return err
		}
		e.sysOK("Права sudo выданы пользователю %s", username)
	} else {
		e.sysInfo("Права sudo не выданы")
	}

	e.sysLog("Пользователь %s успешно создан", username)
	return nil
}

func (e *Env) chpasswd(user, password string) error {
	cmd := exec.Command("chpasswd")
	cmd.Stdout = e.Out
	cmd.Stderr = e.Err
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("chpasswd: %w", err)
	}
	if _, err := fmt.Fprintf(stdin, "%s:%s\n", user, password); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return err
	}
	stdin.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("chpasswd: %w", err)
	}
	return nil
}

// ---------- update ----------

func (e *Env) updateSystem() error {
	if err := e.checkInternet(); err != nil {
		return err
	}
	e.sysLog("Обновление системы...")
	if err := e.runRetry("apt", "update", "-y"); err != nil {
		return err
	}
	e.sysOK("apt update")
	if err := e.runRetry("apt", "upgrade", "-y"); err != nil {
		return err
	}
	e.sysOK("apt upgrade")
	if err := e.Run("apt", "autoremove", "-y"); err != nil {
		e.sysWarn("apt autoremove завершился с ошибкой: %v", err)
	}
	if err := e.Run("apt", "autoclean", "-y"); err != nil {
		e.sysWarn("apt autoclean завершился с ошибкой: %v", err)
	}
	e.sysLog("Система успешно обновлена")
	return nil
}

// ---------- swap ----------

func (e *Env) setupSwap() error {
	out, err := e.Output("free", "-m")
	if err != nil {
		return e.sysError("Не удалось определить объём оперативной памяти")
	}
	totalMemMB := 0
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "Mem:" {
			totalMemMB, _ = strconv.Atoi(fields[1])
			break
		}
	}
	if totalMemMB <= 0 {
		return e.sysError("Не удалось определить объём оперативной памяти")
	}
	if totalMemMB >= 8192 {
		e.sysInfo("Объём ОЗУ не меньше 8 ГБ — файл подкачки не требуется")
		return nil
	}

	currentSwapMB := 0
	if swapOut, serr := e.Output("swapon", "--show", "--bytes"); serr == nil && swapOut != "" {
		lines := strings.Split(swapOut, "\n")
		if len(lines) > 1 {
			sum := 0
			for _, line := range lines[1:] {
				fields := strings.Fields(line)
				if len(fields) >= 3 {
					bytes, _ := strconv.Atoi(fields[2])
					sum += bytes
				}
			}
			currentSwapMB = sum / 1024 / 1024
		}
	}
	if currentSwapMB >= 1024 {
		e.sysInfo("SWAP уже настроен: %dMB", currentSwapMB)
		return nil
	}

	swapSizeMB := 4096 - totalMemMB
	if swapSizeMB < 1024 {
		swapSizeMB = 2048
	}
	if swapSizeMB > 4096 {
		swapSizeMB = 4096
	}

	e.sysInfo("Будет создан SWAP файл размером: %dMB", swapSizeMB)
	if !e.Confirm("Продолжить настройку SWAP?", true) {
		e.sysWarn("Настройка SWAP отменена")
		return nil
	}

	if _, err := os.Stat(swapFilePath); err == nil {
		e.sysWarn("Обнаружен существующий /swapfile, он будет пересоздан")
		e.Run("swapoff", swapFilePath)
		os.Remove(swapFilePath)
	}

	size := strconv.Itoa(swapSizeMB)
	if err := e.runRetry("fallocate", "-l", size+"M", swapFilePath); err != nil {
		return err
	}
	e.sysOK("Swap файл создан")
	if err := e.runRetry("chmod", "600", swapFilePath); err != nil {
		return err
	}
	e.sysOK("Права на swap файл установлены")
	if err := e.runRetry("mkswap", swapFilePath); err != nil {
		return err
	}
	e.sysOK("Swap файл размечен")
	if err := e.runRetry("swapon", swapFilePath); err != nil {
		return err
	}
	e.sysOK("Swap активирован")

	if !fstabHasSwap() {
		f, err := os.OpenFile("/etc/fstab", os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("open /etc/fstab: %w", err)
		}
		if _, err := fmt.Fprintln(f, swapFstabLine); err != nil {
			f.Close()
			return err
		}
		f.Close()
		e.sysOK("Swap добавлен в /etc/fstab")
	} else {
		e.sysInfo("/etc/fstab уже содержит запись для /swapfile")
	}

	if err := e.runRetry("sysctl", "-w", "vm.swappiness=10"); err != nil {
		return err
	}
	e.sysOK("vm.swappiness настроен")
	if err := e.runRetry("sysctl", "-w", "vm.vfs_cache_pressure=50"); err != nil {
		return err
	}
	e.sysOK("vm.vfs_cache_pressure настроен")

	e.sysLog("SWAP %dMB готов", swapSizeMB)
	return nil
}

func fstabHasSwap() bool {
	f, err := os.Open("/etc/fstab")
	if err != nil {
		return false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), swapFilePath+" ") {
			return true
		}
	}
	return false
}

func (e *Env) disableSwap() error {
	e.Run("swapoff", "-a")
	os.Remove(swapFilePath)
	if err := removeFstabLine(swapFstabLine); err != nil {
		return err
	}
	e.Run("sysctl", "-w", "vm.swappiness=60")
	e.sysOK("SWAP отключен")
	return nil
}

func removeFstabLine(line string) error {
	f, err := os.Open("/etc/fstab")
	if err != nil {
		return fmt.Errorf("open /etc/fstab: %w", err)
	}
	defer f.Close()
	var kept []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Text() != line {
			kept = append(kept, scanner.Text())
		}
	}
	return os.WriteFile("/etc/fstab", []byte(strings.Join(kept, "\n")+"\n"), 0644)
}

// ---------- ulimits ----------

const ulimitsConf = `* soft nofile 1000000
* hard nofile 1000000
root soft nofile 1000000
root hard nofile 1000000
`

func (e *Env) setupUlimits() error {
	if err := os.WriteFile(limitsConfPath, []byte(ulimitsConf), 0644); err != nil {
		return fmt.Errorf("write %s: %w", limitsConfPath, err)
	}
	e.sysOK("Лимиты nofile записаны в %s", limitsConfPath)

	e.Run("sh", "-c", "ulimit -n 1000000")

	e.sysWarn("Новые лимиты полностью применятся после нового входа в систему")
	e.sysLog("Лимиты открытых файлов увеличены до 1000000")
	return nil
}

func (e *Env) disableUlimits() error {
	os.Remove(limitsConfPath)
	e.sysWarn("Системные лимиты возвращены к значениям по умолчанию после нового входа")
	e.sysOK("Пользовательские ulimits отключены")
	return nil
}

// ---------- packages ----------

var basicPackages = []string{
	"curl", "wget", "git", "ufw", "micro", "gpg", "ca-certificates",
	"lsb-release", "apt-transport-https", "software-properties-common",
	"build-essential", "unzip", "gnupg", "gnupg-agent", "tree", "htop", "btop",
	"vim", "nano", "jq", "rsync", "tmux", "screen", "bat",
	"fd-find", "ripgrep", "fzf", "python3-pip",
}

func (e *Env) installPackages() error {
	if err := e.checkInternet(); err != nil {
		return err
	}

	e.sysInfo("Будут установлены следующие пакеты:")
	for i := 0; i < len(basicPackages); i += 3 {
		end := min(i+3, len(basicPackages))
		fmt.Fprintln(e.Out, strings.Join(basicPackages[i:end], "\t"))
	}
	if !e.Confirm("Установить перечисленные пакеты?", true) {
		e.sysWarn("Установка пакетов отменена")
		return nil
	}

	e.sysLog("Установка базовых утилит...")
	args := append([]string{"install", "-y"}, basicPackages...)
	if err := e.runRetry("apt-get", args...); err != nil {
		return err
	}

	// Символическая ссылка для bat
	if e.Home != "" {
		localBin := filepath.Join(e.Home, ".local", "bin")
		os.MkdirAll(localBin, 0755)
		link := filepath.Join(localBin, "bat")
		if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			if err := os.Symlink("/usr/bin/batcat", link); err == nil {
				e.sysOK("Символическая ссылка для bat создана")
			}
		}
	}

	// eza
	e.sysLog("Установка eza...")
	if _, err := e.Output("bash", "-lc", "command -v eza"); err != nil {
		if err := e.installEza(); err != nil {
			e.sysWarn("Установка eza через apt не удалась, пропускаем...")
		} else {
			e.sysOK("eza установлен")
		}
	} else {
		e.sysInfo("eza уже установлен")
	}

	e.sysLog("Установка пакетов завершена")
	return nil
}

func (e *Env) installEza() error {
	if err := os.MkdirAll("/etc/apt/keyrings", 0755); err != nil {
		return err
	}
	key, err := e.Output("wget", "-qO-", "https://raw.githubusercontent.com/eza-community/eza/main/deb.asc")
	if err != nil {
		return err
	}
	if err := e.dearmor(key, "/etc/apt/keyrings/gierens.gpg"); err != nil {
		return err
	}
	if err := os.WriteFile("/etc/apt/sources.list.d/gierens.list", []byte("deb [signed-by=/etc/apt/keyrings/gierens.gpg] http://deb.gierens.de stable main\n"), 0644); err != nil {
		return err
	}
	os.Chmod("/etc/apt/keyrings/gierens.gpg", 0644)
	os.Chmod("/etc/apt/sources.list.d/gierens.list", 0644)
	if err := e.Run("apt", "update"); err != nil {
		return err
	}
	return e.Run("apt", "install", "-y", "eza")
}

// dearmor pipes stdin through `gpg --dearmor -o dest`.
func (e *Env) dearmor(stdinData, dest string) error {
	cmd := exec.Command("gpg", "--dearmor", "-o", dest)
	cmd.Stdout = e.Out
	cmd.Stderr = e.Err
	w, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("gpg --dearmor: %w", err)
	}
	if _, err := io.WriteString(w, stdinData); err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return err
	}
	w.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("gpg --dearmor: %w", err)
	}
	return nil
}

// ---------- ssh ----------

var sshdSettings = []struct{ key, value string }{
	{"Port", "33556"}, // replaced below with the configured port
	{"PermitRootLogin", "no"},
	{"PasswordAuthentication", "no"},
	{"PubkeyAuthentication", "yes"},
	{"PermitEmptyPasswords", "no"},
	{"ChallengeResponseAuthentication", "no"},
	{"PermitUserEnvironment", "no"},
	{"MaxAuthTries", "3"},
	{"LoginGraceTime", "20"},
	{"X11Forwarding", "no"},
	{"UseDNS", "no"},
}

func (e *Env) setupSSH() error {
	port, err := e.configuredSSHPort()
	if err != nil {
		return err
	}
	settings := make([]struct{ key, value string }, len(sshdSettings))
	copy(settings, sshdSettings)
	settings[0].value = strconv.Itoa(port)

	if _, err := os.Stat(sshdConfigPath); err != nil {
		return e.sysError("sshd_config не найден")
	}
	os.MkdirAll("/run/sshd", 0755)

	backupPath := fmt.Sprintf("%s.backup.%s", sshdConfigPath, time.Now().Format("20060102_150405"))
	if err := copyFile(sshdConfigPath, backupPath); err != nil {
		return fmt.Errorf("backup sshd_config: %w", err)
	}

	data, err := os.ReadFile(sshdConfigPath)
	if err != nil {
		return err
	}
	config := string(data)
	for _, s := range settings {
		re := regexp.MustCompile(`(?m)^#*\s*` + s.key + ` .*$`)
		line := s.key + " " + s.value
		if re.MatchString(config) {
			config = re.ReplaceAllString(config, line)
		} else {
			config = strings.TrimRight(config, "\n") + "\n" + line + "\n"
		}
	}
	if err := os.WriteFile(sshdConfigPath, []byte(config), 0644); err != nil {
		return err
	}

	restore := func() {
		copyFile(backupPath, sshdConfigPath)
		e.Run("systemctl", "restart", "ssh")
	}

	if err := e.Run("sshd", "-t"); err != nil {
		restore()
		return e.sysError("Ошибка конфигурации SSH — откат")
	}
	if err := e.Run("systemctl", "enable", "ssh"); err != nil {
		restore()
		return e.sysError("Не удалось включить или перезапустить SSH; исходная конфигурация восстановлена.")
	}
	if err := e.Run("systemctl", "restart", "ssh"); err != nil {
		restore()
		return e.sysError("Не удалось включить или перезапустить SSH; исходная конфигурация восстановлена.")
	}

	e.SSHPort = port
	e.sysLog("✓ SSH перезапущен на порту %d (только ключи!)", port)
	e.sysWarn("ВАЖНО: Теперь только ключевой доступ!")
	e.sysWarn("Пример подключения: ssh -p %d user@IP", port)
	return nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	si, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, si.Mode())
}

// ---------- firewall ----------

func (e *Env) firewallStatus() error {
	if _, err := exec.LookPath("ufw"); err != nil {
		return e.sysError("ufw не найден")
	}
	return e.Run("ufw", "status", "verbose")
}

func (e *Env) readPanelRule() (ip string, port int, ok bool) {
	if data, err := os.ReadFile(remnanodeRuleFile); err == nil {
		parts := strings.SplitN(strings.TrimSpace(string(data)), "|", 2)
		if len(parts) == 2 && validIPAddress(parts[0]) && validTCPPort(parts[1]) {
			port, _ := strconv.Atoi(parts[1])
			return parts[0], port, true
		}
		return "", 0, false
	}
	if data, err := os.ReadFile(remnanodePanelIPFile); err == nil {
		ip := strings.TrimSpace(string(data))
		if validIPAddress(ip) {
			return ip, remnanodeNodePortDefault, true
		}
	}
	return "", 0, false
}

func (e *Env) writePanelRule(ip string, port int) error {
	if err := os.MkdirAll(remnanodeDir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(remnanodeDir, "panel-access.XXXXXX")
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(tmp, "%s|%d\n", ip, port); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmp.Close()
	if err := os.Chmod(tmp.Name(), 0600); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), remnanodeRuleFile); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	// The legacy panel-ip file may not exist on a fresh node; removing it is
	// best-effort cleanup, not part of the save contract.
	_ = os.Remove(remnanodePanelIPFile)
	return nil
}

func (e *Env) setupFirewall() error {
	if _, err := exec.LookPath("ufw"); err != nil {
		return e.sysError("ufw не найден")
	}

	sshPort, err := e.configuredSSHPort()
	if err != nil {
		return err
	}

	savedIP, savedPort, savedOK := e.readPanelRule()
	if savedIP != "" && !savedOK {
		e.sysWarn("Сохранённые IP панели или порт некорректны; правило UFW не восстановлено.")
	}
	panelIP, panelPort := savedIP, savedPort
	panelRuleUpdated := false

	if !e.Bulk && panelIP == "" &&
		e.Confirm("Добавить правило UFW для доступа только с IP панели?", false) {
		for {
			answer, err := e.Prompt("Введите IP-адрес панели Remnawave:")
			if err != nil {
				return err
			}
			if validIPAddress(answer) {
				panelIP = answer
				break
			}
			e.sysWarn("Введите корректный IPv4- или IPv6-адрес.")
		}
		if savedPort == 0 {
			savedPort = remnanodeNodePortDefault
		}
		for {
			answer, err := e.Prompt(fmt.Sprintf("TCP-порт RemnaNode (например, 2222): [%d]:", savedPort))
			if err != nil {
				return err
			}
			if answer == "" {
				answer = strconv.Itoa(savedPort)
			}
			if validTCPPort(answer) {
				panelPort, _ = strconv.Atoi(answer)
				break
			}
			e.sysWarn("Введите номер TCP-порта от 1 до 65535.")
		}
		panelRuleUpdated = true
	}

	e.sysLog("Сброс и базовая настройка UFW...")
	if err := e.Run("ufw", "--force", "reset"); err != nil {
		return err
	}
	if err := e.Run("ufw", "default", "deny", "incoming"); err != nil {
		return err
	}
	if err := e.Run("ufw", "default", "allow", "outgoing"); err != nil {
		return err
	}
	port := strconv.Itoa(sshPort)
	if err := e.Run("ufw", "limit", port+"/tcp", "comment", "SSH"); err != nil {
		return err
	}
	if err := e.Run("ufw", "allow", "80/tcp", "comment", "HTTP (ACME/fallback)"); err != nil {
		return err
	}
	if err := e.Run("ufw", "allow", "443/tcp", "comment", "HTTPS / VLESS fallback"); err != nil {
		return err
	}

	if panelIP != "" {
		panelPortStr := strconv.Itoa(panelPort)
		err := e.Run("ufw", "allow", "from", panelIP, "to", "any", "port", panelPortStr, "proto", "tcp", "comment", remnanodeRulePrefix)
		if err != nil {
			e.sysWarn("Не удалось восстановить ограниченное правило UFW для панели Remnawave.")
			if panelRuleUpdated && savedIP != "" {
				if err := e.Run("ufw", "allow", "from", savedIP, "to", "any", "port", strconv.Itoa(savedPort), "proto", "tcp", "comment", remnanodeRulePrefix); err != nil {
					e.sysWarn("Не удалось восстановить ограниченное правило UFW для панели Remnawave.")
				}
			}
		} else if panelRuleUpdated || (fileReadable(remnanodePanelIPFile) && !fileReadable(remnanodeRuleFile)) {
			if err := e.writePanelRule(panelIP, panelPort); err != nil {
				e.sysWarn("Не удалось сохранить IP панели и порт для восстановления правила UFW.")
			}
		} else if savedIP != "" {
			e.sysInfo("Правило доступа RemnaNode восстановлено из сохранённых настроек.")
		}
	}

	// UFW reset восстанавливает пакетные значения по умолчанию, поэтому
	// ICMP-правила применяются после него.
	if err := e.configureUFWICMP(ufwBeforeRulesPath); err != nil {
		e.Run("ufw", "--force", "enable")
		return err
	}
	e.sysInfo("DROP для destination-unreachable/time-exceeded может нарушить PMTU и сетевую диагностику.")

	if err := e.Run("ufw", "--force", "disable"); err != nil {
		return e.sysError("Не удалось перезапустить UFW командами disable/enable.")
	}
	if err := e.Run("ufw", "--force", "enable"); err != nil {
		return e.sysError("Не удалось перезапустить UFW командами disable/enable.")
	}
	e.sysOK("UFW включён и базовые порты открыты")

	e.sysLog("Настройка Fail2Ban...")
	if _, err := exec.LookPath("fail2ban-client"); err != nil {
		if err := e.runRetry("apt", "install", "-y", "fail2ban"); err != nil {
			return err
		}
		e.sysOK("Fail2Ban установлен")
	}

	if err := os.WriteFile(fail2banJailPath, []byte(fail2banJail(port)), 0644); err != nil {
		return fmt.Errorf("write %s: %w", fail2banJailPath, err)
	}
	const fail2banLocal = `[Definition]
logtarget = /var/log/fail2ban.log
loglevel = INFO
syslogsocket = auto
`
	if err := os.WriteFile(fail2banLocalPath, []byte(fail2banLocal), 0644); err != nil {
		return fmt.Errorf("write %s: %w", fail2banLocalPath, err)
	}

	if err := e.Run("systemctl", "restart", "fail2ban"); err != nil {
		return err
	}
	if err := e.Run("systemctl", "enable", "fail2ban"); err != nil {
		return err
	}
	e.sysOK("Fail2Ban настроен и добавлен в автозагрузку")

	if err := e.Run("fail2ban-client", "ping"); err != nil {
		return e.sysError("Fail2Ban не запустился корректно")
	}
	if err := e.Run("fail2ban-client", "status", "sshd"); err != nil {
		return e.sysError("Правило sshd не активировано")
	}
	if err := e.Run("fail2ban-client", "status", "sshd-ddos"); err != nil {
		return e.sysError("Правило sshd-ddos не активировано")
	}

	e.sysLog("✅ Файрвол, защита от пинга и Fail2Ban готовы")
	e.sysLog("Проверьте после перезагрузки")
	return nil
}

func fail2banJail(port string) string {
	return `[DEFAULT]
banaction = ufw
banaction_allports = ufw
backend = systemd
usedns = warn
allowipv6 = no

# Progressive ban policy
bantime = 2h
bantime.increment = true
bantime.factor = 2
bantime.formula = bantime * (1<<(ban.Count if ban.Count<10 else 10))
bantime.maxtime = 1w
bantime.rndtime = 10m

# Detection window
findtime = 5m
maxretry = 3

# Whitelist trusted ranges here if needed
ignoreip = 127.0.0.1/8

[sshd]
enabled = true
port = ` + port + `
mode = aggressive
maxretry = 3
filter = sshd
backend = systemd
journalmatch = _SYSTEMD_UNIT=ssh.service + _COMM=sshd
action = %(action_mwl)s
logpath = /var/log/auth.log
findtime = 5m
bantime = 1d

[sshd-ddos]
enabled = true
port = ` + port + `
filter = sshd[mode=ddos]
backend = systemd
journalmatch = _SYSTEMD_UNIT=ssh.service + _COMM=sshd
action = %(action_)s
findtime = 5m
maxretry = 4
bantime = 72h

[nginx-http-auth]
enabled = false

[recidive]
enabled = true
logpath = /var/log/fail2ban.log
backend = auto
banaction = ufw
findtime = 1d
bantime = 2w
maxretry = 3
`
}

func fileReadable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (e *Env) disableFirewall() error {
	e.Run("systemctl", "disable", "--now", "fail2ban")
	e.Run("ufw", "--force", "disable")
	e.sysOK("UFW и Fail2Ban отключены")
	return nil
}

// configureUFWICMP rewrites the ufw-before rules so that all ICMP traffic in
// the INPUT and FORWARD sections is dropped, replicating the legacy awk pass.
func (e *Env) configureUFWICMP(rulesFile string) error {
	f, err := os.Open(rulesFile)
	if err != nil {
		return e.sysError("Не найден файл правил UFW /etc/ufw/before.rules.")
	}
	defer f.Close()

	inputDrops := []string{
		"-A ufw-before-input -p icmp --icmp-type destination-unreachable -j DROP",
		"-A ufw-before-input -p icmp --icmp-type time-exceeded -j DROP",
		"-A ufw-before-input -p icmp --icmp-type parameter-problem -j DROP",
		"-A ufw-before-input -p icmp --icmp-type echo-request -j DROP",
		"-A ufw-before-input -p icmp --icmp-type source-quench -j DROP",
	}
	forwardDrops := []string{
		"-A ufw-before-forward -p icmp --icmp-type destination-unreachable -j DROP",
		"-A ufw-before-forward -p icmp --icmp-type time-exceeded -j DROP",
		"-A ufw-before-forward -p icmp --icmp-type parameter-problem -j DROP",
		"-A ufw-before-forward -p icmp --icmp-type echo-request -j DROP",
	}

	var (
		out          []string
		section      string
		inputCount   int
		forwardCount int
		invalid      bool
	)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		switch line {
		case "# ok icmp codes for INPUT":
			inputCount++
			if inputCount > 1 {
				invalid = true
			}
			section = "input"
			out = append(out, line)
			out = append(out, inputDrops...)
			continue
		case "# ok icmp codes for FORWARD", "# ok icmp code for FORWARD":
			forwardCount++
			if forwardCount > 1 {
				invalid = true
			}
			section = "forward"
			out = append(out, line)
			out = append(out, forwardDrops...)
			continue
		}
		if section == "input" && strings.HasPrefix(line, "-A ufw-before-input -p icmp --icmp-type ") {
			continue
		}
		if section == "forward" && strings.HasPrefix(line, "-A ufw-before-forward -p icmp --icmp-type ") {
			continue
		}
		if section != "" {
			section = ""
		}
		out = append(out, line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if invalid || inputCount != 1 || forwardCount != 1 {
		return e.sysError("Не удалось безопасно обновить ICMP-правила в /etc/ufw/before.rules.")
	}

	dir := filepath.Dir(rulesFile)
	tmp, err := os.CreateTemp(dir, filepath.Base(rulesFile)+".XXXXXX")
	if err != nil {
		return e.sysError("Не удалось безопасно обновить ICMP-правила в /etc/ufw/before.rules.")
	}
	tmpPath := tmp.Name()
	cleanup := func() { os.Remove(tmpPath) }
	for _, line := range out {
		if _, err := fmt.Fprintln(tmp, line); err != nil {
			tmp.Close()
			cleanup()
			return e.sysError("Не удалось безопасно обновить ICMP-правила в /etc/ufw/before.rules.")
		}
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return e.sysError("Не удалось безопасно обновить ICMP-правила в /etc/ufw/before.rules.")
	}
	if si, err := os.Stat(rulesFile); err == nil {
		os.Chmod(tmpPath, si.Mode())
		os.Chown(tmpPath, uid(si), gid(si))
	}
	if err := os.Rename(tmpPath, rulesFile); err != nil {
		cleanup()
		return e.sysError("Не удалось безопасно обновить ICMP-правила в /etc/ufw/before.rules.")
	}
	e.sysInfo("Правила ICMPv4 для INPUT и FORWARD обновлены.")
	return nil
}

func uid(si os.FileInfo) int { return int(si.Sys().(*syscall.Stat_t).Uid) }
func gid(si os.FileInfo) int { return int(si.Sys().(*syscall.Stat_t).Gid) }

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---------- sysctl hardening ----------

const sysctlHardeningCfg = "net.core.default_qdisc=fq\nnet.ipv4.tcp_congestion_control=bbr\n"

func (e *Env) setupSysctlHardening() error {
	data, err := os.ReadFile(sysctlConfPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	content := string(data)
	var appended []string
	for _, line := range []string{"net.core.default_qdisc=fq", "net.ipv4.tcp_congestion_control=bbr"} {
		found := false
		for _, l := range strings.Split(content, "\n") {
			if strings.TrimSpace(l) == line {
				found = true
				break
			}
		}
		if !found {
			appended = append(appended, line)
		}
	}
	if len(appended) > 0 {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += strings.Join(appended, "\n") + "\n"
		if err := os.WriteFile(sysctlConfPath, []byte(content), 0644); err != nil {
			return err
		}
	}

	if err := e.Run("sysctl", "-p"); err != nil {
		e.sysWarn("Не удалось применить настройки sysctl")
		return e.sysError("Не удалось применить настройки sysctl")
	}
	e.sysOK("Настройки sysctl применены.")
	return nil
}

func (e *Env) disableSysctlHardening() error {
	data, err := os.ReadFile(sysctlConfPath)
	if err == nil {
		var kept []string
		for _, line := range strings.Split(string(data), "\n") {
			if line == "net.core.default_qdisc=fq" || line == "net.ipv4.tcp_congestion_control=bbr" {
				continue
			}
			kept = append(kept, line)
		}
		os.WriteFile(sysctlConfPath, []byte(strings.Join(kept, "\n")), 0644)
	}
	if err := e.Run("sysctl", "-p"); err != nil {
		e.sysWarn("Не удалось полностью применить откат sysctl")
	}
	e.sysOK("sysctl настройки отключены")
	return nil
}
