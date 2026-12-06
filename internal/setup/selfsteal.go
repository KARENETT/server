package setup

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/KARENETT/server/scripts/assets"
)

// selfstealMsg returns the Russian message for a translation key
// (translation/ru.sh, caddy_* and selfsteal_* keys).
func selfstealMsg(key string) string {
	switch key {
	case "opt_24":
		return "Настроить self-steal с помощью Caddy и Nginx"
	case "curl_not_found":
		return "curl не найден"
	case "caddy_raw_domain_prompt":
		return "Введите домен raw (например, raw.example.com):"
	case "caddy_xhttp_domain_prompt":
		return "Введите второй домен для XHTTP (например, xhttp.example.com):"
	case "caddy_domain_invalid":
		return "Некорректный домен. Введите полное доменное имя без схемы и порта."
	case "caddy_domains_must_differ":
		return "Домены raw и XHTTP должны отличаться."
	case "selfsteal_raw_domain_change_prompt":
		return "Введите новый домен RAW (Enter — оставить текущий)"
	case "selfsteal_xhttp_domain_change_prompt":
		return "Введите новый домен XHTTP (Enter — оставить текущий)"
	case "selfsteal_domain_panel_notice":
		return "После смены отдельно обновите соответствующие Host/SNI в профиле RemnaNode."
	case "caddy_docker_required":
		return "Для установки нужен Docker Compose v2 (пункт 14)."
	case "caddy_docker_daemon_required":
		return "Демон Docker не запущен или недоступен."
	case "caddy_validation_tools_required":
		return "Для проверки портов нужна команда ss из пакета iproute2."
	case "caddy_ufw_required":
		return "Для добавления правил портов self-steal необходим UFW."
	case "caddy_ufw_rules_failed":
		return "Не удалось добавить разрешающие правила UFW для TCP/80, TCP/443 и TCP/9443."
	case "caddy_ufw_rules_added":
		return "В UFW добавлены разрешающие правила для TCP/80, TCP/443 и TCP/9443."
	case "caddy_dns_notice":
		return "Оба домена должны указывать прямо на этот сервер без прокси; для ACME нужен доступный TCP/80."
	case "caddy_ports_notice":
		return "NGINX будет принимать TCP/443 и передавать raw в Xray на 127.0.0.1:10443, а XHTTP — на 127.0.0.1:10444; используется PROXY protocol."
	case "caddy_asset_missing":
		return "Не найден файл сайта self-steal."
	case "caddy_template_prompt":
		return "Выберите шаблон сайта self-steal:"
	case "caddy_template_veilstore":
		return "VEILSTORE — статическая витрина одежды."
	case "caddy_template_speedtest":
		return "SpeedtestFast.PRO — интерактивный тест скорости интернета."
	case "caddy_template_devboard":
		return "DevBoard — канбан-доска задач для команд разработки."
	case "caddy_template_timetrack":
		return "TickLine — трекер рабочего времени по проектам."
	case "caddy_template_cloudbox":
		return "CloudBox — файловый менеджер в стиле облачного хранилища."
	case "caddy_template_podcasts":
		return "StackCast — подкаст о разработке ПО."
	case "caddy_template_technews":
		return "Kernel Daily — лента IT-новостей."
	case "caddy_template_choice_prompt":
		return "Номер шаблона [1]:"
	case "caddy_template_invalid":
		return "Выберите вариант от 1 до 7."
	case "caddy_template_change_prompt":
		return "Заменить существующий шаблон сайта? Текущий index.html будет сохранён в резервную копию [y/N]"
	case "selfsteal_template_changed":
		return "Шаблон сайта self-steal обновлён."
	case "caddy_site_preserved":
		return "Найден существующий site/index.html; файл сохранён без изменений."
	case "caddy_compose_invalid":
		return "Docker Compose отклонил конфигурацию веб-стека."
	case "caddy_caddyfile_invalid":
		return "Caddy не прошёл проверку Caddyfile."
	case "caddy_nginx_config_invalid":
		return "NGINX не прошёл проверку nginx.conf."
	case "caddy_system_service_prompt":
		return "Системный Caddy занимает порты нового стека. Остановить и отключить его? [да/нет; по умолчанию — нет]:"
	case "caddy_container_conflicts":
		return "Контейнеры, публикующие TCP/80 или TCP/443:"
	case "caddy_container_conflict_prompt":
		return "Остановить перечисленные контейнеры для переключения на новый стек? [да/нет; по умолчанию — нет]:"
	case "caddy_conflict_stop_failed":
		return "Не удалось остановить конфликтующий контейнер; старые службы оставлены без изменений."
	case "caddy_container_name_conflict":
		return "Имя caddy или nginx уже занято сторонним контейнером. Переименуйте его и повторите запуск."
	case "caddy_service_stop_failed":
		return "Не удалось остановить системный Caddy; его состояние восстановлено."
	case "caddy_compose_start_failed":
		return "Не удалось запустить Caddy/NGINX Compose-стек."
	case "caddy_http_smoke_failed":
		return "Для одного из доменов не прошёл тест HTTP-редиректа."
	case "caddy_listener_check_failed":
		return "Caddy не слушает loopback-порт из Caddyfile или NGINX не слушает TCP/443."
	case "caddy_rollback_failed":
		return "Автоматический откат служб не удался; проверьте контейнеры вручную."
	case "caddy_started":
		return "Caddy и NGINX работают; проверены порты и HTTP-редиректы обоих доменов."
	case "caddy_backup_preserved":
		return "Резервная копия self-steal сохранена в:"
	case "caddy_stage_failed":
		return "Не удалось подготовить конфигурацию self-steal."
	case "caddy_backup_failed":
		return "Не удалось создать резервную копию конфигурации self-steal."
	case "caddy_config_write_failed":
		return "Не удалось записать конфигурацию self-steal."
	case "caddy_asset_install_failed":
		return "Не удалось установить файл сайта self-steal."
	case "selfsteal_state_label":
		return "Состояние self-steal:"
	case "selfsteal_state_missing":
		return "Не установлен"
	case "selfsteal_state_running":
		return "Работает"
	case "selfsteal_state_stopped":
		return "Остановлен"
	case "selfsteal_state_partial":
		return "Работает частично"
	case "selfsteal_state_unavailable":
		return "Docker недоступен"
	case "selfsteal_raw_domain_label":
		return "Домен RAW:"
	case "selfsteal_xhttp_domain_label":
		return "Домен XHTTP:"
	case "selfsteal_ports_label":
		return "Порты:"
	case "selfsteal_ports_value":
		return "NGINX 443/tcp и 9443/tcp; HTTP 80/tcp"
	case "selfsteal_domains_read_failed":
		return "Не удалось определить текущие домены из nginx.conf."
	case "selfsteal_domains_unchanged":
		return "Домены не изменены."
	case "selfsteal_domains_saved_stopped":
		return "Домены сохранены; изменения применятся после запуска self-steal."
	case "selfsteal_domains_changed":
		return "Домены self-steal обновлены."
	case "selfsteal_containers_label":
		return "Контейнеры Caddy / NGINX:"
	case "selfsteal_ssl_label":
		return "SSL:"
	case "selfsteal_ssl_unavailable":
		return "сертификат недоступен"
	case "selfsteal_ssl_invalid":
		return "некорректный сертификат"
	case "selfsteal_ssl_expired":
		return "истёк"
	case "selfsteal_ssl_expiring":
		return "скоро истечёт"
	case "selfsteal_ssl_valid":
		return "действителен"
	case "selfsteal_ssl_mismatch":
		return "домен не совпадает с сертификатом"
	case "selfsteal_days":
		return "дн."
	case "selfsteal_ssl_details_title":
		return "Сертификат для"
	case "selfsteal_ssl_subject_label":
		return "Владелец:"
	case "selfsteal_ssl_issuer_label":
		return "Издатель:"
	case "selfsteal_ssl_expiry_label":
		return "Истекает:"
	case "selfsteal_ssl_status_label":
		return "Состояние:"
	case "selfsteal_not_installed":
		return "Self-steal не установлен."
	case "selfsteal_already_running":
		return "Caddy и NGINX уже запущены."
	case "selfsteal_already_stopped":
		return "Caddy и NGINX уже остановлены."
	case "selfsteal_started":
		return "Caddy и NGINX запущены."
	case "selfsteal_stopped":
		return "Caddy и NGINX остановлены."
	case "selfsteal_restarted":
		return "Caddy и NGINX перезапущены."
	case "status_unknown":
		return "неизвестно"
	case "managed_config_manual_abort":
		return "Текущая конфигурация не изменена; устраните конфликт вручную и повторите настройку."
	}
	return key
}

