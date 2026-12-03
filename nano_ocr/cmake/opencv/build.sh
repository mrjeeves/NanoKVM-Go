#!/usr/bin/env bash
set -euo pipefail

source_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ocr_dir="$(cd "$source_dir/../.." && pwd)"
build_dir="$ocr_dir/.cache/opencv-build"
install_prefix="${1:?Provide the OpenCV install prefix}"

cmake -S "$source_dir" \
    -B "$build_dir" \
    -DCMAKE_TOOLCHAIN_FILE="$ocr_dir/conan/conan_toolchain.cmake" \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_INSTALL_PREFIX="$install_prefix" \
    -DFETCHCONTENT_BASE_DIR="$ocr_dir/.cache/opencv" \
    -DCMAKE_CXX_FLAGS_RELEASE="-Os -ffunction-sections -fdata-sections" \
    -DCMAKE_C_FLAGS_RELEASE="-Os -ffunction-sections -fdata-sections"
cmake --build "$build_dir" --parallel "$(nproc)"
cmake --install "$build_dir"
