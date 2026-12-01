#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
rev=$(tr -d '[:space:]' < .myownmesh-rev)
[[ "$rev" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid .myownmesh-rev" >&2; exit 1; }
mkdir -p build .cache
exec 9>.cache/myownmesh-build.lock
flock 9

if [[ -x build/myownmesh && -f build/myownmesh.rev && $(cat build/myownmesh.rev) == "$rev" ]] &&
   (cd build && sha256sum --check --status myownmesh.sha256); then
  printf 'Using verified MyOwnMesh %s\n' "$rev"
  exit 0
fi

asset=myownmesh-linux-armv7-musl.tar.gz
url="https://github.com/mrjeeves/MyOwnMesh/releases/download/$rev/$asset"
tmp=$(mktemp -d build/.myownmesh.XXXXXXXX)
trap 'rm -rf -- "$tmp"' EXIT
curl_opts=(--silent --show-error --location --retry 2 --proto '=https' --proto-redir '=https')
status=$(curl "${curl_opts[@]}" --output "$tmp/$asset" --write-out '%{http_code}' "$url")
case "$status" in
  200)
    curl "${curl_opts[@]}" --fail --output "$tmp/$asset.sha256" "$url.sha256"
    read -r expected _ < "$tmp/$asset.sha256"
    [[ "$expected" =~ ^[a-f0-9]{64}$ ]] || { echo "Invalid release checksum" >&2; exit 1; }
    printf '%s  %s\n' "$expected" "$asset" | (cd "$tmp" && sha256sum --check --strict)
    tar -xOzf "$tmp/$asset" myownmesh > "$tmp/myownmesh"
    ;;
  404)
    printf 'Building MyOwnMesh %s from its source tag\n' "$rev"
    docker build --platform linux/amd64 --build-arg "MYOWNMESH_REV=$rev" \
      -f "$root/docker/myownmesh.Dockerfile" --output "type=local,dest=$root/$tmp" "$root/docker"
    ;;
  *)
    echo "MyOwnMesh asset lookup failed with HTTP $status" >&2
    exit 1
    ;;
esac

LC_ALL=C readelf -h "$tmp/myownmesh" | grep 'hard-float ABI'
LC_ALL=C readelf -A "$tmp/myownmesh" | grep -E 'Tag_CPU_arch:[[:space:]]+v7$'
if LC_ALL=C readelf -l "$tmp/myownmesh" | grep -q INTERP; then
  echo "Expected a static ARMv7 MyOwnMesh executable" >&2
  exit 1
fi

chmod 0755 "$tmp/myownmesh"
(cd "$tmp" && sha256sum myownmesh > myownmesh.sha256)
printf '%s\n' "$rev" > "$tmp/myownmesh.rev"
mv "$tmp/myownmesh" "$tmp/myownmesh.sha256" "$tmp/myownmesh.rev" build/
