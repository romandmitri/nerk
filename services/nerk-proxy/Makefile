PROXY_CONTAINER := nerk-proxy
PROXY_DIRECTORY := $$(pwd)/services/nerk-proxy

# ================== LOCAL ===============================

nerk-proxy-local-bash:
	@ docker exec -it ${PROXY_CONTAINER} bash

nerk-proxy-local-logs:
	@ docker logs -f ${PROXY_CONTAINER}