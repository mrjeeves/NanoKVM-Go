#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
repo=mrjeeves/NanoKVM-Go
version_pattern='^[0-9]+\.[0-9]+\.[0-9]+$'

fetch_packages() {
  local tag
  if [[ "$1" == latest ]]; then
    tag=$(gh release view --repo "$repo" --json tagName --jq .tagName)
  else
    tag=$1
  fi
  [[ "$tag" =~ $version_pattern ]] || { echo "Expected an app release tag X.Y.Z" >&2; return 1; }
  package_dir="dist/app/$tag"
  version=$tag
  gh release download "$tag" --repo "$repo" --dir "$package_dir" --skip-existing \
    --pattern "kvmcomm_${tag}_armhf.deb" --pattern "nanokvm-go_${tag}_armhf.deb" \
    --pattern SHA256SUMS
  (
    cd "$package_dir"
    for file in "kvmcomm_${tag}_armhf.deb" "nanokvm-go_${tag}_armhf.deb"; do
      grep -F "  $file" SHA256SUMS | sha256sum --check --strict
    done
  )
}

deploy_packages() {
  local device=$1 remote
  [[ "$device" =~ ^[a-zA-Z0-9][a-zA-Z0-9_.@-]*$ ]] || { echo "Expected an SSH hostname or user@hostname" >&2; return 1; }
  local core="kvmcomm_${version}_armhf.deb" app="nanokvm-go_${version}_armhf.deb"
  test -s "$package_dir/$core" && test -s "$package_dir/$app" || { echo "Both Debian packages are required" >&2; return 1; }
  remote=$(ssh -- "$device" 'mktemp -d /tmp/nanokvm-go.XXXXXXXX')
  [[ "$remote" =~ ^/tmp/nanokvm-go\.[a-zA-Z0-9]+$ ]] || { echo "Unexpected remote staging path" >&2; return 1; }
  scp -- "$package_dir/$core" "$package_dir/$app" "$device:$remote/"
  ssh -t -- "$device" "cd '$remote' && sudo apt-get install './$core' './$app'"
}

case "${1:-}" in
  fetch) fetch_packages "${2:-latest}" ;;
  install) fetch_packages "${2:-latest}"; deploy_packages "$3" ;;
  deploy)
    python3 ci/scripts/validate_version.py --output build/version.env
    source build/version.env
    version=$RELEASE_VERSION
    [[ "$version" =~ $version_pattern ]] || exit 1
    package_dir=build
    deploy_packages "$2"
    ;;
  *) echo "Usage: $0 fetch [version] | install <version> <device> | deploy <device>" >&2; exit 2 ;;
esac
