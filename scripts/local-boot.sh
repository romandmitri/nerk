#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# ================== IMPORTS ===============================

DIR=$(dirname "${BASH_SOURCE[0]}")
source "${DIR}/common/utility.sh"

log_script_start "$0"

# ================== OPTIONS ===============================

COMPOSE=

# http://mywiki.wooledge.org/BashFAQ/035
while :; do
	case $1 in
	--compose=*) COMPOSE=${1#*=} ;;
	*) break ;;
	esac
	shift
done

echo ""
argument_confirm "--compose" "${COMPOSE}" "true"

COMPOSE_FILE=$(docker_compose_file "${COMPOSE}")
export COMPOSE_FILE

prepare_variables
prepare_environment

docker_kill_all
docker_compose_build
service_configure_pre
docker_compose_up
service_configure_post
docker_ps

log_script_end "$0"
