#!/bin/sh
# Uploads files to the GitHub Release of the tag being built ($GITHUB_REF_NAME,
# e.g. v1.2.3), each with its SHA-256 beside it. The Linux, Windows and Android
# workflows call it at once, so the first one creates the release.
#   GH_TOKEN=... scripts/release-upload.sh build/ProdPanel-Setup.exe ...
set -eu
tag=$GITHUB_REF_NAME
if ! gh release view "$tag" >/dev/null 2>&1; then
  gh release create "$tag" --verify-tag --title "ProdPanel ${tag#v}" --generate-notes >/dev/null 2>&1 ||
    gh release view "$tag" >/dev/null # another workflow created it meanwhile
fi
for f; do
  (cd "$(dirname "$f")" && sha256sum "$(basename "$f")" >"$(basename "$f").sha256")
  gh release upload "$tag" "$f" "$f.sha256" --clobber
done
