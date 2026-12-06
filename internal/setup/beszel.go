package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	beszelDir            = "/opt/beszel"
	beszelDefaultHub     = "http://localhost:8090"
	beszelAgentPort      = "45876"
	beszelLegacyListener = "      DISABLE_SSH: \"true\"\n"
	beszelListener       = "      LISTEN: \"" + beszelAgentPort + "\"\n"
	beszelComposeBase    = `name: beszel
services:
  beszel-agent:
    image: henrygd/beszel-agent:latest
    container_name: beszel-agent
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./beszel_agent_data:/var/lib/beszel-agent
      - /var/run/docker.sock:/var/run/docker.sock:ro
    environment:
`
)

var beszelHubPattern = regexp.MustCompile(`^https?://[^/\s]+[^\s]*$`)

func beszelComposeTemplate(hubURL, key, token string) string {
	return beszelComposeBase + beszelListener + `      HUB_URL: ` + composeSingleQuote(hubURL) + `
      KEY: ` + composeSingleQuote(key) + `
      TOKEN: ` + composeSingleQuote(token) + `
`
}

func (e *Env) Beszel() error {
	return e.installBeszel(beszelDir)
}

func (e *Env) installBeszel(dir string) error {
	if !e.dockerComposeV2OK() || !e.dockerDaemonOK() {
		return fmt.Errorf("для Beszel Agent нужны запущенный Docker и Docker Compose")
	}

	path := filepath.Join(dir, "docker-compose.yml")
	old, err := os.ReadFile(path)
	var candidate string
	switch {
	case os.IsNotExist(err):
		hub, err := e.Prompt("URL Beszel Hub [" + beszelDefaultHub + "]:")
		if err != nil {
			return err
		}
		hub = strings.TrimSpace(hub)
		if hub == "" {
			hub = beszelDefaultHub
		}
		key, err := e.Prompt("Публичный ключ KEY из Beszel Hub:")
		if err != nil {
			return err
		}
		token, err := e.Secret("TOKEN из Beszel Hub (ввод скрыт):")
		if err != nil {
			return err
		}
		key, token = strings.TrimSpace(key), strings.TrimSpace(token)
		if !beszelHubPattern.MatchString(hub) || key == "" || token == "" {
			return fmt.Errorf("укажите URL с http:// или https://, публичный ключ и токен")
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		candidate = beszelComposeTemplate(hub, key, token)
	case err != nil:
		return err
	default:
		if settings, ok := strings.CutPrefix(string(old), beszelComposeBase+beszelLegacyListener); ok {
			candidate = beszelComposeBase + beszelListener + settings
		}
	}

	if candidate != "" {
		if err := e.saveBeszelCompose(path, candidate); err != nil {
			return err
		}
	}

	for {
		ip, err := e.Prompt("IP-адрес Beszel Hub для входящего подключения к агенту (TCP/" + beszelAgentPort + "):")
		if err != nil {
			return err
		}
		ip = strings.TrimSpace(ip)
		if !validIPAddress(ip) {
			e.warnLine("Введите один IPv4 или IPv6 адрес, без порта и префикса сети.")
			continue
		}
		if err := e.Run("ufw", "allow", "from", ip, "to", "any", "port", beszelAgentPort, "proto", "tcp"); err != nil {
			return fmt.Errorf("не удалось добавить правило UFW для Beszel: %w", err)
		}
		break
	}

	if err := e.Run("docker", "compose", "-f", path, "up", "-d", "--wait"); err != nil {
		return err
	}
	e.infoLine("Контейнер Beszel Agent запущен. Проверьте подключение в Beszel Hub.")
	return nil
}

func (e *Env) saveBeszelCompose(path, candidate string) error {
	staged, err := os.CreateTemp(filepath.Dir(path), ".beszel-compose-*")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	_, writeErr := staged.WriteString(candidate)
	closeErr := staged.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := e.Run("docker", "compose", "-f", staged.Name(), "config", "--quiet"); err != nil {
		return err
	}
	return os.Rename(staged.Name(), path)
}
