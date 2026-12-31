#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Test C++ library"
python3 OptClass_Example.py "$PWD/../../Implementations/Cpp/build/optclass$OSLIBEXT"

echo "Test Pascal library"
python3 OptClass_Example.py "$PWD/../../Implementations/Pascal/build/optclass$OSLIBEXT"
