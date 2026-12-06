package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/KARENETT/server/internal/setup"
	"github.com/KARENETT/server/internal/ui"
)

var version = "1.4.4-dev"

func main() {
	e := &setup.Env{In: bufio.NewReader(os.Stdin), Input: os.Stdin, Out: os.Stdout, Err: os.Stderr, Home: os.Getenv("HOME")}
	if len(os.Args) == 1 && os.Geteuid() == 0 && os.Getenv("SETUP_CLI_VERSION") == "" {
		if executable, err := os.Executable(); err == nil && executable == binaryPath {
			autoUpdate(e, func() (string, error) { return latestRelease(startupHTTP) }, installTag, restartSetupCLI)
		}
	}
	if err := dispatch(e, os.Args[1:]); err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(e.Err, "Ошибка:", err)
		os.Exit(1)
	}
}

func dispatch(e *setup.Env, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "version", "-v", "--version":
			if len(args) != 1 {
				return errors.New("лишние аргументы")
			}
			fmt.Fprintln(e.Out, "setup-cli", version)
			return nil
		case "help", "-h", "--help":
			printHelp(e.Out)
			return nil
		}
	}
	if os.Geteuid() != 0 {
		return errors.New("требуются права суперпользователя: sudo setup-cli")
	}
	if len(args) == 0 {
		return mainMenu(e)
	}
	if len(args) > 2 {
		return errors.New("лишние аргументы")
	}
	var action string
	if len(args) == 2 {
		action = args[1]
	}
	switch args[0] {
	case "remnanode", "selfsteal":
		if action == "help" || action == "--help" || action == "-h" {
			printHelp(e.Out)
			return nil
		}
		if action == "" {
			return serviceMenu(e, args[0])
		}
		if action == "configure" || action == "setup" {
			action = "install"
		}
		if args[0] == "remnanode" {
			return e.Remnanode(action)
		}
		if action == "certificate" {
			action = "cert"
		}
		return e.Selfsteal(action)
	case "firewall":
		if action == "status" {
			return e.System("firewall-status")
		}
	case "check-updates", "update", "self-update":
		if action == "" {
			return update(e, args[0] != "check-updates")
		}
	}
	return fmt.Errorf("неизвестная команда: %s", strings.Join(args, " "))
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, `setup-cli — настройка сервера

  sudo setup-cli
  sudo setup-cli remnanode [install|status|start|stop|restart|logs|update]
  sudo setup-cli selfsteal [install|status|start|stop|restart|logs|validate|cert|template]
  sudo setup-cli firewall status
  sudo setup-cli [check-updates|update]
  setup-cli --version`)
}

type option struct {
	id, label, group, action string
}

func pick(e *setup.Env, title, subtitle string, choices []option) (option, error) {
	items := make([]ui.Item, 0, len(choices))
	for _, c := range choices {
		items = append(items, ui.Item{ID: c.id, Label: c.label, Group: c.group})
	}
	for {
		id, err := ui.Pick(e.In, e.Out, title, subtitle, items)
		if errors.Is(err, ui.ErrCanceled) {
			id, err = "0", nil
		}
		if err != nil {
			return option{}, err
		}
		for _, c := range choices {
			if c.id == id {
				return c, nil
			}
		}
		fmt.Fprintln(e.Err, "Нет такого пункта")
	}
}

func showStep(e *setup.Env, label string, run func() error) error {
	if err := ui.Step(e.Out, label, run); err != nil {
		if errors.Is(err, io.EOF) {
			return err
		}
		fmt.Fprintln(e.Err, "Ошибка:", err)
	}
	_, err := e.Prompt("Enter — вернуться в меню")
	return err
}

