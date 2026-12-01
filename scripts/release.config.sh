# shellcheck shell=bash
# Backend settings for scripts/release.sh (sourced, not run).
#
# The release commit writes VERSION, which the Dockerfile reads, so the server
# Render builds from the deploy branch reports its release. Release files:
# server binaries for each platform, the OpenAPI spec, a linux/amd64 deploy
# bundle and SHA256SUMS.

COMPONENT=backend
VERSION_FILES="VERSION"
PLATFORMS="${PLATFORMS:-linux/amd64 linux/arm64 darwin/arm64}"
BINARY="${BINARY:-server}"

# Reuse the project-local tools (make init) instead of installing them again.
prepare_worktree() {
	[ -d "$1/.tools" ] && ln -s "$1/.tools" "$2/.tools"
	return 0
}

bump_version() {
	printf '%s\n' "v$1" >VERSION
}

build_artifacts() {
	local next="$1" out="$2" platform os arch bundle
	for platform in $PLATFORMS; do
		os="${platform%/*}"
		arch="${platform#*/}"
		echo "    $os/$arch"
		CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build \
			-trimpath \
			-ldflags "-s -w -X main.version=$next" \
			-o "$out/$BINARY-$next-$os-$arch" \
			./cmd/server
	done

	cp docs/swagger.json docs/swagger.yaml "$out/"

	bundle="$BINARY-$next"
	mkdir -p "$out/$bundle"
	cp "$out/$BINARY-$next-linux-amd64" "$out/$bundle/$BINARY"
	cp docs/swagger.json docs/swagger.yaml .env.example README.md "$out/$bundle/"
	tar -czf "$out/$bundle.tar.gz" -C "$out" "$bundle"
	rm -rf "${out:?}/$bundle"
}

# make cd:deploy. Render watches the deploy branch and deploys by itself, so a
# merged release PR is already on its way. To roll back, use Render's
# Rollback on an earlier deploy, then fix main and cut a new release.
deploy_release() {
	echo "Render builds and deploys $1 from the deploy branch."
}
