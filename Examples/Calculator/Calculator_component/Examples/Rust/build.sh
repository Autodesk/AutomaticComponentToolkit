#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Rust example"
export CARGO_TARGET_DIR=build
cargo build

echo "Test C++ library"
./build/debug/calculator_example $PWD/../../Implementations/Cpp/build/calculator$OSLIBEXT

echo "Test Pascal library"
./build/debug/calculator_example $PWD/../../Implementations/Pascal/build/calculator$OSLIBEXT
