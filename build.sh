#! /usr/bin/env bash
set -eEo pipefail

# -E above makes this trap fire for failures inside functions and subshells too, not just at the top level.
trap 'echo -e "\033[33;5mBuild failed on build.sh:$LINENO\033[0m"' ERR

# Everything below runs from the root of the source tree, wherever this script lives and wherever it is run from.
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$ROOT"

# The go.mod for github.com/richardwilkes/genesis must be here, not in a directory above. Workspace mode is turned off
# for the check so that the answer describes this directory alone rather than whatever go.work is in effect.
MODULE_PATH=github.com/richardwilkes/genesis
if ! FOUND_MODULE=$(GOWORK=off go list -m -f '{{.Path}} {{.Dir}}' 2>/dev/null) ||
	[ "${FOUND_MODULE%% *}" != "$MODULE_PATH" ] ||
	[ "$(cd "${FOUND_MODULE#* }" && pwd -P)" != "$(pwd -P)" ]; then
	echo "$ROOT is not the root of the $MODULE_PATH module (go reports: ${FOUND_MODULE:-no module})" >&2
	exit 1
fi

export GOEXPERIMENT=simd

RELEASE="0.0"
while [ $# -gt 0 ]; do
	arg="$1"
	shift
	case "$arg" in
	--all | -a)
		BUILD_GO=1
		BUILD_GEN=1
		FMT=1
		LINT=1
		TEST=1
		RACE=-race
		PACKAGER=1
		SOMETHING=1
		;;
	--most | -m)
		BUILD_GO=1
		BUILD_GEN=1
		FMT=1
		LINT=1
		TEST=1
		PACKAGER=1
		SOMETHING=1
		;;
	--go | -g)
		BUILD_GO=1
		PACKAGER=1
		SOMETHING=1
		;;
	--gen | -G)
		BUILD_GEN=1
		SOMETHING=1
		;;
	--genpkg | -p)
		RUN_GENPKG=1
		SOMETHING=1
		;;
	--fmt | -f)
		FMT=1
		SOMETHING=1
		;;
	--lint | -l)
		LINT=1
		SOMETHING=1
		;;
	--test | -t)
		TEST=1
		SOMETHING=1
		;;
	--race | -r)
		TEST=1
		RACE=-race
		SOMETHING=1
		;;
	--dist | -d)
		if [ -z "$GENESIS_RELEASE" ]; then
			echo "GENESIS_RELEASE must be set" >&2
			exit 1
		fi
		EXTRA_LD_FLAGS="-s -w"
		EXTRA_BUILD_FLAGS="-a -trimpath"
		RELEASE="$GENESIS_RELEASE"
		PACKAGER=1
		DIST=--dist
		BUILD_GO=1
		BUILD_GEN=1
		SOMETHING=1
		;;
	--help | -h)
		echo "$0 [options]"
		echo "  -a, --all     Equivalent to --gen --go --fmt --lint --race"
		echo "  -m, --most    Equivalent to --gen --go --fmt --lint --test"
		echo "  -d, --dist    Create a distribution of the release that GENESIS_RELEASE names"
		echo "  -f, --fmt     Verify the source formatting (gofumpt)"
		echo "  -g, --go      Build the Go code and package it"
		echo "  -G, --gen     Generate the source"
		echo "  -p, --genpkg  Generate the icons and the packaging.yml file"
		echo "  -l, --lint    Run the linters"
		echo "  -r, --race    Run the tests with the race detector"
		echo "  -t, --test    Run the tests"
		echo "  -h, --help    This help text"
		exit 0
		;;
	*)
		echo "Invalid argument: $arg"
		exit 1
		;;
	esac
done

if [ "$SOMETHING"x != "1x" ]; then
	BUILD_GEN=1
	BUILD_GO=1
fi

# Go 1.27+ hard-stamps its own macOS support floor (13.0 as of 1.27) into the intermediate go.o it hands to Apple's
# linker, which makes ld warn "object file (go.o) was built for newer 'macOS' version" on every link that targets 11. Go
# still runs fine on macOS 11, so stamp go.o with the real target instead. GOFLAGS covers the go test and go run links;
# the application's build below passes explicit -ldflags, which override those in GOFLAGS, so EXTRA_LD_FLAGS needs it as
# well.
MACOS_MIN_VERSION=11.0
case "$(go env GOOS)" in
darwin)
	export MACOSX_DEPLOYMENT_TARGET="$MACOS_MIN_VERSION"
	export GOFLAGS="$GOFLAGS -ldflags=-macos=$MACOS_MIN_VERSION"
	EXTRA_LD_FLAGS="$EXTRA_LD_FLAGS -macos=$MACOS_MIN_VERSION"
	;;
