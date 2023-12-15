ROOT_DIRECTORY := $$(pwd)

help:
	@ ${ROOT_DIRECTORY}/scripts/local-help.sh

# ================== LOCAL ===============================

local-boot:
	@ ${ROOT_DIRECTORY}/scripts/local-boot.sh --compose="local"

local-kill:
	@ ${ROOT_DIRECTORY}/scripts/local-kill.sh --compose="local"

local-license:
	@ make nerk-core-local-license

local-run:
	@make nerk-core-local-run

local-version:
	@ ${ROOT_DIRECTORY}/scripts/local-version.sh --version="$(v)"

# ================== SERVER ===============================

server-boot:
	@ ${ROOT_DIRECTORY}/scripts/local-boot.sh --compose="server"

server-kill:
	@ ${ROOT_DIRECTORY}/scripts/local-kill.sh --compose="server"

include services/*/Makefile
