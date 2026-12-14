#!/usr/bin/env bash
# Runs the word check on a pull request CI couldn't check: one from a fork or from
# Dependabot, which GitHub gives no secrets. On a pass it sets the pull request's
# words status, which main's ruleset requires before a merge.
#
#   scripts/check-pr-words.sh <pull request number>
#
# The status goes on the head commit as fetched, so anything pushed after the run
# needs a run of its own.
set -euo pipefail

pr=${1:?usage: check-pr-words.sh <pull request number>}
case "$pr" in
    *[!0-9]*)
        echo "FAIL $pr is not a pull request number"
        exit 1
        ;;
esac

ref=refs/pr-words/$pr
trap 'git update-ref -d "$ref" 2>/dev/null || true' EXIT
git fetch --quiet origin "+refs/pull/$pr/head:$ref"
sha=$(git rev-parse "$ref")

# check-words.sh scans every ref, so this scans the pull request's commits too.
scripts/check-words.sh

gh api --silent "repos/{owner}/{repo}/statuses/$sha" -f state=success -f context=words \
    -f description="make words:check passed, run by a maintainer"
echo "ok   pull request $pr: words status set on $sha"