const (
	selfstealCaddyDir  = selfstealWebDir + "/caddy"
	selfstealNginxDir  = selfstealWebDir + "/nginx"
	selfstealSiteDir   = selfstealWebDir + "/site"
	selfstealComposeFp = selfstealWebDir + "/docker-compose.yml"
	selfstealCaddyFp   = selfstealCaddyDir + "/Caddyfile"
	selfstealNginxFp   = selfstealNginxDir + "/nginx.conf"
)

// selfstealTemplateNames mirrors selfsteal_template_asset(): template number →
// embedded asset path.
func selfstealTemplateAsset(choice string) (string, bool) {
	switch choice {
	case "1":
		return "selfsteal/index.html", true
	case "2":
		return "selfsteal/speedtest/index.html", true
	case "3":
		return "selfsteal/devboard/index.html", true
	case "4":
		return "selfsteal/timetrack/index.html", true
	case "5":
		return "selfsteal/cloudbox/index.html", true
	case "6":
		return "selfsteal/podcasts/index.html", true
	case "7":
		return "selfsteal/technews/index.html", true
	default:
		return "", false
	}
}

// renderSelfstealCaddyfile mirrors render_selfsteal_caddyfile().
func renderSelfstealCaddyfile(rawDomain, xhttpDomain string) []byte {
	return []byte(`{
    http_port 80
    https_port 9444

    auto_https disable_redirects

    servers {
        protocols h1 h2
    }
}

http://` + rawDomain + `, http://` + xhttpDomain + ` {
    redir https://{host}{uri} 301
}

` + rawDomain + `, ` + xhttpDomain + ` {
    bind 127.0.0.1

    tls {
        protocols tls1.2 tls1.3

        issuer acme {
            disable_tlsalpn_challenge
        }
    }

    root * /srv
    file_server

    header -Server
    header Strict-Transport-Security "max-age=31536000"
}
`)
}

// renderSelfstealNginxConf mirrors render_selfsteal_nginx_conf().
func renderSelfstealNginxConf(rawDomain, xhttpDomain string) []byte {
	return []byte(`worker_processes auto;
pid /var/run/nginx.pid;

events {
    worker_connections 4096;
}

stream {
    map $ssl_preread_server_name $backend {
        ` + rawDomain + `   127.0.0.1:10443;
        ` + xhttpDomain + ` 127.0.0.1:10444;
        default       127.0.0.1:10443;
    }

    log_format tcp '$remote_addr:$remote_port -> $upstream_addr '
                   'sni="$ssl_preread_server_name" '
                   'sent=$bytes_sent recv=$bytes_received time=$session_time';

    access_log /dev/stdout tcp;
    error_log /dev/stderr warn;

    server {
        listen 0.0.0.0:443;
        listen 0.0.0.0:9443;

        ssl_preread on;
        proxy_pass $backend;
        proxy_protocol on;

        proxy_connect_timeout 5s;
        proxy_timeout 1h;
    }
}
`)
}

