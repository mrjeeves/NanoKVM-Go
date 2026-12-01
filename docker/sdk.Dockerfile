FROM ubuntu:22.04@sha256:3b06811b2afd352be909dd088a004166d665dc76d38b13eada33522a9d915c6f

RUN apt-get update && apt-get install -y --no-install-recommends \
    bash bc binfmt-support bison bsdextrautils build-essential ca-certificates cpio curl \
    debootstrap device-tree-compiler dosfstools e2fsprogs file flex fusefat \
    gawk git libncurses-dev libpcre3 libssl-dev mtools parted patchelf \
    python3 python3-lxml python3-pyelftools qemu-user-static rsync sudo \
    texinfo u-boot-tools util-linux wget xz-utils zip \
    && rm -rf /var/lib/apt/lists/*

# Jammy's debootstrap may predate the trixie alias.
RUN test -e /usr/share/debootstrap/scripts/trixie || \
    ln -s sid /usr/share/debootstrap/scripts/trixie
