---
name: remnawave-xray
description: Справочник по настройке и диагностике Remnawave, Xray/Reality, Caddy self-steal и mihomo.
---

# Remnawave-Xray — selfsteal-ноды (Xray Reality + Caddy + mihomo)

Справочник отражает версии upstream на 2026-08-11. Перед изменениями сверяй параметры с установленными версиями и конфигурацией проекта; схема из справочника не заменяет код установщика.

## Куда смотреть

| Задача | Файл |
|---|---|
| Как устроена нода, порты, потоки данных, xver/proxy_protocol | `reference/architecture.md` |
| Reality/Vision: параметры, dest, ключи, post-quantum, анти-пробинг, что выпилено | `reference/xray-reality.md` |
| Caddy selfsteal: Caddyfile, ACME, listener_wrappers, DNS-only домен | `reference/caddy-selfsteal.md` |
| mihomo клиент: yaml, VLESS+Reality запись, DNS/rules/sniffer/tun, грабли | `reference/mihomo.md` |
| Панель: Config Profile→Inbound→Host, node-agent, автогенерация pubkey | `reference/remnawave.md` |
| Другие транспорты: xhttp / ws / grpc / httpupgrade / mkcp / hysteria (HY2) | `reference/transports.md` |
| Другие протоколы: vmess / trojan / ss / wireguard / VLESS-Encryption + статус HY2/TUIC/AnyTLS | `reference/protocols.md` |
| Routing: сплит-туннель РФ, гео-разблок (OpenAI/Gemini), WARP outbound, geosite/geoip | `reference/routing.md` |
| Сгенерировать конфиг под параметры + команды ключей | `generators.md` |
| Проверить готовый конфиг на согласованность (скрипт) | `python validate.py <config.json> [Caddyfile]` |
| Что-то не работает / палится → симптом→причина→фикс | `diagnostics.md` |
| Готовые обезличенные боевые шаблоны (selfsteal / CDN-мост / балансир / mihomo / SRR) | `examples/` |
