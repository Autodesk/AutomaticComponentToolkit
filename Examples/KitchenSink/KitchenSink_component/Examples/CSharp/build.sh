#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build C# example"
[ -d bin ] && rm -rf bin
[ -d obj ] && rm -rf obj
dotnet restore KitchenSink_Example.csproj
dotnet build KitchenSink_Example.csproj --configuration Debug

pushd bin/Debug/net6.0
echo "Test C++ library"
rm -f kitchensink.dll
ln -s ../../../../../Implementations/Cpp/build/kitchensink$OSLIBEXT kitchensink.dll
dotnet KitchenSink_Example.dll
popd
