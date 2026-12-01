set shell := ["bash", "-euc"]

repo := "mrjeeves/NanoKVM-Go"
app-image := "nanokvm-go-app:$(python3 ci/scripts/armv7_image_tag.py)"

default: help

help:
    @just --list

[doc("Fetch Git refs and fast-forward the current branch.")]
pull:
    git fetch --all --prune
    git pull --ff-only

[doc("Fetch Git refs and switch branches without discarding edits.")]
checkout branch:
    git fetch --all --prune
    git switch {{quote(branch)}}

[doc("Format the portable Go packages used by local checks.")]
fmt:
    cd server && gofmt -w config logger updateverify

fmt-check:
    @cd server && files="$(gofmt -l config logger updateverify)"; if [ -n "$files" ]; then printf '%s\n' "$files"; exit 1; fi

lint:
    cd server && go vet ./config/... ./logger/... ./updateverify/...

test:
    python3 -m unittest discover -s support/scripts -p 'test_*.py'
    cd server && go test ./config/... ./logger/... ./updateverify/...

[doc("Run the local format, vet, package, and Go tests.")]
check: fmt-check lint test

[doc("Build both Linux Docker environments.")]
setup-go: setup-sdk setup-app

setup-sdk:
    docker build --platform linux/amd64 -f docker/sdk.Dockerfile -t nanokvm-go-sdk .

setup-app:
    docker build --platform linux/amd64 -f ci/images/armv7/Dockerfile -t "{{app-image}}" .

[doc("Build the pinned USB system update image and local ARMv7 app packages.")]
build: build-go

build-go: build-image

[doc("Build a complete Go image. Formats: recovery, axp, sd. Optionally reuse built packages.")]
build-image format="recovery" package-dir="":
    bash scripts/build-system.sh {{quote(format)}} {{quote(package-dir)}}

[doc("Build the native ARMv7 components, web UI, and Debian packages.")]
build-app:
    bash scripts/build-app.sh package

build-server:
    bash scripts/build-app.sh server

build-web:
    bash scripts/build-app.sh web

sdk-rev:
    @cat .sdk-rev

[doc("Stage the pinned static ARMv7 MyOwnMesh daemon.")]
daemon:
    bash scripts/build-myownmesh.sh

[doc("Show the bundled MyOwnMesh version.")]
daemon-rev:
    @cat .myownmesh-rev

[doc("Download and verify both ARMv7 Debian packages from a release.")]
fetch version="latest":
    bash scripts/app-artifacts.sh fetch {{quote(version)}}

[doc("Fetch a release and install its Debian packages on a Go device over SSH.")]
install device version="latest":
    bash scripts/app-artifacts.sh install {{quote(version)}} {{quote(device)}}

[doc("Build and install the current Go app over SSH, or reuse an explicit package directory.")]
deploy device package-dir="":
    bash scripts/app-artifacts.sh deploy {{quote(device)}} {{quote(package-dir)}}

verify device:
    bash scripts/app-artifacts.sh verify {{quote(device)}}

reboot device:
    ssh -- {{quote(device)}} 'sudo reboot'

[doc("Start the signed app release flow for a tested version already on main.")]
release version:
    python3 ci/scripts/validate_version.py --tag {{quote(version)}} --output dist/version.env
    gh workflow run create-tag.yml --repo {{repo}} --ref main -f tag={{quote(version)}}

[doc("Remove generated local app and staged image outputs.")]
clean-go:
    rm -rf -- build dist
