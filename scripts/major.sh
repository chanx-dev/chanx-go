#!/usr/bin/env bash
# Move one module to its next major version: its module path, and every import, require
# and mention of that path in the repository.
#
#   scripts/major.sh layers          # the layers module from /v201 to /v202
#   scripts/major.sh . 301           # the root module to a named major (a new contract)
#
# The major is contract * 100 + api (https://chanx.dev/#versions). Modules move on their
# own: layers can be /v202 while the root is /v201.
#
# Nothing is committed. Commit the result as a breaking change ("feat!: ...") with the
# change that needed it, then scripts/release.sh reads the new major from go.mod.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

MODULES=(layers layers/redis . adapters/gin adapters/echo adapters/fiber)
GOMODS=("${MODULES[@]}" examples docs)

dir="${1:?usage: major.sh MODULE [MAJOR]   (the root module is \".\")}"
dir="${dir%/}"
known=false
for m in "${MODULES[@]}"; do [ "$m" = "$dir" ] && known=true; done
$known || { echo "$dir is not a released module: ${MODULES[*]}" >&2; exit 2; }

old="$(awk '/^module /{print $2}' "$dir/go.mod")"
if [[ "$old" =~ ^(.*)/v([0-9]+)$ ]]; then
	base="${BASH_REMATCH[1]}" from="${BASH_REMATCH[2]}"
else
	base="$old" from=1
fi

to="${2:-$((from + 1))}"
to="${to#v}"
[[ "$to" =~ ^[0-9]+$ ]] || { echo "not a major version: $to" >&2; exit 2; }
if [ "$to" -le "$from" ]; then
	echo "$dir is already at v$from" >&2
	exit 1
fi
if [ "$to" -ge 100 ] && [ $((to % 100)) = 0 ]; then
	echo "v$to has no api number: a major is contract * 100 + api, and api runs from 1 to 99." \
		"A new contract starts at v$((to + 1))" >&2
	exit 1
fi
if [ "$to" != "$((from + 1))" ] && [ $((to % 100)) != 1 ]; then
	echo "v$to skips versions: the next api is v$((from + 1))," \
		"and a new contract starts at api 1 (v$(((from / 100 + 1) * 100 + 1)))" >&2
	exit 1
fi

new="$base/v$to"
export OLD="$old" NEW="$new" TO="$to"

# Every tracked text file that names the path, except history: released changelogs and
# the design notes keep the path they were written with.
files=()
while IFS= read -r f; do
	case "$f" in
	CHANGELOG.md | */CHANGELOG.md | notes/* | go.sum | */go.sum) continue ;;
	esac
	files+=("$f")
done < <(git grep -lI -F "$old" -- . || true)

if [ "${#files[@]}" = 0 ]; then
	echo "nothing names $old" >&2
	exit 1
fi

# The path, when no digit follows it: /v2 is not the start of /v201.
perl -pi -e 's{\Q$ENV{OLD}\E(?![0-9])}{$ENV{NEW}}g' "${files[@]}"

# A go.mod requires a version of the new major; release.sh writes the released one.
for gomod in "${GOMODS[@]}"; do
	perl -pi -e 's{^(\s*(?:require\s+)?\Q$ENV{NEW}\E) v[0-9][^\s]*}{$1 v$ENV{TO}.0.0}' "$gomod/go.mod"
done

for gomod in "${GOMODS[@]}"; do
	(cd "$gomod" && go mod tidy)
done

echo "$old -> $new in ${#files[@]} files"
