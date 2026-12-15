#!/bin/sh
# Stop the agent on removal only. deb passes "remove", rpm passes 0, apk (pre-deinstall) passes nothing.
case "${1:-remove}" in
    remove|purge|0) ;;
    *) exit 0 ;; # upgrade
esac
if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    systemctl disable --now patchplan-agent-go.timer patchplan-agent-go.service 2>/dev/null || true
elif command -v rc-service >/dev/null 2>&1; then
    rc-service patchplan-agent-go stop 2>/dev/null || true
    rc-update del patchplan-agent-go default 2>/dev/null || true
fi
exit 0
