#!/usr/bin/env bash
# Fails if the working tree, the contents of any commit, or any commit message
# matches a private word list.
#
# The list is deliberately not in this repository: a list committed here would
# publish exactly what it exists to keep out, and git history would keep it even
# after it was deleted. Never add those words to this script or to anything else
# that is committed.
#
#   BANNED_WORDS_FILE   the list, one case-insensitive extended regex per line, with
#                       blank lines and # comments ignored. Defaults to
#                       ~/.config/go-clean-architecture-skill/banned-words.txt
#
# A missing or empty list fails, since passing would mean nothing was checked. It
# reports only where a match is, never the matched text, so that a CI log can't
# reveal the list either.
set -euo pipefail

list=${BANNED_WORDS_FILE:-$HOME/.config/go-clean-architecture-skill/banned-words.txt}
if [ ! -r "$list" ]; then
    echo "FAIL no word list at $list; set BANNED_WORDS_FILE (see this script's header)"
    exit 1
fi

# A shallow clone would scan only its last commit and report a clean history.
if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
    echo "FAIL this is a shallow clone, so the history can't be scanned; fetch all of it"
    exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
grep -Ev '^[[:space:]]*(#|$)' "$list" > "$tmp/patterns" || true
if [ ! -s "$tmp/patterns" ]; then
    echo "FAIL the word list at $list is empty, so nothing would be checked"
    exit 1
fi

# tree prints each file in the working tree that matches the patterns in $1.
tree() {
    git grep --no-color -I -l -i -E --untracked -f "$1" || true
}

# The scan must be able to fail: a pattern this repository certainly contains has
# to match, or a broken scan would report a clean tree.
printf 'mab-go/pinax\n' > "$tmp/probe"
if [ -z "$(tree "$tmp/probe")" ]; then
    echo "FAIL the scan found nothing for a word that must be present, so it is broken"
    exit 1
fi

found=$(tree "$tmp/patterns")
if [ -n "$found" ]; then
    echo "FAIL a listed word appears in the working tree:"
    echo "$found"
    exit 1
fi

commits=0
failed=0
for rev in $(git rev-list --all); do
    commits=$((commits + 1))
    found=$(git grep --no-color -I -l -i -E -f "$tmp/patterns" "$rev" || true)
    if [ -n "$found" ]; then
        echo "FAIL a listed word appears in the contents of commit:"
        echo "$found"
        failed=1
    fi
    # Captured first: under pipefail, grep -q exiting early can SIGPIPE git log and
    # turn a real match into a pass.
    message=$(git log -1 --format=%B "$rev")
    if grep -qiEf "$tmp/patterns" <<<"$message"; then
        echo "FAIL a listed word appears in the message of commit $rev"
        failed=1
    fi
done
if [ "$failed" -ne 0 ]; then
    exit 1
fi
echo "ok   $(wc -l < "$tmp/patterns") patterns, working tree and $commits commit(s) clean"
