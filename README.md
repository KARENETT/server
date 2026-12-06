<div align="center">

<img src="logo.png" alt="KARENET" width="240"  />

`setup-cli` — интерактивный Go-установщик для настройки Ubuntu/Debian-сервера.

[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Ubuntu/Debian](https://img.shields.io/badge/OS-Ubuntu%20%7C%20Debian-E95420?style=for-the-badge&logo=ubuntu&logoColor=white)](https://ubuntu.com)
[![Docker Ready](https://img.shields.io/badge/Docker-Ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

</div>

---

## 🚀 Что делает проект

`KARENET Server` автоматизирует первичную подготовку VPS/выделенного сервера:

- Hardening SSH и сетевой безопасности;
- базовый firewall и защитные сервисы;
- сетевые оптимизации (BBR/sysctl/TFO);
- установка dev-инструментов и runtime-компонентов;
- развёртывание RemnaNode и self-steal Caddy/Nginx через Docker Compose;
- интерактивное меню и CLI-команды через `setup-cli`.

В меню `setup-cli` используйте ↑/↓ или введите номер пункта, затем нажмите Enter. `0` возвращает назад или закрывает главное меню. В пайпе вывод остаётся текстовым; `NO_COLOR=1` отключает цвет в терминале.

---

## ✨ Возможности

<table>
<tr>
<td width="50%" valign="top">

### 🔐 Security

- Настройка SSH (порт, ограничения, базовый hardening)
- UFW/Firewall профили и базовые правила доступа
- Fail2Ban и дополнительные защитные модули
- TrafficGuard и сетевые ограничения для снижения шума

</td>
<td width="50%" valign="top">

### 🛠 Infrastructure

- Настройка sysctl hardening и congestion control (BBR)
- Оптимизация сети (MSS clamp, TCP tweaks)
- Установка Docker и вспомогательных пакетов
- Модули Node.js, uv, ZSH и системные утилиты

</td>
</tr>
</table>

---

## ⚡ Быстрый старт

Загрузчик устанавливает релизный бинарник Linux amd64/arm64 после проверки SHA-256:

```bash
curl -fsSL setup.haxgun.dev | sudo bash
```

Локальный запуск после установки:

```bash
sudo setup-cli
```

Для перехода со старой версии повторите установку командой из раздела «Быстрый старт». После этого используйте только `setup-cli`.

При запуске `sudo setup-cli` без аргументов установленный CLI проверяет обновления, устанавливает новый релиз и открывает меню уже в новой версии. Если GitHub недоступен или обновление не удалось, меню открывается в текущей версии. Обновляется только CLI, не установленные сервисы.
---

## ⚙️ Модули установки

| Категория | Что настраивается |
|:--|:--|
| System | Базовые системные пакеты, user/system tweaks |
| Network | sysctl hardening, BBR, network tuning, Caddy/Nginx self-steal, Psiphon |
| Security | SSH, firewall (в том числе ограничение порта RemnaNode IP панели), fail2ban, trafficguard, опциональная блокировка торрентов через ds-guard |
| Runtime | Docker, Node.js, uv, ZSH, XanMod, WARP Native |
| Monitoring | Beszel Agent |

**Beszel Agent:** выберите `7` в главном меню. Нужен запущенный Docker с Compose и установленный UFW. В [Beszel Hub](https://www.beszel.dev/guide/agent-installation) откройте **Add System**, скопируйте `KEY` и `TOKEN` и укажите URL Hub (`http://localhost:8090` по умолчанию, если Hub на той же машине). В конце введите IP, с которого Hub подключается к агенту: установщик добавит правило UFW для этого адреса на `45876/tcp`. Установщик не включает UFW автоматически и не удаляет ранее добавленные правила. Конфигурация сохраняется в `/opt/beszel/docker-compose.yml` с правами `0600`; повторный запуск сохраняет реквизиты подключения. Для метрик контейнеров агент получает доступ к сокету Docker.

При полной установке (`4`) скрипт отдельно предлагает установить Beszel Agent. По умолчанию агент пропускается.

## 🔐 RemnaNode и self-steal

Главное меню разделяет настройки: `1` — сервер, `2` — RemnaNode, `3` — self-steal, `4` — полная настройка сервера, `5` — выборочная установка. Путь к установке RemnaNode: `2 → 1`; self-steal: `3 → 1`. При переустановке self-steal с существующим сайтом скрипт предлагает заменить шаблон.

В выборочной установке (`5`) перемещайтесь стрелками ↑/↓, отмечайте модули пробелом и запускайте установку клавишей Enter. `q` возвращает в главное меню без установки. Можно также ввести номера и диапазоны, например `3 5-7`; номера RemnaNode и self-steal — `26` и `24`.

Интерфейс скрипта всегда русский, независимо от локали сервера. Пункт `4` сначала запрашивает порт SSH (по умолчанию `33556`), затем применяет основные настройки сервера. Блокировка торрентов и установка Beszel Agent требуют отдельного подтверждения. Сервер не перезагружается автоматически. RemnaNode, self-steal и WARP Native настраиваются отдельно.

- RemnaNode создаётся в `/opt/remnanode/docker-compose.yml`; скрипт запрашивает IP панели, TCP-порт ноды (по умолчанию `30100`) и скрытый `SECRET_KEY`. UFW разрешает порт ноды только с IP панели; правило сохраняется для восстановления после сброса UFW. После добавления правила установка принудительно выполняет `ufw --force enable`; если SSH-порт не разрешён во входящих правилах, соединение с сервером может оборваться. Ключ хранится в `/opt/remnanode/.env` с правами `600`. Создаётся `/var/log/remnanode`; если `logrotate` отсутствует, он устанавливается, а правила ротации записываются в `/etc/logrotate.d/remnanode` (`size 50M`, 5 архивов, gzip, `copytruncate`) и проверяются командой `logrotate -vf`. Параметр `-f` принудительно ротирует существующие непустые логи и архивирует их также при повторной установке.
- Self-steal создаёт Caddy/Nginx Compose-стек в `/opt/remnanode/web` и запрашивает домены `raw` и `xhttp`. DNS должен вести прямо на сервер; TCP/80 нужен для ACME. NGINX принимает TCP/443 и TCP/9443 и передаёт RAW на `127.0.0.1:10443`, XHTTP — на `127.0.0.1:10444`; оба Xray inbound должны принимать PROXY protocol. Caddy обслуживает оба домена на `127.0.0.1:9444` и перенаправляет HTTP для обоих. Установщик добавляет правила UFW для TCP/80, 443 и 9443. Compose-проект называется `remnanode-web`.
- При первой установке self-steal можно выбрать шаблон сайта VEILSTORE или SpeedtestFast.PRO. Если `/opt/remnanode/web/site/index.html` уже существует, повторная настройка сохраняет его без изменений. Шаблон SpeedtestFast.PRO загружает шрифты и библиотеки с внешних CDN, а тест скорости выполняет через инфраструктуру Яндекса; для полной работы браузеру нужен доступ к этим адресам.
- Настройка UFW в меню сервера (`1 → 7`) запрещает входящие подключения по умолчанию и разрешает выбранный TCP-порт SSH, `80/tcp` и `443/tcp`. Полная установка использует порт SSH, введённый в начале сценария, без повторного запроса и не спрашивает IP панели. RemnaNode сохраняет правило доступа с IP панели и портом ноды; настройка UFW восстанавливает его без повторного ввода. При отдельной настройке UFW необязательный ввод IP панели доступен, только если сохранённого правила ещё нет.

Если проверка запуска завершается ошибкой, установщик восстанавливает предыдущие конфиги; при первой установке это удаляет новые `docker-compose.yml`. Меню оставляет сообщение об ошибке на экране до нажатия Enter.
- В `/etc/ufw/before.rules` блокируются ICMPv4: для INPUT — `destination-unreachable`, `time-exceeded`, `parameter-problem`, `echo-request`, `source-quench`; для FORWARD — первые четыре типа. ICMPv6 не изменяется; блокировка `destination-unreachable` и `time-exceeded` может нарушить PMTU и сетевую диагностику.
- При установке self-steal скрипт попросит остановить системный Caddy и контейнеры, занимающие порты `80` или `443`.

### Статус, управление и CLI

Подменю RemnaNode и self-steal показывают состояние служб и доступные для него действия. Для RemnaNode доступны статус, запуск, остановка, перезапуск, логи и обновление образа. Для self-steal — статус Caddy/NGINX, домены, порты, краткое состояние SSL, управление службами, логи, проверка конфигурации и подробности сертификатов.

В подменю self-steal (`3 → 9`) можно изменить домены RAW и XHTTP; пустой ввод оставляет прежнее значение. Перед применением направьте DNS на сервер, затем отдельно обновите соответствующие Host/SNI в профиле RemnaNode.

В меню ошибка показывается перед возвратом к выбору действия. Команды CLI завершаются ненулевым кодом при ошибке.


Без аргументов `setup-cli` открывает меню. Те же функции доступны из командной строки:

```bash
sudo setup-cli remnanode status
sudo setup-cli remnanode logs
sudo setup-cli remnanode restart
sudo setup-cli remnanode update
sudo setup-cli selfsteal status
sudo setup-cli selfsteal restart
sudo setup-cli selfsteal validate
sudo setup-cli selfsteal cert
sudo setup-cli firewall status
sudo setup-cli check-updates
sudo setup-cli update
sudo setup-cli --version
```

Релизные бинарники скачиваются с GitHub Releases. Для ручной установки обновления используйте пункт **6** в главном меню или `sudo setup-cli update`; `sudo setup-cli check-updates` только проверяет версию.


---

## 📁 Структура репозитория

- `setup.sh` — загрузчик релизного бинарника
- `cmd/setup-cli/` — меню, команды CLI и обновление
- `internal/setup/` — модули настройки сервера
- `internal/ui/` — терминальный интерфейс на Lip Gloss, визуальный ориентир — [tested](https://github.com/PalMeany/tested-cli)
- `scripts/assets/selfsteal/index.html` — шаблон VEILSTORE для Caddy self-steal
- `scripts/assets/selfsteal/speedtest/index.html` — шаблон SpeedtestFast.PRO
- `scripts/assets/selfsteal/devboard/index.html` — шаблон DevBoard (канбан-доска)
- `scripts/assets/selfsteal/timetrack/index.html` — шаблон TickLine (трекер времени)
- `scripts/assets/selfsteal/cloudbox/index.html` — шаблон CloudBox (файловый менеджер)
- `scripts/assets/selfsteal/podcasts/index.html` — шаблон StackCast (подкаст)
- `scripts/assets/selfsteal/technews/index.html` — шаблон Kernel Daily (IT-новости)

Шаблон сайта можно изменить после установки: пункт `10` в меню self-steal или `sudo setup-cli selfsteal template`. Повторная настройка self-steal (`3 → 1`) при существующем `site/index.html` спрашивает, заменить ли шаблон. Перед заменой текущий файл сохраняется в `index.html.bak`; файлы сохраняют свою локальную логику без внешних зависимостей, кроме Tailwind CDN и Google Fonts.
- `skills/remnawave-xray/` и `.agents/skills/remnawave-xray/SKILL.md` — upstream-справочник Remnawave/Xray и его роутер; оба распространяются отдельно по AGPL-3.0

---

## 🔗 Полезные команды

```bash
# Клонировать проект
git clone git@github.com:KARENETT/server.git

# Собрать и запустить из исходников (Go 1.24+)
cd server
go build -o setup-cli ./cmd/setup-cli
sudo ./setup-cli
```

---

## 📄 Лицензия

MIT для кода проекта, см. файл `LICENSE`. Вендоренный skill и его роутер (`skills/remnawave-xray/`, `.agents/skills/remnawave-xray/SKILL.md`) лицензированы отдельно по AGPL-3.0; см. `skills/remnawave-xray/LICENSE` и `UPSTREAM.txt`.
