# Building NanoKVM Go

Use an x86-64 Linux Docker host with ARM user emulation and loop device
support. On Windows, run the commands in WSL 2 with a clone on the Linux
filesystem. Install `just`, Git, Python 3, Docker, and `flock` (from
util-linux) before starting.
Clone with `--recurse-submodules` so packaging and its tests can use the
recorded Apps checkout.

```sh
just setup-go
just build
```

`just build` builds the Sipeed USB-mode root filesystem update and then the
Go application.
Use the individual recipes to build either one separately.

## System image

| Command | Output | Intended use |
| --- | --- | --- |
| `just build-image` | `*-recovery.img` | Replace the system partition in USB flashing mode |
| `just build-image axp` | `*-axp.axp` | eMMC flashing with AXDL |
| `just build-image sd` | `*-sd.img` | Full SD boot card |

Images, SHA-256 checksums, and SDK submodule revisions go in `dist/system/`.
The builder uses the Go AX620Q project and Debian trixie armhf rootfs.
`.sdk-rev` pins the source and its kernel and media submodules.
`.sdk-toolchain-sha256` verifies the GCC 10 archive before the compiler runs.
Docker keeps the source and SDK build cache in a volume keyed by the SDK
revision. To use an existing checkout at that revision, set
`NANOKVM_GO_SDK_DIR` to its Linux path. Set `NANOKVM_GO_BUILD_JOBS=1` to
retry a failed parallel SDK build serially.

The build container uses elevated Docker permissions for the ARM Debian
chroot and SD image loop device. It writes image files to the checkout.
Use Sipeed's documentation for flashing and device boot verification.
[System build](https://wiki.sipeed.com/hardware/en/kvm/NanoKVM_Go/system/introduction.html)
[Flash image](https://wiki.sipeed.com/hardware/en/kvm/NanoKVM_Go/system/flashing.html)

## Application

`just build-app` reuses the pinned ARMv7 environment and builds all components,
the web UI, and the `kvmcomm` and `nanokvm-go` Debian packages under `build/`.
`just build-server` and `just build-web` build just those components. Install
the two local packages on a booted unit with `just deploy user@device`, or use
`just install user@device VERSION` to fetch and verify a published pair before
installation. `just verify user@device` reports the installed versions.

For a signed app release, prepare matching Debian changelog versions and run
`just release VERSION` after the commit passes CI on main. This uses the
existing GitHub signing workflow and its configured signing environment.
Local builds leave the unsigned update bundle in `build/update/`.
Use Go 1.26.5 and the Linux checkout to run `just check`.

`just daemon-rev` reports the shared MyOwnMesh pin. Go uses 32-bit ARMv7.
The pinned MyOwnMesh release has no ARMv7 daemon asset, so the Go system
and app builds ship the upstream networking stack.
