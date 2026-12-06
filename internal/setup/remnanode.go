package setup

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// remnanodeMsg returns the Russian message for a translation key
// (translation/ru.sh, remnanode_* and shared status_* keys).
func remnanodeMsg(key string) string {
	switch key {
	case "remnanode_title":
		return "Установка RemnaNode через Docker Compose"
	case "remnanode_docker_required":
		return "Для установки нужен Docker Compose v2 (пункт 14)."
	case "remnanode_docker_daemon_required":
		return "Демон Docker не запущен или недоступен."
	case "remnanode_validation_tools_required":
		return "Для проверки IP, SECRET_KEY и порта ноды нужны python3, base64 и ss."
	case "remnanode_log_directory_failed":
		return "Не удалось создать каталог /var/log/remnanode."
	case "remnanode_logrotate_apt_required":
		return "Для установки logrotate требуется apt-get."
	case "remnanode_logrotate_installing":
		return "Установка logrotate..."
	case "remnanode_logrotate_install_failed":
		return "Не удалось установить logrotate."
	case "remnanode_logrotate_config_write_failed":
		return "Не удалось записать /etc/logrotate.d/remnanode."
	case "remnanode_logrotate_test_failed":
		return "logrotate отклонил конфигурацию RemnaNode."
	case "remnanode_logrotate_ready":
		return "Ротация логов RemnaNode настроена; принудительная проверка прошла."
	case "remnanode_existing_container_warning":
		return "Найден remnanode-контейнер вне Compose-проекта /opt/remnanode."
	case "remnanode_replace_prompt":
		return "Остановить и заменить существующий контейнер? Будет короткий перерыв [да/нет; по умолчанию — нет]:"
	case "remnanode_cancelled":
		return "Установка отменена."
	case "remnanode_panel_ip_prompt":
		return "Введите IP-адрес панели Remnawave:"
	case "remnanode_panel_ip_invalid":
		return "Введите корректный IPv4- или IPv6-адрес."
	case "remnanode_node_port_prompt":
		return "TCP-порт RemnaNode (например, 2222):"
	case "remnanode_node_port_invalid":
		return "Введите номер TCP-порта от 1 до 65535."
	case "remnanode_secret_prompt":
		return "Вставьте SECRET_KEY из панели (base64; ввод скрыт):"
	case "remnanode_secret_invalid":
		return "Нужен полный SECRET_KEY из настроек ноды в панели Remnawave."
	case "remnanode_compose_invalid":
		return "Docker Compose отклонил конфигурацию RemnaNode."
	case "remnanode_image_pull_failed":
		return "Не удалось загрузить образ RemnaNode."
	case "remnanode_firewall_rule_failed":
		return "Не удалось добавить ограниченное правило UFW для панели Remnawave."
	case "remnanode_ufw_enable_warning":
		return "UFW включается принудительно. Если порт SSH не разрешён, подключение к серверу может оборваться."
	case "remnanode_ufw_enable_failed":
		return "Не удалось включить UFW."
	case "remnanode_ufw_enabled":
		return "UFW включён."
	case "remnanode_panel_rule_save_failed":
		return "Не удалось сохранить IP панели и порт для восстановления правила UFW."
	case "remnanode_existing_container_failed":
		return "Не удалось безопасно переключить существующий контейнер RemnaNode."
	case "remnanode_rollback_failed":
		return "Автоматический откат RemnaNode не удался; проверьте контейнеры вручную."
	case "remnanode_start_failed":
		return "RemnaNode не запустился или не слушает выбранный TCP-порт."
	case "remnanode_previous_container_cleanup_failed":
		return "Старый контейнер RemnaNode оставлен для ручной очистки."
	case "remnanode_old_firewall_rule_cleanup_failed":
		return "Старое правило UFW не удалено; проверьте его вручную."
	case "remnanode_done":
		return "RemnaNode запущен; TCP-порт доступен только с IP панели, ротация логов настроена."
	case "remnanode_backup_preserved":
		return "Резервная копия сохранена в:"
	case "remnanode_secret_preserved":
		return "Существующий SECRET_KEY сохранён."
	case "remnanode_stage_failed":
		return "Не удалось подготовить файлы RemnaNode."
	case "remnanode_backup_failed":
		return "Не удалось создать резервную копию файлов RemnaNode."
	case "remnanode_not_installed":
		return "RemnaNode не установлен."
	case "remnanode_already_running":
		return "RemnaNode уже запущен."
	case "remnanode_already_stopped":
		return "RemnaNode уже остановлен."
	case "remnanode_started":
		return "RemnaNode запущен."
	case "remnanode_stopped":
		return "RemnaNode остановлен."
	case "remnanode_restarted":
		return "RemnaNode перезапущен."
	case "remnanode_updated":
		return "Образ RemnaNode обновлён, контейнер запущен."
	case "remnanode_state_label":
		return "Состояние RemnaNode:"
	case "remnanode_port_label":
		return "Порт ноды:"
	case "remnanode_image_label":
		return "Образ:"
	case "remnanode_version_label":
		return "Версия RemnaNode:"
	case "remnanode_xray_version_label":
		return "Версия Xray:"
	case "ufw_not_found":
		return "ufw не найден"
	case "status_running":
		return "Работает"
	case "status_stopped":
		return "Остановлен"
	case "status_missing":
		return "Не установлен"
	case "status_unavailable":
		return "Docker недоступен"
	case "status_restarting":
		return "Перезапускается"
	case "status_unknown":
		return "неизвестно"
	}
	return key
}

