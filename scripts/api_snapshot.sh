#!/usr/bin/env bash
#
# Records or checks the exported API of every consolizer library package.
#
#   scripts/api_snapshot.sh check    Fails if any package's API differs from its snapshot in api/. Incompatible
#                                    changes are listed by apidiff; any other difference asks for a new snapshot.
#   scripts/api_snapshot.sh update   Writes a new snapshot of every package to api/.
#
# Each package has two snapshot files: <name>.apidiff, apidiff's export data used to classify changes as compatible
# or incompatible, and <name>.txt, the "go doc -all" listing kept for reviewing API changes in a diff.

set -euo pipefail

readonly APIDIFF_VERSION="v0.0.0-20261201173642-769317750722"
readonly MODULE_PATH="github.com/supercom32/consolizer"
readonly SNAPSHOT_DIRECTORY="api"
readonly PACKAGES=(
	"."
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
		echo "$1"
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
	local temporary_directory
	temporary_directory="$(mktemp -d)"
	trap 'rm -rf "${temporary_directory}"' RETURN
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
		local report
		report="$(run_apidiff -incompatible "${snapshot_file}" "$(import_path "${package}")")"
		if [[ -n "${report}" ]]; then
			echo "Incompatible API changes in $(import_path "${package}"):" >&2
			echo "${report}" >&2
			is_failed=1
		fi
		write_doc_listing "${package}" "${temporary_directory}/${name}.txt"
		if ! diff -u "${SNAPSHOT_DIRECTORY}/${name}.txt" "${temporary_directory}/${name}.txt" \
			> "${temporary_directory}/${name}.diff"; then
			echo "The API of $(import_path "${package}") differs from its snapshot:" >&2
			cat "${temporary_directory}/${name}.diff" >&2
			echo "If the change is intended, run 'make api-snapshot' and commit the result." >&2
			is_failed=1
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
