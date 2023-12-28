#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

PWD=$(pwd)
source "$PWD/scripts/common/utility.sh"

log_script_start "$0"

DIRECTORY=
CONTAINER=

# http://mywiki.wooledge.org/BashFAQ/035
while :; do
	case $1 in
	--directory=*) DIRECTORY=${1#*=} ;;
	--container=*) CONTAINER=${1#*=} ;;
	*) break ;;
	esac
	shift
done

argument_confirm "--directory" "${DIRECTORY}" "true"
argument_confirm "--container" "${CONTAINER}" "true"

prepare_variables

# git values
PATH_GIT="${DIRECTORY}/git.env"
true > "${PATH_GIT}"
echo "NERK_WEB_GIT_COMMIT_SHORT=$(git rev-parse --short HEAD)" >> "${PATH_GIT}"
cat_file_env "${PATH_GIT}"

# yarn/node packages

cd "${DIRECTORY}"
docker build --file="${DIRECTORY}/Dockerfile.local" --tag="${CONTAINER}" ${BUILD_ARGS_OWNER} .
docker run -it --rm \
	-v "${DIRECTORY}":/src \
	-w /src \
	"${CONTAINER}" \
	bash -c "yarn config set cache-folder /src/yarn && yarn install"

# https://unix.stackexchange.com/questions/466999/what-does-exec-do
exec "$@"
