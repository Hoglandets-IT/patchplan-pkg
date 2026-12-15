#!/bin/sh
# Unprivileged account for inventory collection (the agent requires it, non-root, no login shell).
set -e
if ! getent passwd patchplan-scan >/dev/null 2>&1; then
    if command -v useradd >/dev/null 2>&1; then
        shell=/usr/sbin/nologin; [ -x "$shell" ] || shell=/bin/false
        useradd --system --user-group --no-create-home --shell "$shell" patchplan-scan
    else # Alpine without shadow
        addgroup -S patchplan-scan
        adduser -S -D -H -s /sbin/nologin -G patchplan-scan patchplan-scan
    fi
    mkdir -p /var/lib/patchplan-agent
    chmod 0700 /var/lib/patchplan-agent
    touch /var/lib/patchplan-agent/owns-scan-account # host removal deletes the account again
fi
