#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

DIR=$(dirname "${BASH_SOURCE[0]}")
source "${DIR}/utility-color.sh"
source "${DIR}/utility-log.sh"

# TODO: reidenzon - Use [argument_extract] instead!
function argument_confirm() {

	KEY="$1"
	VALUE="$2"
	IS_EXPECTED="$3"

	echo "Argument ${KEY}=$(yellow "${VALUE}")"

	if [ "${IS_EXPECTED}" = "true" ]; then
		if [ -z "${VALUE}" ]; then
			echo "Missing! $(red_light "${KEY}")"
			exit 1
		fi
	fi
}

function argument_extract() {
	# http://mywiki.wooledge.org/BashFAQ/035
	# https://www.cyberciti.biz/tips/bash-shell-parameter-substitution-2.html

	KEY="$1"
	IS_EXPECTED="$2"

	for ARG in "$@"
	do
		case $ARG in
		$KEY=*)
			echo "${ARG#*=}"
			return
			;;
		esac
	done
}

function prepare_variables() {

	log_script_event "Variables..."

	PATH_ROOT="$(pwd)"
	export PATH_ROOT

	# The following OWNER_USER/GROUP ids are taken from the HOST system and are switched to
	# from within some containers. This prevents ROOT ownership of content generated within the container.
	# This is specifically useful for content generated into shared volumes that appear on the host machine.
	OWNER_USER=$(id -u)
	OWNER_GROUP=$(id -g)

	echo "Path... $(yellow "${PATH_ROOT}")"
	echo "Owner... $(yellow "${OWNER_USER}"):$(yellow "${OWNER_GROUP}") in $(yellow "${HOST_OS}")"

	BUILD_ARGS_OWNER="--build-arg OWNER_USER=${OWNER_USER} --build-arg OWNER_GROUP=${OWNER_GROUP}"
	export BUILD_ARGS_OWNER

	# https://docs.docker.com/compose/reference/envvars/#compose_project_name
	export COMPOSE_PROJECT_NAME="nerk"
}

function prepare_environment() {
  log_script_event "Environment..."
  touch "${PATH_ROOT}/scripts/common/secrets/nerk-secrets.env"
}

function cat_file_env() {
	FILE="$1"

	log_script_event "cat_file_env"
	echo "File... $(yellow "${FILE}")"

	# https://github.com/koalaman/shellcheck/wiki/SC2013
	grep -v '^ *#' <"${FILE}" | while IFS= read -r LINE; do
		KEY="$(cut -d'=' -f1 <<<"${LINE}")"
		VALUE="$(cut -d'=' -f2 <<<"${LINE}")"
		echo "$(cyan "${KEY}")=$(yellow_light "${VALUE}")"
	done

	echo ""
}

function docker_kill_all() {

	log_script_event "Killing ALL [${COMPOSE_PROJECT_NAME}] containers..."
	CONTAINER_COUNT=$(docker ps -q --filter "name=^${COMPOSE_PROJECT_NAME}" | wc -l)
	echo "Count... $(yellow "${CONTAINER_COUNT}")"

	if [ "${CONTAINER_COUNT}" -gt 0 ]; then
		docker kill $(docker ps -q --filter "name=^${COMPOSE_PROJECT_NAME}") || true
	fi

#	echo "Data..."
#	docker container rm nerk-database || true
}

function docker_compose_file() {
	case "${COMPOSE}" in
	local) VALUE="local-docker-compose.yml" ;;
	server) VALUE="server-docker-compose.yml" ;;
	esac
	echo "${VALUE}"
}

function docker_compose_build() {

	echo "File... $(yellow "${COMPOSE_FILE}")"
	echo "Project... $(yellow "${COMPOSE_PROJECT_NAME}")"
	echo "Profile... $(yellow "${COMPOSE_PROFILE}")"
	echo "Args... $(yellow "${BUILD_ARGS_OWNER}")"
	echo ""

	(cd "${PATH_ROOT}/scripts" && docker compose "--file=${COMPOSE_FILE}" "--project-name=${COMPOSE_PROJECT_NAME}" "--profile=${COMPOSE_PROFILE}" build ${BUILD_ARGS_OWNER})
}

function docker_compose_up() {

	COMPOSE_PROFILE="$1"

	echo "File... $(yellow "${COMPOSE_FILE}")"
	echo "Project... $(yellow "${COMPOSE_PROJECT_NAME}")"
	echo "Profile... $(yellow "${COMPOSE_PROFILE}")"
	echo ""

	(cd "${PATH_ROOT}/scripts" && docker compose "--file=${COMPOSE_FILE}" "--project-name=${COMPOSE_PROJECT_NAME}" "--profile=${COMPOSE_PROFILE}" up --detach --no-build)
}

function docker_ps() {
	log_script_event "Containers..."
	docker ps --size --filter "name=^${COMPOSE_PROJECT_NAME}"
}

function make_target() {
	MAKE_TARGET="$1"

	echo "-"
	echo -n "Make... $(cyan "${MAKE_TARGET}")... "

	if make_target_exists "${MAKE_TARGET}"; then
		green "FOUND"
		echo "Calling..."
		echo ""
#		(cd "${PATH_ROOT}" && make "${MAKE_TARGET}") || true
		(cd "${PATH_ROOT}" && make "${MAKE_TARGET}")
	else
		yellow "MISSING"
	fi

	echo "-"
}

# https://stackoverflow.com/questions/23849953/how-to-check-existence-of-the-target-in-a-makefile
function make_target_exists() {
	MAKE_TARGET="$1"
	MAKE_TARGET_RECON=$(make --makefile="${PATH_ROOT}/Makefile" -n "${MAKE_TARGET}" 2>&1 | grep -c "...no target?!")
	[[ "${MAKE_TARGET_RECON}" -eq 0 ]]
}

function service_configure_pre() {
	log_script_event "Configure (PRE)..."
#	make_target nerk-dash-local-configure-pre || true
#	make_target nerk-web-local-configure-pre || true
}

function service_configure_post {
	log_script_event "Configure (POST)..."
	make_target nerk-database-migrate-local-configure-post
	make_target nerk-core-local-configure-post
#	make_target nerk-dash-local-configure-post || true
	make_target nerk-diagram-local-configure-post || true
#	make_target nerk-web-local-configure-post || true
}

# https://unix.stackexchange.com/questions/466999/what-does-exec-do
#exec "$@"