// renderSelfstealCompose mirrors render_selfsteal_compose().
func renderSelfstealCompose() []byte {
	return []byte(`name: remnanode-web

services:
  caddy:
    image: caddy:2-alpine
    container_name: caddy
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./caddy:/etc/caddy:ro
      - ./site:/srv:ro
      - caddy_data:/data
      - caddy_config:/config
    logging:
      options:
        max-size: "10m"
        max-file: "3"

  nginx:
    image: nginx:stable-alpine
    container_name: nginx
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
    logging:
      options:
        max-size: "10m"
        max-file: "3"

volumes:
  caddy_data:
  caddy_config:
`)
}

// selfstealPickTemplate mirrors selfsteal_pick_template(): prompts for a
// template number and returns the embedded asset content.
func (e *Env) selfstealPickTemplate() ([]byte, error) {
	e.infoLine(selfstealMsg("caddy_template_prompt"))
	fmt.Fprintf(e.Out, "  1) %s\n", selfstealMsg("caddy_template_veilstore"))
	fmt.Fprintf(e.Out, "  2) %s\n", selfstealMsg("caddy_template_speedtest"))
	fmt.Fprintf(e.Out, "  3) %s\n", selfstealMsg("caddy_template_devboard"))
	fmt.Fprintf(e.Out, "  4) %s\n", selfstealMsg("caddy_template_timetrack"))
	fmt.Fprintf(e.Out, "  5) %s\n", selfstealMsg("caddy_template_cloudbox"))
	fmt.Fprintf(e.Out, "  6) %s\n", selfstealMsg("caddy_template_podcasts"))
	fmt.Fprintf(e.Out, "  7) %s\n", selfstealMsg("caddy_template_technews"))
	for {
		choice, err := e.Prompt(selfstealMsg("caddy_template_choice_prompt"))
		if err != nil {
			return nil, err
		}
		choice = strings.TrimSpace(choice)
		if choice == "" {
			choice = "1"
		}
		path, ok := selfstealTemplateAsset(choice)
		if ok {
			data, readErr := assets.Selfsteal.ReadFile(path)
			if readErr != nil {
				e.errorLine(selfstealMsg("caddy_asset_missing"))
				return nil, readErr
			}
			return data, nil
		}
		e.warnLine(selfstealMsg("caddy_template_invalid"))
	}
}

// selfstealCompose runs docker compose inside the web directory, mirroring
// selfsteal_compose().
func (e *Env) selfstealCompose(args ...string) error {
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Dir = selfstealWebDir
	cmd.Stdout = e.Out
	cmd.Stderr = e.Err
	return cmd.Run()
}

// selfstealComposeOutput captures docker compose output inside the web dir.
func (e *Env) selfstealComposeOutput(args ...string) (string, error) {
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Dir = selfstealWebDir
	out, err := cmd.Output()
	return string(out), err
}

// selfstealServiceState mirrors selfsteal_service_state().
func (e *Env) selfstealServiceState() string {
	for _, path := range []string{selfstealComposeFp, selfstealCaddyFp, selfstealNginxFp} {
		if _, err := os.Stat(path); err != nil {
			return "missing"
		}
	}
	if !e.hasCommand("docker") || !e.dockerDaemonOK() {
		return "unavailable"
	}
	caddyState := e.dockerState("caddy")
	nginxState := e.dockerState("nginx")
	if caddyState == "running" && nginxState == "running" {
		return "running"
	}
	if caddyState == "" && nginxState == "" {
		return "stopped"
	}
	if caddyState == "running" || nginxState == "running" ||
		caddyState == "restarting" || nginxState == "restarting" {
		return "partial"
	}
	return "stopped"
}

// selfstealReadDomains mirrors selfsteal_read_domains(): parse the stream map
// in nginx.conf for the raw and XHTTP backend domains.
func selfstealReadDomains() (rawDomain, xhttpDomain string) {
	data, err := os.ReadFile(selfstealNginxFp)
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if fields[0] != "default" && fields[1] == "127.0.0.1:10443;" {
			rawDomain = fields[0]
		}
		if fields[0] != "default" && fields[1] == "127.0.0.1:10444;" {
			xhttpDomain = fields[0]
		}
	}
	return rawDomain, xhttpDomain
}

// selfstealHTTPSPort mirrors selfsteal_caddy_https_port().
func selfstealHTTPSPort() string {
	data, err := os.ReadFile(selfstealCaddyFp)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "https_port" {
			return fields[1]
		}
	}
	return ""
}

// selfstealPeerCertificate fetches the certificate the loopback stack serves
// for domain (replaces openssl s_client), within 1s.
func selfstealPeerCertificate(port, domain string) (cert *tls.Certificate, err error) {
	dialer := &net.Dialer{Timeout: 1 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", "127.0.0.1:"+port, &tls.Config{
		ServerName:         domain,
		InsecureSkipVerify: true,
	})
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	peer := conn.ConnectionState().PeerCertificates
	if len(peer) == 0 {
		return nil, fmt.Errorf("no certificate")
	}
	return &tls.Certificate{Certificate: [][]byte{peer[0].Raw}, Leaf: peer[0]}, nil
}

