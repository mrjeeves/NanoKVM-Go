#!/usr/bin/env bash
set -euo pipefail

export DEBIAN_FRONTEND=noninteractive
project=AX620Q_emmc_arm32_k419_sipeed_nanoagent
toolchain=gcc-arm-10.3-2021.07-x86_64-arm-none-linux-gnueabihf
toolchain_url=https://armkeil.blob.core.windows.net/developer/Files/downloads/gnu-a/10.3-2021.07/binrel
[[ "$BUILD_JOBS" =~ ^[1-9][0-9]*$ ]] || { echo "Build job count must be positive" >&2; exit 2; }

exec 9>/sdk/.nanokvm-go-build.lock
flock -n 9 || { echo "Another build is using this SDK checkout" >&2; exit 1; }

git config --global --add safe.directory /sdk
git config --global --add safe.directory /sdk/kernel
git config --global --add safe.directory /sdk/msp
if [[ ! -e /sdk/.git ]]; then
  git init -q /sdk
  git -C /sdk remote add origin https://github.com/sipeed/maix_ax620e_sdk.git
fi
cd /sdk
if ! git cat-file -e "$SDK_REVISION^{commit}" 2>/dev/null; then
  git fetch --depth 1 origin "$SDK_REVISION"
fi
current=$(git rev-parse --verify HEAD 2>/dev/null || true)
if [[ -z "$current" ]]; then
  git checkout --detach "$SDK_REVISION"
elif [[ "$current" != "$SDK_REVISION" ]]; then
  echo "SDK checkout is at $current, expected $SDK_REVISION" >&2
  exit 1
fi
git -c url.https://github.com/.insteadOf=git@github.com: submodule update --init --depth 1 --recursive

mkdir -p /sdk/.build-cache
cd /sdk/.build-cache
if [[ ! -f "$toolchain.tar.xz" ]]; then
  curl --fail --location --retry 3 "$toolchain_url/$toolchain.tar.xz" -o "$toolchain.tar.xz.part"
  mv "$toolchain.tar.xz.part" "$toolchain.tar.xz"
fi
sha256sum --check /recipes/.sdk-toolchain-sha256
if [[ ! -x "$toolchain/bin/arm-none-linux-gnueabihf-gcc" ]]; then
  tar -xJf "$toolchain.tar.xz"
fi
export PATH="/sdk/.build-cache/$toolchain/bin:$PATH"
test "$(arm-none-linux-gnueabihf-gcc -dumpmachine)" = arm-none-linux-gnueabihf

cd /sdk/rootfs/arm/glibc/debian
if [[ ! -s debian_rootfs_base.tar.gz ]]; then
  if ! mountpoint -q /proc/sys/fs/binfmt_misc; then
    mount -t binfmt_misc binfmt_misc /proc/sys/fs/binfmt_misc
  fi
  update-binfmts --enable qemu-arm
  grep -qx enabled /proc/sys/fs/binfmt_misc/qemu-arm
  # The vendor script chowns its archive to the working directory's named
  # owner. Build in a container-owned directory even when /sdk is a bind mount.
  rootfs_work=$(mktemp -d)
  cp ch-mount.sh "$rootfs_work/"
  TARGET_ARCH=armhf DEBIAN_RELEASE=trixie DEBIAN_MIRROR=https://deb.debian.org/debian \
    bash ./mk_debian_base.sh "$rootfs_work"
  mv "$rootfs_work/debian_rootfs_base.tar.gz" .debian_rootfs_base.tar.gz.part
  mv .debian_rootfs_base.tar.gz.part debian_rootfs_base.tar.gz
fi

# Use the SDK's Debian overlay so AXDL, USB update, and SD images all start
# the same daemon that the kvmcomm package installs.
install -Dm0755 /recipes/build/myownmesh rootfs_overlay/usr/bin/myownmesh
install -Dm0644 /recipes/debhelper/packages/kvmcomm/debian/myownmesh.service \
  rootfs_overlay/usr/lib/systemd/system/myownmesh.service
mkdir -p rootfs_overlay/etc/systemd/system/multi-user.target.wants
ln -sfn /usr/lib/systemd/system/myownmesh.service \
  rootfs_overlay/etc/systemd/system/multi-user.target.wants/myownmesh.service

cd /sdk/build
make "p=$project" all "-j$BUILD_JOBS"
make "p=$project" install
# The vendor AXP target also generates the SD boot pack used by both raw
# image formats.
make "p=$project" axp
case "$IMAGE_FORMAT" in
  axp)
    shopt -s nullglob
    images=(out/"$project"*.axp)
    if (( ${#images[@]} == 0 )); then echo "AXP output missing" >&2; exit 1; fi
    image=${images[0]}
    for candidate in "${images[@]}"; do
      [[ "$candidate" -nt "$image" ]] && image=$candidate
    done
    ;;
  recovery|sd)
    image="out/${project}_$IMAGE_FORMAT.img"
    args=()
    [[ "$IMAGE_FORMAT" == recovery ]] && args+=(--update)
    bash "projects/$project/gen_sd_image.sh" "${args[@]}" --output "/sdk/build/$image"
    ;;
esac

test -s "$image"
mesh_rev=$(cat /recipes/build/myownmesh.rev)
artifact="nanokvm-go-${SDK_REVISION:0:12}-mesh-$mesh_rev-$IMAGE_FORMAT.${image##*.}"
install -m 0644 "$image" "/output/$artifact"
git submodule status --recursive > "/output/$artifact.submodules"
cd /output
sha256sum "$artifact" > "$artifact.sha256"
chown "$OUTPUT_UID:$OUTPUT_GID" "$artifact" "$artifact.sha256" "$artifact.submodules" 2>/dev/null || true
printf 'Built %s\n' "$artifact"
