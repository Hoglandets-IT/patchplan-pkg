#!/bin/sh
# Pins the bundled Go helper in Runner.ps1, as the server does on download (agent-download.mjs).
# usage: windows-runner.sh <signed exe> <output Runner.ps1>
set -eu
hash=$(sha256sum "$1" | cut -d' ' -f1)
grep -qx '# PATCHPLAN_WINDOWS_INVENTORY' agents/windows/Runner.ps1
mkdir -p "$(dirname "$2")"
sed "s/^# PATCHPLAN_WINDOWS_INVENTORY\$/\$script:inventoryHash = '$hash'/" agents/windows/Runner.ps1 > "$2"
