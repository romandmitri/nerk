#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# See WAIT_HOSTS (in docker-compose.yml) for the full list!
# Wait for localhost to serve, which means /src/main build is finished!
# https://github.com/ufoscout/docker-compose-wait
#WAIT_HOSTS="$WAIT_HOSTS,localhost:3001"
#WAIT_TIMEOUT=180 /wait

# ==== IMPORT =======================

#/src/main cli dev-seed