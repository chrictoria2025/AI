#!/usr/bin/env bash
# Usage: scripts/export.sh <path-to-new-repo-checkout>
# Copies the app + parameterized infra into the new repo.
set -euo pipefail
SRC="$(cd "$(dirname "$0")/../.." && pwd)"; M="$SRC/account-migration"; DST="${1:?target dir}"
mkdir -p "$DST/tf"
cp "$SRC"/main.go "$SRC"/go.mod "$SRC"/go.sum "$SRC"/buildspec.yml "$SRC"/.gitignore "$DST"/
cp "$M/Dockerfile" "$DST/Dockerfile"
cp "$M"/tf/*.tf "$M"/tf/terraform.tfvars.example "$DST/tf/"
mkdir -p "$DST/.github" && cp "$SRC"/.github/CODEOWNERS "$DST/.github/" 2>/dev/null || true
echo "Copied. Do NOT copy the compiled 'main' binary or .claude/settings.local.json."
