# KitchenSink

A deliberately artificial component that uses **every construct the IDL supports** (and every construct lib3mf relies on). It is a test bed for bindings and implementations, not a real library.

When you change a binding generator, generate `KitchenSink.xml` and run that binding's test. If something compiles for lib3mf but not for KitchenSink, or the other way round, the generator has a gap.

## What it covers

| Area | Constructs |
|---|---|
| Types | `bool`, `uint8` to `uint64`, `int8` to `int64`, `single`, `double`, `pointer`, `string` |
| Directions | `in`, `out` and `return` for each of the above |
| Enums | contiguous, with gaps, used as parameter, struct member and struct member array |
| Structs | homogeneous numeric (`Vec3`, `Vec2`, `Triangle`, `Transform`), heterogeneous (`Mixed`, `Beam`), every scalar type (`AllScalars`), array members, non-square 2D members, enum and pointer members |
| Arrays | `basicarray` of every element type as `in` and `out`, `structarray` of homogeneous and heterogeneous structs as `in` and `out`, empty arrays, large arrays |
| Classes | three level hierarchy with two siblings, `class` and `optionalclass` as `in`, `out` and `return`, downcasting a returned base class, two class parameters |
| Callbacks | `functiontype` with `return`, `out`, `enum`, `pointer`, `class`, array in and out, and `UserData` parameters, with and without user data, two callbacks sharing one user data |
| Library | version, prerelease, build info, journal, injection and symbol lookup methods, global methods with plain, struct and array parameters, thread safety option, `disablestringoutcache`, a method without parameters, a method that always throws |

Not covered on purpose: `importcomponent` (see `Examples/Injection`) and `enumarray` (no binding generates it).

IDL rules found while writing it: descriptions must start with a letter, and global methods cannot have `string` out or return parameters.

## Bindings and tests

| Binding | Status |
|---|---|
| WASM | `KitchenSink_component/Examples/WASM/KitchenSink_Test.mjs`, built and run by `buildExample.py` (needs Emscripten and node) |
| Go | `KitchenSink_component/Examples/Go`, built and run by its `build.sh` |
| Python | `KitchenSink_component/Examples/Python`, built and run by its `build.sh` |
| Node | `KitchenSink_component/Examples/NodeJS`, built and run by its `build.sh` (needs the headers of Node.js) |
| CSharp | `KitchenSink_component/Examples/CSharp`, built and run by its `build.sh` (needs .NET 6) |
| Java | `KitchenSink_component/Examples/Java9`, built and run by its `build.sh` (downloads JNA) |
| Cpp, CppDynamic, CDynamic | generated, no test yet |
| Others | add the binding to `KitchenSink.xml` and a test in `KitchenSink_component/Examples`; `build.sh` runs every `build.sh` in there |

The C++ implementation under `KitchenSink_component/Implementations/Cpp` is hand-completed, so regenerating does not overwrite it. When you add a method to `KitchenSink.xml`, add it to the stub by hand. Constructs that a binding does not support yet are listed as known gaps in its test and reported without failing the run. The WASM test has none at the moment.
