#!/usr/bin/env bash
#
# Records or checks the exported API of every consolizer library package.
#
#   scripts/api_snapshot.sh check    Fails if any package's API has an incompatible change compared with its
#                                    snapshot in api/, such as a removal or a changed signature. Compatible changes,
#                                    such as additions, are listed but do not fail.
#   scripts/api_snapshot.sh update   Writes a new snapshot of every package to api/.
#
# The snapshot holds the API of the last release, so between releases every addition since then is listed. It is
# updated when a release is tagged. Each package has two snapshot files: <name>.apidiff, apidiff's export data used to
# classify changes, and <name>.txt, the "go doc -all" listing kept for reviewing API changes in a diff.

set -euo pipefail

readonly APIDIFF_VERSION="v0.0.0-20261201173642-769317750722"
readonly MODULE_PATH="github.com/supercom32/consolizer"
readonly SNAPSHOT_DIRECTORY="api"
readonly PACKAGES=(
	"."
	"backend"
	"backend/conformance"
	"backend/memorybackend"
	"backend/tcellbackend"
	"constants"
	"math"
	"memory"
	"recast"
	"scrambler"
	"stringformat"
	"types"
)

cd "$(dirname "$0")/.."

run_apidiff() {
	GOTOOLCHAIN=auto go run "golang.org/x/exp/cmd/apidiff@${APIDIFF_VERSION}" "$@"
}

snapshot_name() {
	if [[ "$1" == "." ]]; then
		echo "consolizer"
	else
		echo "${1//\//_}"
	fi
}

import_path() {
	if [[ "$1" == "." ]]; then
		echo "${MODULE_PATH}"
	else
		echo "${MODULE_PATH}/$1"
	fi
}

write_doc_listing() {
	go doc -all "$(import_path "$1")" > "$2"
}

update_snapshots() {
	mkdir -p "${SNAPSHOT_DIRECTORY}"
	for package in "${PACKAGES[@]}"; do
		local name
		name="$(snapshot_name "${package}")"
		run_apidiff -w "${SNAPSHOT_DIRECTORY}/${name}.apidiff" "$(import_path "${package}")"
		write_doc_listing "${package}" "${SNAPSHOT_DIRECTORY}/${name}.txt"
		echo "Recorded the API of $(import_path "${package}")."
	done
}

check_snapshots() {
	local is_failed=0
	for package in "${PACKAGES[@]}"; do
		local name
		name="$(snapshot_name "${package}")"
		local snapshot_file="${SNAPSHOT_DIRECTORY}/${name}.apidiff"
		if [[ ! -f "${snapshot_file}" ]]; then
			echo "No API snapshot for $(import_path "${package}"); run 'make api-snapshot'." >&2
			is_failed=1
			continue
		fi
		local incompatible_report
		incompatible_report="$(run_apidiff -incompatible "${snapshot_file}" "$(import_path "${package}")")"
		if [[ -n "${incompatible_report}" ]]; then
			echo "Incompatible API changes in $(import_path "${package}") since the snapshot:" >&2
			echo "${incompatible_report}" >&2
			is_failed=1
			continue
		fi
		local full_report
		full_report="$(run_apidiff "${snapshot_file}" "$(import_path "${package}")")"
		if [[ -n "${full_report}" ]]; then
			echo "Compatible API changes in $(import_path "${package}") since the snapshot:"
			echo "${full_report}"
		fi
	done
	return "${is_failed}"
}

case "${1:-}" in
check)
	check_snapshots
	;;
update)
	update_snapshots
	;;
*)
	echo "usage: $0 check|update" >&2
	exit 2
	;;
esac
