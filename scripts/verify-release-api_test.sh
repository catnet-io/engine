#!/usr/bin/env bash
# Tests verify-release-api.sh in a throwaway module.
set -euo pipefail

SCRIPT="$(cd "$(dirname "$0")" && pwd)/verify-release-api.sh"
REPO="$(mktemp -d)"
trap 'rm -rf "$REPO"' EXIT
cd "$REPO"

git init -q -b main
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
git config tag.gpgsign false
printf 'module example.com/lib\n\ngo 1.26\n' > go.mod

# release TAG CODE commits a package with the given code and tags it.
release() {
  printf 'package lib\n\n%s\n' "$2" > lib.go
  git add .
  git commit -q --allow-empty -m "$1"
  git tag "$1"
}

check() {
  local want="$1" tag="$2" got=pass
  "$SCRIPT" "$tag" > out.log 2>&1 || got=fail
  if [ "$got" != "$want" ] || { [ "$want" = fail ] && ! grep -q '^ERROR: ' out.log; }; then
    echo "FAIL: $tag: expected $want, got $got"
    cat out.log
    exit 1
  fi
  echo "PASS: $tag: $got"
}

A='func A() {}'
AB="$A
func B() {}"

release v0.1.0 "$A"
check pass v0.1.0 # first release
release v0.1.1 "$A
func internal() {}"
check pass v0.1.1 # no API change
release v0.1.2 "$AB"
check fail v0.1.2 # new function in a patch
check pass HEAD   # only reports, even for the same change
grep -q '^- B: added' out.log
git tag -d v0.1.2 >/dev/null
release v0.2.0-rc.1 "$AB"
check pass v0.2.0-rc.1
release v0.1.3 "$AB"
check fail v0.1.3 # a candidate is not the base of the comparison
git tag -d v0.1.3 >/dev/null
release v0.2.0 "$A"
check pass v0.2.0
release v0.3.0 'func A(int) {}'
check pass v0.3.0 # before 1.0, a minor version may break the API
release v1.0.0 "$A"
check pass v1.0.0
release v1.1.0 'func A(int) {}'
check fail v1.1.0
