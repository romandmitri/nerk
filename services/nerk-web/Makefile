WEB_CONTAINER := nerk-web
WEB_DIRECTORY := $$(pwd)/services/nerk-web

# ================== LOCAL ===============================

nerk-web-local-configure-pre:
	@ ${WEB_DIRECTORY}/scripts/local-configure-pre.sh --directory="${WEB_DIRECTORY}" --container="${WEB_CONTAINER}-configure"

nerk-web-local-configure-post:
	@ docker exec -it ${WEB_CONTAINER} scripts/local-configure.sh

nerk-web-local-bash:
	@ docker exec -it ${WEB_CONTAINER} bash

nerk-web-local-logs:
	@ docker logs -f ${WEB_CONTAINER}

nerk-web-local-restart:
	@ docker restart ${WEB_CONTAINER}
	@ make nerk-web-local-logs

nerk-web-local-serve:
	@ docker exec -it ${WEB_CONTAINER} yarn serve
