# Building NanoKVM Go

Use an x86-64 Linux Docker host with ARM user emulation and loop device
support. On Windows, run the commands in WSL 2 with a clone on the Linux
filesystem. Install `just`, Git, Python 3, Docker, curl, binutils, and
`flock` (from util-linux) before starting.
Clone with `--recurse-submodules` so packaging and its tests can use the
recorded Apps checkout.

```sh
just setup-go
just build
```

`just build` builds both ARMv7 application packages and installs them into
the USB-mode root filesystem update. Use `just build-app` for packages only.

## System image

| Command | Output | Intended use |
| --- | --- | --- |
| `just build-image` | `*-recovery.img` | Replace the system partition in USB flashing mode |
| `just build-image axp` | `*-axp.axp` | eMMC flashing with AXDL |
| `just build-image sd` | `*-sd.img` | Full SD boot card |

Images, SHA-256 checksums, and SDK submodule revisions go in `dist/system/`.
Both applications and the MyOwnMesh service are installed in every image.
Use `just build-image axp build` to reuse packages built from the same checkout.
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
`just build-server` and `just build-web` build just those components.
`just deploy device` builds and installs the current checkout over SSH as root.
Use `just deploy user@device` for a different account with sudo, or pass an
explicit package directory to reuse a pair you already built. Use
`just install user@device VERSION` to fetch and verify a published pair.

On a factory Sipeed Go, finish the device’s first boot and connect it to your
network before deploying. Use its Wi-Fi IP for SSH if available because setting
up the virtual disk briefly reconnects USB. The installer replaces the factory
app packages in place and enables the CEC web app and MyOwnMesh. A factory
device with default update settings uses the CEC stable channel after the
conversion.

The installer verifies the update keyring and the running KVM server’s web
bundle. When the device has no disk image or saved USB storage preference, it
creates and attaches the CEC KVM virtual disk with its starter files. An
existing disk image, ISO mode, or disk opt-out keeps its current settings.
`just verify device` reports the installed versions and service status.

For a signed app release, prepare matching Debian changelog versions and run
`just release VERSION` after the commit passes CI on main. This uses the
existing GitHub signing workflow and its configured signing environment.
Local builds leave the unsigned update bundle in `build/update/`.
The default online update source is the fork's latest stable GitHub release.
Keep `latest.json` and its signed archive on the same release. A signed preview
can be published as a prerelease tagged `preview` with the same two assets.
The existing unsigned `nightly` release is for offline testing. Configure the
`release` environment with `NANOKVM_CI_SIGNING_KEY` and pin its matching public
key in `support/keys/nanokvm-go-ci.pub.pem` before publishing CEC updates.
Use Go 1.26.5 and the Linux checkout to run `just check`.

## MyOwnMesh

`just daemon` stages the ARMv7 hard-float daemon from `.myownmesh-rev`.
It verifies the release archive's checksum when available. When that
tag predates ARMv7 release assets, it cross-builds the same source tag
with the pinned Rust and Zig toolchain. The system image and the
`kvmcomm` package both include `myownmesh.service` and enable it at boot.

The daemon stores its identity and mesh configuration in
`/var/lib/myownmesh` and uses the Unix socket in that directory. The
appliance package controls its version. Run
`MYOWNMESH_HOME=/var/lib/myownmesh myownmesh ctl status` on the device to
check the local daemon.

In AllMyStuff, look for **CEC KVM Go (hostname)** under **Ready to claim**.
The web app's **AllMyStuff** settings tab shows ownership, mesh status, and
support requests. Public claiming is off by default.
