#!/bin/sh
# Writes dist/catalog.json, the plugin list a Silo server reads to install and update the plugin. Run ./build.sh first.
# Usage: ./catalog.sh https://github.com/Darhole/fablarr-silo
set -e
cd "$(dirname "$0")"
version=$(jq -r .version manifest.json)
sum() { shasum -a 256 "dist/fablarr-for-silo-$1" | cut -d ' ' -f 1; }
jq --arg repo "$1" --arg tag "v$version" --arg amd64 "$(sum amd64)" --arg arm64 "$(sum arm64)" '
  def build(arch; sum): { url: "\($repo)/releases/download/\($tag)/fablarr-for-silo-\(arch)", checksum: sum };
  # Silo reads the kinds of form field by number here, as in admin_form of its plugin kit.
  def number: { ADMIN_FORM_CONTROL_TEXT: 1, ADMIN_FORM_CONTROL_PASSWORD: 3 }[.] // error("Add \(.) to catalog.sh");
  { plugins: [{
      manifest: (del(.checksum) | .global_config_schema[].admin_form.fields[].control |= number), repo_url: $repo, tag: $tag,
      binaries: { "linux/amd64": build("amd64"; $amd64), "linux/arm64": build("arm64"; $arm64) }
  }] }' manifest.json > dist/catalog.json
