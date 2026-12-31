#!/bin/sh
# Tests the plugin and builds dist/fablarr-for-silo for Silo's container.
set -e
cd "$(dirname "$0")"
/usr/local/bin/docker build --platform linux/arm64 --target plugin --output dist .
