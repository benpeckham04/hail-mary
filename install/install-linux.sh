#!/usr/bin/env bash
set -euo pipefail

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "install-linux.sh must be run on Linux" >&2
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run this installer with sudo" >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
binary_path="/usr/local/sbin/hail-mary"
service_path="/etc/systemd/system/hail-mary.service"

cd "${repo_root}"
go build -o hail-mary .

install -d -o root -g root -m 0755 /usr/local/sbin
install -o root -g root -m 0755 hail-mary "${binary_path}"
install -o root -g root -m 0644 install/hail-mary.service "${service_path}"
rm -f hail-mary

systemctl daemon-reload
systemctl enable --now hail-mary.service

echo "Installed and started hail-mary.service"
echo "Status: sudo systemctl status hail-mary.service"
