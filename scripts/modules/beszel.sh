#!/bin/bash

setup_beszel_agent() (
    local dir=/opt/beszel compose_file=/opt/beszel/docker-compose.yml
    local hub_url key token staged

    if ! docker compose version >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then
        error "$(t beszel_docker_required)"
        return 1
    fi

    if [[ ! -f "$compose_file" ]]; then
        IFS= read -rp "${PROMPT_PREFIX} $(t beszel_hub_prompt): " hub_url || return 1
        IFS= read -rp "${PROMPT_PREFIX} $(t beszel_key_prompt): " key || return 1
        IFS= read -rsp "${PROMPT_PREFIX} $(t beszel_token_prompt): " token || return 1
        printf '\n'
        if [[ ! "$hub_url" =~ ^https?://[^/[:space:]]+[^[:space:]]*$ ||
            ! "$key" =~ [^[:space:]] || ! "$token" =~ [^[:space:]] ]]; then
            error "$(t beszel_invalid_settings)"
            return 1
        fi

        umask 077
        mkdir -p -- "$dir" || return 1
        staged=$(mktemp "$dir/.compose.XXXXXX") || return 1
        trap 'rm -f -- "$staged"' EXIT
        {
            cat <<'EOF'
name: beszel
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
      DISABLE_SSH: "true"
EOF
            printf '      HUB_URL: %s\n      KEY: %s\n      TOKEN: %s\n' \
                "$(beszel_compose_value "$hub_url")" "$(beszel_compose_value "$key")" "$(beszel_compose_value "$token")"
        } > "$staged" || return 1
        docker compose -f "$staged" config --quiet || return 1
        ln -T -- "$staged" "$compose_file" || return 1
    fi

    docker compose -f "$compose_file" up -d --wait || return 1
    info "$(t beszel_started)"
)

beszel_compose_value() {
    local value="$1"
    value="${value//\$/\$\$}"
    printf "'%s'" "${value//\'/\'\'}"
}
