#!/bin/bash
set -euxo pipefail

cd "$(dirname "$0")"
echo "Download JNA"
[ -f jna-5.14.0.jar ] || curl -O https://repo1.maven.org/maven2/net/java/dev/jna/jna/5.14.0/jna-5.14.0.jar

echo "Compile Java Bindings"
javac -classpath *.jar kitchensink/*

echo "Create JAR"
jar cvf kitchensink-1.2.3-alpha+test.jar kitchensink
