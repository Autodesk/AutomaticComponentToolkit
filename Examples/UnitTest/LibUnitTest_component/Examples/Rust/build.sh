#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Rust example"
export CARGO_TARGET_DIR=build
cargo build

echo "Test C++ library"
./build/debug/libunittest_example $PWD/../../Implementations/Cpp/build/libunittest$OSLIBEXT

echo "Test Pascal library"
./build/debug/libunittest_example $PWD/../../Implementations/Pascal/build/libunittest$OSLIBEXT
