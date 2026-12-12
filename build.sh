#!/usr/bin/env bash
# Usage: ./build.sh /path/to/MasterDnsVPN-source /path/to/android-ndk
# Needs Go >= 1.25 (go.mod), internet for modules, and the NDK (r27 used upstream).
set -euo pipefail
SRC=$(realpath "$1"); NDK=$(realpath "$2"); HERE=$(cd "$(dirname "$0")" && pwd)
TC="$NDK/toolchains/llvm/prebuilt/linux-x86_64/bin"
OUT="$HERE/out"; mkdir -p "$SRC/cmd/masterlib" "$OUT"
cp "$HERE/main.go" "$SRC/cmd/masterlib/main.go"

build_go() { # abi goarch cc
  mkdir -p "$OUT/$1"
  (cd "$SRC" && CGO_ENABLED=1 GOOS=android GOARCH=$2 CC="$TC/$3" \
     go build -trimpath -ldflags="-s -w" -buildmode=c-shared \
     -o "$OUT/$1/libmasterdns.so" ./cmd/masterlib)
}
build_go arm64-v8a arm64 aarch64-linux-android21-clang
build_go x86_64    amd64 x86_64-linux-android21-clang

# hev-socks5-tunnel (MIT): upstream's documented layout is a "jni" folder
HEV="$OUT/hevbuild"; rm -rf "$HEV"; mkdir -p "$HEV"
git clone --recursive --depth 1 https://github.com/heiher/hev-socks5-tunnel "$HEV/jni"
(cd "$HEV" && "$NDK/ndk-build" APP_ABI="arm64-v8a x86_64" APP_PLATFORM=android-21)

# JNI bridge
for p in "arm64-v8a aarch64-linux-android21-clang" "x86_64 x86_64-linux-android21-clang"; do
  set -- $p
  cp "$HEV/libs/$1/libhev-socks5-tunnel.so" "$OUT/$1/"
  "$TC/$2" -shared -fPIC -O2 -o "$OUT/$1/libsixbridge.so" "$HERE/master_jni.c" \
     -L"$OUT/$1" -lmasterdns -lhev-socks5-tunnel
done
echo "Done: $OUT/{arm64-v8a,x86_64}/lib*.so"