const logrotateConfig = `/var/log/remnanode/*.log {
    size 50M
    rotate 5
    compress
    missingok
    notifempty
    copytruncate
}
`

const remnanodeComposeTemplate = `services:
  remnanode:
    container_name: remnanode
    hostname: remnanode
    image: remnawave/node:latest
    network_mode: host
    restart: always
    cap_add:
      - NET_ADMIN
    ulimits:
      nofile:
        soft: 1048576
        hard: 1048576
    environment:
      NODE_PORT: "${NODE_PORT:-30100}"
      SECRET_KEY: "${SECRET_KEY:?Set SECRET_KEY in /opt/remnanode/.env}"
      CUSTOM_CORE_URL: "https://github.com/MakostaDev/UwuRay/releases/latest/download/Xray-linux-64"
    volumes:
      - /var/log/remnanode:/var/log/remnanode
      - /dev/shm:/dev/shm
`

const nodeVersionScript = `
        const fs = require("fs");
        const valid = value => typeof value === "string" &&
            /^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$/.test(value);
        let version;
        try {
            version = JSON.parse(fs.readFileSync("package.json", "utf8")).version;
        } catch {}
        if (!valid(version)) {
            try {
                const bundle = fs.readFileSync("dist/main.js", "utf8");
                const match = bundle.match(/Remnawave Node v(?:["'` + "`" + `]\s*(?:\.concat\(\s*|\+\s*)["'` + "`" + `])?([0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?)/);
                version = match && match[1];
            } catch {}
        }
        if (!valid(version)) process.exit(1);
        process.stdout.write(version);
    `