// selfstealCertificateStatus mirrors selfsteal_certificate_status().
func (e *Env) selfstealCertificateStatus(domain string) string {
	port := selfstealHTTPSPort()
	if !validTCPPort(port) {
		return selfstealMsg("selfsteal_ssl_unavailable")
	}
	peer, err := selfstealPeerCertificate(port, domain)
	if err != nil || peer == nil || peer.Leaf == nil {
		return selfstealMsg("selfsteal_ssl_unavailable")
	}
	leaf := peer.Leaf
	expiry := leaf.NotAfter
	daysLeft := int(time.Until(expiry).Hours() / 24)
	if time.Now().After(expiry) {
		overdue := int(time.Since(expiry).Hours()/24) + 1
		return fmt.Sprintf("%s %d %s", selfstealMsg("selfsteal_ssl_expired"), overdue, selfstealMsg("selfsteal_days"))
	}
	if leaf.VerifyHostname(domain) != nil {
		return selfstealMsg("selfsteal_ssl_mismatch")
	}
	if daysLeft <= 30 {
		return fmt.Sprintf("%s %d %s", selfstealMsg("selfsteal_ssl_expiring"), daysLeft, selfstealMsg("selfsteal_days"))
	}
	return fmt.Sprintf("%s %d %s", selfstealMsg("selfsteal_ssl_valid"), daysLeft, selfstealMsg("selfsteal_days"))
}

// selfstealContainerStateLabel mirrors selfsteal_container_state_label().
func selfstealContainerStateLabel(state string) string {
	switch state {
	case "running":
		return selfstealMsg("selfsteal_state_running")
	case "restarting":
		return "Перезапускается"
	case "created", "exited", "dead", "paused":
		return selfstealMsg("selfsteal_state_stopped")
	case "":
		return selfstealMsg("selfsteal_state_missing")
	default:
		return state
	}
}

// selfstealPrintStatus mirrors selfsteal_print_status().
func (e *Env) selfstealPrintStatus() {
	state := e.selfstealServiceState()
	fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_state_label"), selfstealMsg("selfsteal_state_"+state))
	if state == "missing" || state == "unavailable" {
		return
	}

	rawDomain, xhttpDomain := selfstealReadDomains()
	fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_raw_domain_label"), orUnknown(rawDomain))
	fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_xhttp_domain_label"), orUnknown(xhttpDomain))
	fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ports_label"), selfstealMsg("selfsteal_ports_value"))
	if port := selfstealHTTPSPort(); validTCPPort(port) {
		fmt.Fprintf(e.Out, "  Caddy: 127.0.0.1:%s\n", port)
	}

	caddyState := e.dockerState("caddy")
	nginxState := e.dockerState("nginx")
	if caddyState == "running" {
		domain := rawDomain
		if domain == "" {
			domain = "Caddy"
		}
		fmt.Fprintf(e.Out, "  %s %s: %s\n", selfstealMsg("selfsteal_ssl_label"), domain,
			e.selfstealCertificateStatus(orUnknown(rawDomain)))
		if xhttpDomain != "" && xhttpDomain != rawDomain {
			fmt.Fprintf(e.Out, "  %s %s: %s\n", selfstealMsg("selfsteal_ssl_label"), xhttpDomain,
				e.selfstealCertificateStatus(xhttpDomain))
		}
	} else {
		fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ssl_label"), selfstealMsg("selfsteal_ssl_unavailable"))
	}
	fmt.Fprintf(e.Out, "  %s %s / %s\n", selfstealMsg("selfsteal_containers_label"),
		selfstealContainerStateLabel(caddyState), selfstealContainerStateLabel(nginxState))
}

// orUnknown renders an empty value as the status_unknown message.
func orUnknown(value string) string {
	if value == "" {
		return selfstealMsg("status_unknown")
	}
	return value
}

// selfstealPrintCertificateDetails mirrors selfsteal_print_certificate_details().
func (e *Env) selfstealPrintCertificateDetails() error {
	if e.selfstealServiceState() == "missing" {
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	}
	rawDomain, xhttpDomain := selfstealReadDomains()
	port := selfstealHTTPSPort()
	for _, domain := range []string{rawDomain, xhttpDomain} {
		if domain == "" {
			continue
		}
		fmt.Fprintf(e.Out, "\n%s %s\n", selfstealMsg("selfsteal_ssl_details_title"), domain)
		peer, err := selfstealPeerCertificate(port, domain)
		if err != nil || peer == nil || peer.Leaf == nil {
			fmt.Fprintf(e.Out, "  %s\n", selfstealMsg("selfsteal_ssl_unavailable"))
			continue
		}
		leaf := peer.Leaf
		fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ssl_subject_label"), leaf.Subject.String())
		fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ssl_issuer_label"), leaf.Issuer.String())
		fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ssl_expiry_label"), leaf.NotAfter.Format("Jan 02 15:04:05 2006 MST"))
		daysLeft := int(time.Until(leaf.NotAfter).Hours() / 24)
		if time.Now().After(leaf.NotAfter) {
			overdue := int(time.Since(leaf.NotAfter).Hours()/24) + 1
			fmt.Fprintf(e.Out, "  %s %s %d %s\n", selfstealMsg("selfsteal_ssl_status_label"),
				selfstealMsg("selfsteal_ssl_expired"), overdue, selfstealMsg("selfsteal_days"))
		} else if leaf.VerifyHostname(domain) == nil {
			fmt.Fprintf(e.Out, "  %s %s %d %s\n", selfstealMsg("selfsteal_ssl_status_label"),
				selfstealMsg("selfsteal_ssl_valid"), daysLeft, selfstealMsg("selfsteal_days"))
		} else {
			fmt.Fprintf(e.Out, "  %s %s\n", selfstealMsg("selfsteal_ssl_status_label"),
				selfstealMsg("selfsteal_ssl_mismatch"))
		}
	}
	return nil
}

