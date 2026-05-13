#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "install-macos.sh must be run on macOS" >&2
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run this installer with sudo" >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
binary_path="/usr/local/sbin/hail-mary"
plist_path="/Library/LaunchDaemons/com.hailmary.proxy.plist"

cd "${repo_root}"
go build -o hail-mary .

install -d -o root -g wheel -m 0755 /usr/local/sbin
install -o root -g wheel -m 0755 hail-mary "${binary_path}"
install -o root -g wheel -m 0644 install/com.hailmary.proxy.plist "${plist_path}"
rm -f hail-mary

launchctl bootout system "${plist_path}" 2>/dev/null || true
launchctl bootstrap system "${plist_path}"
launchctl enable system/com.hailmary.proxy
launchctl kickstart -k system/com.hailmary.proxy

echo "Installed and started com.hailmary.proxy"
echo "Status: sudo launchctl print system/com.hailmary.proxy"