// validRemnanodeSecret mirrors is_valid_remnanode_secret(): the SECRET_KEY is
// base64 JSON carrying the four non-empty certificate/public-key fields.
func validRemnanodeSecret(secretKey string) bool {
	raw, err := base64.StdEncoding.DecodeString(secretKey)
	if err != nil {
		return false
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	for _, field := range []string{"caCertPem", "jwtPublicKey", "nodeCertPem", "nodeKeyPem"} {
		value, ok := payload[field].(string)
		if !ok || strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

// remnanodeCompose runs docker compose with the project fixed to remnanode,
// mirroring remnanode_compose() (NODE_PORT and SECRET_KEY removed from env).
func (e *Env) remnanodeCompose(args ...string) error {
	cmd := exec.Command("docker", append([]string{
		"compose", "-p", "remnanode",
		"--project-directory", remnanodeDir,
		"--env-file", remnanodeEnvFile,
		"-f", remnanodeComposeFile,
	}, args...)...)
	cmd.Env = filteredEnv("NODE_PORT", "SECRET_KEY")
	cmd.Stdout = e.Out
	cmd.Stderr = e.Err
	return cmd.Run()
}

// remnanodeComposeOutput captures compose command output.
func (e *Env) remnanodeComposeOutput(args ...string) (string, error) {
	cmd := exec.Command("docker", append([]string{
		"compose", "-p", "remnanode",
		"--project-directory", remnanodeDir,
		"--env-file", remnanodeEnvFile,
		"-f", remnanodeComposeFile,
	}, args...)...)
	cmd.Env = filteredEnv("NODE_PORT", "SECRET_KEY")
	out, err := cmd.Output()
	return string(out), err
}

// readRemnanodePanelRule mirrors read_remnanode_panel_rule(): the rule file
// holds "ip|port", the legacy panel-ip file holds only the IP.
func (e *Env) readRemnanodePanelRule() (panelIP, panelPort string) {
	if data, err := os.ReadFile(remnanodeRuleFile); err == nil {
		parts := strings.SplitN(strings.TrimRight(string(data), "\r\n"), "|", 2)
		panelIP = parts[0]
		if len(parts) > 1 {
			panelPort = parts[1]
		}
	} else if data, err := os.ReadFile(remnanodePanelIPFile); err == nil {
		panelIP = strings.TrimRight(string(data), "\r\n")
		panelPort = remnanodeNodePortDef
	}
	return panelIP, panelPort
}

// writeRemnanodePanelRule mirrors write_remnanode_panel_rule().
func (e *Env) writeRemnanodePanelRule(panelIP, panelPort string) error {
	if err := installDirs(remnanodeDir); err != nil {
		return err
	}
	if err := writeFileAtomic(remnanodeRuleFile, 0o600, []byte(panelIP+"|"+panelPort+"\n")); err != nil {
		return err
	}
	// The legacy panel-ip file may not exist on a fresh node; removing it is
	// best-effort cleanup, not part of the save contract.
	_ = os.Remove(remnanodePanelIPFile)
	return nil
}

// removeRemnanodePanelUfwRule mirrors remove_remnanode_panel_ufw_rule().
func (e *Env) removeRemnanodePanelUfwRule(panelIP, panelPort string) {
	_, _ = e.Output("ufw", "--force", "delete", "allow", "from", panelIP,
		"to", "any", "port", panelPort, "proto", "tcp",
		"comment", "remnanode: только панель")
	_, _ = e.Output("ufw", "--force", "delete", "allow", "from", panelIP,
		"to", "any", "port", panelPort, "proto", "tcp")
}

// writeRemnanodeEnv mirrors write_remnanode_env(): replace NODE_PORT and
// SECRET_KEY in place, keep everything else, single-quote new secrets.
func writeRemnanodeEnv(envFile string, nodePort, secretKey string, preserveSecret bool) error {
	var lines []string
	if data, err := os.ReadFile(envFile); err == nil {
		lines = strings.Split(string(data), "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}
	foundPort, foundSecret := false, false
	out := make([]string, 0, len(lines)+2)
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "NODE_PORT="):
			if !foundPort {
				out = append(out, "NODE_PORT="+nodePort)
				foundPort = true
			}
		case strings.HasPrefix(line, "SECRET_KEY="):
			if !foundSecret {
				if preserveSecret {
					out = append(out, line)
				} else {
					out = append(out, "SECRET_KEY='"+secretKey+"'")
				}
				foundSecret = true
			}
		default:
			out = append(out, line)
		}
	}
	if !foundPort {
		out = append(out, "NODE_PORT="+nodePort)
	}
	if !foundSecret {
		out = append(out, "SECRET_KEY='"+secretKey+"'")
	}
	return writeFileAtomic(envFile, 0o600, []byte(strings.Join(out, "\n")+"\n"))
}

// setupRemnanodeLogrotate mirrors setup_remnanode_logrotate().
func (e *Env) setupRemnanodeLogrotate() error {
	configFile := "/etc/logrotate.d/remnanode"
	if !e.hasCommand("logrotate") {
		if !e.hasCommand("apt-get") {
			e.errorLine(remnanodeMsg("remnanode_logrotate_apt_required"))
			return fmt.Errorf("apt-get required")
		}
		e.infoLine(remnanodeMsg("remnanode_logrotate_installing"))
		if err := e.Run("apt-get", "update"); err != nil {
			e.errorLine(remnanodeMsg("remnanode_logrotate_install_failed"))
			return err
		}
		apt := exec.Command("apt-get", "install", "-y", "logrotate")
		apt.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
		apt.Stdout, apt.Stderr = e.Out, e.Err
		if err := apt.Run(); err != nil {
			e.errorLine(remnanodeMsg("remnanode_logrotate_install_failed"))
			return err
		}
	}
	if err := installDirs("/etc/logrotate.d"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_logrotate_config_write_failed"))
		return err
	}
	if err := writeFileAtomic(configFile, 0o644, []byte(logrotateConfig)); err != nil {
		e.errorLine(remnanodeMsg("remnanode_logrotate_config_write_failed"))
		return err
	}
	if err := e.Run("logrotate", "-vf", configFile); err != nil {
		e.errorLine(remnanodeMsg("remnanode_logrotate_test_failed"))
		return err
	}
	e.infoLine(remnanodeMsg("remnanode_logrotate_ready"))
	return nil
}

// remnanodeEnableFirewall mirrors remnanode_enable_firewall().
func (e *Env) remnanodeEnableFirewall() error {
	e.warnLine(remnanodeMsg("remnanode_ufw_enable_warning"))
	if _, err := e.Output("ufw", "--force", "enable"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_ufw_enable_failed"))
		return err
	}
	e.infoLine(remnanodeMsg("remnanode_ufw_enabled"))
	return nil
}

// remnanodeRollbackPanelRule mirrors remnanode_rollback_panel_rule().
func (e *Env) remnanodeRollbackPanelRule(oldIP, oldPort, newIP, newPort string) {
	if newIP != oldIP || newPort != oldPort {
		e.removeRemnanodePanelUfwRule(newIP, newPort)
	}
	if oldIP != "" && oldPort != "" {
		if err := e.writeRemnanodePanelRule(oldIP, oldPort); err != nil {
			e.warnLine(remnanodeMsg("remnanode_panel_rule_save_failed"))
		}
	} else {
		os.Remove(remnanodeRuleFile)
		os.Remove(remnanodePanelIPFile)
	}
}

// remnanodeRestoreContainer mirrors remnanode_restore_container().
func (e *Env) remnanodeRestoreContainer(previousContainer, existingProject string) error {
	if previousContainer == "" {
		if existingProject != "remnanode" {
			return e.remnanodeCompose("rm", "-sf", "remnanode")
		}
		return nil
	}
	_ = e.remnanodeCompose("rm", "-sf", "remnanode")
	if err := e.Run("docker", "rename", previousContainer, "remnanode"); err != nil {
		return err
	}
	return e.Run("docker", "start", "remnanode")
}

// remnanodeRestoreSetupFiles mirrors remnanode_restore_setup_files().
func (e *Env) remnanodeRestoreSetupFiles(stageDir string) error {
	targets := []string{remnanodeComposeFile, remnanodeEnvFile}
	if err := restoreManagedFiles(filepath.Join(stageDir, "backup"), targets...); err != nil {
		e.warnLine(remnanodeMsg("remnanode_rollback_failed"))
		e.infoLine(remnanodeMsg("remnanode_backup_preserved") + " " + filepath.Join(stageDir, "backup"))
		return err
	}
	return os.RemoveAll(stageDir)
}

// remnanodeSetup implements setup_remnanode().
func (e *Env) remnanodeSetup() error {
	e.logLine("==========================================")
	e.logLine(remnanodeMsg("remnanode_title"))
	e.logLine("==========================================")

	if !e.dockerComposeV2OK() {
		e.errorLine(remnanodeMsg("remnanode_docker_required"))
		return fmt.Errorf("docker compose required")
	}
	if !e.dockerDaemonOK() {
		e.errorLine(remnanodeMsg("remnanode_docker_daemon_required"))
		return fmt.Errorf("docker daemon required")
	}
	if !e.hasCommand("ufw") {
		e.errorLine(remnanodeMsg("ufw_not_found"))
		return fmt.Errorf("ufw required")
	}
	if !e.hasCommand("ss") {
		e.errorLine(remnanodeMsg("remnanode_validation_tools_required"))
		return fmt.Errorf("ss required")
	}

	oldIP, oldPortRaw := e.readRemnanodePanelRule()
	if oldIP != "" && !validIPAddress(oldIP) {
		oldIP, oldPortRaw = "", ""
	}
	if !validTCPPort(oldPortRaw) {
		oldPortRaw = remnanodeNodePortDef
	}

	replaceExisting := false
	existingProject := ""
	if e.dockerState("remnanode") != "" {
		existingProject = e.dockerProject("remnanode")
		if existingProject != "remnanode" {
			e.warnLine(remnanodeMsg("remnanode_existing_container_warning"))
			if !e.Confirm(remnanodeMsg("remnanode_replace_prompt"), false) {
				e.infoLine(remnanodeMsg("remnanode_cancelled"))
				return nil
			}
			replaceExisting = true
		}
	}

	var panelIP string
	for {
		input, err := e.Prompt(remnanodeMsg("remnanode_panel_ip_prompt"))
		if err != nil {
			return err
		}
		panelIP = strings.TrimSpace(input)
		if validIPAddress(panelIP) {
			break
		}
		e.warnLine(remnanodeMsg("remnanode_panel_ip_invalid"))
	}

	nodePortDefault := oldPortRaw
	if oldIP == "" {
		nodePortDefault = remnanodeNodePortDef
	}
	var nodePort string
	for {
		input, err := e.Prompt(fmt.Sprintf("%s [%s]:", remnanodeMsg("remnanode_node_port_prompt"), nodePortDefault))
		if err != nil {
			return err
		}
		nodePort = strings.TrimSpace(input)
		if nodePort == "" {
			nodePort = nodePortDefault
		}
		if validTCPPort(nodePort) {
			break
		}
		e.warnLine(remnanodeMsg("remnanode_node_port_invalid"))
	}

	if err := installDirs(remnanodeDir, "/var/log/remnanode"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_log_directory_failed"))
		return err
	}
	if err := e.setupRemnanodeLogrotate(); err != nil {
		return err
	}

	var secretKey string
	existingSecret := readEnvValue(remnanodeEnvFile, "SECRET_KEY")
	preserveSecret := validRemnanodeSecret(existingSecret)
	if preserveSecret {
		secretKey = existingSecret
		e.infoLine(remnanodeMsg("remnanode_secret_preserved"))
	} else {
		input, err := e.Secret(remnanodeMsg("remnanode_secret_prompt"))
		if err != nil {
			return err
		}
		secretKey = strings.TrimSpace(input)
		if !validRemnanodeSecret(secretKey) {
			e.errorLine(remnanodeMsg("remnanode_secret_invalid"))
			return fmt.Errorf("invalid secret")
		}
	}

	stageDir, err := os.MkdirTemp(remnanodeDir, ".setup.XXXXXX")
	if err != nil {
		e.errorLine(remnanodeMsg("remnanode_stage_failed"))
		return err
	}
	composeCandidate := filepath.Join(stageDir, "docker-compose.yml")
	if err := writeFileAtomic(composeCandidate, 0o644, []byte(remnanodeComposeTemplate)); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(remnanodeMsg("remnanode_stage_failed"))
		return err
	}

	rollbackFiles := func() { _ = e.remnanodeRestoreSetupFiles(stageDir) }

	candidate, err := os.ReadFile(composeCandidate)
	if err == nil {
		var safe bool
		safe, err = managedFileIsSafe(remnanodeComposeFile, candidate)
		if !safe {
			_ = e.managedFileSaveCandidate(remnanodeComposeFile, candidate, 0o644)
			os.RemoveAll(stageDir)
			e.errorLine("Текущая конфигурация не изменена; устраните конфликт вручную и повторите настройку.")
			return fmt.Errorf("managed config conflict")
		}
	}
	if err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(remnanodeMsg("remnanode_stage_failed"))
		return err
	}

	if err := snapshotManagedFiles(filepath.Join(stageDir, "backup"), remnanodeComposeFile, remnanodeEnvFile); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(remnanodeMsg("remnanode_backup_failed"))
		return err
	}

	if err := managedFileCommit(remnanodeComposeFile, 0o644, candidate); err != nil {
		rollbackFiles()
		return err
	}
	if err := writeRemnanodeEnv(remnanodeEnvFile, nodePort, secretKey, preserveSecret); err != nil {
		rollbackFiles()
		return err
	}

	if _, err := e.remnanodeComposeOutput("config", "--quiet"); err != nil {
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_compose_invalid"))
		return err
	}
	if err := e.remnanodeCompose("pull", "remnanode"); err != nil {
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_image_pull_failed"))
		return err
	}

	if err := e.Run("ufw", "allow", "from", panelIP, "to", "any", "port", nodePort, "proto", "tcp",
		"comment", "remnanode: только панель"); err != nil {
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_firewall_rule_failed"))
		return err
	}
	if err := e.writeRemnanodePanelRule(panelIP, nodePort); err != nil {
		e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_panel_rule_save_failed"))
		return err
	}

	if err := e.remnanodeEnableFirewall(); err != nil {
		e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
		rollbackFiles()
		return err
	}

	previousContainer := ""
	if replaceExisting {
		previousContainer = "remnanode-previous-" + time.Now().Format("20060102150405") + "-" + strconv.Itoa(os.Getpid())
		if err := e.Run("docker", "stop", "remnanode"); err != nil {
			_ = e.Run("docker", "start", "remnanode")
			e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
			rollbackFiles()
			e.errorLine(remnanodeMsg("remnanode_existing_container_failed"))
			return err
		}
		if err := e.Run("docker", "rename", "remnanode", previousContainer); err != nil {
			_ = e.Run("docker", "start", "remnanode")
			e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
			rollbackFiles()
			e.errorLine(remnanodeMsg("remnanode_existing_container_failed"))
			return err
		}
	}

	if err := e.remnanodeCompose("up", "-d", "remnanode"); err != nil {
		if restoreErr := e.remnanodeRestoreContainer(previousContainer, existingProject); restoreErr != nil {
			e.warnLine(remnanodeMsg("remnanode_rollback_failed"))
		}
		e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return err
	}

	listening := false
	for range 10 {
		if e.dockerRunning("remnanode") && e.ssListener("sport = :"+nodePort) {
			listening = true
			break
		}
		time.Sleep(1 * time.Second)
	}
	if !e.dockerRunning("remnanode") || !listening {
		if restoreErr := e.remnanodeRestoreContainer(previousContainer, existingProject); restoreErr != nil {
			e.warnLine(remnanodeMsg("remnanode_rollback_failed"))
		}
		e.remnanodeRollbackPanelRule(oldIP, oldPortRaw, panelIP, nodePort)
		rollbackFiles()
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return fmt.Errorf("remnanode did not start")
	}

	if previousContainer != "" {
		if err := e.Run("docker", "rm", previousContainer); err != nil {
			e.warnLine(remnanodeMsg("remnanode_previous_container_cleanup_failed"))
		}
	}
	if oldIP != "" && (oldIP != panelIP || oldPortRaw != nodePort) {
		os.RemoveAll(stageDir)
		e.removeRemnanodePanelUfwRule(oldIP, oldPortRaw)
	}

	e.logLine(remnanodeMsg("remnanode_done"))
	os.RemoveAll(stageDir)
	return nil
}

