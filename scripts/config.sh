#!/bin/bash

# Семантические цвета установщика; NO_COLOR сохраняет текст и маркеры.
if [[ -n "${NO_COLOR:-}" || "${TERM:-}" == dumb ]]; then
    RED='' GREEN='' YELLOW='' CYAN='' MAGENTA='' NC=''
    ACCENT='' GRAY='' BORDER='' BOLD=''
else
    installer_palette() {
        RED="\033[${1}m" GREEN="\033[${2}m" YELLOW="\033[${3}m"
        CYAN="\033[${4}m" MAGENTA="\033[${5}m"
        printf -v ACCENT '\033[%sm' "$6"
        printf -v GRAY '\033[%sm' "$7"
        printf -v BORDER '\033[%sm' "$8"
    }
    case "${TERM:-}:${COLORTERM:-}" in
        *256color*|*direct*|*:truecolor|*:24bit|*kitty*|*ghostty*)
            case "${COLORFGBG:-}" in
                7|15|231|*';7'|*';15'|*';231')
                    installer_palette '38;5;124' '38;5;28' '38;5;130' '38;5;94' '38;5;240' '38;5;130' '38;5;243' '38;5;248' ;;
                *) installer_palette '38;5;173' '38;5;150' '38;5;179' '38;5;180' '38;5;249' '38;5;222' '38;5;246' '38;5;240' ;;
            esac ;;
        *) installer_palette 31 32 33 33 37 33 90 90 ;;
    esac
    unset -f installer_palette
    NC=$'\033[0m'
    BOLD=$'\033[1m'
fi
export RED GREEN YELLOW CYAN MAGENTA NC

# Путь к скриптам
export SCRIPTS_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export MODULES_DIR="$SCRIPTS_DIR/modules"
export REMNANODE_DIR="/opt/remnanode"
export REMNANODE_NODE_PORT="30100"
export REMNANODE_PANEL_IP_FILE="$REMNANODE_DIR/panel-ip"
export REMNANODE_PANEL_RULE_FILE="$REMNANODE_DIR/panel-access"
