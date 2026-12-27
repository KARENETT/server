#!/bin/bash
# Строгий режим выполнения
set -euo pipefail
IFS=$'\n\t'

# Resolve installed shortcuts while preserving process-substitution launchers.
SCRIPT_SOURCE="${BASH_SOURCE[0]:-$0}"
case "$SCRIPT_SOURCE" in
    /dev/fd/*|/proc/*) ;;
    *) SCRIPT_SOURCE="$(readlink -f -- "$SCRIPT_SOURCE" 2>/dev/null || printf '%s' "$SCRIPT_SOURCE")" ;;
esac
SCRIPT_DIR="$(cd "$(dirname "$SCRIPT_SOURCE")" 2>/dev/null && pwd || pwd)"
SCRIPT_VERSION="2.4.0"

LANGUAGE="ru"
export LANGUAGE
unset BULK_INSTALL INTERNET_CHECK_PASSED
SSH_CONFIGURED_PORT=""
INSTALL_DIR="/opt/karenet-setup"
SHORTCUT_PATH="/usr/local/bin/setup-cli"
TUI_PICKER=''
TUI_PICKER_CHECKED=0
REPO_RAW_BASE="https://raw.githubusercontent.com/KARENETT/server/main"
REPO_MIRROR_BASE="https://cdn.jsdelivr.net/gh/KARENETT/server@main"
RUNTIME_FILES=(
    "setup.sh"
    "scripts/config.sh"
    "scripts/utils.sh"
    "scripts/modules/user.sh"
    "scripts/modules/system.sh"
    "scripts/modules/swap.sh"
    "scripts/modules/ulimits.sh"
    "scripts/modules/packages.sh"
    "scripts/modules/ssh.sh"
    "scripts/modules/firewall.sh"
    "scripts/modules/zsh.sh"
    "scripts/modules/nodejs.sh"
    "scripts/modules/uv.sh"
    "scripts/modules/docker.sh"
    "scripts/modules/xanmod.sh"
    "scripts/modules/sysctl_hardening.sh"
    "scripts/modules/trafficguard.sh"
    "scripts/modules/ds_guard.sh"
    "scripts/modules/warp_native.sh"
    "scripts/modules/caddy_selfsteal.sh"
    "scripts/modules/remnanode.sh"
    "scripts/modules/psiphon.sh"
    "scripts/modules/beszel.sh"
    "scripts/assets/selfsteal/index.html"
    "scripts/assets/selfsteal/speedtest/index.html"
    "scripts/assets/selfsteal/devboard/index.html"
    "scripts/assets/selfsteal/timetrack/index.html"
    "scripts/assets/selfsteal/cloudbox/index.html"
    "scripts/assets/selfsteal/podcasts/index.html"
    "scripts/assets/selfsteal/technews/index.html"
    "translation/ru.sh"
)

fetch_runtime_file() {
    local path="$1"
    local destination="$2"
    local timeout="${3:-45}"
    local base

    mkdir -p "$(dirname "$destination")" || return 1
    for base in "$REPO_RAW_BASE" "$REPO_MIRROR_BASE"; do
        rm -f -- "$destination"
        if curl -fsSL --connect-timeout 5 --max-time "$timeout" "$base/$path" -o "$destination" &&
            [[ -s "$destination" ]]; then
            if [[ "$path" == *.sh ]] && ! bash -n "$destination" >/dev/null 2>&1; then
                continue
            fi
            return 0
        fi
    done
    rm -f -- "$destination"
    return 1
}

download_runtime_files() {
    local target_dir="$1"
    local file first i failed=0
    local -a pids
    # Дожидаемся всей группы до очистки временного каталога при ошибке.
    for ((first=0; first<${#RUNTIME_FILES[@]}; first+=6)); do
        pids=()
        for file in "${RUNTIME_FILES[@]:first:6}"; do
            fetch_runtime_file "$file" "$target_dir/$file" &
            pids+=("$!")
        done
        for i in "${!pids[@]}"; do
            if ! wait "${pids[i]}"; then
                echo "[ОШИБКА] Не удалось скачать или проверить: ${RUNTIME_FILES[first+i]}"
                failed=1
            fi
        done
        if ((failed)); then return 1; fi
    done
}

# Доступ только для суперпользователя
if [[ $EUID -ne 0 ]]; then
    echo "[ОШИБКА] Требуются права суперпользователя. Запустите: sudo bash setup.sh"
    exit 1
fi

install_shortcut() {
    local legacy_shortcut="/usr/local/bin/karenet-setup"
    ln -sfnT "$INSTALL_DIR/setup.sh" "$SHORTCUT_PATH" || return 1
    if [[ -L "$legacy_shortcut" && "$(readlink -- "$legacy_shortcut")" == "$INSTALL_DIR/setup.sh" ]]; then
        rm -- "$legacy_shortcut" || return 1
    fi
}

ensure_global_install() {
    local source_dir target_dir tmp_dir

    if [[ ! -f "$SCRIPT_DIR/scripts/config.sh" ]]; then
        tmp_dir="$(mktemp -d /tmp/karenet-setup.XXXXXX)"
        if ! download_runtime_files "$tmp_dir"; then
            rm -rf -- "$tmp_dir"
            exit 1
        fi
        mkdir -p "$INSTALL_DIR"
        cp -a "$tmp_dir/." "$INSTALL_DIR/"
        rm -rf -- "$tmp_dir"
        chmod +x "$INSTALL_DIR/setup.sh"
        install_shortcut || exit 1
        exec "$INSTALL_DIR/setup.sh" "$@"
    fi

    mkdir -p "$INSTALL_DIR"
    source_dir="$(realpath "$SCRIPT_DIR")"
    target_dir="$(realpath "$INSTALL_DIR")"
    if [[ "$source_dir" != "$target_dir" && -d "$SCRIPT_DIR/scripts" ]]; then
        cp -a "$SCRIPT_DIR/." "$INSTALL_DIR/"
    fi

    chmod +x "$INSTALL_DIR/setup.sh"
    install_shortcut || exit 1
    if [[ "$SCRIPT_DIR/setup.sh" != "$INSTALL_DIR/setup.sh" ]]; then
        exec "$INSTALL_DIR/setup.sh" "$@"
    fi
}

ensure_global_install "$@"

# Загрузка конфигурации
source "$SCRIPT_DIR/scripts/config.sh"
source "$SCRIPT_DIR/scripts/utils.sh"
source "$SCRIPT_DIR/translation/ru.sh"

PROMPT_PREFIX="${ACCENT}[?]${NC}"

# Загрузка модулей
source "$MODULES_DIR/user.sh"
source "$MODULES_DIR/system.sh"
source "$MODULES_DIR/swap.sh"
source "$MODULES_DIR/ulimits.sh"
source "$MODULES_DIR/packages.sh"
source "$MODULES_DIR/ssh.sh"
source "$MODULES_DIR/firewall.sh"
source "$MODULES_DIR/zsh.sh"
source "$MODULES_DIR/nodejs.sh"
source "$MODULES_DIR/uv.sh"
source "$MODULES_DIR/docker.sh"
source "$MODULES_DIR/xanmod.sh"
source "$MODULES_DIR/sysctl_hardening.sh"
source "$MODULES_DIR/trafficguard.sh"
source "$MODULES_DIR/ds_guard.sh"
source "$MODULES_DIR/caddy_selfsteal.sh"
source "$MODULES_DIR/remnanode.sh"
source "$MODULES_DIR/warp_native.sh"
source "$MODULES_DIR/psiphon.sh"
source "$MODULES_DIR/beszel.sh"

# Общий упорядоченный список компонентов автоматической установки (опция 5).
# Порядок совпадает с порядком выполнения полной установки и используется
# выборочной установкой (опция 6). 17 — рабочие каталоги, 18 — Beszel Agent.
INSTALL_COMPONENTS=(4 15 6 7 5 8 9 10 23 11 12 13 14 16 25 17 18)

component_label() {
    case "$1" in
        4) t opt_4 ;;
        15) t opt_15 ;;
        6) t opt_6 ;;
        7) t opt_7 ;;
        5) t opt_5 ;;
        8) t opt_8 ;;
        9) t opt_9 ;;
        10) t opt_10 ;;
        23) t opt_23 ;;
        11) t opt_11 ;;
        12) t opt_12 ;;
        13) t opt_13 ;;
        14) t opt_14 ;;
        16) t opt_16 ;;
        25) t opt_25 ;;
        17) t install_dirs_label ;;
        18) t opt_beszel_install ;;
        *) return 1 ;;
    esac
}

component_group_key() {
    case "$1" in
        4|15|6|7|5|8|9|10|23) printf '%s' category_system ;;
        11|12|13|14) printf '%s' category_dev ;;
        16) printf '%s' category_performance ;;
        25|17|18) printf '%s' category_misc ;;
        *) return 1 ;;
    esac
}

component_optional() {
    [[ "$1" == 18 || "$1" == 23 ]]
}

component_needs_internet() {
    [[ "$1" != "17" ]]
}

create_install_directories() {
    if ! mkdir -p ~/projects ~/scripts ~/downloads ~/backup; then
        error "$(t install_dirs_failed)"
        return 1
    fi
    check_success "$(t install_dirs_created)" || return 1
}

install_beszel_task() {
    if [[ "${1:-checklist}" != "all" ]] || confirm_yes_no "$(t beszel_bulk_confirm)" no yes; then
        setup_beszel_agent || return 1
    fi
}

component_task() {
    local id="$1" mode="${2:-checklist}"
    case "$id" in
        4) update_system ;;
        15) setup_xanmod ;;
        6) setup_swap ;;
        7) setup_ulimits ;;
        5) install_packages ;;
        8) setup_ssh "$SSH_CONFIGURED_PORT" ;;
        9) setup_firewall "$SSH_CONFIGURED_PORT" "skip-panel-prompt" ;;
        10)
            if is_trafficguard_installed; then
                info "$(t opt_10_installed)"
            else
                setup_trafficguard
            fi
            ;;
        23)
            if is_ds_guard_installed; then
                info "$(t opt_23_installed)"
            else
                setup_ds_guard "$mode"
            fi
            ;;
        11) setup_zsh ;;
        12) setup_bun ;;
        13) setup_uv ;;
        14) setup_docker ;;
        16) setup_sysctl_hardening ;;
        25) setup_psiphon ;;
        17) create_install_directories ;;
        18) install_beszel_task "$mode" ;;
        *) return 1 ;;
    esac
}

# Выполняет выбранные компоненты в автоматическом порядке. Уже установленные
# защитные компоненты не отключаются и не удаляются — повторно применяется
# только включающий путь.
run_install_components() {
    local selected=" $1 " mode="${2:-checklist}"
    local id need_internet=0

    for id in "${INSTALL_COMPONENTS[@]}"; do
        [[ "$selected" == *" $id "* ]] || continue
        if component_needs_internet "$id"; then
            need_internet=1
        fi
    done

    if [[ ("$selected" == *" 8 "* || "$selected" == *" 9 "*) && -z "$SSH_CONFIGURED_PORT" ]]; then
        prompt_ssh_port || return 1
    fi
    if [[ "$mode" != all ]] && ((need_internet)); then
        check_internet || return 1
    fi

    for id in "${INSTALL_COMPONENTS[@]}"; do
        [[ "$selected" == *" $id "* ]] || continue
        component_task "$id" "$mode" || return 1
    done
    return 0
}

# Функция установки всего
install_all() {
    local BULK_INSTALL=1
    local INTERNET_CHECK_PASSED=0
    local DEBIAN_FRONTEND=noninteractive
    export DEBIAN_FRONTEND

    log "=========================================="
    log "$(t install_all_title)"
    log "=========================================="
    prompt_ssh_port || return 1
    info "$(t install_all_scope_notice)"
    check_internet || return 1

    local all_components
    printf -v all_components '%s ' "${INSTALL_COMPONENTS[@]}"
    run_install_components "$all_components" all || return 1

    log "=========================================="
    log "$(t install_all_done)"
    log "=========================================="
    echo ""
    info "$(t post_steps_title)"
    echo "1. $(t post_step_shell)"
    echo "2. $(t post_step_docker)"
    echo ""
    info "$(t install_all_reboot_notice)"
}


# Заполняет checklist_prompt и массивы пунктов
# чек-листа (menu_ids/menu_labels/menu_colors) из общего списка компонентов.
build_component_checklist() {
    local id key group=""

    for id in "${INSTALL_COMPONENTS[@]}"; do
        key="$(component_group_key "$id")"
        if [[ "$key" != "$group" ]]; then
            group="$key"
            menu_group "$key"
        fi
        if component_optional "$id"; then
            menu_item "$id" "$(component_label "$id")" "$ACCENT"
        else
            menu_item "$id" "$(component_label "$id")"
        fi
    done
    checklist_prompt="$(t checklist_prompt)"
}

# Выборочная установка: чек-лист со стрелками/пробелом (TUI-пикер, затем
# Bash-резерв), в неинтерактивном режиме — ввод номеров того же списка.
selective_install() {
    local picked line id selected="" interactive=0
    local menu_intro checklist_prompt
    local -a menu_ids=() menu_labels=() menu_colors=()
    local -A want=()

    menu_intro="$(menu_frame "KARENET · v${SCRIPT_VERSION} — $(t selective_title)")"
    if [[ -t 0 && -t 1 && -n "${TERM:-}" && "$TERM" != dumb ]]; then
        interactive=1
        ensure_tui_picker || true
    fi
    picked="$(pick_install_components "$interactive")" || return 0

    while IFS= read -r line; do
        [[ -n "$line" ]] || continue
        [[ "$line" == "0" ]] && return 0
        if ! component_label "$line" >/dev/null; then
            warning "$(t selective_invalid): $line"
            return 0
        fi
        want["$line"]=1
    done <<< "$picked"

    for id in "${INSTALL_COMPONENTS[@]}"; do
        if [[ -n "${want[$id]:-}" ]]; then
            selected+="$id "
        fi
    done

    if [[ -z "${selected// }" ]]; then
        info "$(t selective_empty)"
        return 0
    fi

    if ! run_install_components "$selected" checklist; then
        return 1
    fi
    read -rp "${PROMPT_PREFIX} $(t press_enter)" || true
    return 0
}

pick_install_components() {
    build_component_checklist

    local out i tone interactive="$1"

    if ((interactive)); then
        if [[ -n "$TUI_PICKER" && "${KARENET_NO_TUI:-}" != 1 ]] &&
            out="$(
                {
                    printf '%s\0' "$menu_intro" "$checklist_prompt" ""
                    for i in "${!menu_ids[@]}"; do
                        if [[ -z "${menu_ids[i]}" ]]; then
                            printf '\0%s\0normal\0' "${menu_labels[i]}"
                        else
                            tone=normal
                            if component_optional "${menu_ids[i]}"; then tone=accent; fi
                            printf '%s\0%s\0%s\0' "${menu_ids[i]}" "${menu_labels[i]}" "$tone"
                        fi
                    done
                } | "$TUI_PICKER" --checklist
            )"; then
            printf '%s' "$out"
            return 0
        fi
        if bash_component_checklist; then
            return 0
        fi
        return 2
    fi

    numbered_component_input
}

# Интерактивный резерв: стрелки, пробел, Enter; Esc/q/Ctrl+C — отмена.
bash_component_checklist() (
    local -a row_group=() row_id=() row_label=() row_checked=() selectable=()
    local i pos=0 key tail mark state active start=0 page rows columns intro_breaks
    state="$(stty -g)" || return 2
    trap 'stty "$state"' EXIT
    stty -isig || return 2

    for i in "${!menu_ids[@]}"; do
        if [[ -z "${menu_ids[i]}" ]]; then
            row_group+=(1); row_id+=(''); row_label+=("${menu_labels[i]}"); row_checked+=(0)
        else
            row_group+=(0); row_id+=("${menu_ids[i]}"); row_label+=("${menu_labels[i]}")
            if component_optional "${menu_ids[i]}"; then
                row_checked+=(0)
            else
                row_checked+=(1)
            fi
            selectable+=("$i")
        fi
    done
    if ((${#selectable[@]} == 0)); then
        return 2
    fi

    while true; do
        IFS=' ' read -r rows columns < <(stty size) || rows=24
        if ((rows == 0)); then rows=24; fi
        intro_breaks="${menu_intro//[^$'\n']/}"
        page=$((rows - ${#intro_breaks} - 4))
        if ((page < 1)); then page=1; fi
        active="${selectable[pos]}"
        if ((active < start)); then start="$active"; fi
        if ((active >= start + page)); then start=$((active - page + 1)); fi
        clear_screen >&2
        printf '%s\n' "$menu_intro" >&2
        for ((i = start; i < start + page && i < ${#row_id[@]}; i++)); do
            if ((row_group[i])); then
                printf '%b%s%b\n' "$GRAY" "${row_label[i]}" "$NC" >&2
            elif [[ -n "${row_id[i]}" && "${row_checked[i]}" == 1 ]]; then
                mark=■
            else
                mark=□
            fi
            if ((row_group[i])); then
                continue
            fi
            if ((i == ${selectable[pos]})); then
                printf '%s▸%s %s %s\n' "$ACCENT" "$NC" "$mark" "${row_label[i]}" >&2
            else
                printf '  %s %s\n' "$mark" "${row_label[i]}" >&2
            fi
        done
        printf '\n%s\n' "$(t checklist_keys)" >&2
        printf '%s%s' "$PROMPT_PREFIX" " " >&2

        IFS= read -rsn1 key || return 2
        case "$key" in
            '')
                printf '\n' >&2
                for i in "${selectable[@]}"; do
                    if ((row_checked[i])); then
                        printf '%s\n' "${row_id[i]}"
                    fi
                done
                return 0
                ;;
            ' ')
                i="${selectable[pos]}"
                row_checked[i]=$((1 - row_checked[i]))
                ;;
            c|C|с|С)
                for i in "${selectable[@]}"; do row_checked[i]=0; done
                ;;
            $'\e')
                IFS= read -rsn2 -t 0.15 tail || return 2
                case "$tail" in
                    '[A'|'OA') pos=$(((pos + ${#selectable[@]} - 1) % ${#selectable[@]})) ;;
                    '[B'|'OB') pos=$(((pos + 1) % ${#selectable[@]})) ;;
                    *) continue ;;
                esac
                ;;
            q|Q|$'\003'|$'\004')
                printf '\n' >&2
                return 2
                ;;
        esac
    done
)

# Неинтерактивный/TERM=dumb резерв: ввод номеров того же списка.
numbered_component_input() {
    local i token
    local -a raw=()
    printf '%s\n\n' "$menu_intro" >&2
    for i in "${!menu_ids[@]}"; do
        if [[ -z "${menu_ids[i]}" ]]; then
            printf '%s\n' "${menu_labels[i]}" >&2
        else
            printf ' %s. %s\n' "${menu_ids[i]}" "${menu_labels[i]}" >&2
        fi
    done
    printf '\n' >&2
    IFS=$' \t' read -rp "${PROMPT_PREFIX} $(t selective_input) " -a raw || return 2

    local -A want=()
    for token in "${raw[@]}"; do
        if [[ "$token" == 0 ]]; then return 2; fi
        if component_label "$token" >/dev/null; then
            want["$token"]=1
        else
            warning "$(t selective_invalid): $token" >&2
            return 2
        fi
    done

    local id
    for id in "${INSTALL_COMPONENTS[@]}"; do
        if [[ -n "${want[$id]:-}" ]]; then
            printf '%s\n' "$id"
        fi
    done
    return 0
}

is_swap_enabled() { swapon --show 2>/dev/null | tail -n +2 | grep -q .; }
is_ulimits_enabled() { [[ -f /etc/security/limits.d/99-server-opt.conf ]]; }
is_firewall_enabled() { ufw status 2>/dev/null | grep -qi "Status: active" || systemctl is-active --quiet fail2ban; }
is_sysctl_hardening_enabled() {
    grep -qxF 'net.core.default_qdisc=fq' /etc/sysctl.conf 2>/dev/null &&
        grep -qxF 'net.ipv4.tcp_congestion_control=bbr' /etc/sysctl.conf 2>/dev/null
}
is_trafficguard_enabled() { is_trafficguard_installed; }
is_ds_guard_enabled() { is_ds_guard_installed; }
is_warp_native_enabled() { is_warp_native_installed; }

toggle_swap() { if is_swap_enabled; then disable_swap; else setup_swap; fi; }
toggle_ulimits() { if is_ulimits_enabled; then disable_ulimits; else setup_ulimits; fi; }
toggle_firewall() {
    if is_firewall_enabled; then
        disable_firewall
    elif [[ -n "$SSH_CONFIGURED_PORT" ]]; then
        setup_firewall "$SSH_CONFIGURED_PORT"
    else
        setup_firewall
    fi
}
toggle_sysctl_hardening() { if is_sysctl_hardening_enabled; then disable_sysctl_hardening; else setup_sysctl_hardening; fi; }

menu_option_text() {
    local option="$1"
    case "$option" in
        6) if is_swap_enabled; then t opt_6_disable; else t opt_6; fi ;;
        7) if is_ulimits_enabled; then t opt_7_disable; else t opt_7; fi ;;
        9) if is_firewall_enabled; then t opt_9_disable; else t opt_9; fi ;;
        10) if is_trafficguard_enabled; then t opt_10_installed; else t opt_10; fi ;;
        23) if is_ds_guard_enabled; then t opt_23_installed; else t opt_23; fi ;;
        16) if is_sysctl_hardening_enabled; then t opt_16_disable; else t opt_16; fi ;;
        21) if is_warp_native_enabled; then t opt_21_installed; else t opt_21; fi ;;
        *) t "opt_${option}" ;;
    esac
}

get_remote_script_version() {
    local temporary_file remote_version

    temporary_file="$(mktemp "${TMPDIR:-/tmp}/karenet-setup.version.XXXXXX")" || return 1
    if ! fetch_runtime_file "setup.sh" "$temporary_file" "${1:-45}"; then
        rm -f -- "$temporary_file"
        return 1
    fi
    remote_version="$(awk -F'"' '/^SCRIPT_VERSION="/ { print $2; exit }' "$temporary_file")"
    rm -f -- "$temporary_file"
    [[ "$remote_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]] || return 1
    printf '%s' "$remote_version"
}

version_is_newer() {
    local current="$1"
    local candidate="$2"
    local newest

    [[ "$current" != "$candidate" ]] || return 1
    newest="$(printf '%s\n%s\n' "$current" "$candidate" | sort -V | tail -n 1)"
    [[ "$newest" == "$candidate" ]]
}
check_script_updates() {
    local remote_version

    remote_version="$(get_remote_script_version)" || {
        error "$(t updates_fetch_failed)"
        return 1
    }
    if [[ "$remote_version" == "$SCRIPT_VERSION" ]]; then
        info "$(t updates_ok) ($remote_version)"
    elif version_is_newer "$SCRIPT_VERSION" "$remote_version"; then
        warning "$(t updates_available) ($remote_version)"
        info "$(t updates_hint)"
    else
        warning "$(t updates_local_newer) ($remote_version)"
    fi
}


uninstall_script() {
    if confirm_yes_no "$(t uninstall_confirm)"; then
        read -rp "${PROMPT_PREFIX} $(t uninstall_type_delete) " confirm_delete
        if [[ "$confirm_delete" != "DELETE" ]]; then
            warning "$(t uninstall_cancelled)"
            return 0
        fi
        rm -f "$SHORTCUT_PATH"
        rm -rf "$INSTALL_DIR"
        log "$(t uninstall_done)"
        exit 0
    fi

    info "$(t uninstall_cancelled)"
}

self_update_script() {
    local restart_menu=0 startup=0 version_timeout=45
    local stage_dir=""
    local backup_dir="${INSTALL_DIR}.rollback.$$"
    local remote_version=""
    local had_install=0

    if [[ "${1:-}" == "--restart-menu" ]]; then
        restart_menu=1
    fi
    if [[ "${1:-}" == "--startup" ]]; then
        restart_menu=1
        startup=1
        version_timeout=5
    fi
    remote_version="$(get_remote_script_version "$version_timeout")" || {
        error "$(t updates_fetch_failed)"
        return 1
    }
    if ! version_is_newer "$SCRIPT_VERSION" "$remote_version"; then
        if (( startup )); then
            return 0
        fi
        if [[ "$remote_version" == "$SCRIPT_VERSION" ]]; then
            info "$(t updates_ok) ($remote_version)"
        else
            warning "$(t updates_local_newer) ($remote_version)"
        fi
        return 0
    fi
    log "$(t updates_run)"

    stage_dir="$(mktemp -d "$(dirname "$INSTALL_DIR")/karenet-setup.stage.XXXXXX")" || {
        error "$(t updates_stage_failed)"
        return 1
    }
    if ! download_runtime_files "$stage_dir"; then
        rm -rf -- "$stage_dir"
        error "$(t updates_fetch_failed)"
        return 1
    fi

    remote_version="$(awk -F'"' '/^SCRIPT_VERSION="/ { print $2; exit }' "$stage_dir/setup.sh")"
    if [[ ! "$remote_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]]; then
        rm -rf -- "$stage_dir"
        error "$(t updates_version_invalid)"
        return 1
    fi
    if ! version_is_newer "$SCRIPT_VERSION" "$remote_version"; then
        rm -rf -- "$stage_dir"
        if [[ "$remote_version" == "$SCRIPT_VERSION" ]]; then
            info "$(t updates_ok) ($remote_version)"
        else
            warning "$(t updates_local_newer) ($remote_version)"
        fi
        return 0
    fi

    if ! chmod +x "$stage_dir/setup.sh"; then
        rm -rf -- "$stage_dir"
        error "$(t updates_install_failed)"
        return 1
    fi
    if [[ -e "$INSTALL_DIR" ]]; then
        if ! mv -- "$INSTALL_DIR" "$backup_dir"; then
            rm -rf -- "$stage_dir"
            error "$(t updates_install_failed)"
            return 1
        fi
        had_install=1
    fi
    if ! mv -- "$stage_dir" "$INSTALL_DIR"; then
        rm -rf -- "$stage_dir"
        if (( had_install )); then
            mv -- "$backup_dir" "$INSTALL_DIR" || true
        fi
        error "$(t updates_install_failed)"
        return 1
    fi
    if ! bash -n "$INSTALL_DIR/setup.sh" ||
        ! ln -sfnT "$INSTALL_DIR/setup.sh" "$SHORTCUT_PATH"; then
        rm -rf -- "$INSTALL_DIR"
        if (( had_install )); then
            mv -- "$backup_dir" "$INSTALL_DIR" || true
            ln -sfnT "$INSTALL_DIR/setup.sh" "$SHORTCUT_PATH" || true
        fi
        error "$(t updates_install_failed)"
        return 1
    fi

    rm -rf -- "$backup_dir"
    log "$(t updates_installed) $remote_version"
    if (( restart_menu )); then
        export LANGUAGE
        KARENET_SKIP_STARTUP_UPDATE=1 exec "$INSTALL_DIR/setup.sh"
    fi
}





t() {
    translate_ru "$1"
}

menu_frame() {
    local title="$1" line width=0 border
    shift
    for line in "$title" "$@"; do
        if ((${#line} > width)); then width=${#line}; fi
    done
    printf -v border '%*s' "$((width + 2))" ''
    border=${border// /─}
    printf '%s╭%s╮%s\n' "$BORDER" "$border" "$NC"
    printf '%s│ %s%s%s%*s%s %s│%s\n' "$BORDER" "$ACCENT" "$BOLD" "$title" \
        "$((width - ${#title}))" '' "$NC" "$BORDER" "$NC"
    if (($#)); then
        printf '%s├%s┤%s\n' "$BORDER" "$border" "$NC"
        for line; do
            printf '%s│ %s%s%*s %s│%s\n' "$BORDER" "$NC" "$line" \
                "$((width - ${#line}))" '' "$BORDER" "$NC"
        done
    fi
    printf '%s╰%s╯%s\n' "$BORDER" "$border" "$NC"
}

clear_screen() {
    if [[ -t 1 && -n "${TERM:-}" && "$TERM" != "dumb" ]]; then
        printf '\033[H\033[2J'
    fi
}

# The menu builders fill the picker’s locally scoped arrays.
menu_group() {
    menu_ids+=('')
    menu_labels+=("$(t "$1")")
    menu_colors+=("$GRAY")
}

menu_item() {
    local id="$1" label="$2" color="${3:-}"
    menu_ids+=("$id")
    menu_labels+=("$label")
    menu_colors+=("$color")
}

ensure_tui_picker() {
    if [[ "${KARENET_NO_TUI:-}" == 1 ]]; then return 1; fi
    if ((TUI_PICKER_CHECKED)); then
        [[ -n "$TUI_PICKER" ]]
        return
    fi
    TUI_PICKER_CHECKED=1

    local arch asset cache tmp base expected actual
    [[ "$(uname -s)" == Linux ]] || return 1
    case "$(uname -m)" in
        x86_64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) return 1 ;;
    esac
    cache="$INSTALL_DIR/.setup-tui-v$SCRIPT_VERSION"
    if [[ -f "$cache" && -x "$cache" ]]; then
        TUI_PICKER="$cache"
        return 0
    fi

    asset="setup-tui-linux-$arch"
    base="https://github.com/KARENETT/server/releases/download/v${SCRIPT_VERSION}"
    tmp="$(mktemp -d "$INSTALL_DIR/.setup-tui.XXXXXX" 2>/dev/null)" || return 1
    if curl -fsSL --connect-timeout 3 --max-time 10 -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" 2>/dev/null &&
        expected="$(awk -v asset="$asset" '$2 == asset || $2 == "*" asset { print $1 }' "$tmp/SHA256SUMS")" &&
        [[ "$expected" =~ ^[[:xdigit:]]{64}$ ]] &&
        curl -fsSL --connect-timeout 3 --max-time 10 -o "$tmp/$asset" "$base/$asset" 2>/dev/null &&
        actual="$(sha256sum < "$tmp/$asset")" &&
        [[ "${actual%% *}" == "${expected,,}" ]] &&
        chmod 0755 "$tmp/$asset" &&
        mv -fT -- "$tmp/$asset" "$cache"; then
        TUI_PICKER="$cache"
    fi
    rm -rf -- "$tmp"
    [[ -n "$TUI_PICKER" ]]
}

menu_pick() {
    local builder="$1" prompt="$2" key tail digits='' selected=0 i step
    local rows columns intro_breaks page start=0 active
    local menu_intro='' menu_footer=''
    local -a menu_ids=() menu_labels=() menu_colors=() selectable=()
    "$builder"
    for i in "${!menu_ids[@]}"; do
        if [[ -n "${menu_ids[i]}" ]]; then selectable+=("$i"); fi
    done

    if [[ ! -t 0 || ! -t 1 || -z "${TERM:-}" || "$TERM" == dumb ]]; then
        printf '%s\n\n' "$menu_intro"
        for i in "${!menu_ids[@]}"; do
            if [[ -z "${menu_ids[i]}" ]]; then
                printf '%s\n' "${menu_labels[i]}"
            else
                printf ' %s %s\n' "${menu_ids[i]}" "${menu_labels[i]}"
            fi
        done
        if [[ -n "$menu_footer" ]]; then printf '\n%s\n' "$menu_footer"; fi
        read -rp "${PROMPT_PREFIX} $prompt " choice
        return
    fi

    local picked tone
    if ensure_tui_picker && picked="$(
        {
            printf '%s\0' "$menu_intro" "$prompt" "$menu_footer"
            for i in "${!menu_ids[@]}"; do
                tone=normal
                if [[ -n "${menu_colors[i]}" ]]; then
                    case "${menu_colors[i]}" in
                        "$ACCENT") tone=accent ;;
                        "$YELLOW") tone=warning ;;
                        "$RED") tone=danger ;;
                    esac
                fi
                printf '%s\0' "${menu_ids[i]}" "${menu_labels[i]}" "$tone"
            done
        } | "$TUI_PICKER"
    )"; then
        for i in "${selectable[@]}"; do
            if [[ "$picked" == "${menu_ids[i]}" ]]; then
                choice="$picked"
                return 0
            fi
        done
    fi

    while true; do
        IFS=' ' read -r rows columns < <(stty size 2>/dev/null) || rows=24
        if ((rows == 0)); then rows=24; fi
        intro_breaks="${menu_intro//[^$'\n']/}"
        page=$((rows - ${#intro_breaks} - 5))
        if ((page < 1)); then page=1; fi
        active="${selectable[selected]}"
        if ((active < start)); then start="$active"; fi
        if ((active >= start + page)); then start=$((active - page + 1)); fi
        clear_screen
        printf '%s\n' "$menu_intro"
        for ((i = start; i < start + page && i < ${#menu_ids[@]}; i++)); do
            if [[ -z "${menu_ids[i]}" ]]; then
                printf '%b%s%b\n' "${menu_colors[i]}" "${menu_labels[i]}" "$NC"
            elif [[ "$i" == "$active" ]]; then
                printf '%s▸ %s%s %s\n' "$ACCENT" "$NC" "${menu_ids[i]}" "${menu_labels[i]}"
            else
                printf '%b %s %s%b\n' "${menu_colors[i]}" "${menu_ids[i]}" "${menu_labels[i]}" "$NC"
            fi
        done
        printf '\n%s↑/↓ или номер пункта · Enter — выбрать%s\n' "$GRAY" "$NC"
        if [[ -n "$menu_footer" ]]; then printf '%s\n' "$menu_footer"; fi
        printf '%s %s %s' "$PROMPT_PREFIX" "$prompt" "$digits"
        IFS= read -rsn1 key || return 1
        case "$key" in
            '')
                if [[ -n "$digits" ]]; then
                    choice="$digits"
                else
                    choice="${menu_ids[${selectable[selected]}]}"
                fi
                printf '\n'
                return 0
                ;;
            [0-9])
                if ((${#digits} == 2)); then digits=''; fi
                digits+="$key"
                for i in "${!selectable[@]}"; do
                    if [[ "${menu_ids[${selectable[i]}]}" == "$digits" ]]; then
                        selected="$i"
                        break
                    fi
                done
                ;;
            $'\177'|$'\b') digits="${digits%?}" ;;
            $'\e')
                IFS= read -rsn2 -t 0.15 tail || continue
                case "$tail" in
                    '[A'|'OA') step=-1 ;;
                    '[B'|'OB') step=1 ;;
                    *) continue ;;
                esac
                digits=''
                selected=$(((selected + step + ${#selectable[@]}) % ${#selectable[@]}))
                ;;
            $'\004') return 1 ;;
        esac
    done
}

show_menu() {
    local snapshot name state
    local -A states=([remnanode]=unavailable [caddy]=unavailable [nginx]=unavailable)
    if command -v docker >/dev/null 2>&1 &&
        snapshot="$(docker ps -a --format '{{.Names}} {{.State}}' 2>/dev/null)"; then
        states=([remnanode]=missing [caddy]=missing [nginx]=missing)
        while IFS=' ' read -r name state; do
            case "$name" in
                remnanode|caddy|nginx)
                    if [[ "$state" == running ]]; then states[$name]=running; else states[$name]=stopped; fi
                    ;;
            esac
        done <<< "$snapshot"
    fi
    local -a statuses=()
    for name in remnanode caddy nginx; do
        printf -v state '%-12s %s' "$(t "status_${name}_label")" "$(t "status_${states[$name]}")"
        statuses+=("$state")
    done
    menu_intro="$(menu_frame "KARENET · v${SCRIPT_VERSION} — $(t main_menu_title)" "${statuses[@]}")"
    menu_group category_services
    menu_item 1 "$(t opt_server_settings)" "$ACCENT"
    menu_item 2 "$(t opt_remnanode_settings)" "$ACCENT"
    menu_item 3 "$(t opt_selfsteal_settings)" "$ACCENT"
    menu_item 4 "$(t opt_beszel_install)"
    menu_group category_quick
    menu_item 5 "$(t opt_1)"
    menu_item 6 "$(t opt_2)"
    menu_item 7 "$(t opt_22)" "$YELLOW"
    menu_item 0 "$(t opt_0)"
    menu_footer="${GRAY}$(t quick_launch): ${ACCENT}setup-cli${NC}"
}

show_server_settings_menu() {
    menu_intro="$(menu_frame "KARENET · v${SCRIPT_VERSION} — $(t server_menu_title)")"
    menu_group category_system
    menu_item 1 "$(t opt_3)"
    menu_item 2 "$(t opt_4)"
    menu_item 3 "$(t opt_5)"
    menu_item 4 "$(menu_option_text 6)"
    menu_item 5 "$(menu_option_text 7)"
    menu_group category_security
    menu_item 6 "$(t opt_8)"
    menu_item 7 "$(menu_option_text 9)"
    menu_item 8 "$(menu_option_text 10)"
    menu_item 9 "$(menu_option_text 23)"
    menu_group category_dev
    menu_item 10 "$(t opt_11)"
    menu_item 11 "$(t opt_12)"
    menu_item 12 "$(t opt_13)"
    menu_item 13 "$(t opt_14)"
    menu_group category_performance
    menu_item 14 "$(t opt_15)"
    menu_item 15 "$(menu_option_text 16)"
    menu_group category_misc
    menu_item 16 "$(menu_option_text 21)"
    menu_item 17 "$(t opt_25)"
    menu_item 18 "$(t opt_19)" "$YELLOW"
    menu_item 19 "$(t opt_22)" "$YELLOW"
    menu_item 20 "$(t opt_20)" "$RED"
    menu_item 0 "$(t opt_back)"
}

run_menu_action_and_pause() {
    "$@" || true
    read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1
}

server_settings_menu() {
    local choice
    while true; do
        menu_pick show_server_settings_menu "$(t choose_server_item)" || return 1
        echo ""

        case "$choice" in
            1) run_menu_action_and_pause add_user || return 1 ;;
            2) run_menu_action_and_pause update_system || return 1 ;;
            3) run_menu_action_and_pause install_packages || return 1 ;;
            4) run_menu_action_and_pause toggle_swap || return 1 ;;
            5) run_menu_action_and_pause toggle_ulimits || return 1 ;;
            6) run_menu_action_and_pause setup_ssh || return 1 ;;
            7) run_menu_action_and_pause toggle_firewall || return 1 ;;
            8) run_menu_action_and_pause setup_trafficguard || return 1 ;;
            9) run_menu_action_and_pause setup_ds_guard || return 1 ;;
            10) run_menu_action_and_pause setup_zsh || return 1 ;;
            11) run_menu_action_and_pause setup_bun || return 1 ;;
            12) run_menu_action_and_pause setup_uv || return 1 ;;
            13) run_menu_action_and_pause setup_docker || return 1 ;;
            14) run_menu_action_and_pause setup_xanmod || return 1 ;;
            15) run_menu_action_and_pause toggle_sysctl_hardening || return 1 ;;
            16) run_menu_action_and_pause setup_warp_native || return 1 ;;
            17) run_menu_action_and_pause setup_psiphon || return 1 ;;
            18) run_menu_action_and_pause check_script_updates || return 1 ;;
            19) run_menu_action_and_pause self_update_script --restart-menu || return 1 ;;
            20) run_menu_action_and_pause uninstall_script || return 1 ;;
            0) return 0 ;;
            *) error "$(t invalid_choice)" || true; read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1 ;;
        esac
    done
}

show_remnanode_menu() {
    local state
    state="$(remnanode_service_state)"
    menu_intro="$(menu_frame "KARENET · v${SCRIPT_VERSION} — $(t remnanode_menu_title)")"
    menu_intro+=$'\n\n'"$(remnanode_print_status "$state")"

    case "$state" in
        missing)
            menu_group category_install
            menu_item 1 "$(t opt_remnanode_install)" "$ACCENT"
            ;;
        unavailable)
            menu_group category_monitor
            menu_item 5 "$(t opt_remnanode_status)"
            ;;
        running|restarting|stopped)
            menu_group category_manage
            if [[ "$state" == stopped ]]; then
                menu_item 2 "$(t opt_remnanode_start)"
            else
                menu_item 3 "$(t opt_remnanode_stop)"
                menu_item 4 "$(t opt_remnanode_restart)"
            fi
            menu_group category_monitor
            menu_item 5 "$(t opt_remnanode_status)"
            menu_item 6 "$(t opt_remnanode_logs)"
            menu_group category_updates
            menu_item 7 "$(t opt_remnanode_update)" "$YELLOW"
            ;;
    esac
    menu_item 0 "$(t opt_back)"
}


remnanode_settings_menu() {
    local choice
    while true; do
        menu_pick show_remnanode_menu "$(t choose_remnanode_item)" || return 1
        echo ""
        case "$choice" in
            1) run_menu_action_and_pause setup_remnanode || return 1 ;;
            2) run_menu_action_and_pause remnanode_start || return 1 ;;
            3) run_menu_action_and_pause remnanode_stop || return 1 ;;
            4) run_menu_action_and_pause remnanode_restart || return 1 ;;
            5) run_menu_action_and_pause remnanode_print_status || return 1 ;;
            6) run_menu_action_and_pause remnanode_logs || return 1 ;;
            7) run_menu_action_and_pause remnanode_update || return 1 ;;
            0) return 0 ;;
            *) error "$(t invalid_choice)" || true; read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1 ;;
        esac
    done
}


show_selfsteal_menu() {
    local state
    state="$(selfsteal_service_state)"
    menu_intro="$(menu_frame "KARENET · v${SCRIPT_VERSION} — $(t selfsteal_menu_title)")"
    menu_intro+=$'\n\n'"$(selfsteal_print_status "$state")"

    case "$state" in
        missing)
            menu_group category_install
            menu_item 1 "$(t opt_selfsteal_install)" "$ACCENT"
            ;;
        unavailable)
            menu_group category_monitor
            menu_item 5 "$(t opt_selfsteal_status)"
            ;;
        running|partial|stopped)
            menu_group category_manage
            if [[ "$state" != running ]]; then menu_item 2 "$(t opt_selfsteal_start)"; fi
            if [[ "$state" != stopped ]]; then
                menu_item 3 "$(t opt_selfsteal_stop)"
                menu_item 4 "$(t opt_selfsteal_restart)"
            fi
            menu_item 9 "$(t opt_selfsteal_change_domains)"
            menu_item 10 "$(t opt_selfsteal_change_template)"
            menu_group category_monitor
            menu_item 5 "$(t opt_selfsteal_status)"
            menu_item 6 "$(t opt_selfsteal_logs)"
            menu_item 7 "$(t opt_selfsteal_validate)"
            menu_group category_ssl
            menu_item 8 "$(t opt_selfsteal_cert)"
            ;;
    esac
    menu_item 0 "$(t opt_back)"
}



selfsteal_settings_menu() {
    local choice
    while true; do
        menu_pick show_selfsteal_menu "$(t choose_selfsteal_item)" || return 1
        echo ""
        case "$choice" in
            1) run_menu_action_and_pause setup_caddy_selfsteal || return 1 ;;
            2) run_menu_action_and_pause selfsteal_start || return 1 ;;
            3) run_menu_action_and_pause selfsteal_stop || return 1 ;;
            4) run_menu_action_and_pause selfsteal_restart || return 1 ;;
            5) run_menu_action_and_pause selfsteal_print_status || return 1 ;;
            6) run_menu_action_and_pause selfsteal_logs || return 1 ;;
            7) run_menu_action_and_pause selfsteal_validate_config || return 1 ;;
            8) run_menu_action_and_pause selfsteal_print_certificate_details || return 1 ;;
            9) run_menu_action_and_pause selfsteal_change_domains || return 1 ;;
            10) run_menu_action_and_pause selfsteal_change_template || return 1 ;;
            0) return 0 ;;
            *) error "$(t invalid_choice)" || true; read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1 ;;
        esac
    done
}



main() {
    local choice
    while true; do
        menu_pick show_menu "$(t choose_item)" || return 1
        echo ""
        case "$choice" in
            1) server_settings_menu || continue ;;
            2) remnanode_settings_menu || continue ;;
            3) selfsteal_settings_menu || continue ;;
            4) run_menu_action_and_pause setup_beszel_agent || return 1 ;;
            5)
                run_menu_action_and_pause install_all || return 1
                ;;
            6)
                selective_install || return 1
                ;;
            7)
                self_update_script --restart-menu || true
                read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1
                ;;
            0) exit 0 ;;
            *) error "$(t invalid_choice)" || true; read -rp "${PROMPT_PREFIX} $(t press_enter)" || return 1 ;;
        esac
    done
}



show_help() {
    echo "$(t cli_usage_title)"
    echo
    echo "  sudo setup-cli"
    echo "  sudo setup-cli remnanode [install|status|start|stop|restart|logs|update]"
    echo "  sudo setup-cli selfsteal [install|status|start|stop|restart|logs|validate|cert|template]"
    echo "  sudo setup-cli firewall status"
    echo "  sudo setup-cli [check-updates|update|version]"
}

firewall_status() {
    if ! command -v ufw >/dev/null 2>&1; then
        error "$(t ufw_not_found)"
        return 1
    fi
    ufw status verbose
}

cli_remnanode() {
    local action="${1:-}"
    if (($#)); then shift; fi
    if [[ -z "$action" ]]; then
        if ! remnanode_settings_menu; then
            main
        fi
        return 0
    fi
    case "$action" in
        install|configure|setup) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; setup_remnanode ;;
        status) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_print_status ;;
        start) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_start ;;
        stop) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_stop ;;
        restart) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_restart ;;
        logs) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_logs ;;
        update) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; remnanode_update ;;
        help|-h|--help) show_help ;;
        *) error "$(t cli_unknown_command) $action" || true; show_help; return 2 ;;
    esac
}

cli_selfsteal() {
    local action="${1:-}"
    if (($#)); then shift; fi
    if [[ -z "$action" ]]; then
        if ! selfsteal_settings_menu; then
            main
        fi
        return 0
    fi
    case "$action" in
        install|configure|setup) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; setup_caddy_selfsteal ;;
        status) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_print_status ;;
        start) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_start ;;
        stop) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_stop ;;
        restart) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_restart ;;
        logs) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_logs ;;
        validate) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_validate_config ;;
        cert|certificate) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_print_certificate_details ;;
        template) (($# == 0)) || { error "$(t cli_unexpected_arguments)"; return 1; }; selfsteal_change_template ;;
        help|-h|--help) show_help ;;
        *) error "$(t cli_unknown_command) $action" || true; show_help; return 2 ;;
    esac
}

cli_firewall() {
    local action="${1:-}"
    if (($#)); then shift; fi
    if [[ "$action" == "status" && $# -eq 0 ]]; then
        firewall_status
        return
    fi
    error "$(t cli_unknown_command) firewall ${action:-}" || true
    show_help
    return 2
}

dispatch_cli() {
    local command="${1:-}"
    if (($# == 0)); then
        if [[ "${KARENET_SKIP_STARTUP_UPDATE:-0}" == 1 ]]; then
            unset KARENET_SKIP_STARTUP_UPDATE
        else
            self_update_script --startup || true
        fi
        main
        return
    fi
    if (($#)); then shift; fi

    case "$command" in
        version|--version|-v)
            printf 'KARENET — версия %s\n' "$SCRIPT_VERSION"
            ;;
        help|--help|-h)
            show_help
            ;;
        update|self-update)
            self_update_script
            ;;
        check-updates)
            check_script_updates
            ;;
        remnanode)
            cli_remnanode "$@"
            ;;
        selfsteal)
            cli_selfsteal "$@"
            ;;
        firewall)
            cli_firewall "$@"
            ;;
        *)
            error "$(t cli_unknown_command) $command" || true
            show_help
            return 2
            ;;
    esac
}

# Parse the whole command before redirecting input away from a piped script.
{
    if [[ ! -t 0 ]] && ( : </dev/tty ) 2>/dev/null; then
        dispatch_cli "$@" </dev/tty
    else
        dispatch_cli "$@"
    fi
}

