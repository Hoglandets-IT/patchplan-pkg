#!/bin/sh
# Install/upgrade: register the service, but only start it once the agent is registered
# (/etc/patchplan-agent/runner.json exists). Registration is expected to start it.
set -e
config=/etc/patchplan-agent/runner.json
if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    systemctl daemon-reload
    if systemctl is-enabled --quiet patchplan-agent.timer 2>/dev/null; then
        echo 'patchplan-agent: the legacy Patchplan agent timer is enabled; not starting the Go agent.' >&2
    elif [ -s "$config" ]; then
        systemctl enable --now patchplan-agent-go.timer
    else
        echo 'patchplan-agent: register the agent, then run: systemctl enable --now patchplan-agent-go.timer'
    fi
elif command -v rc-update >/dev/null 2>&1; then
    if rc-update show default 2>/dev/null | grep -q '^ *patchplan-agent |'; then
        echo 'patchplan-agent: the legacy Patchplan agent service is enabled; not starting the Go agent.' >&2
    elif [ -s "$config" ]; then
        rc-update add patchplan-agent-go default
        rc-service patchplan-agent-go restart
    else
        echo 'patchplan-agent: register the agent, then run: rc-update add patchplan-agent-go default && rc-service patchplan-agent-go start'
    fi
fi