func mainMenu(e *setup.Env) error {
	host := hostCard()
	choices := []option{
		{"1", "Настройки сервера", "Управление", ""}, {"2", "RemnaNode", "Управление", ""}, {"3", "Self-steal", "Управление", ""},
		{"4", "Полная настройка сервера", "Быстрый старт", ""}, {"5", "Выборочная установка", "Быстрый старт", ""}, {"6", "Обновить установщик", "Быстрый старт", ""},
		{"7", "Установить Beszel Agent", "Мониторинг", ""}, {"0", "Выход", "", ""},
	}
	for {
		rows := make([][2]string, 0, 4)
		for _, name := range []string{"remnanode", "caddy", "nginx", "beszel-agent"} {
			state, err := e.Output("docker", "inspect", "--format", "{{.State.Status}}", name)
			state = strings.TrimSpace(state)
			if err != nil {
				state = "○ нет данных"
			} else if state == "running" {
				state = "● работает"
			} else if state == "exited" {
				state = "○ остановлен"
			} else if state == "restarting" {
				state = "↻ перезапускается"
			}
			rows = append(rows, [2]string{name, state})
		}
		ui.Status(e.Out, "◆ Сервер", host)
		ui.Status(e.Out, "◆ Сервисы", rows)
		c, err := pick(e, "setup-cli · "+version, "Главное меню", choices)
		if err != nil {
			return err
		}
		switch c.id {
		case "0":
			return nil
		case "1":
			err = serverMenu(e)
		case "2":
			err = serviceMenu(e, "remnanode")
		case "3":
			err = serviceMenu(e, "selfsteal")
		case "4":
			err = showStep(e, c.label, func() error { return installAll(e, runAction) })
		case "5":
			err = showStep(e, c.label, func() error { return selective(e) })
		case "6":
			err = showStep(e, c.label, func() error { return update(e, true) })
		case "7":
			err = showStep(e, c.label, e.Beszel)
		}
		if err != nil {
			return err
		}
	}
}

var serverOptions = []option{
	{"1", "Добавить пользователя", "Система", "system:user"}, {"2", "Обновить Ubuntu", "Система", "system:update"}, {"3", "Базовые пакеты", "Система", "system:packages"}, {"4", "Swap", "Система", "system:swap"}, {"5", "Лимиты ресурсов", "Система", "system:ulimits"},
	{"6", "Настроить SSH", "Безопасность", "system:ssh"}, {"7", "UFW и Fail2Ban", "Безопасность", "system:firewall"}, {"8", "TrafficGuard", "Безопасность", "tools:trafficguard"}, {"9", "DS-Guard", "Безопасность", "tools:ds-guard"},
	{"10", "Zsh", "Разработка", "tools:zsh"}, {"11", "Node.js, Bun и PM2", "Разработка", "tools:nodejs"}, {"12", "uv", "Разработка", "tools:uv"}, {"13", "Docker", "Разработка", "tools:docker"},
	{"14", "Ядро XanMod", "Производительность", "tools:xanmod"}, {"15", "Настройки sysctl", "Производительность", "system:sysctl"}, {"16", "WARP Native", "Прочее", "tools:warp"}, {"17", "Psiphon", "Прочее", "tools:psiphon"},
	{"18", "Проверить обновления установщика", "Прочее", "check"}, {"19", "Обновить установщик", "Прочее", "update"}, {"20", "Удалить установщик", "Прочее", "uninstall"}, {"0", "Назад", "", ""},
}

func serverMenu(e *setup.Env) error {
	for {
		c, err := pick(e, "Настройки сервера", "", serverOptions)
		if err != nil || c.id == "0" {
			return err
		}
		if err := showStep(e, c.label, func() error { return runAction(e, c.action) }); err != nil {
			return err
		}
	}
}

func serviceMenu(e *setup.Env, name string) error {
	run := e.Remnanode
	title := "RemnaNode"
	if name == "selfsteal" {
		run, title = e.Selfsteal, "Self-steal"
	}
	options := []option{{"1", "Установить", "Настройка", "install"}, {"2", "Запустить", "Управление", "start"}, {"3", "Остановить", "Управление", "stop"}, {"4", "Перезапустить", "Управление", "restart"}, {"5", "Статус", "Диагностика", "status"}, {"6", "Логи", "Диагностика", "logs"}}
	if name == "selfsteal" {
		options = append(options, option{"7", "Проверить конфигурацию", "Диагностика", "validate"}, option{"8", "Сертификаты", "Диагностика", "cert"}, option{"9", "Изменить домены", "Настройка", "domains"}, option{"10", "Изменить шаблон сайта", "Настройка", "template"})
	} else {
		options = append(options, option{"7", "Обновить контейнер", "Управление", "update"})
	}
	options = append(options, option{"0", "Назад", "", ""})
	for {
		c, err := pick(e, title, "", options)
		if err != nil || c.id == "0" {
			return err
		}
		if err := showStep(e, c.label, func() error { return run(c.action) }); err != nil {
			return err
		}
	}
}

