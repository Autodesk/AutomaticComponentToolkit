#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

echo "Build Pascal implementation"
[ -d build ] && rm -rf build
mkdir build
# -Cg: a shared library with global variables needs position-independent code
fpc -Cg -Fu../../Bindings/Pascal -FuInterfaces -FuStub -FU./build -o./build/optclass$OSLIBEXT Interfaces/optclass.lpr
