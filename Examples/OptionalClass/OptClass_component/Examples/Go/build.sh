#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Go example"
[ -d build ] && rm -rf build
mkdir build
GO111MODULE=off go build -o build/OptClass_example OptClass_example.go

echo "Test C++ library"
./build/OptClass_example "$PWD/../../Implementations/Cpp/build/optclass$OSLIBEXT"

echo "Test Pascal library"
./build/OptClass_example "$PWD/../../Implementations/Pascal/build/optclass$OSLIBEXT"
