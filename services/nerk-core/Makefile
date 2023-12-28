CORE_CONTAINER := nerk-core
CORE_DIRECTORY := $$(pwd)/services/nerk-core

nerk-core-local-bash:
	@ docker exec -it ${CORE_CONTAINER} bash

nerk-core-local-configure-post:
	@ docker exec -it ${CORE_CONTAINER} scripts/local-configure.sh

nerk-core-local-license:
	@ docker exec -it ${CORE_CONTAINER} /src/main cli dev-license --verbosity=debug --verbose="$(verbose)"

nerk-core-local-logs:
	@ docker logs -f --tail=10 ${CORE_CONTAINER}

nerk-core-local-run:
	@ docker exec -it ${CORE_CONTAINER} /src/main cli network-execute --runner=cifar10-v1

nerk-core-local-test:
	@ docker exec -it ${CORE_CONTAINER} scripts/local-test.sh --directory=${CORE_DIRECTORY} --package=$(package)

nerk-core-local-test-benchmark:
	@ docker exec -it ${CORE_CONTAINER} scripts/local-test-benchmark.sh --directory=${CORE_DIRECTORY} --package=$(package)
