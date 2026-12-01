#!/usr/bin/env bash
set -euo pipefail

stage=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
[[ "$stage" =~ ^/var/tmp/nanokvm-go\.[a-zA-Z0-9]+$ ]]
version=$1
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
trap 'rm -rf -- "$stage"' EXIT
cd "$stage"

sha256sum --check --strict SHA256SUMS
for package in kvmcomm nanokvm-go; do
  archive="${package}_${version}_armhf.deb"
  test "$(dpkg-deb -f "$archive" Package)" = "$package"
  test "$(dpkg-deb -f "$archive" Version)" = "$version"
  test "$(dpkg-deb -f "$archive" Architecture)" = armhf
done

core="kvmcomm_${version}_armhf.deb"
app="nanokvm-go_${version}_armhf.deb"
dpkg-deb --control "$core" "$stage/core-control"
dpkg-deb --extract "$app" "$stage/app"
core_changed=false
if ! cmp -s "$stage/core-control/md5sums" /var/lib/dpkg/info/kvmcomm.md5sums; then
  core_changed=true
fi

# Let dpkg finish both packages before their maintainer hooks can restart any
# service. Restarting the capture and network helpers mid-install can reboot Go.
DEBIAN_FRONTEND=noninteractive SYSTEMD_OFFLINE=1 dpkg --force-confold --force-confdef -i "./$core" "./$app"
for package in kvmcomm nanokvm-go; do
  test "$(dpkg-query -W -f='${Status} ${Version}' "$package")" = "install ok installed $version"
done
cmp "$stage/app/kvmapp/server/web/index.html" /kvmapp/server/web/index.html

systemctl daemon-reload
systemctl enable kvmcomm.service myownmesh.service nanokvm-go.service
mesh_pid=$(systemctl show myownmesh.service --property=MainPID --value)
if ! cmp -s "/proc/$mesh_pid/exe" /usr/bin/myownmesh; then
  systemctl restart myownmesh.service
fi
if [[ "$core_changed" == true ]] || ! systemctl is-active --quiet kvmcomm.service; then
  systemctl restart kvmcomm.service
fi
# Apply the first-use disk default on deploy. Leave existing USB settings and
# media alone, including a device that is temporarily in HID-only mode.
if [[ "$core_changed" == true && ! -e /exfat.img && ! -e /boot/usb.disk0 &&
      ! -e /boot/usb.disk1.off && ! -e /dev/shm/tmp/hid_only ]] &&
   systemctl is-active --quiet usbdev.service; then
  systemctl reload usbdev.service
fi
systemctl restart nanokvm-go.service

runtime=/var/lib/nanokvm-runtime/kvmapp/server
for _ in $(seq 1 30); do
  if cmp -s "$stage/app/kvmapp/server/web/index.html" "$runtime/web/index.html" &&
     systemctl is-active --quiet nanokvm-go.service &&
     systemctl is-active --quiet myownmesh.service &&
     systemctl is-active --quiet kvmcomm.service &&
     pgrep -f "^$runtime/NanoKVM-Server$" >/dev/null; then
    dpkg-query -W kvmcomm nanokvm-go
    /usr/bin/myownmesh --version
    sha256sum "$runtime/web/index.html"
    exit 0
  fi
  sleep 1
done
echo 'The installed Go web UI did not come up after restarting the services' >&2
exit 1