windows)
	EXTRA_LD_FLAGS="$EXTRA_LD_FLAGS -H windowsgui"
	;;
esac

LDFLAGS_ALL="-X github.com/richardwilkes/toolbox/v3/xos.AppVersion=$RELEASE $EXTRA_LD_FLAGS"

# The tools need no cgo and always run on this machine.
if [ "$RUN_GENPKG"x == "1x" ]; then
	echo -e "\033[33mGenerating the icons and packaging.yml...\033[0m"
	CGO_ENABLED=0 go run ./cmd/genpkg
fi

if [ "$BUILD_GEN"x == "1x" ]; then
	echo -e "\033[33mGenerating...\033[0m"
	CGO_ENABLED=0 go run ./cmd/enumgen -root "$ROOT"
fi

if [ "$BUILD_GO"x == "1x" ]; then
	# On Windows the app icon and the version info come from a .syso resource object, which the Go linker links in
	# only if it exists when `go build` runs. The packager writes it, so it is run here first. The packaging step at
	# the end writes it again, too late for this build.
	if [ "$PACKAGER"x == "1x" ] && [ "$(go env GOOS)" == "windows" ]; then
		echo -e "\033[33mGenerating Windows resources...\033[0m"
		CGO_ENABLED=0 go run ./cmd/pack --release "$RELEASE"
	fi
	echo -e "\033[33mBuilding the Go code...\033[0m"
	go build -v -buildvcs=true $EXTRA_BUILD_FLAGS -ldflags all="$LDFLAGS_ALL" .
fi

# Both the formatting check and the linters come out of golangci-lint, so whichever of them runs first installs it.
ensure_golangci_lint() {
	if [ -n "$GOLANGCI_LINT" ]; then
		return
	fi
	GOLANGCI_LINT_VERSION=$(curl --head -s https://github.com/golangci/golangci-lint/releases/latest | grep -i location: | sed 's/^.*v//' | tr -d '\r\n')
	TOOLS_DIR=$(go env GOPATH)/bin
	if [ ! -e "$TOOLS_DIR/golangci-lint" ] || [ "$("$TOOLS_DIR/golangci-lint" version 2>&1 | awk '{ print $4 }' || true)x" != "${GOLANGCI_LINT_VERSION}x" ]; then
		echo -e "\033[33mInstalling version $GOLANGCI_LINT_VERSION of golangci-lint into $TOOLS_DIR...\033[0m"
		mkdir -p "$TOOLS_DIR"
		curl -sfL https://golangci-lint.run/install.sh | sh -s -- -b "$TOOLS_DIR" v$GOLANGCI_LINT_VERSION
	fi
	GOLANGCI_LINT="$TOOLS_DIR/golangci-lint"
}

# `golangci-lint run` also enforces the `formatters` section of .golangci.yml, but only for the files it loads.
# `golangci-lint fmt` ignores build constraints, so this pass covers every file, and it prints the actual diff rather
# than a single "not properly formatted" issue per file.
if [ "$FMT"x == "1x" ]; then
	ensure_golangci_lint
	echo -e "\033[33mChecking the formatting of the Go code...\033[0m"
	if ! "$GOLANGCI_LINT" fmt --diff; then
		echo -e "\033[31mRun 'golangci-lint fmt' to apply the formatting shown above.\033[0m" >&2
		exit 1
	fi
	echo "0 issues."
fi

if [ "$LINT"x == "1x" ]; then
	ensure_golangci_lint
	echo -e "\033[33mLinting the Go code...\033[0m"
	"$GOLANGCI_LINT" run
fi

if [ "$TEST"x == "1x" ]; then
	if [ -n "$RACE" ]; then
		echo -e "\033[33mTesting with -race enabled...\033[0m"
	else
		echo -e "\033[33mTesting...\033[0m"
	fi
	# The output is captured before being filtered so that a run in which every package lacks tests, which leaves grep
	# with nothing to print and a failing status, is not reported as a failure.
	TEST_OUTPUT=$(go test $RACE ./...) || {
		echo "$TEST_OUTPUT"
		exit 1
	}
	grep -v "no test files" <<<"$TEST_OUTPUT" || true
fi

# On macOS this makes the application bundle. With --dist it also makes what is given out: a signed and notarized disk
# image there, and an archive of the executable elsewhere.
if [ "$PACKAGER"x == "1x" ]; then
	echo -e "\033[33mPackaging...\033[0m"
	CGO_ENABLED=0 go run ./cmd/pack --release "$RELEASE" $DIST
fi
