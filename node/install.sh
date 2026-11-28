#!/usr/bin/env bash
set -euo pipefail
umask 077
HERE="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
if [[ ${EUID} -ne 0 ]]; then
  echo "Run with sudo: sudo bash install.sh --name 'GOAL Atlas'" >&2
  exit 1
fi
if [[ ! -r /etc/os-release ]]; then echo "Ubuntu 24.04 LTS is required." >&2; exit 1; fi
source /etc/os-release
if [[ "${ID}" != ubuntu || "${VERSION_ID}" != 24.04 || "$(uname -m)" != x86_64 ]]; then
  echo "This release supports Ubuntu 24.04 LTS on x86_64/amd64 only." >&2
  exit 1
fi
command -v python3 >/dev/null || { echo "Install Ubuntu's python3 package first." >&2; exit 1; }
command -v systemctl >/dev/null || { echo "A systemd VPS is required." >&2; exit 1; }
exec python3 -B "$HERE/node.py" install --bundle "$HERE" "$@"
