#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

source "$(dirname "${BASH_SOURCE[0]}")/common/utility.sh"
source "$(dirname "${BASH_SOURCE[0]}")/utility.sh"

log_script_start "$0"

FILE=$(argument_extract "--file" "$@")
argument_confirm "--file" "${FILE}" "true"

psql "$(connection_string)" --command "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
psql "$(connection_string)" --file "tmp/${FILE}"

# TODO: reidenzon - Use the custom format approach?! Leads to issues with dropping connections (when dropping database)...
# https://www.postgresql.org/docs/15/app-pgdump.html
# https://www.postgresql.org/docs/15/app-pgrestore.html
# https://stackoverflow.com/questions/28324711/in-pg-restore-how-can-you-use-a-postgres-connection-string-to-specify-the-host
# https://stackoverflow.com/questions/36502401/postgres-drop-database-error-pq-cannot-drop-the-currently-open-database?rq=1
#dropdb "$(connection_string)" suite
#pg_restore -d "$(connection_string_template)" --clean --create tmp/db.dump

log_script_end "$0"
