#!/bin/sh
# Tests the plugin and builds it for Intel and AMD (amd64) and ARM (arm64) servers, in dist/.
set -e
cd "$(dirname "$0")"
PATH="$PATH:/usr/local/bin" # where Docker Desktop is on a Mac, which some shells leave out
docker build --output dist .
