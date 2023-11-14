#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# ================== BOOT ===============================

# See WAIT_HOSTS (in docker-compose.yml) for the full list!
/wait

# ================== INSTALL ===============================

# Composer.
composer install --ignore-platform-reqs

# ================== MIGRATE ===============================

# Migrate!
php vendor/bin/phinx migrate -e local -vvv
php vendor/bin/phinx status -e local
