#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$repo_root"

if [[ ! -s testacc.env ]] || ! awk '
	/^PROXMOX_VE_API_TOKEN=/ {
		token = substr($0, index($0, "=") + 1)
		sub(/^"/, "", token)
		sub(/"$/, "", token)
	}
	/^PROXMOX_VE_ENDPOINT=/ {
		endpoint = substr($0, index($0, "=") + 1)
		sub(/^"/, "", endpoint)
		sub(/"$/, "", endpoint)
	}
	END {
		exit !(token != "" && endpoint ~ /^https:\/\//)
	}
' testacc.env; then
	printf 'Set PROXMOX_VE_API_TOKEN and an https:// PROXMOX_VE_ENDPOINT in testacc.env first.\n' >&2
	exit 2
fi

printf 'This runs ACME plugin acceptance tests against the configured cluster.\n'
read -r -p 'Continue? [y/N] ' confirmation
case "$confirmation" in
	y|Y|yes|YES) ;;
	*) printf 'Cancelled.\n'; exit 0 ;;
esac

go test ./fwprovider/cluster/acme -run '^TestACMEPluginCredentialAttributesAreProtected$' -count=1
./testacc TestAccResourceACMEDNSPlugin