// remnanodeServiceState mirrors remnanode_service_state().
func (e *Env) remnanodeServiceState() string {
	if _, err := os.Stat(remnanodeComposeFile); err != nil {
		return "missing"
	}
	if _, err := os.Stat(remnanodeEnvFile); err != nil {
		return "missing"
	}
	if !e.hasCommand("docker") || !e.dockerDaemonOK() {
		return "unavailable"
	}
	switch e.dockerState("remnanode") {
	case "":
		return "stopped"
	case "running":
		return "running"
	case "restarting":
		return "restarting"
	default:
		return "stopped"
	}
}

// remnanodeReadComponentVersion mirrors remnanode_read_component_version().
func (e *Env) remnanodeReadComponentVersion() string {
	out, err := e.Output("docker", "exec", "remnanode", "node", "-e", nodeVersionScript)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// remnanodeReadXrayVersion mirrors remnanode_read_xray_version().
func (e *Env) remnanodeReadXrayVersion() string {
	out, err := e.Output("docker", "exec", "remnanode", "xray", "version")
	if err != nil || strings.TrimSpace(out) == "" {
		out, err = e.Output("docker", "exec", "remnanode", "/usr/local/bin/xray", "version")
		if err != nil {
			return ""
		}
	}
	first := strings.SplitN(strings.TrimSpace(out), "\n", 2)[0]
	fields := strings.Fields(first)
	if len(fields) < 2 {
		return ""
	}
	return fields[1]
}

// remnanodePrintStatus mirrors remnanode_print_status().
func (e *Env) remnanodePrintStatus() {
	state := e.remnanodeServiceState()
	fmt.Fprintf(e.Out, "  %s %s\n", remnanodeMsg("remnanode_state_label"), remnanodeMsg("status_"+state))
	if state == "missing" || state == "unavailable" {
		return
	}

	port := readEnvValue(remnanodeEnvFile, "NODE_PORT")
	if !validTCPPort(port) {
		port = remnanodeNodePortDef
	}
	fmt.Fprintf(e.Out, "  %s %s/tcp\n", remnanodeMsg("remnanode_port_label"), port)

	image := e.dockerInspectField("remnanode", "{{.Config.Image}}")
	if image == "" {
		if data, err := os.ReadFile(remnanodeComposeFile); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				fields := strings.Fields(strings.TrimSpace(line))
				if len(fields) >= 2 && fields[0] == "image:" {
					image = fields[1]
					break
				}
			}
		}
	}
	if image == "" {
		image = remnanodeMsg("status_unknown")
	}
	fmt.Fprintf(e.Out, "  %s %s\n", remnanodeMsg("remnanode_image_label"), image)

	nodeVersion, xrayVersion := "", ""
	if state == "running" {
		nodeVersion = e.remnanodeReadComponentVersion()
		xrayVersion = e.remnanodeReadXrayVersion()
	}
	if nodeVersion == "" {
		nodeVersion = remnanodeMsg("status_unknown")
	}
	if xrayVersion == "" {
		xrayVersion = remnanodeMsg("status_unknown")
	}
	fmt.Fprintf(e.Out, "  %s %s\n", remnanodeMsg("remnanode_version_label"), nodeVersion)
	fmt.Fprintf(e.Out, "  %s %s\n", remnanodeMsg("remnanode_xray_version_label"), xrayVersion)
}

