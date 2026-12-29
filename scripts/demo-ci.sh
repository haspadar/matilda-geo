#!/usr/bin/env bash
# Install the same pinned container linters for checking and publication.
set -euo pipefail
arch=${1:?Expected amd64 or arm64}
hadolint_version=2.18.0
checkov_version=3.4.20
mise install "hadolint@$hadolint_version"
tools=$(mktemp -d)
trap 'rm -rf "$tools"' EXIT
python3 -m venv "$tools/checkov"
"$tools/checkov/bin/pip" install "checkov==$checkov_version"
export PATH="$tools/checkov/bin:$PATH"
go test -tags democontainer ./cmd/matilda-geo
mise exec "hadolint@$hadolint_version" -- bash scripts/demo-image.sh "$arch"
