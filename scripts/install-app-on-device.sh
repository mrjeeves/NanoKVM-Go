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
keyring=/usr/share/nanokvm/update-keys.json
dpkg-deb --fsys-tarfile "$core" | tar -xOf - ".$keyring" > "$stage/update-keys.json"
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
cmp "$stage/update-keys.json" "$keyring"

# The stock recovery filesystem may not have a configuration directory yet.
# The app launcher needs it before the server can generate its own defaults.
mkdir -p /etc/kvm
systemctl daemon-reload
systemctl enable kvmcomm.service myownmesh.service nanokvm-go.service
mesh_pid=$(systemctl show myownmesh.service --property=MainPID --value)
if ! cmp -s "/proc/$mesh_pid/exe" /usr/bin/myownmesh; then
  systemctl restart myownmesh.service
fi
if [[ "$core_changed" == true ]] || ! systemctl is-active --quiet kvmcomm.service; then
  systemctl restart kvmcomm.service
fi
# Apply the first-use disk default even if usbdev did not start on the stock
# system or this is a retry after the packages were already installed.
storage_failed=false
storage_pending=/var/lib/nanokvm-go-update/deploy-storage.pending
disk_lun=/sys/kernel/config/usb_gadget/g0/functions/mass_storage.disk1/lun.0/file
disk_attached() {
  [[ -s /exfat.img && -e /boot/usb.disk1 ]] && grep -Fxqs /exfat.img "$disk_lun"
}
if [[ -e /boot/usb.disk0 || -e /boot/usb.disk1.off ]]; then
  rm -f -- "$storage_pending"
elif [[ ! -e /dev/shm/tmp/hid_only ]] &&
     { [[ -f "$storage_pending" ]] || [[ ! -e /exfat.img && ! -L /exfat.img ]]; }; then
  mkdir -p -- "${storage_pending%/*}"
  touch -- "$storage_pending"
  if disk_attached || { systemctl reload-or-restart usbdev.service && disk_attached; }; then
    rm -f -- "$storage_pending"
    echo 'CEC KVM virtual disk is attached.'
  else
    storage_failed=true
  fi
fi
systemctl restart nanokvm-go.service

runtime=/var/lib/nanokvm-runtime/kvmapp/server
for _ in $(seq 1 30); do
  if pgrep -fx -- "$runtime/NanoKVM-Server" >/dev/null &&
     cmp -s "$stage/app/kvmapp/server/NanoKVM-Server" "$runtime/NanoKVM-Server" &&
     cmp -s "$stage/app/kvmapp/server/web/index.html" "$runtime/web/index.html" &&
     systemctl is-active --quiet nanokvm-go.service &&
     systemctl is-active --quiet myownmesh.service &&
     systemctl is-active --quiet kvmcomm.service; then
    dpkg-query -W kvmcomm nanokvm-go
    /usr/bin/myownmesh --version
    sha256sum "$runtime/web/index.html"
    if [[ "$storage_failed" == true ]]; then
      echo 'CEC KVM Go is running, but the default virtual disk did not attach. See journalctl -u usbdev.service.' >&2
      exit 1
    fi
    exit 0
  fi
  sleep 1
done
echo 'The installed CEC KVM server, web bundle, or services did not come up after deployment.' >&2
exit 1
