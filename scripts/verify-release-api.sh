#!/usr/bin/env bash
# Refuses a release tag whose number is too small for its Go API changes since
# the last final release: a patch cannot change the API, and from 1.0 on an
# incompatible change needs a new major version.
# With HEAD instead of a tag, it only reports the changes.
# Usage: ./scripts/verify-release-api.sh vX.Y.Z[-prerelease]|HEAD
set -euo pipefail

TAG="${1:?usage: $0 vX.Y.Z[-prerelease]|HEAD}"
APIDIFF="${APIDIFF:-golang.org/x/exp/cmd/apidiff@v0.0.0-20261221221335-b60be12c2001}"

fail() {
  echo "ERROR: $1" >&2
  exit 1
}

# Release candidates are skipped: the final version must account for everything
# that is new to users of the previous final version.
if ! BASE="$(git describe --tags --abbrev=0 --match 'v*' --exclude '*-*' "${TAG}^" 2>/dev/null)"; then
  echo "✓ $TAG is the first release"
  exit 0
fi

WORK="$(mktemp -d)"
trap 'git worktree remove --force "$WORK/old" 2>/dev/null || true
      git worktree remove --force "$WORK/new" 2>/dev/null || true
      rm -rf "$WORK"' EXIT
git worktree add -q --detach "$WORK/old" "$BASE"
git worktree add -q --detach "$WORK/new" "$TAG"

MODULE="$(cd "$WORK/new" && go list -m)"
(cd "$WORK/old" && go run "$APIDIFF" -m -w "$WORK/old.api" "$MODULE")
(cd "$WORK/new" && go run "$APIDIFF" -m -w "$WORK/new.api" "$MODULE")
REPORT="$(go run "$APIDIFF" -m "$WORK/old.api" "$WORK/new.api")"
echo "API changes from $BASE to $TAG:"
echo "${REPORT:-none}"

[[ "$TAG" != HEAD ]] || exit 0

IFS=. read -r MAJOR MINOR PATCH <<<"${TAG#v}"
PATCH="${PATCH%%-*}"
if [[ "$PATCH" != 0 ]] && grep -qiE '^(in)?compatible changes:' <<<"$REPORT"; then
  fail "$TAG changes the API, so it needs at least a new minor version"
fi
if [[ "$MAJOR" != 0 && "$MINOR.$PATCH" != 0.0 ]] && grep -qi '^incompatible changes:' <<<"$REPORT"; then
  fail "$TAG breaks the API, so it needs a new major version"
fi
echo "✓ $TAG fits its API changes"
