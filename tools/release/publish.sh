#!/bin/sh
# Publishes the GitHub release of the tag $1 with the files of the folder
# $2 (dist by default) and the notes of tools/release/notes.md, under which
# GitHub lists what changed since the last release published.
#
# That release is named to it: left to itself, GitHub starts from the last
# tag on the line of $1, and light tags most releases beside main. The first
# release has none before it, and GitHub then lists everything.
#
#	tools/release/publish.sh <tag> [dir]
set -eu
tag=$1
dir=${2:-dist}
notes=$(cd "$(dirname "$0")" && pwd)/notes.md

last=$(gh release list --exclude-drafts --exclude-pre-releases --limit 100 \
	--json tagName,isLatest --jq '.[] | select(.isLatest) | .tagName')

set -- "$tag" "$dir"/* --verify-tag --title "$tag" --notes-file "$notes" --generate-notes
if [ -n "$last" ]; then
	set -- "$@" --notes-start-tag "$last"
fi
case "$tag" in
	*-*) set -- "$@" --prerelease ;;
esac

echo "publish: $tag, what changed since ${last:-the beginning}"
gh release create "$@"
