# Automatic Component Toolkit
[![Build](https://github.com/Autodesk/AutomaticComponentToolkit/actions/workflows/build.yml/badge.svg?branch=develop)](https://github.com/Autodesk/AutomaticComponentToolkit/actions/workflows/build.yml?query=branch%3Adevelop)
[![Build ACT examples](https://github.com/Autodesk/AutomaticComponentToolkit/actions/workflows/build_examples.yml/badge.svg?branch=develop)](https://github.com/Autodesk/AutomaticComponentToolkit/actions/workflows/build_examples.yml?query=branch%3Adevelop)

The Automatic Component Toolkit (ACT) is a code generator that takes an instance of an [Interface Description Language](#interface-description-language-idl) file and generates 
a [thin C89-API](#thin-c89-api), [implementation stubs](#implementation-stubs) and [language bindings](#language-bindings) of your desired software component.


__You might not know that yet, but this toolkit is the ultimate solution for you if__
- you want to write code that somebody else should use in a separate application
- you want to create an extensible plugin system for your application 
- you need to merge two codebases with separate long-lasting history or
- you want to deploy your code into a properly made production cloud service.

__Not using ACT for any of these purposes will either make you one of those three things:__
- redevelop most of the features ACT offers over time by yourself
- rewrite your code using ACT in the first place
- live a very miserable life.


## Concepts of ACT:

### Interface Description Language (IDL)
The IDL file defines the types and functions of your API and serves as the source for the automatically generated Code.
The exact schema of the IDL and explanation of each element is described in [Documentation/IDL.md](Documentation/IDL.md).

### Thin C89-API
A thin C89-API is a C header file that declares all functions, structs, enums and constants exported by your software component. The C89-API unambiguously defines the binary interface (ABI) of the component.

### Implementation Stubs
An implementation stub is a collection of source files in a certain programming language *L*
that implements
- the classes, structs, methods, ... defined by the IDL
- as well as the mapping between the thin C89 API and these native classes.
Such an implementation stub fulfills the interface and compiles by itself, however, it does not contain any domain logic.

### Language Bindings
A language binding of the component for programming language *C* implements the classes, enums, methods, ... defined by the IDL by
calling the functions exported by your component via the thin C89-API.
A consumer of your component only needs to include the language binding relevant for them and not worry about the C89 interface or the underlying implementation.

## How to use ACT:
1) Download the precompiled binaries of from one of the [releases](../../releases)
2) Write an interface description file `idl_file.xml` for your desired component
3) Generate implementation stubs and language bindings for your component:
<br/>`act.exe idl_file.xml`
4) Integrate the generated code in your project

You are probably best of starting of with our extensive [Tutorial](Examples/Primes/Tutorial.md).

Alternatively to 1) build ACT from source ([master](../../tree/master) for a released vesion, [develop](../../tree/develop) for the latest developments):
1. Install go https://golang.org/doc/install
2. Build automaticcomponenttoolkit.go:
<br/>`Build\build.bat` on Windows or <br/>`Build\build.sh` on Unix

## Language Support
ACT supports generation of bindings or implementation stubs for C++, C, Pascal, Golang, NodeJS and Python3. However, not all features of the IDL are yet supported by the individual binding or implementation language:
  
#### Feature Matrix: Bindings
| Binding         |         Status                                             | Operating Systems |   class   |  scalar type  |     struct    |  enumeration  |     string    | basicarray | structarray | Callbacks | Error Message Propagation | Injection | API Documentation |
|:---------------:|:----------------------------------------------------------:|:-----------------:|:---------:|:-------------:|:-------------:|:-------------:|:-------------:|:----------:|:-----------:|:---------:|:---------:|:---------:|:---------:|
| C++             | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | + | + |
| C++ Dynamic     | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | + | + |
| C               | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | - | - |
| C Dynamic       | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | - | - |
| Pascal          | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | + | + |
| Python3         | ![](Documentation/images/Tick.png) complete (but not very pythonic) | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | + | - |
| Golang         | ![](Documentation/images/Tick.png) mature                  | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | + | - |
| NodeJS          | ![](Documentation/images/O.png) partial support            | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |     ?    |      ?      |     -     |         +        | - | - |
| WebAssembly (Emscripten) | ![](Documentation/images/O.png) partial support | Browser, Node.js | in,out,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   |    in     |         +        | - | - |
| C#              | ![](Documentation/images/O.png) experimental               | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |      -     |      -      |     -     |         +        | - | - |
| Java            | ![](Documentation/images/Tick.png) experimental            | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |    in,out  |    in,out   |    in     |         +        | + | - |
| PHP             | ![](Documentation/images/X.png) not implemented            | Win, Linux, MacOS | -         | -             |       -       |       -       |      -        |       -    |      -      |     -     |         -        | - | - |

#### Feature Matrix: Implementation Stubs
| Implementation |         Status                                        | Operating Systems |   class   |  scalar type  |     struct    |  enumeration  |     string    | basicarray | structarray | Callbacks | Journaling | Error Message Propagation | Injection |
|:--------------:|:-----------------------------------------------------:|:-----------------:|:---------:|:-------------:|:-------------:|:-------------:|:-------------:|:----------:|:-----------:|:---------:|:----------:|:---------:|:---------:|
| C++            | ![](Documentation/images/Tick.png) mature             | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   | in        | +          | +         | + |
| Pascal         | ![](Documentation/images/Tick.png) mature             | Win, Linux, MacOS | in,return | in,out,return | in,out,return | in,out,return | in,out,return |   in,out   |    in,out   | in        | -          | +         | + |

#### WebAssembly binding notes
The WASM binding is generated as one `<base>_bindings.cpp` for Emscripten (embind). It wraps the generated C++ binding, so the component definition must list a `Cpp` binding as well as `WASM`. The generated `Examples/WASM/buildExample.py` builds the component with `em++` and runs the examples with node; it also writes TypeScript declarations (`.d.ts`).

* Objects returned by the library are handles to C++ objects. Call `.delete()` on them (and on struct wrappers) when you are done.
* C++ exceptions surface as JavaScript errors; the library's error message is in `e.message`.
* 64 bit integers and `pointer` values are `BigInt` in JavaScript.
* Basic arrays are exchanged as typed arrays (`Float32Array`, `BigUint64Array`, ...). Structs whose members share one numeric type are exchanged as one interleaved typed array; other structs as an object with one typed array per member.
* A function of the IDL that takes a callback takes a JavaScript function instead (`null` removes it), and the user data pointer is hidden. The function receives the in-parameters of the callback type in IDL order. Its result is the return value of the function: one result directly, several results as an object keyed by parameter name. An exception thrown by the function reaches the caller of the method that triggered the callback.
  * A class argument arrives as an object of its most derived type, and the JavaScript object owns a reference: call `.delete()` on it.
  * An array out-parameter is returned as a typed array (or a plain array). The library may call the callback once to ask for the size and again to fetch the data, so the function can run more than once per library call.
  * Some libraries pass the address of a buffer as an integer (a `uint64` or `pointer`, for example a write callback). `ReadMemory(address, length)` copies bytes from such an address into a `Uint8Array`, and `WriteMemory(address, bytes)` copies bytes to it. Both are functions of the module and are only generated for components that have callbacks.
  * A callback type is not supported if it has an enum or struct parameter of an imported component, or a class parameter of an imported component.
* Classes of imported components can be passed as parameters and returned. Methods that take or return an enum or struct of an imported component are not exposed (the generated file lists them as skipped).
* Link the module with `ENVIRONMENT=web,worker,node` to run it in a browser (this is the default of the generated build script). The KitchenSink test passes in headless Chrome and in node, with Emscripten 4.0.21 and 7.0.1.

## Example
A complete example of the implementation and usage of an ACT component can be found in [Examples/Primes](Examples/Primes).
This folder also contains a complete [Tutorial](Examples/Primes/Tutorial.md) to set up this example project.

[Examples/KitchenSink](Examples/KitchenSink) is a deliberately artificial component that uses every construct of the IDL: all types in every direction, structs, arrays, class hierarchies, callbacks and more. It is not meant to be a model for a real library, but it is a good resource for building and testing language bindings and for reproducing binding issues.

## Background: the hourglass pattern-API for shared software components
A very clean approach to creating software components is the hourglass pattern for APIs.
The rationale is to pipe any domain code with a thick API through a C89-interface, narrowing exported types
and functions to C89-types and methods, and thereby also catching all exceptions.

            Domain-Code with thick API
      \ (templates, complex classes, custom  /
         \ exceptions, custom control flows/
           \         ...                /
             \                        /
                Narrow C89-interface (thin API)
                  (return values,
                   error codes, 
                   error strings)
               /                     \
             /                         \
        Language bindings in any other language;
                      Thick API

This enables producers of libraries to use their own programming paradigms and styles, without affecting their consumer and results in a great isolation of code (and responsibility) between library-producer and -consumer.
Due to the very clear interface, such libraries are very easy to integrate in existing projects.

A very detailed introduction the topic this presentation: https://www.youtube.com/watch?v=PVYdHDm0q6Y

### Difficulty of the hourglass pattern:
Generating (and maintaining!) the required layers of interfaces (language bindings, thin API and domain code-API) and their consistency is labor-intensive and error prone _if_ it is not automated. That's what ACT is here for.

## Contributing
The Automatic Component Toolkit is an open source project.

Contributions are welcome and we are looking for people that can improve existing language bindings or create new bindings or implementation stubs. Have a look at the [contributor's guide](CONTRIBUTING.md) for details.
