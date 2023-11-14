#!/bin/bash

##################################################################################################################
#
# Updates version in appropriate files.
#
# Designed for execution on LOCAL Mac and/or Linux development environment.
#
# ARGUMENTS
#
#   --version=1.2.3
#   New version number. Do NOT prepend "v" - use "1.2.3" format instead!
#
##################################################################################################################

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# ================== IMPORTS ===============================

DIR=$(dirname "${BASH_SOURCE[0]}")
source "${DIR}/common/utility.sh"

log_script_start "$0"

# ================== OPTIONS ===============================

VERSION=

# http://mywiki.wooledge.org/BashFAQ/035
while :; do
	case $1 in
	--version=*) VERSION=${1#*=} ;;
	*) break ;;
	esac
	shift
done

echo ""
argument_confirm "--version" "${VERSION}" "true"

VERSION_DASH="${VERSION//./_}"

prepare_variables

# ================== LOGIC ===============================

# root
log_script_event "root"
touch "${PATH_ROOT}/deployments/v${VERSION}.md"
echo -e "# Version \`v${VERSION}\`" >> "${PATH_ROOT}/deployments/v${VERSION}.md"
echo "↳ $(green "file://${PATH_ROOT}/deployments/v${VERSION}.md")"
sed -i "s|VERSION: v.*|VERSION: v${VERSION}|g" "${PATH_ROOT}/.gitlab-ci.yml"
echo "↳ $(green "file://${PATH_ROOT}/.gitlab-ci.yml")"
sed -i "s|## Version.*|## Version \`v${VERSION}\`|g" "${PATH_ROOT}/README.md"
echo "↳ $(green "file://${PATH_ROOT}/README.md")"

log_script_event "nerk-core"
sed -i "s|AppVersion =.*|AppVersion = \"${VERSION}\"|g" "${PATH_ROOT}/services/nerk-core/src/common/config/service_config.go"
echo "↳ $(green "file://${PATH_ROOT}/services/nerk-core/src/common/config/service_config.go")"

#log_script_event "nerk-dash"
#sed -i "0,/version.*/{s//version\": \"${VERSION}\",/}" "${PATH_ROOT}/services/nerk-dash/package.json"
#echo "↳ $(green "file://${PATH_ROOT}/services/nerk-dash/package.json")"
#
#log_script_event "nerk-web"
#sed -i "0,/version.*/{s//version\": \"${VERSION}\",/}" "${PATH_ROOT}/services/nerk-web/package.json"
#echo "↳ $(green "file://${PATH_ROOT}/services/nerk-web/package.json")"
#echo "↳ $(yellow "file://${PATH_ROOT}/services/nerk-web/src/modules/info/layout/release/ReleaseList.tsx")"

log_script_end "$0"