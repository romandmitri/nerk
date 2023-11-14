#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

source "$(dirname "${BASH_SOURCE[0]}")/common/utility.sh"
source "$(dirname "${BASH_SOURCE[0]}")/utility.sh"

log_script_start "$0"

FILE=$(argument_extract "--file" "$@")
argument_confirm "--file" "${FILE}" "true"

pg_dump "$(connection_string)" > "tmp/${FILE}"

# TODO: reidenzon - Use the custom format approach?!
# https://www.postgresql.org/docs/15/app-pgdump.html
# https://www.postgresql.org/docs/15/app-pgrestore.html
#pg_dump -d "$(connection_string)" -Fc > tmp/db.dump

log_script_end "$0"


