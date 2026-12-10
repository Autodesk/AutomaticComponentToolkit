#!/bin/bash
# Generates Calculation (which imports Numbers) with splitclasses="true" (C++ implementation and CppDynamic binding)
# into build-split, builds both C++ implementations with the committed stubs and runs the CppDynamic example.

set -euxo pipefail

cd "$(dirname "$0")"
source ../../Build/build.inc

rm -rf build-split
sed -E 's#(<binding language="CppDynamic")#\1 splitclasses="true"#; s#(<implementation language="Cpp")#\1 splitclasses="true"#' Calculation.xml > CalculationSplit.xml
../../$ACT Numbers.xml -suppressexamples -o build-split
../../$ACT CalculationSplit.xml -o build-split
rm CalculationSplit.xml

N=build-split/Numbers_component
C=build-split/Calculation_component

echo "Build C++ implementations"
for comp in Numbers Calculation; do
  cp ${comp}_component/Implementations/Cpp/Stub/* build-split/${comp}_component/Implementations/Cpp/Stub/
  cmake -S build-split/${comp}_component/Implementations/Cpp -B build-split/${comp}_component/Implementations/Cpp/build -DCMAKE_BUILD_TYPE=Debug
  cmake --build build-split/${comp}_component/Implementations/Cpp/build
done

echo "Build and test the example with the split CppDynamic binding"
mkdir -p $C/Examples/CppDynamic
cp Calculation_component/Examples/CppDynamic/Calculation_example.cpp $C/Examples/CppDynamic/
cat > $C/Examples/CppDynamic/CMakeLists.txt <<'CMAKE'
cmake_minimum_required(VERSION 3.5)
project(CalculationExample_CPPDynamicSplit)
set(CMAKE_CXX_STANDARD 11)
set(BINDING_DIR ${CMAKE_CURRENT_SOURCE_DIR}/../../Bindings/CppDynamic)
set(NUMBERS_BINDING_DIR ${CMAKE_CURRENT_SOURCE_DIR}/../../../Numbers_component/Bindings/CppDynamic)
add_executable(CalculationExample_CPPDynamicSplit Calculation_example.cpp ${BINDING_DIR}/calculation_dynamic.cpp)
if (UNIX)
  target_link_libraries(CalculationExample_CPPDynamicSplit ${CMAKE_DL_LIBS})
endif (UNIX)
target_include_directories(CalculationExample_CPPDynamicSplit PRIVATE ${BINDING_DIR} ${NUMBERS_BINDING_DIR})
CMAKE
cmake -S $C/Examples/CppDynamic -B $C/Examples/CppDynamic/build -DCMAKE_BUILD_TYPE=Debug
cmake --build $C/Examples/CppDynamic/build
RUN $C/Examples/CppDynamic/build/CalculationExample_CPPDynamicSplit $C/Implementations/Cpp/build $N/Implementations/Cpp/build

echo "Split build and test are done and successful"
