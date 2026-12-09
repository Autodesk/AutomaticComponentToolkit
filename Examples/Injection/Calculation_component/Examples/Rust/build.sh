#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Rust example"
export CARGO_TARGET_DIR=build
cargo build

echo "Test C++ library"
./build/debug/calculation_example $PWD/../../Implementations/Cpp/build/calculation$OSLIBEXT $PWD/../../../Numbers_component/Implementations/Cpp/build/numbers$OSLIBEXT

echo "Test Pascal library"
./build/debug/calculation_example $PWD/../../Implementations/Pascal/build/calculation$OSLIBEXT $PWD/../../../Numbers_component/Implementations/Pascal/build/numbers$OSLIBEXT
