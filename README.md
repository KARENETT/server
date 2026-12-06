# KARENET Server

Bash-установщик для Ubuntu и Debian. Настраивает SSH, UFW и Fail2Ban, устанавливает Docker и разворачивает RemnaNode, self-steal и Beszel Agent.

## Установка

```bash
curl -fsSL setup.haxgun.dev | sudo bash
```

После установки запускайте `sudo setup-cli`. При открытии меню установщик автоматически проверяет обновления. Список команд: `sudo setup-cli --help`.

Перед настройкой SSH или UFW держите текущую SSH-сессию открытой и проверьте доступ из второй.

## Лицензия

Код — [MIT](LICENSE). Справочник Remnawave/Xray и его роутер — [AGPL-3.0](skills/remnawave-xray/LICENSE).
