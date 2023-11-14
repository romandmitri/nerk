#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

DIR=$(dirname "${BASH_SOURCE[0]}")
source "${DIR}/common/utility.sh"

log_script_start "$0"

DIRECTORY=$(argument_extract "--directory" "$@")
PACKAGE=$(argument_extract "--package" "$@")
PROFILE_OUT=tmp/coverprofile.out
PROFILE_HTML=tmp/coverprofile.html

argument_confirm "--directory" "${DIRECTORY}"
argument_confirm "--package" "${PACKAGE}"

prepare_variables
prepare_environment

log_script_event "Testing..."
echo ""

if [ -n "${PACKAGE}" ]; then
	PACKAGE_PATH="nerk-core/src/${PACKAGE}/..."
	go test "${PACKAGE_PATH}" -cover -coverprofile="${PROFILE_OUT}" -v
else
	# TODO: reidenzon - Do NOT use parallel, leads to race conditions... ya?!
	go test nerk-core/src/... -cover -coverprofile="${PROFILE_OUT}" -parallel 4
fi

log_script_event "...done!"

# ================== COVERAGE ===============================

# Taking a nap to allow for [CTRL]+[C] if only needing test results.
sleep 1s

log_script_event "Coverage..."

go tool cover -func="${PROFILE_OUT}"
go tool cover -html="${PROFILE_OUT}" -o="${PROFILE_HTML}"

log_script_event "...done!"
echo "Profile: $(yellow "file://${DIRECTORY}/tmp/coverprofile.html")"

# ================== BENCHMARKS ===============================

# TODO: reidenzon - Run benchmarks for packages only?!

if [ -n "${PACKAGE}" ]; then

	# Taking a nap to allow for [CTRL]+[C] if only needing test results.
    sleep 1s

	log_script_event "Benchmarks..."
	PACKAGE_PATH="nerk-core/src/${PACKAGE}/..."
	go test "${PACKAGE_PATH}" -cover -coverprofile="${PROFILE_OUT}" -v -bench=.
fi

# ================== END ===============================

log_script_end "$0"