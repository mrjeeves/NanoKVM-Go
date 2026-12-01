FROM rust:1.88.0-bookworm AS builder

RUN apt-get update && apt-get install -y --no-install-recommends python3-venv \
    && rm -rf /var/lib/apt/lists/*
RUN python3 -m venv /opt/zig && /opt/zig/bin/pip install --no-cache-dir ziglang==0.13.0 \
    && printf '#!/bin/sh\nexec /opt/zig/bin/python -m ziglang "$@"\n' > /usr/local/bin/zig \
    && chmod +x /usr/local/bin/zig
RUN rustup target add armv7-unknown-linux-musleabihf \
    && cargo install cargo-zigbuild --version 0.19.8 --locked

ARG MYOWNMESH_REV
WORKDIR /src
RUN git clone --depth 1 --branch "$MYOWNMESH_REV" https://github.com/mrjeeves/MyOwnMesh.git .
ENV CARGO_TARGET_ARMV7_UNKNOWN_LINUX_MUSLEABIHF_RUSTFLAGS="-C target-feature=+crt-static -C link-arg=-Wl,-u,getrandom"
RUN cargo zigbuild --locked --release --bin myownmesh --target armv7-unknown-linux-musleabihf

FROM scratch
COPY --from=builder /src/target/armv7-unknown-linux-musleabihf/release/myownmesh /myownmesh
