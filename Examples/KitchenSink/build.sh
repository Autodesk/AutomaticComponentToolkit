#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../Build/build.inc

echo "Generate IDL"
../../$ACT KitchenSink.xml

echo "Build the C++ library"
./KitchenSink_component/Implementations/Cpp/build.sh

echo "Build and test bindings examples with the C++ library"
for example in ./KitchenSink_component/Examples/*/build.sh; do
    "$example"
done
python3 ./KitchenSink_component/Examples/WASM/buildExample.py
echo "Build and test are done and successful"
