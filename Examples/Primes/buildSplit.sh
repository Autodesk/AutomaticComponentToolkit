#!/bin/bash
# Generates Primes with splitclasses="true" (C++ implementation and CppDynamic binding) into build-split,
# builds the split C++ implementation with the committed stubs and runs the CppDynamic example against it.

set -euxo pipefail

cd "$(dirname "$0")"
source ../../Build/build.inc

rm -rf build-split
sed -E 's#(<binding language="CppDynamic")#\1 splitclasses="true"#; s#(<implementation language="Cpp")#\1 splitclasses="true"#' libPrimes.xml > libPrimesSplit.xml
../../$ACT libPrimesSplit.xml -o build-split
rm libPrimesSplit.xml

C=build-split/LibPrimes_component

echo "Build split C++ implementation"
cp LibPrimes_component/Implementations/Cpp/Stub/* $C/Implementations/Cpp/Stub/
cmake -S $C/Implementations/Cpp -B $C/Implementations/Cpp/build -DCMAKE_BUILD_TYPE=Debug
cmake --build $C/Implementations/Cpp/build

echo "Build and test the example with the split CppDynamic binding"
mkdir -p $C/Examples/CppDynamic
cp LibPrimes_component/Examples/CppDynamic/LibPrimes_example.cpp $C/Examples/CppDynamic/
cat > $C/Examples/CppDynamic/CMakeLists.txt <<'EOF'
cmake_minimum_required(VERSION 3.5)
project(LibPrimesExample_CPPDynamicSplit)
set(CMAKE_CXX_STANDARD 11)
set(BINDING_DIR ${CMAKE_CURRENT_SOURCE_DIR}/../../Bindings/CppDynamic)
add_executable(LibPrimesExample_CPPDynamicSplit LibPrimes_example.cpp ${BINDING_DIR}/libprimes_dynamic.cpp)
if (UNIX)
  target_link_libraries(LibPrimesExample_CPPDynamicSplit ${CMAKE_DL_LIBS})
endif (UNIX)
target_include_directories(LibPrimesExample_CPPDynamicSplit PRIVATE ${BINDING_DIR})
EOF
cmake -S $C/Examples/CppDynamic -B $C/Examples/CppDynamic/build -DCMAKE_BUILD_TYPE=Debug
cmake --build $C/Examples/CppDynamic/build
RUN $C/Examples/CppDynamic/build/LibPrimesExample_CPPDynamicSplit $C/Implementations/Cpp/build

echo "Split build and test are done and successful"
