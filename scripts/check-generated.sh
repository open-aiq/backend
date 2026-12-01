#!/usr/bin/env sh
# Regenerates the Ent client, the Swagger docs and docs/problems.json, then
# fails if anything under internal/platform/ent or docs changed. That means
# a schema, handler annotation or problem type was edited without running
# the generators. Run from the repository root (make ci:generate does).
#
# Locally it also fails on your own uncommitted changes in those folders.
set -eu

make --no-print-directory orm:gen swagger:gen >/dev/null

drift="$(git status --porcelain -- internal/platform/ent docs)"
if [ -n "$drift" ]; then
	echo "Generated files are out of date. Run 'make orm:gen swagger:gen' and commit:"
	echo "$drift"
	exit 1
fi
echo "Ent client, Swagger and problems.json match their sources."
