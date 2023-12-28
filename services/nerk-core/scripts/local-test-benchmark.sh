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

# ================== BENCHMARKS ===============================

if [ -n "${PACKAGE}" ]; then

	log_script_event "Benchmarks..."
	PACKAGE_PATH="nerk-core/src/${PACKAGE}/..."
	go test "${PACKAGE_PATH}" -cover -coverprofile="${PROFILE_OUT}" -v -bench=.
	log_script_event "...done!"
fi

# ================== END ===============================

log_script_end "$0"
