#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "uninstall-macos.sh must be run on macOS" >&2
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run this uninstaller with sudo" >&2
  exit 1
fi

plist_path="/Library/LaunchDaemons/com.hailmary.proxy.plist"

launchctl bootout system "${plist_path}" 2>/dev/null || true
rm -f "${plist_path}"
rm -f /usr/local/sbin/hail-mary

echo "Uninstalled com.hailmary.proxy"
