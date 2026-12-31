#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build C++ implementation"
[ -d build ] && rm -rf build
mkdir build
cmake -H. -Bbuild -DCMAKE_BUILD_TYPE=Debug
cmake --build build
