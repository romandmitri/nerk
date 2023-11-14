#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# ================== IMPORTS ===============================

DIR=$(dirname "${BASH_SOURCE[0]}")
source "${DIR}/common/utility.sh"

# ================== CONTENT ===============================

echo ""
echo ""
echo "Welcome to $(cyan_light "nerk") project!!!"
echo ""

log_facts