#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
mode=${1:-package}
case "$mode" in
  package|server|web) ;;
  *) echo "Usage: $0 [package|server|web]" >&2; exit 2 ;;
esac
mkdir -p .cache
exec 9>.cache/app-build.lock
flock -n 9 || { echo "Another app build is using this checkout" >&2; exit 1; }
if [[ "$mode" == package ]]; then
  git submodule update --init --recursive
  bash scripts/build-myownmesh.sh
fi

tag=$(python3 ci/scripts/armv7_image_tag.py)
docker run --rm --platform linux/amd64 \
  --mount "type=bind,source=$PWD,target=/workspace" --workdir /workspace \
  --env "BUILD_MODE=$mode" --env "HOST_UID=$(id -u)" --env "HOST_GID=$(id -g)" \
  "nanokvm-go-app:$tag" bash -euo pipefail -c '
    trap '\''chown -R "$HOST_UID:$HOST_GID" /workspace'\'' EXIT
    git config --global --add safe.directory /workspace
    if [[ "$BUILD_MODE" != server ]]; then
      pnpm --dir web install --frozen-lockfile
    fi
    case "$BUILD_MODE" in
      web) python3 build.py web ;;
      server)
        mkdir -p support/toolchains
        if [[ ! -e support/toolchains/armv7-toolchain ]]; then
          ln -s /opt/armv7-toolchain support/toolchains/armv7-toolchain
        fi
        ./support/scripts/toolchain_setup_components.sh --config support/scripts/nanokvm-go.ini --switch
        python3 build.py server
        ;;
      package)
        python3 ci/scripts/validate_version.py --output build/version.env
        source build/version.env
        python3 build.py web
        bash ci/scripts/build_armv7_release.sh "$RELEASE_VERSION"
        ;;
    esac
  '
