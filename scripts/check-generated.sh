#!/usr/bin/env sh
# Regenerates the Ent client, the Swagger docs, docs/problems.json and
# docs/erd.json, then fails if anything under internal/platform/ent or docs changed, or if
# go.mod or go.sum did. That means a schema, handler annotation or problem
# type was edited without running the generators, or the generators left
# the module files untidy. Run from the repository root (make ci:generate
# does).
#
# Locally it also fails on your own uncommitted changes in those paths.
set -eu

make --no-print-directory orm:gen swagger:gen >/dev/null
# On its own line: it reads the Ent code that orm:gen has just written.
make --no-print-directory erd:gen >/dev/null

drift="$(git status --porcelain -- internal/platform/ent docs go.mod go.sum)"
if [ -n "$drift" ]; then
	echo "Generated files are out of date. Run 'make orm:gen swagger:gen erd:gen' and commit:"
	echo "$drift"
	exit 1
fi
echo "Ent client, Swagger, problems.json and erd.json match their sources."