// selfstealValidateConfig mirrors selfsteal_validate_config().
func (e *Env) selfstealValidateConfig() error {
	if _, err := e.selfstealComposeOutput("config", "--quiet"); err != nil {
		e.errorLine(selfstealMsg("caddy_compose_invalid"))
		return err
	}
	if err := e.selfstealCompose("run", "--rm", "--no-deps", "--entrypoint", "caddy",
		"caddy", "validate", "--config", "/etc/caddy/Caddyfile"); err != nil {
		e.errorLine(selfstealMsg("caddy_caddyfile_invalid"))
		return err
	}
	if err := e.selfstealCompose("run", "--rm", "--no-deps",
		"nginx", "nginx", "-t", "-c", "/etc/nginx/nginx.conf"); err != nil {
		e.errorLine(selfstealMsg("caddy_nginx_config_invalid"))
		return err
	}
	return nil
}

// selfstealHTTPSmoke checks the port-80 redirect for one domain, mirroring the
// curl --noproxy smoke test.
func selfstealHTTPSmoke(domain string) bool {
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           (&net.Dialer{Timeout: 1 * time.Second}).DialContext,
			ResponseHeaderTimeout: 1 * time.Second,
		},
	}
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/", nil)
	if err != nil {
		return false
	}
	req.Host = domain
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusMovedPermanently
}

// selfstealVerifyRunning mirrors selfsteal_verify_running().
func (e *Env) selfstealVerifyRunning(domains ...string) error {
	port := selfstealHTTPSPort()
	if !validTCPPort(port) {
		e.errorLine(selfstealMsg("caddy_listener_check_failed"))
		return fmt.Errorf("invalid port")
	}
	if len(domains) == 0 {
		rawDomain, xhttpDomain := selfstealReadDomains()
		domains = []string{rawDomain, xhttpDomain}
	}
	failure := selfstealMsg("caddy_listener_check_failed")
	for range 10 {
		if !e.dockerRunning("caddy") || !e.dockerRunning("nginx") {
			failure = selfstealMsg("caddy_compose_start_failed")
		} else if !e.ssListener("src 127.0.0.1 and sport = :"+port) || !e.ssListener("sport = :443") {
			failure = selfstealMsg("caddy_listener_check_failed")
		} else {
			ok := true
			for _, domain := range domains {
				if domain == "" {
					continue
				}
				if !selfstealHTTPSmoke(domain) {
					ok = false
					failure = selfstealMsg("caddy_http_smoke_failed")
					break
				}
			}
			if ok {
				return nil
			}
		}
		time.Sleep(1 * time.Second)
	}
	e.errorLine(failure)
	return fmt.Errorf("self-steal not verified")
}

// selfstealRestorePreviousServices mirrors selfsteal_restore_previous_services().
func (e *Env) selfstealRestorePreviousServices(systemCaddyActive, systemCaddyEnabled bool, stoppedContainers ...string) {
	_ = e.selfstealCompose("stop", "caddy", "nginx")
	for _, container := range stoppedContainers {
		if err := e.Run("docker", "start", container); err != nil {
			e.warnLine(selfstealMsg("caddy_rollback_failed"))
		}
	}
	if systemCaddyEnabled {
		if _, err := e.Output("systemctl", "enable", "caddy"); err != nil {
			e.warnLine(selfstealMsg("caddy_rollback_failed"))
		}
	}
	if systemCaddyActive {
		if _, err := e.Output("systemctl", "start", "caddy"); err != nil {
			e.warnLine(selfstealMsg("caddy_rollback_failed"))
		}
	}
}

// selfstealRollbackSetupConfig mirrors selfsteal_rollback_setup_config().
func (e *Env) selfstealRollbackSetupConfig(stageDir string, targets ...string) error {
	if err := restoreManagedFiles(filepath.Join(stageDir, "backup"), targets...); err != nil {
		e.warnLine(selfstealMsg("caddy_rollback_failed"))
		e.infoLine(selfstealMsg("caddy_backup_preserved") + " " + filepath.Join(stageDir, "backup"))
		return err
	}
	return os.RemoveAll(stageDir)
}

// selfstealStageConfigs renders the three config candidates into stageDir and
// enforces managed-file safety, mirroring the staged setup flow.
func (e *Env) selfstealStageConfigs(stageDir string, rawDomain, xhttpDomain string) ([]string, error) {
	targets := []string{selfstealCaddyFp, selfstealNginxFp, selfstealComposeFp}
	names := []string{"Caddyfile", "nginx.conf", "docker-compose.yml"}
	files := [][]byte{
		renderSelfstealCaddyfile(rawDomain, xhttpDomain),
		renderSelfstealNginxConf(rawDomain, xhttpDomain),
		renderSelfstealCompose(),
	}
	for i, name := range names {
		if err := writeFileAtomic(filepath.Join(stageDir, name), 0o644, files[i]); err != nil {
			return nil, err
		}
	}
	for i, target := range targets {
		safe, err := managedFileIsSafe(target, files[i])
		if err != nil {
			return nil, err
		}
		if !safe {
			_ = e.managedFileSaveCandidate(target, files[i], 0o644)
			e.errorLine(selfstealMsg("managed_config_manual_abort"))
			return nil, fmt.Errorf("managed config conflict")
		}
	}
	return targets, nil
}

