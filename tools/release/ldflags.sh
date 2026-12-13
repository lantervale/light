#!/bin/sh
# ldflags.sh prints the -X flags that stamp a build of light with its
# version, its commit and the commit's date, as a release's are (the
# ldflags of .goreleaser.yaml): light --version names them. Run from the
# checkout; "version" prints the version alone.
set -eu

version=$(git describe --tags --always --dirty | sed 's/^v//')
if [ "${1:-}" = version ]; then
	echo "$version"
	exit 0
fi
commit=$(git rev-parse HEAD)
date=$(git log -1 --format=%cI)
echo "-X main.version=$version -X main.commit=$commit -X main.date=$date"
