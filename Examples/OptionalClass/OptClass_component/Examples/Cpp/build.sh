#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build C++ implicit example with the Cpp library"
[ -d build-cpp ] && rm -rf build-cpp
mkdir build-cpp
pushd build-cpp
cmake -H.. -B. -DCMAKE_BUILD_TYPE=Debug -DOPTCLASS_LIB_LOCATION="$PWD/../../../Implementations/Cpp/build/optclass$OSLIBEXT"
cmake --build .
RUN ./OptClassExample_CPPImplicit "$PWD/../../../Implementations/Cpp/build"
popd

echo "Build C++ implicit example with the Pascal library"
[ -d build-pascal ] && rm -rf build-pascal
mkdir build-pascal
pushd build-pascal
cmake -H.. -B. -DCMAKE_BUILD_TYPE=Debug -DOPTCLASS_LIB_LOCATION="$PWD/../../../Implementations/Pascal/build/optclass$OSLIBEXT"
cmake --build .
RUN ./OptClassExample_CPPImplicit "$PWD/../../../Implementations/Pascal/build"
popd
