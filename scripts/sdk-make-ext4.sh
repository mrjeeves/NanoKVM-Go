#!/usr/bin/env bash
set -euo pipefail

tools=/sdk/tools/mkext4fs
image=${@: -2:1}
if [[ ${image##*/} != debian_rootfs_sparse.ext4 ]]; then
  exec "$tools/make_ext4fs" "$@"
fi

# The SDK's Debian sparse image can leave the unused end of its inode bitmap
# clear. Repair and verify the ext4 image before the AXP packer reads it.
scratch=$(mktemp -d "$(dirname "$image")/.debian-rootfs.XXXXXXXX")
trap 'rm -f -- "$scratch/root.ext4" "$scratch/root.sparse"; rmdir -- "$scratch"' EXIT
"$tools/make_ext4fs" "${@:1:$#-2}" "$scratch/root.sparse" "${@: -1}"
"$tools/simg2img" "$scratch/root.sparse" "$scratch/root.ext4"
status=0
e2fsck -fp "$scratch/root.ext4" || status=$?
if (( status > 1 )); then
  exit "$status"
fi
e2fsck -fn "$scratch/root.ext4"
"$tools/img2simg" "$scratch/root.ext4" "$scratch/root.sparse"
mv -- "$scratch/root.sparse" "$image"
