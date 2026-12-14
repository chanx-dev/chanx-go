#!/usr/bin/env bash
# Version every module that changed, each on its own; CI tags them once main is green:
#
#   scripts/release.sh                 # versions from the commits since each module's last tag
#   scripts/release.sh --dry-run       # print the versions and changelogs, change nothing
#   scripts/release.sh layers=2.1.0    # force a module's version (root is ".")
#   scripts/release.sh --pending       # each released version not tagged yet
#   scripts/release.sh --notes TAG     # print the release notes of a tag
#
# A module releases when a feat, fix, perf or breaking commit touched its directory
# since its last tag (vX.Y.Z for the root, layers/vX.Y.Z...): fix and perf bump the patch,
# feat the minor.
#
# The major is contract * 100 + api (https://chanx.dev/#versions) and is read from the
# module path in go.mod. A breaking commit releases the next major once scripts/major.sh
# has moved the path, and is refused until then, as is a major that ends in 00.
#
# Every go.mod then requires the latest version of this repo's modules, each released
# module gets <dir>/CHANGELOG.md, and one signed "chore(release): ..." commit carries
# them all. Nothing is tagged here: a pushed Go tag is published for good, so release.yml
# tags the versions --pending lists once CI passes on that commit.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# In dependency order, so a dependency is always tagged before what requires it.
MODULES=(layers layers/redis . adapters/gin adapters/echo adapters/fiber)
GOMODS=("${MODULES[@]}" examples docs)

# Paths a module's history ignores: the modules nested inside it, and the examples
# module and go.work, which are never released.
excludes() {
	case "$1" in
	.) echo layers adapters examples go.work ;;
	layers) echo layers/redis ;;
	esac
}

prefix() { [ "$1" = . ] && echo "v" || echo "$1/v"; }
import_path() { awk '/^module /{print $2}' "$1/go.mod"; }

last_tag() { git describe --tags --abbrev=0 --match "$(prefix "$1")[0-9]*" "${2:-HEAD}" 2>/dev/null || true; }

pathspec() {
	local ex
	echo "$1"
	for ex in $(excludes "$1"); do echo ":!$ex"; done
}

cliff_paths() {
	local ex
	if [ "$1" = . ]; then echo "--include-path=**"; else echo "--include-path=$1/**"; fi
	for ex in $(excludes "$1"); do echo "--exclude-path=$ex" "--exclude-path=$ex/**"; done
}

# The major a module path names: N for .../vN, and 1 for a path without the suffix,
# which also covers 0.x.
path_major() {
	local path
	path="$(import_path "$1")"
	if [[ "$path" =~ /v([0-9]+)$ ]]; then echo "${BASH_REMATCH[1]}"; else echo 1; fi
}

# A version a module may release: the major its path names, with an api number.
check_version() {
	local dir="$1" version="$2" major want
	major="${version%%.*}"
	want="$(path_major "$dir")"
	if [ "$major" -ge 100 ] && [ $((major % 100)) = 0 ]; then
		echo "$dir: $version has no api number: the major is contract * 100 + api," \
			"and api runs from 1 to 99" >&2
		return 1
	fi
	if [ "$major" -ge 2 ] && [ "$major" != "$want" ] || { [ "$major" -lt 2 ] && [ "$want" -ge 2 ]; }; then
		echo "$dir: $version does not match its module path $(import_path "$dir");" \
			"scripts/major.sh $dir moves the path" >&2
		return 1
	fi
}

next_version() {
	local dir="$1" last="$2" commits major minor patch want breaking=false
	commits="$(git log "${last:+$last..}HEAD" --format='%s%n%b' -- $(pathspec "$dir"))"
	if [ -z "$last" ]; then
		echo 0.1.0
		return
	fi
	IFS=. read -r major minor patch <<<"${last##*v}"
	want="$(path_major "$dir")"
	grep -qE '^[a-z]+(\([^)]*\))?!:|^BREAKING CHANGE' <<<"$commits" && breaking=true
	if [ "$major" = 0 ]; then
		if $breaking; then
			echo "0.$((minor + 1)).0"
		elif grep -qE '^feat(\([^)]*\))?:' <<<"$commits"; then
			echo "0.$((minor + 1)).0"
		elif grep -qE '^(fix|perf)(\([^)]*\))?:' <<<"$commits"; then
			echo "0.$minor.$((patch + 1))"
		fi
		return
	fi
	if [ "$want" -gt "$major" ]; then
		# The path moved: the next api, or api 1 of a new contract (2 -> 201, 201 -> 301).
		if [ "$want" != "$((major + 1))" ] && [ $((want % 100)) != 1 ]; then
			echo "$dir: the module path is at v$want, but the last release is $last:" \
				"the next api is v$((major + 1)), and a new contract starts at api 1" >&2
			return 1
		fi
		if ! $breaking; then
			echo "$dir: the module path moved to v$want without a breaking commit;" \
				"mark the commit that moved it (feat!: ...)" >&2
			return 1
		fi
		echo "$want.0.0"
	elif [ "$want" -lt "$major" ]; then
		echo "$dir: the module path is at v$want, behind the last release $last" >&2
		return 1
	elif $breaking; then
		echo "$dir: a breaking change needs the next major, and in Go that is a new module" \
			"path: run scripts/major.sh $dir (make major MODULE=$dir), or keep the API compatible" >&2
		return 1
	elif grep -qE '^feat(\([^)]*\))?:' <<<"$commits"; then
		echo "$major.$((minor + 1)).0"
	elif grep -qE '^(fix|perf)(\([^)]*\))?:' <<<"$commits"; then
		echo "$major.$minor.$((patch + 1))"
	fi
}

