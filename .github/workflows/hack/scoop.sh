#!/usr/bin/env bash
# Writes the Scoop manifest for a release from its checksums.txt, and pushes it
# to uvw/scoop-bucket with the token in SCOOP_BUCKET_TOKEN, unless the bucket
# already has it. Without the token it prints the manifest, the only thing it
# writes to stdout, and pushes nothing.
#
# Usage: .github/workflows/hack/scoop.sh TAG CHECKSUMS
set -euo pipefail

tag=${1:?usage: scoop.sh TAG CHECKSUMS}
sums=${2:?usage: scoop.sh TAG CHECKSUMS}
version=${tag#v}
bucket=uvw/scoop-bucket
releases=https://github.com/uvw/claudes/releases/download

sha() {
  local sum
  sum=$(awk -v f="claudes_${version}_$1.zip" '$2 == f { print $1 }' "$sums")
  [[ $sum =~ ^[0-9a-f]{64}$ ]] || {
    echo "::error::$sums has no claudes_${version}_$1.zip" >&2
    exit 1
  }
  printf '%s' "$sum"
}

# Each in its own assignment, so a missing archive stops the script.
intel=$(sha windows_amd64)
arm=$(sha windows_arm64)

# Scoop fills in $version and $baseurl when it checks for a newer release.
manifest=$(
  cat <<EOF
{
    "version": "$version",
    "description": "Pocketknife for Claude Code sessions: move, find, restart, and clean up",
    "homepage": "https://github.com/uvw/claudes",
    "license": "MIT",
    "architecture": {
        "64bit": {
            "url": "$releases/$tag/claudes_${version}_windows_amd64.zip",
            "hash": "$intel"
        },
        "arm64": {
            "url": "$releases/$tag/claudes_${version}_windows_arm64.zip",
            "hash": "$arm"
        }
    },
    "bin": "claudes.exe",
    "checkver": "github",
    "autoupdate": {
        "architecture": {
            "64bit": {
                "url": "$releases/v\$version/claudes_\$version_windows_amd64.zip"
            },
            "arm64": {
                "url": "$releases/v\$version/claudes_\$version_windows_arm64.zip"
            }
        },
        "hash": {
            "url": "\$baseurl/checksums.txt"
        }
    }
}
EOF
)

if [[ -z ${SCOOP_BUCKET_TOKEN:-} ]]; then
  echo "::notice::SCOOP_BUCKET_TOKEN is not set, so the manifest was not pushed to $bucket" >&2
  printf '%s\n' "$manifest"
  exit 0
fi

path=bucket/claudes.json
# The contents API replaces a file only when given the blob it replaces. Only a
# 404 means there is none; any other error, such as an expired token's 401,
# fails the job.
if ! current=$(GH_TOKEN=$SCOOP_BUCKET_TOKEN gh api "repos/$bucket/contents/$path" -q .sha 2>&1); then
  [[ $current == *"(HTTP 404)"* ]] || {
    echo "::error::Looking up $path in $bucket failed: $current" >&2
    exit 1
  }
  current=
fi
if [[ $current == "$(printf '%s\n' "$manifest" | git hash-object --stdin)" ]]; then
  echo "$bucket already has the claudes $version manifest"
  exit 0
fi
args=(-X PUT "repos/$bucket/contents/$path" -f "message=claudes $version"
  -f "content=$(printf '%s\n' "$manifest" | base64 | tr -d '\n')")
[[ -z $current ]] || args+=(-f "sha=$current")
GH_TOKEN=$SCOOP_BUCKET_TOKEN gh api "${args[@]}" >/dev/null
echo "Pushed the claudes $version manifest to $bucket"