func runAction(e *setup.Env, action string) error {
	kind, name, _ := strings.Cut(action, ":")
	switch kind {
	case "system":
		if !e.Bulk {
			switch name {
			case "swap", "ulimits", "firewall", "sysctl":
				return e.SystemToggle(name)
			}
		}
		return e.System(name)
	case "tools":
		return e.Tools(name)
	case "beszel":
		return e.Beszel()
	case "check", "update":
		return update(e, kind == "update")
	case "uninstall":
		if !e.Confirm("Удалить setup-cli? Сервисы останутся без изменений.", false) {
			return nil
		}
		word, err := e.Prompt("Введите DELETE для подтверждения:")
		if err != nil || word != "DELETE" {
			return err
		}
		if err := os.Remove(binaryPath); err != nil {
			return err
		}
		os.Exit(0)
	}
	return fmt.Errorf("неизвестное действие: %s", action)
}

func installAll(e *setup.Env, run func(*setup.Env, string) error) error {
	for {
		s, err := e.Prompt("Порт SSH [33556]:")
		if err != nil {
			return err
		}
		if s == "" {
			s = "33556"
		}
		p, err := strconv.Atoi(s)
		if err == nil && p >= 1024 && p <= 65535 {
			e.SSHPort = p
			break
		}
		fmt.Fprintln(e.Err, "Введите порт от 1024 до 65535")
	}
	e.Bulk = true
	defer func() { e.Bulk = false; e.SSHPort = 0 }()
	order := []int{1, 13, 3, 4, 2, 5, 6, 7, 8, 9, 10, 11, 12, 14, 16}
	for _, i := range order {
		c := serverOptions[i]
		switch c.action {
		case "tools:xanmod", "tools:trafficguard", "tools:ds-guard":
			if !confirmOptionalInstall(e, c.label) {
				continue
			}
		}
		if err := ui.Step(e.Out, c.label, func() error { return run(e, c.action) }); err != nil {
			return err
		}
	}
	for _, dir := range []string{"projects", "scripts", "downloads", "backup"} {
		if err := os.MkdirAll(e.Home+"/"+dir, 0755); err != nil {
			return err
		}
	}
	if confirmOptionalInstall(e, "Beszel Agent") {
		if err := run(e, "beszel"); err != nil {
			return err
		}
	}
	fmt.Fprintln(e.Out, "Настройка завершена. Проверьте доступ по SSH перед ручной перезагрузкой.")
	return nil
}

func confirmOptionalInstall(e *setup.Env, label string) bool {
	return e.ConfirmInteractive("Установить "+label+"? [да/нет; по умолчанию — да]", true)
}

func selective(e *setup.Env) error {
	ids := []int{3, 4, 5, 6, 7, 8, 9, 10, 23, 11, 12, 13, 14, 15, 16, 21, 25}
	available := make(map[int]option, len(ids)+2)
	for i, id := range ids {
		available[id] = serverOptions[i]
	}
	available[24] = option{label: "Self-steal", action: "selfsteal"}
	available[26] = option{label: "RemnaNode", action: "remnanode"}
	for id := 1; id <= 26; id++ {
		if c, ok := available[id]; ok {
			fmt.Fprintf(e.Out, "  %2d  %s\n", id, c.label)
		}
	}
	line, err := e.Prompt("Номера или диапазоны через пробел (3 5-7):")
	if err != nil {
		return err
	}
	seen := make(map[int]bool)
	for _, part := range strings.Fields(line) {
		first, last, rangeOK := strings.Cut(part, "-")
		a, err := strconv.Atoi(first)
		b := a
		if err == nil && rangeOK {
			b, err = strconv.Atoi(last)
		}
		if err != nil || a < 1 || a > 26 || b < 1 || b > 26 {
			fmt.Fprintln(e.Err, "Неверный номер:", part)
			continue
		}
		step := 1
		if a > b {
			step = -1
		}
		for i := a; ; i += step {
			if !seen[i] {
				seen[i] = true
				if c, ok := available[i]; ok {
					switch c.action {
					case "selfsteal":
						err = e.Selfsteal("install")
					case "remnanode":
						err = e.Remnanode("install")
					default:
						err = runAction(e, c.action)
					}
					if err != nil {
						return err
					}
				} else {
					fmt.Fprintln(e.Err, "Нет пункта:", i)
				}
			}
			if i == b {
				break
			}
		}
	}
	return nil
}