// remnanodeValidateCompose mirrors remnanode_validate_compose().
func (e *Env) remnanodeValidateCompose() error {
	if _, err := e.remnanodeComposeOutput("config", "--quiet"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_compose_invalid"))
		return err
	}
	return nil
}

// remnanodeStart mirrors remnanode_start().
func (e *Env) remnanodeStart() error {
	switch e.remnanodeServiceState() {
	case "missing":
		e.errorLine(remnanodeMsg("remnanode_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(remnanodeMsg("remnanode_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	case "running":
		e.infoLine(remnanodeMsg("remnanode_already_running"))
		return nil
	}
	if err := e.remnanodeValidateCompose(); err != nil {
		return err
	}
	if err := e.remnanodeCompose("up", "-d", "remnanode"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return err
	}
	if e.remnanodeServiceState() != "running" {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return fmt.Errorf("not running")
	}
	e.logLine(remnanodeMsg("remnanode_started"))
	return nil
}

// remnanodeStop mirrors remnanode_stop().
func (e *Env) remnanodeStop() error {
	switch e.remnanodeServiceState() {
	case "missing":
		e.errorLine(remnanodeMsg("remnanode_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(remnanodeMsg("remnanode_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	case "stopped":
		e.infoLine(remnanodeMsg("remnanode_already_stopped"))
		return nil
	}
	if err := e.remnanodeCompose("stop", "remnanode"); err != nil {
		return err
	}
	e.logLine(remnanodeMsg("remnanode_stopped"))
	return nil
}

// remnanodeRestart mirrors remnanode_restart().
func (e *Env) remnanodeRestart() error {
	switch e.remnanodeServiceState() {
	case "missing":
		e.errorLine(remnanodeMsg("remnanode_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(remnanodeMsg("remnanode_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	}
	if err := e.remnanodeValidateCompose(); err != nil {
		return err
	}
	if err := e.remnanodeCompose("up", "-d", "--force-recreate", "remnanode"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return err
	}
	if e.remnanodeServiceState() != "running" {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return fmt.Errorf("not running")
	}
	e.logLine(remnanodeMsg("remnanode_restarted"))
	return nil
}

// remnanodeLogs mirrors remnanode_logs().
func (e *Env) remnanodeLogs() error {
	if _, err := os.Stat(remnanodeComposeFile); err != nil {
		e.errorLine(remnanodeMsg("remnanode_not_installed"))
		return err
	}
	return e.remnanodeCompose("logs", "--tail", "100", "remnanode")
}

// remnanodeUpdate mirrors remnanode_update().
func (e *Env) remnanodeUpdate() error {
	switch e.remnanodeServiceState() {
	case "missing":
		e.errorLine(remnanodeMsg("remnanode_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(remnanodeMsg("remnanode_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	}
	if err := e.remnanodeValidateCompose(); err != nil {
		return err
	}
	if err := e.remnanodeCompose("pull", "remnanode"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_image_pull_failed"))
		return err
	}
	if err := e.remnanodeCompose("up", "-d", "remnanode"); err != nil {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return err
	}
	if e.remnanodeServiceState() != "running" {
		e.errorLine(remnanodeMsg("remnanode_start_failed"))
		return fmt.Errorf("not running")
	}
	e.logLine(remnanodeMsg("remnanode_updated"))
	return nil
}

// Remnanode dispatches a RemnaNode action: install|start|stop|restart|logs|status|update.
func (e *Env) Remnanode(action string) error {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "install":
		return e.remnanodeSetup()
	case "start":
		return e.remnanodeStart()
	case "stop":
		return e.remnanodeStop()
	case "restart":
		return e.remnanodeRestart()
	case "logs":
		return e.remnanodeLogs()
	case "status":
		e.remnanodePrintStatus()
		return nil
	case "update":
		return e.remnanodeUpdate()
	default:
		return fmt.Errorf("unknown remnanode action %q", action)
	}
}