# git-cliff drops a tag whose commit is outside --include-path (a release commit that
# never touched the module), so each section is rendered from an explicit range. A
# lone commit id is the range from the first commit; a tag name there is refused.
section() {
	local dir="$1" from="$2" to="$3" tag="$4" range
	range="$(git rev-parse "$to^{commit}")"
	[ -n "$from" ] && range="$from..$range"
	git cliff "$range" $(cliff_paths "$dir") --tag-pattern "^$(prefix "$dir")[0-9]" \
		--tag "$tag" --strip header 2>/dev/null
}

changelog() {
	local dir="$1" next="$2" tags prev="" tag out=""
	tags="$(git tag --list "$(prefix "$dir")[0-9]*" --sort=v:refname)"
	for tag in $tags; do
		out="$(section "$dir" "$prev" "$tag" "$tag")${out:+$'\n\n'$out}"
		prev="$tag"
	done
	if [ -n "$next" ]; then
		out="$(section "$dir" "$prev" HEAD "$next")${out:+$'\n\n'$out}"
	fi
	printf '# Changelog\n\n%s\n' "$out"
}

# The version at the top of each module's CHANGELOG.md, when it has no tag yet.
pending() {
	local dir version tag
	for dir in "${MODULES[@]}"; do
		[ -f "$dir/CHANGELOG.md" ] || continue
		version="$(grep -m1 -oE '^## [0-9]+\.[0-9]+\.[0-9]+' "$dir/CHANGELOG.md" | cut -c4-)"
		tag="$(prefix "$dir")$version"
		[ -z "$version" ] || git rev-parse -q --verify "refs/tags/$tag" >/dev/null || echo "$tag"
	done
	return 0
}

if [ "${1:-}" = --pending ]; then
	pending
	exit 0
fi

if [ "${1:-}" = --notes ]; then
	tag="${2:?usage: release.sh --notes TAG}"
	dir="${tag%v*}"
	dir="${dir%/}"
	dir="${dir:-.}"
	# Before CI tags it, the version's notes run up to HEAD.
	ref="$tag" from_ref="$tag^"
	if ! git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
		ref=HEAD from_ref=HEAD
	fi
	section "$dir" "$(last_tag "$dir" "$from_ref")" "$ref" "$tag"
	exit 0
fi

DRY=false
FORCED=()
for arg in "$@"; do
	case "$arg" in
	--dry-run) DRY=true ;;
	*=*) FORCED+=("$arg") ;;
	*) echo "unknown argument: $arg" >&2 && exit 2 ;;
	esac
done

forced() {
	local arg
	for arg in ${FORCED[@]+"${FORCED[@]}"}; do
		[ "${arg%%=*}" = "$1" ] && echo "${arg#*=}"
	done
	return 0
}

PENDING="$(pending)"
if [ -n "$PENDING" ]; then
	echo "not tagged yet, push main and let release.yml tag it first:" >&2
	echo "$PENDING" >&2
	exit 1
fi

# LAST[i], NEXT[i] and TAG[i] belong to MODULES[i]; NEXT is empty when it does not release.
LAST=() NEXT=() TAG=()
for i in "${!MODULES[@]}"; do
	dir="${MODULES[$i]}"
	LAST[i]="$(last_tag "$dir")"
	version="$(forced "$dir")"
	version="${version:-$(next_version "$dir" "${LAST[i]}")}"
	NEXT[i]="${version#v}"
	[ -z "${NEXT[i]}" ] || check_version "$dir" "${NEXT[i]}"
	TAG[i]="$(prefix "$dir")${NEXT[i]}"
	if [ -n "${NEXT[i]}" ] && [ "${TAG[i]}" = "${LAST[i]}" ]; then
		echo "${TAG[i]} is already released" >&2
		exit 1
	fi
done

if [ -z "$(printf '%s' "${NEXT[@]}")" ]; then
	echo "nothing to release: no feat, fix, perf or breaking commits since the last tags" >&2
	exit 1
fi

if $DRY; then
	for i in "${!MODULES[@]}"; do
		if [ -n "${NEXT[i]}" ]; then
			printf '%-16s %s -> %s\n' "${MODULES[$i]}" "${LAST[i]:-none}" "${TAG[i]}"
		fi
	done
	for i in "${!MODULES[@]}"; do
		if [ -n "${NEXT[i]}" ]; then
			echo
			section "${MODULES[$i]}" "${LAST[i]}" HEAD "${TAG[i]}"
		fi
	done
	exit 0
fi

if [ -n "$(git status --porcelain)" ]; then
	echo "working tree not clean" >&2
	exit 1
fi
if [ "$(git rev-parse --abbrev-ref HEAD)" != main ]; then
	echo "not on main" >&2
	exit 1
fi
git fetch -q origin main
if ! git merge-base --is-ancestor origin/main HEAD; then
	echo "main is behind origin/main" >&2
	exit 1
fi

for gomod in "${GOMODS[@]}"; do
	for i in "${!MODULES[@]}"; do
		path="$(import_path "${MODULES[$i]}")"
		version="${NEXT[i]:-${LAST[i]##*v}}"
		if [ -n "$version" ] && grep -q "^\s*$path v" "$gomod/go.mod"; then
			(cd "$gomod" && go mod edit -require="$path@v$version")
		fi
	done
done

SUMMARY=""
for i in "${!MODULES[@]}"; do
	[ -z "${NEXT[i]}" ] && continue
	dir="${MODULES[$i]}"
	changelog "$dir" "${TAG[i]}" >"$dir/CHANGELOG.md"
	SUMMARY="${SUMMARY:+$SUMMARY, }$([ "$dir" = . ] && echo chanx || echo "$dir") ${NEXT[i]}"
done

git add -A
git commit -S -m "chore(release): $SUMMARY"
echo "committed chore(release): $SUMMARY"
echo "push main; release.yml tags it once CI passes"
