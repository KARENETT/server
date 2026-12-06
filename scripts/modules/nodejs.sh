#!/bin/bash

# Keep the filename for upgrades from installers that fetch a fixed file list.
setup_bun() {
    if command -v bun >/dev/null 2>&1 || [[ -x "$HOME/.bun/bin/bun" ]]; then
        info "$(t bun_present)"
    else
        log "$(t bun_installing)"
        retry_command "curl -fsSL https://bun.sh/install | bash" || return 1
        check_success "$(t bun_done)"
    fi
    export BUN_INSTALL="$HOME/.bun"
    export PATH="$BUN_INSTALL/bin:$PATH"
}
