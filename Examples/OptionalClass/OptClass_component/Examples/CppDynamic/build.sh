#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build C++ dynamic example"
[ -d build ] && rm -rf build
mkdir build
cmake -H. -Bbuild -DCMAKE_BUILD_TYPE=Debug
cmake --build build

echo "Test C++ library"
./build/OptClassExample_CPPDynamic "$PWD/../../Implementations/Cpp/build/optclass$OSLIBEXT"

echo "Test Pascal library"
./build/OptClassExample_CPPDynamic "$PWD/../../Implementations/Pascal/build/optclass$OSLIBEXT"
