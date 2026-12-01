#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
format=${1:-recovery}
case "$format" in
  axp|recovery|sd) ;;
  *) echo "Usage: $0 [axp|recovery|sd] [app-package-directory]" >&2; exit 2 ;;
esac
revision=$(tr -d '[:space:]' < "$root/.sdk-rev")
[[ "$revision" =~ ^[a-f0-9]{40}$ ]] || { echo "Invalid SDK commit in .sdk-rev" >&2; exit 1; }
output="$root/dist/system"
mkdir -p "$output"
if [[ -z ${2:-} ]]; then
  bash "$root/scripts/build-app.sh" package
fi
packages=$(realpath "${2:-$root/build}")
version_file=$(mktemp)
trap 'rm -f -- "$version_file"' EXIT
python3 "$root/ci/scripts/validate_version.py" --output "$version_file"
app_version=$(sed -n 's/^RELEASE_VERSION=//p' "$version_file")
mesh_rev=$(tr -d '[:space:]' < "$root/.myownmesh-rev")
app_revision=$(git -C "$root" rev-parse --short=12 HEAD)
for name in kvmcomm nanokvm-go; do
  test -s "$packages/${name}_${app_version}_armhf.deb"
done
if [[ -n "${NANOKVM_GO_SDK_DIR:-}" ]]; then
  sdk_mount="type=bind,source=$(realpath "$NANOKVM_GO_SDK_DIR"),target=/sdk"
else
  sdk_mount="type=volume,source=nanokvm-go-sdk-${revision:0:12},target=/sdk"
fi

docker run --rm --privileged --platform linux/amd64 \
  --mount "$sdk_mount" \
  --mount "type=bind,source=$root,target=/recipes,readonly" \
  --mount "type=bind,source=$packages,target=/app-packages,readonly" \
  --mount "type=bind,source=$output,target=/output" \
  --env "SDK_REVISION=$revision" --env "IMAGE_FORMAT=$format" \
  --env "APP_VERSION=$app_version" --env "APP_REVISION=$app_revision" --env "MESH_REV=$mesh_rev" \
  --env "BUILD_JOBS=${NANOKVM_GO_BUILD_JOBS:-8}" \
  --env "OUTPUT_UID=$(id -u)" --env "OUTPUT_GID=$(id -g)" \
  nanokvm-go-sdk bash /recipes/scripts/sdk-in-container.sh
