#!/bin/bash
set -euo pipefail

bootstrap() (
    local arch asset base work expected target=/usr/local/bin/setup-cli
    if [[ $EUID -ne 0 ]]; then
        printf 'Требуются права суперпользователя. Запустите установщик через sudo.\n' >&2
        return 1
    fi
    case "$(uname -s):$(uname -m)" in
        Linux:x86_64) arch=amd64 ;;
        Linux:aarch64|Linux:arm64) arch=arm64 ;;
        *) printf 'Поддерживается только Linux amd64 и arm64.\n' >&2; return 1 ;;
    esac
    asset="setup-cli-linux-$arch"
    base='https://github.com/KARENETT/server/releases/latest/download'
    if [[ -n "${SETUP_CLI_VERSION:-}" ]]; then
        if [[ ! "$SETUP_CLI_VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
            printf 'SETUP_CLI_VERSION должен быть тегом вида v1.4.0.\n' >&2
            return 1
        fi
        base="https://github.com/KARENETT/server/releases/download/$SETUP_CLI_VERSION"
    fi

    work=$(mktemp -d "$(dirname -- "$target")/.setup-cli.XXXXXX")
    trap 'rm -rf -- "$work"' EXIT
    curl -fsSL --connect-timeout 5 --max-time 60 "$base/SHA256SUMS" -o "$work/SHA256SUMS" || return 1
    curl -fsSL --connect-timeout 5 --max-time 60 "$base/$asset" -o "$work/$asset" || return 1
    expected=$(awk -v asset="$asset" '$2 == asset && NF == 2 { print $1; exit }' "$work/SHA256SUMS")
    if [[ ! "$expected" =~ ^[a-f0-9]{64}$ ]] ||
        ! (cd "$work" && printf '%s  %s\n' "$expected" "$asset" | sha256sum --check --status); then
        printf 'Контрольная сумма setup-cli не совпала.\n' >&2
        return 1
    fi
    chmod 0755 "$work/$asset" || return 1
    mv -fT -- "$work/$asset" "$target" || return 1
    local legacy=/usr/local/bin/karenet-setup
    if [[ -L "$legacy" && $(readlink -- "$legacy") == /opt/karenet-setup/setup.sh ]]; then
        rm -- "$legacy"
    fi
)

# Parse the entire bootstrap before borrowing the terminal from a pipe.
{
    bootstrap
    if [[ ! -t 0 ]] && ( : </dev/tty ) 2>/dev/null; then
        exec /usr/local/bin/setup-cli "$@" </dev/tty
    fi
    exec /usr/local/bin/setup-cli "$@"
}
