#!/bin/bash

# https://www.gnu.org/software/bash/manual/html_node/The-Set-Builtin.html
set -o errexit
set -o errtrace

# Copy to mounted volume so IDE on host machine can recognize binaries.
mkdir -p /src/bin
cp -f /usr/local/bin/node /src/bin/node
cp -f /usr/local/bin/yarn /src/bin/yarn

yarn config set cache-folder /src/yarn
yarn install
