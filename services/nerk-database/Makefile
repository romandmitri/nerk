DATABASE_CONTAINER := nerk-database

nerk-database-local-bash:
	@ docker exec -it ${DATABASE_CONTAINER} bash

nerk-database-local-dump:
	# TODO: reidenzon - Remove [--user user] directive after [Dockerfile.local] sets [USER user]
	@ docker exec -i --user user ${DATABASE_CONTAINER} scripts/local-dump.sh --file=$(file)

nerk-database-local-logs:
	@ docker logs -f ${DATABASE_CONTAINER}

nerk-database-local-psql:
	@ docker exec -it ${DATABASE_CONTAINER} scripts/local-connect.sh

nerk-database-local-restore:
	@ docker exec -i ${DATABASE_CONTAINER} scripts/local-restore.sh --file=$(file)