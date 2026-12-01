#!/usr/bin/env bash
set -euo pipefail

rootfs=$1
version=$2
mesh_rev=$3
test -x "$rootfs/usr/bin/dpkg"
test -d "$rootfs/usr/sbin"

(
  temporary=$(mktemp -d "$rootfs/tmp/nanokvm-go-app.XXXXXXXX")
  policy="$rootfs/usr/sbin/policy-rc.d"
  saved_policy="$temporary/policy-rc.d"
  if [[ -e $policy || -L $policy ]]; then
    mv -- "$policy" "$saved_policy"
  fi
  cleanup() {
    rm -f -- "$policy" "$temporary/kvmcomm.deb" "$temporary/nanokvm-go.deb"
    if [[ -e $saved_policy || -L $saved_policy ]]; then
      mv -- "$saved_policy" "$policy"
    fi
    rmdir -- "$temporary"
  }
  trap cleanup EXIT
  printf '#!/bin/sh\nexit 101\n' > "$policy"
  chmod 0755 "$policy"

  for package in kvmcomm nanokvm-go; do
    deb="/app-packages/${package}_${version}_armhf.deb"
    test "$(dpkg-deb -f "$deb" Package)" = "$package"
    test "$(dpkg-deb -f "$deb" Version)" = "$version"
    test "$(dpkg-deb -f "$deb" Architecture)" = armhf
    install -m0644 "$deb" "$temporary/$package.deb"
  done
  staged="/tmp/${temporary##*/}"
  SYSTEMD_OFFLINE=1 chroot "$rootfs" /usr/bin/dpkg -i "$staged/kvmcomm.deb" "$staged/nanokvm-go.deb"
  test -z "$(chroot "$rootfs" /usr/bin/dpkg --audit)"
  test "$(chroot "$rootfs" /usr/bin/myownmesh --version)" = "myownmesh ${mesh_rev#v}"
  test -x "$rootfs/kvmapp/server/NanoKVM-Server"
  test -s "$rootfs/kvmapp/server/web/index.html"
  for unit in kvmcomm.service nanokvm-go.service myownmesh.service; do
    chroot "$rootfs" /usr/bin/systemctl --root=/ is-enabled "$unit"
  done
)
