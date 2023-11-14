#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

source "$(dirname "${BASH_SOURCE[0]}")/common/utility.sh"
source "$(dirname "${BASH_SOURCE[0]}")/utility.sh"

log_script_start "$0"

PAGER=less psql "$(connection_string)"

