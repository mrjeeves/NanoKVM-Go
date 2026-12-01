#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
repo=mrjeeves/NanoKVM-Go
version_pattern='^[0-9]+\.[0-9]+\.[0-9]+$'
device_address() {
  local address=$1
  [[ "$address" =~ ^([a-zA-Z0-9_][a-zA-Z0-9_.-]*@)?[a-zA-Z0-9][a-zA-Z0-9_.-]*$ ]] || {
    echo "Expected an SSH hostname or user@hostname" >&2; return 1;
  }
  [[ "$address" == *@* ]] || address="root@$address"
  printf '%s\n' "$address"
}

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

deploy_packages() (
  local device remote payload unit
  device=$(device_address "$1")
  local core="kvmcomm_${version}_armhf.deb" app="nanokvm-go_${version}_armhf.deb"
  test -s "$package_dir/$core" && test -s "$package_dir/$app" || { echo "Both Debian packages are required" >&2; return 1; }
  payload=$(mktemp -d)
  trap 'rm -f -- "$payload/SHA256SUMS"; rmdir -- "$payload"' EXIT
  (cd "$package_dir" && sha256sum "$core" "$app") > "$payload/SHA256SUMS"
  remote=$(ssh -- "$device" '
    if [ "$(dpkg --print-architecture)" != armhf ]; then
      echo "Expected the Debian armhf system on a NanoKVM Go" >&2
      exit 1
    fi
    mktemp -d /var/tmp/nanokvm-go.XXXXXXXX
  ')
  [[ "$remote" =~ ^/var/tmp/nanokvm-go\.[a-zA-Z0-9]+$ ]] || { echo "Unexpected remote staging path" >&2; return 1; }
  scp -- "$package_dir/$core" "$package_dir/$app" scripts/install-app-on-device.sh "$payload/SHA256SUMS" "$device:$remote/"
  unit="nanokvm-go-deploy-${remote##*.}.service"
  ssh -t -- "$device" "
    set -eu
    if [ \"\$(id -u)\" -eq 0 ]; then admin=; else admin=sudo; fi
    result=0
    \$admin systemd-run --unit='$unit' --wait --collect /bin/bash '$remote/install-app-on-device.sh' '$version' || result=\$?
    \$admin journalctl --no-pager -o cat -u '$unit'
    exit \"\$result\"
  "
)

case "${1:-}" in
  fetch) fetch_packages "${2:-latest}" ;;
  install) fetch_packages "${2:-latest}"; deploy_packages "$3" ;;
  deploy)
    device_address "$2" >/dev/null
    package_dir=${3:-build}
    if [[ -z ${3:-} ]]; then
      bash scripts/build-app.sh package
    fi
    python3 ci/scripts/validate_version.py --output build/version.env
    source build/version.env
    version=$RELEASE_VERSION
    [[ "$version" =~ $version_pattern ]] || exit 1
    deploy_packages "$2"
    ;;
  verify)
    ssh -- "$(device_address "$2")" 'dpkg-query -W kvmcomm nanokvm-go && systemctl is-active kvmcomm myownmesh nanokvm-go && /usr/bin/myownmesh --version'
    ;;
  *) echo "Usage: $0 fetch [version] | install <version> <device> | deploy <device> [package-directory] | verify <device>" >&2; exit 2 ;;
esac
