#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

bash -n .devcontainer/post-attach.sh

test -f .devcontainer/devcontainer.json
test -f .devcontainer/Dockerfile
test -f .devcontainer/post-attach.sh

grep -Eq 'FROM golang:[^[:space:]]+@sha256:[0-9a-f]{64}' .devcontainer/Dockerfile
grep -q 'GOLANGCI_LINT_VERSION=' Makefile
grep -q 'version: v2\.' .github/workflows/golangci-lint.yml
grep -q 'dev_overrides' .devcontainer/post-attach.sh
grep -q '"bpg/proxmox"' .devcontainer/post-attach.sh
grep -q 'postCreateCommand' .devcontainer/devcontainer.json
grep -q 'postAttachCommand' .devcontainer/devcontainer.json

printf 'Devcontainer validation passed.\n'
