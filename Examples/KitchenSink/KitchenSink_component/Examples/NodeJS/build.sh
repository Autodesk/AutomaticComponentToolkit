#!/bin/bash

set -euxo pipefail

cd "$(dirname "$0")"
source ../../../../../Build/build.inc

BINDING=../../Bindings/NodeJS

# The V8 headers must be those of the node that loads the addon. Distributions of nodejs.org contain them.
NODE_INCLUDE="$(node -p 'require("path").resolve(process.execPath, "..", "..", "include", "node")')"
if [ ! -f "$NODE_INCLUDE/node.h" ]; then
    echo "The headers of Node.js were not found in $NODE_INCLUDE"
    exit 1
fi

echo "Build Node.js addon"
[ -d build ] && rm -rf build
mkdir build
FLAGS="-shared -fPIC"
[ "$(uname)" = "Darwin" ] && FLAGS="$FLAGS -undefined dynamic_lookup"
c++ -std=c++17 $FLAGS -DBUILDING_NODE_EXTENSION -DNODE_GYP_MODULE_NAME=kitchensink_nodeaddon \
    -I"$NODE_INCLUDE" -I$BINDING $BINDING/*.cc -o build/kitchensink_nodeaddon.node

echo "Test C++ library"
node KitchenSink_Example.js "$PWD/../../Implementations/Cpp/build/kitchensink$OSLIBEXT"
