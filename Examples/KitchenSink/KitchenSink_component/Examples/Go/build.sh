#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Go example"
[ -d build ] && rm -rf build
mkdir build
GO111MODULE=off go build -o build/KitchenSink_example KitchenSink_example.go

echo "Test C++ library"
./build/KitchenSink_example "$PWD/../../Implementations/Cpp/build/kitchensink$OSLIBEXT"
