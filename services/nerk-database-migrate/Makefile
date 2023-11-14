DATABASE_MIGRATE_CONTAINER := nerk-database-migrate
DATABASE_MIGRATE_DIRECTORY := $$(pwd)/services/database-migrate

# ================== LOCAL ===============================

nerk-database-migrate-local-configure-post:
	@ docker exec -it ${DATABASE_MIGRATE_CONTAINER} scripts/local-configure.sh

nerk-database-migrate-local-bash:
	@ docker exec -it ${DATABASE_MIGRATE_CONTAINER} bash

nerk-database-migrate-local-create:
	@ docker exec -it ${DATABASE_MIGRATE_CONTAINER} php vendor/bin/phinx create --template "src/template.php.dist" -vvv $(name)

nerk-database-migrate-local-migrate:
	# TODO: reidenzon - Consider --target directive, as needed.
	# https://book.cakephp.org/phinx/0/en/commands.html#the-migrate-command
	@ docker exec -it ${DATABASE_MIGRATE_CONTAINER} php vendor/bin/phinx migrate -e local -vvv

nerk-database-migrate-local-status:
	@ docker exec -it ${DATABASE_MIGRATE_CONTAINER} php vendor/bin/phinx status -e local