// selfstealSetup implements setup_caddy_selfsteal().
func (e *Env) selfstealSetup() error {
	e.logLine("==========================================")
	e.logLine(selfstealMsg("opt_24"))
	e.logLine("==========================================")

	if !e.dockerComposeV2OK() {
		e.errorLine(selfstealMsg("caddy_docker_required"))
		return fmt.Errorf("docker compose required")
	}
	if !e.dockerDaemonOK() {
		e.errorLine(selfstealMsg("caddy_docker_daemon_required"))
		return fmt.Errorf("docker daemon required")
	}
	if !e.hasCommand("ss") {
		e.errorLine(selfstealMsg("caddy_validation_tools_required"))
		return fmt.Errorf("ss required")
	}
	if !e.hasCommand("ufw") {
		e.errorLine(selfstealMsg("caddy_ufw_required"))
		return fmt.Errorf("ufw required")
	}

	e.infoLine(selfstealMsg("caddy_dns_notice"))
	e.infoLine(selfstealMsg("caddy_ports_notice"))

	rawDomain, err := e.promptDomain(selfstealMsg("caddy_raw_domain_prompt"), "")
	if err != nil {
		return err
	}
	var xhttpDomain string
	for {
		xhttpDomain, err = e.promptDomain(selfstealMsg("caddy_xhttp_domain_prompt"), "")
		if err != nil {
			return err
		}
		if rawDomain == xhttpDomain {
			e.warnLine(selfstealMsg("caddy_domains_must_differ"))
			continue
		}
		break
	}

	var asset []byte
	if _, statErr := os.Stat(selfstealSiteDir + "/index.html"); os.IsNotExist(statErr) {
		asset, err = e.selfstealPickTemplate()
		if err != nil {
			return err
		}
	} else {
		e.infoLine(selfstealMsg("caddy_site_preserved"))
		if e.Confirm(selfstealMsg("caddy_template_change_prompt"), false) {
			asset, err = e.selfstealPickTemplate()
			if err != nil {
				return err
			}
		}
	}

	if err := installDirs(selfstealCaddyDir, selfstealNginxDir, selfstealSiteDir); err != nil {
		e.errorLine(selfstealMsg("caddy_stage_failed"))
		return err
	}
	stageDir, err := os.MkdirTemp(selfstealWebDir, ".setup.XXXXXX")
	if err != nil {
		e.errorLine(selfstealMsg("caddy_stage_failed"))
		return err
	}

	rollback := func() {
		_ = e.selfstealRollbackSetupConfig(stageDir, selfstealCaddyFp, selfstealNginxFp, selfstealComposeFp)
	}

	targets, err := e.selfstealStageConfigs(stageDir, rawDomain, xhttpDomain)
	if err != nil {
		os.RemoveAll(stageDir)
		return err
	}
	if err := snapshotManagedFiles(filepath.Join(stageDir, "backup"), targets...); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(selfstealMsg("caddy_backup_failed"))
		return err
	}

	names := []string{"Caddyfile", "nginx.conf", "docker-compose.yml"}
	for i, target := range targets {
		candidate, readErr := os.ReadFile(filepath.Join(stageDir, names[i]))
		if readErr != nil {
			rollback()
			e.errorLine(selfstealMsg("caddy_config_write_failed"))
			return readErr
		}
		if err := managedFileCommit(target, 0o644, candidate); err != nil {
			rollback()
			e.errorLine(selfstealMsg("caddy_config_write_failed"))
			return err
		}
	}

	if asset != nil {
		if err := writeFileAtomic(selfstealSiteDir+"/index.html", 0o644, asset); err != nil {
			rollback()
			e.errorLine(selfstealMsg("caddy_asset_install_failed"))
			return err
		}
	}

	if err := e.selfstealValidateConfig(); err != nil {
		rollback()
		return err
	}

	conflictingContainers, err := e.selfstealConflictingContainers()
	if err != nil {
		rollback()
		e.errorLine(selfstealMsg("caddy_container_name_conflict"))
		return err
	}
	if len(conflictingContainers) > 0 {
		e.infoLine(selfstealMsg("caddy_container_conflicts") + " " + strings.Join(conflictingContainers, " "))
		if !e.Confirm(selfstealMsg("caddy_container_conflict_prompt"), false) {
			rollback()
			return nil
		}
	}

	for _, rule := range [][]string{
		{"80/tcp", "self-steal: HTTP/ACME"},
		{"443/tcp", "self-steal: NGINX"},
		{"9443/tcp", "self-steal: NGINX"},
	} {
		if err := e.Run("ufw", "allow", rule[0], "comment", rule[1]); err != nil {
			rollback()
			e.errorLine(selfstealMsg("caddy_ufw_rules_failed"))
			return err
		}
	}
	e.infoLine(selfstealMsg("caddy_ufw_rules_added"))

	var systemCaddyActive, systemCaddyEnabled bool
	if e.hasCommand("systemctl") {
		if _, err := e.Output("systemctl", "is-active", "--quiet", "caddy"); err == nil {
			systemCaddyActive = true
		}
		if _, err := e.Output("systemctl", "is-enabled", "--quiet", "caddy"); err == nil {
			systemCaddyEnabled = true
		}
		if systemCaddyActive || systemCaddyEnabled {
			if !e.Confirm(selfstealMsg("caddy_system_service_prompt"), false) {
				rollback()
				return nil
			}
			if systemCaddyActive {
				if err := e.Run("systemctl", "stop", "caddy"); err != nil {
					_, _ = e.Output("systemctl", "start", "caddy")
					rollback()
					e.errorLine(selfstealMsg("caddy_service_stop_failed"))
					return err
				}
			}
			if systemCaddyEnabled {
				if err := e.Run("systemctl", "disable", "caddy"); err != nil {
					if systemCaddyActive {
						_, _ = e.Output("systemctl", "start", "caddy")
					}
					rollback()
					e.errorLine(selfstealMsg("caddy_service_stop_failed"))
					return err
				}
			}
		}
	}

	var stoppedContainers []string
	for _, container := range conflictingContainers {
		if !e.dockerRunning(container) {
			continue
		}
		if err := e.Run("docker", "stop", container); err != nil {
			e.selfstealRestorePreviousServices(systemCaddyActive, systemCaddyEnabled, stoppedContainers...)
			rollback()
			e.errorLine(selfstealMsg("caddy_conflict_stop_failed"))
			return err
		}
		stoppedContainers = append(stoppedContainers, container)
	}

	if err := e.selfstealCompose("up", "-d"); err != nil {
		e.selfstealRestorePreviousServices(systemCaddyActive, systemCaddyEnabled, stoppedContainers...)
		rollback()
		e.errorLine(selfstealMsg("caddy_compose_start_failed"))
		return err
	}

	if err := e.selfstealVerifyRunning(rawDomain, xhttpDomain); err != nil {
		e.selfstealRestorePreviousServices(systemCaddyActive, systemCaddyEnabled, stoppedContainers...)
		rollback()
		return err
	}

	e.logLine(selfstealMsg("caddy_started"))
	os.RemoveAll(stageDir)
	return nil
}

