#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Pascal example"
[ -d build ] && rm -rf build
mkdir build
fpc -Fu../../Bindings/Pascal -FU./build -o./build/OptClass_Example$OSEXEEXT OptClass_Example.lpr

echo "Test C++ library"
./build/OptClass_Example$OSEXEEXT "$PWD/../../Implementations/Cpp/build/optclass$OSLIBEXT"

echo "Test Pascal library"
./build/OptClass_Example$OSEXEEXT "$PWD/../../Implementations/Pascal/build/optclass$OSLIBEXT"
