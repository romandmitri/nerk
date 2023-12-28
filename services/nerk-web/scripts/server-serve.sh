#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

PWD=$(pwd)
source "$PWD/scripts/common/utility.sh"

log_script_start "$0"

yarn config set cache-folder /src/yarn
yarn install

log_script_event "Build..."
yarn server-build

log_script_event "Serve..."
yarn server-serve