// selfstealConflictingContainers mirrors the docker ps -a scan: it fails on a
// foreign container named caddy/nginx and collects containers publishing
// TCP/80 or TCP/443.
func (e *Env) selfstealConflictingContainers() ([]string, error) {
	out, err := e.Output("docker", "ps", "-a", "--format", "{{.Names}}|{{.Ports}}")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	var conflicts []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, ports, _ := strings.Cut(line, "|")
		if name == "" {
			continue
		}
		if e.dockerProject(name) == "remnanode-web" {
			continue
		}
		if name == "caddy" || name == "nginx" {
			return nil, fmt.Errorf("container name conflict: %s", name)
		}
		if strings.Contains(ports, ":80->") || strings.Contains(ports, ":443->") {
			if _, dup := seen[name]; !dup {
				seen[name] = struct{}{}
				conflicts = append(conflicts, name)
			}
		}
	}
	return conflicts, nil
}

// selfstealChangeDomains mirrors selfsteal_change_domains().
func (e *Env) selfstealChangeDomains() error {
	state := e.selfstealServiceState()
	switch state {
	case "missing":
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(selfstealMsg("caddy_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	}

	oldRawDomain, oldXhttpDomain := selfstealReadDomains()
	if oldRawDomain == "" || oldXhttpDomain == "" {
		e.errorLine(selfstealMsg("selfsteal_domains_read_failed"))
		return fmt.Errorf("domains unreadable")
	}

	e.infoLine(selfstealMsg("caddy_dns_notice"))
	e.infoLine(selfstealMsg("selfsteal_domain_panel_notice"))

	rawDomain, err := e.promptDomain(
		fmt.Sprintf("%s [%s]:", selfstealMsg("selfsteal_raw_domain_change_prompt"), oldRawDomain), oldRawDomain)
	if err != nil {
		return err
	}
	var xhttpDomain string
	for {
		xhttpDomain, err = e.promptDomain(
			fmt.Sprintf("%s [%s]:", selfstealMsg("selfsteal_xhttp_domain_change_prompt"), oldXhttpDomain), oldXhttpDomain)
		if err != nil {
			return err
		}
		if rawDomain == xhttpDomain {
			e.warnLine(selfstealMsg("caddy_domains_must_differ"))
			continue
		}
		break
	}

	if rawDomain == oldRawDomain && xhttpDomain == oldXhttpDomain {
		e.infoLine(selfstealMsg("selfsteal_domains_unchanged"))
		return nil
	}

	stageDir, err := os.MkdirTemp(selfstealWebDir, ".domains.XXXXXX")
	if err != nil {
		e.errorLine(selfstealMsg("caddy_stage_failed"))
		return err
	}
	targets := []string{selfstealCaddyFp, selfstealNginxFp}
	names := []string{"Caddyfile", "nginx.conf"}
	files := [][]byte{
		renderSelfstealCaddyfile(rawDomain, xhttpDomain),
		renderSelfstealNginxConf(rawDomain, xhttpDomain),
	}
	for i, name := range names {
		if err := writeFileAtomic(filepath.Join(stageDir, name), 0o644, files[i]); err != nil {
			os.RemoveAll(stageDir)
			e.errorLine(selfstealMsg("caddy_stage_failed"))
			return err
		}
	}
	for i, target := range targets {
		safe, err := managedFileIsSafe(target, files[i])
		if err != nil {
			os.RemoveAll(stageDir)
			return err
		}
		if !safe {
			_ = e.managedFileSaveCandidate(target, files[i], 0o644)
			os.RemoveAll(stageDir)
			e.errorLine(selfstealMsg("managed_config_manual_abort"))
			return fmt.Errorf("managed config conflict")
		}
	}
	if err := snapshotManagedFiles(filepath.Join(stageDir, "backup"), targets...); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(selfstealMsg("caddy_backup_failed"))
		return err
	}
	for i, target := range targets {
		if err := managedFileCommit(target, 0o644, files[i]); err != nil {
			_ = e.selfstealRollbackSetupConfig(stageDir, targets...)
			e.errorLine(selfstealMsg("caddy_config_write_failed"))
			return err
		}
	}

	if state == "stopped" {
		if err := e.selfstealValidateConfig(); err != nil {
			_ = e.selfstealRollbackSetupConfig(stageDir, targets...)
			return err
		}
	} else if err := e.selfstealRestart(); err != nil {
		if err := e.selfstealRollbackSetupConfig(stageDir, targets...); err == nil {
			if restartErr := e.selfstealRestart(); restartErr != nil {
				e.warnLine(selfstealMsg("caddy_rollback_failed"))
			}
		}
		return fmt.Errorf("restart after domain change failed")
	}

	os.RemoveAll(stageDir)
	if state == "stopped" {
		e.infoLine(selfstealMsg("selfsteal_domains_saved_stopped"))
	} else {
		e.logLine(selfstealMsg("selfsteal_domains_changed"))
	}
	return nil
}

// selfstealChangeTemplate mirrors selfsteal_change_template().
func (e *Env) selfstealChangeTemplate() error {
	siteIndex := selfstealSiteDir + "/index.html"
	if _, err := os.Stat(siteIndex); err != nil {
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	}

	asset, err := e.selfstealPickTemplate()
	if err != nil {
		return nil
	}
	stageDir, err := os.MkdirTemp(selfstealWebDir, ".template.XXXXXX")
	if err != nil {
		e.errorLine(selfstealMsg("caddy_stage_failed"))
		return err
	}
	if err := writeFileAtomic(filepath.Join(stageDir, "index.html"), 0o644, asset); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(selfstealMsg("caddy_asset_install_failed"))
		return err
	}
	if err := snapshotManagedFiles(filepath.Join(stageDir, "backup"), siteIndex); err != nil {
		os.RemoveAll(stageDir)
		e.errorLine(selfstealMsg("caddy_backup_failed"))
		return err
	}
	if err := managedFileCommit(siteIndex, 0o644, asset); err != nil {
		_ = e.selfstealRollbackSetupConfig(stageDir, siteIndex)
		e.errorLine(selfstealMsg("caddy_asset_install_failed"))
		return err
	}

	os.RemoveAll(stageDir)
	e.logLine(selfstealMsg("selfsteal_template_changed"))
	return nil
}

// promptDomain prompts until a valid self-steal domain is entered; empty
// fallback is used for the change-domains flow.
func (e *Env) promptDomain(label, fallback string) (string, error) {
	for {
		input, err := e.Prompt(label)
		if err != nil {
			return "", err
		}
		input = strings.ToLower(strings.TrimSpace(input))
		if input == "" && fallback != "" {
			return fallback, nil
		}
		if validSelfstealDomain(input) {
			return input, nil
		}
		e.warnLine(selfstealMsg("caddy_domain_invalid"))
	}
}

// selfstealStart mirrors selfsteal_start().
func (e *Env) selfstealStart() error {
	switch e.selfstealServiceState() {
	case "missing":
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(selfstealMsg("caddy_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	case "running":
		e.infoLine(selfstealMsg("selfsteal_already_running"))
		return nil
	}
	if err := e.selfstealValidateConfig(); err != nil {
		return err
	}
	if err := e.selfstealCompose("up", "-d"); err != nil {
		e.errorLine(selfstealMsg("caddy_compose_start_failed"))
		return err
	}
	if err := e.selfstealVerifyRunning(); err != nil {
		return err
	}
	e.logLine(selfstealMsg("selfsteal_started"))
	return nil
}

// selfstealStop mirrors selfsteal_stop().
func (e *Env) selfstealStop() error {
	switch e.selfstealServiceState() {
	case "missing":
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(selfstealMsg("caddy_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	case "stopped":
		e.infoLine(selfstealMsg("selfsteal_already_stopped"))
		return nil
	}
	if err := e.selfstealCompose("stop", "caddy", "nginx"); err != nil {
		return err
	}
	e.logLine(selfstealMsg("selfsteal_stopped"))
	return nil
}

// selfstealRestart mirrors selfsteal_restart().
func (e *Env) selfstealRestart() error {
	switch e.selfstealServiceState() {
	case "missing":
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return fmt.Errorf("not installed")
	case "unavailable":
		e.errorLine(selfstealMsg("caddy_docker_daemon_required"))
		return fmt.Errorf("docker unavailable")
	}
	if err := e.selfstealValidateConfig(); err != nil {
		return err
	}
	if err := e.selfstealCompose("up", "-d", "--force-recreate"); err != nil {
		e.errorLine(selfstealMsg("caddy_compose_start_failed"))
		return err
	}
	if err := e.selfstealVerifyRunning(); err != nil {
		return err
	}
	e.logLine(selfstealMsg("selfsteal_restarted"))
	return nil
}

// selfstealLogs mirrors selfsteal_logs().
func (e *Env) selfstealLogs() error {
	if _, err := os.Stat(selfstealComposeFp); err != nil {
		e.errorLine(selfstealMsg("selfsteal_not_installed"))
		return err
	}
	return e.selfstealCompose("logs", "--tail", "100", "caddy", "nginx")
}

// Selfsteal dispatches a self-steal action:
// install|start|stop|restart|logs|status|validate|cert|domains|template.
func (e *Env) Selfsteal(action string) error {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "install":
		return e.selfstealSetup()
	case "start":
		return e.selfstealStart()
	case "stop":
		return e.selfstealStop()
	case "restart":
		return e.selfstealRestart()
	case "logs":
		return e.selfstealLogs()
	case "status":
		e.selfstealPrintStatus()
		return nil
	case "validate":
		return e.selfstealValidateConfig()
	case "cert":
		return e.selfstealPrintCertificateDetails()
	case "domains":
		return e.selfstealChangeDomains()
	case "template":
		return e.selfstealChangeTemplate()
	default:
		return fmt.Errorf("unknown selfsteal action %q", action)
	}
}
