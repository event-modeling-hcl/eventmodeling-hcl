#!/usr/bin/env sh
# Prepare release VERSION: date the CHANGELOG.md [Unreleased] notes and move
# every pinned release reference to VERSION. Checks all inputs before it edits
# a file, so a failed check leaves the checkout unchanged.

set -eu

fail() {
  printf 'prepare-release: %s\n' "$*" >&2
  exit 1
}

if [ $# -ne 1 ]; then
  printf 'usage: %s vMAJOR.MINOR.PATCH\n' "$0" >&2
  exit 2
fi

version=$1
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$(git -C "$script_dir" rev-parse --show-toplevel)"

sh "$script_dir/require-stable-tag.sh" "$version"

if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
  fail "tag $version already exists"
fi

latest=$(git tag --list 'v*' --sort=-v:refname |
  grep -E '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$' | head -n 1)
if [ -n "$latest" ] &&
  [ "$(printf '%s\n%s\n' "$latest" "$version" | sort -V | tail -n 1)" != "$version" ]; then
  fail "$version must be newer than the latest release tag $latest"
fi

grep -Fqx '## [Unreleased]' CHANGELOG.md || fail 'CHANGELOG.md has no "## [Unreleased]" heading'
if grep -Fq "## [$version]" CHANGELOG.md; then
  fail "CHANGELOG.md already has a $version section"
fi
notes=$(awk '$0 == "## [Unreleased]" { found = 1; next } found && /^## \[/ { exit } found && NF { print }' CHANGELOG.md)
[ -n "$notes" ] || fail 'CHANGELOG.md has no notes under [Unreleased]'

spec=$(sed -n 's/^const Spec = "\(.*\)"$/\1/p' internal/version/version.go)
[ -n "$spec" ] || fail 'internal/version/version.go declares no Spec constant'
spec_re=$(printf '%s' "$spec" | sed 's/\./\\./g')

semver='v[0-9]+\.[0-9]+\.[0-9]+'
bare_semver='[0-9]+\.[0-9]+\.[0-9]+'

# rewrites ACTION runs ACTION FILE PATTERN REPLACEMENT for every pinned release
# reference. PATTERN is an extended regular expression without "|".
rewrites() {
  "$1" Makefile '(-X main\.buildVersion=)'"$semver" '\1'"$version"
  "$1" Makefile "'emhcl $semver'" "'emhcl $version'"
  # Also requires the README to name the Specification version in version.Spec.
  "$1" README.md '^(`emhcl` )'"$semver"'( implements Event Modeling HCL Specification '"$spec_re"'\.)' '\1'"$version"'\2'
  "$1" README.md '(cmd/emhcl@)'"$semver" '\1'"$version"
  "$1" README.md "emhcl_${bare_semver}_" "emhcl_${version#v}_"
  "$1" architecture-guide.md '^(The code at release )'"$semver"'( does not follow)' '\1'"$version"'\2'
}

require() {
  grep -Eq -- "$2" "$1" || fail "$1 has no line matching $2; update it or scripts/prepare-release.sh"
}

# replace writes through the original file to keep its mode.
replace() {
  temporary=$(mktemp)
  sed -E "s|$2|$3|g" "$1" >"$temporary"
  cat "$temporary" >"$1"
  rm -f "$temporary"
}

rewrites require

rewrites replace
temporary=$(mktemp)
awk -v heading="## [$version] - $(date +%Y-%m-%d)" \
  '{ print } $0 == "## [Unreleased]" { print ""; print heading }' CHANGELOG.md >"$temporary"
cat "$temporary" >CHANGELOG.md
rm -f "$temporary"

printf 'Prepared %s (Specification %s): CHANGELOG.md, Makefile, README.md, architecture-guide.md.\n' "$version" "$spec"
