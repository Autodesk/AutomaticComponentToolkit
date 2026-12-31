#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Test C++ library"
python3 KitchenSink_Example.py "$PWD/../../Implementations/Cpp/build/kitchensink$OSLIBEXT"
