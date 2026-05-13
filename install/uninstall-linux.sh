#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "uninstall-linux.sh must be run on Linux" >&2
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run this uninstaller with sudo" >&2
  exit 1
fi

systemctl disable --now hail-mary.service 2>/dev/null || true
rm -f /etc/systemd/system/hail-mary.service
rm -f /usr/local/sbin/hail-mary
systemctl daemon-reload

echo "Uninstalled hail-mary.service"
