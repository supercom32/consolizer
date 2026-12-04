#!/usr/bin/env bash
#
# Runs staticcheck and compares its findings with the accepted baseline in scripts/staticcheck_baseline.txt.
#
#   scripts/staticcheck_baseline.sh check    Fails if staticcheck reports any finding that is not in the baseline.
#                                            Baseline findings that have been fixed are listed, so the baseline can
#                                            be shrunk with "update".
#   scripts/staticcheck_baseline.sh update   Writes the current findings as the new baseline.
#
# Findings are compared without line and column numbers, so editing a file does not invalidate its baseline entries.
# A finding that occurs more often than the baseline allows is also reported as new. staticcheck is built with the
# toolchain this module selects, because a staticcheck built with an older Go cannot load the module.

set -euo pipefail

readonly STATICCHECK_VERSION="2025.1.1"
readonly BASELINE_FILE="scripts/staticcheck_baseline.txt"

cd "$(dirname "$0")/.."

collect_findings() {
	local output
	local status=0
	local module_toolchain
	module_toolchain="$(go env GOVERSION)"
	output="$(GOTOOLCHAIN="${module_toolchain}" go run "honnef.co/go/tools/cmd/staticcheck@${STATICCHECK_VERSION}" \
		./... 2>&1)" || status=$?
	if [[ "${status}" -ne 0 && "${status}" -ne 1 ]]; then
		echo "staticcheck failed to run (exit status ${status}):" >&2
		echo "${output}" >&2
		exit "${status}"
	fi
	output="$(grep -v -x 'exit status 1' <<< "${output}" || true)"
	if [[ -z "${output}" ]]; then
		return
	fi
	if grep -v -E '^[^:]+:[0-9]+:[0-9]+: ' <<< "${output}" | grep -q .; then
		echo "staticcheck reported something other than findings:" >&2
		echo "${output}" >&2
		exit 1
	fi
	sed -E 's/^([^:]+):[0-9]+:[0-9]+: /\1: /' <<< "${output}" | LC_ALL=C sort
}

case "${1:-}" in
check)
	temporary_directory="$(mktemp -d)"
	trap 'rm -rf "${temporary_directory}"' EXIT
	collect_findings > "${temporary_directory}/current.txt"
	touch "${BASELINE_FILE}"
	LC_ALL=C comm -13 "${BASELINE_FILE}" "${temporary_directory}/current.txt" > "${temporary_directory}/new.txt"
	LC_ALL=C comm -23 "${BASELINE_FILE}" "${temporary_directory}/current.txt" > "${temporary_directory}/fixed.txt"
	if [[ -s "${temporary_directory}/fixed.txt" ]]; then
		echo "These baseline findings are fixed; run 'make staticcheck-baseline' to remove them from the baseline:"
		cat "${temporary_directory}/fixed.txt"
	fi
	if [[ -s "${temporary_directory}/new.txt" ]]; then
		echo "staticcheck reported new findings:" >&2
		cat "${temporary_directory}/new.txt" >&2
		exit 1
	fi
	echo "staticcheck: no new findings ($(wc -l < "${temporary_directory}/current.txt") accepted in the baseline)."
	;;
update)
	collect_findings > "${BASELINE_FILE}"
	echo "Wrote $(wc -l < "${BASELINE_FILE}") findings to ${BASELINE_FILE}."
	;;
*)
	echo "usage: $0 check|update" >&2
	exit 2
	;;
esac
