# Node.js bindings

`<binding language="Node" indentation="tabs" />` generates a native addon for Node.js in `Bindings/NodeJS`. It loads the shared library of the component at runtime.

`Examples/KitchenSink/KitchenSink_component/Examples/NodeJS` builds the addon with a C++ compiler and tests every feature on this page. The generated `binding.gyp` does the same with `node-gyp`.

```js
const loadCalculator = require("./build/calculator_nodeaddon.node");
const wrapper = new loadCalculator("/path/to/calculator.so");
```

## Values

* 64 bit integers and pointers are returned as strings. Parameters accept a string, a `BigInt` or a number.
* An enum value is a number. The wrapper object has all of them, for example `wrapper.eColor_Red`.
* A struct is an object with one member per IDL member.
* Array parameters accept arrays and typed arrays. Results are arrays.
* Several results of a method are the members of one object. A single result is returned directly.
* An `optionalclass` can be `null`, as parameter and as result.
* A returned object has its real class, for example `Triangle` if a method that returns a `Shape` creates a triangle.

The garbage collector does not release objects of the library. Call the release method of the component, for example `wrapper.ReleaseInstance(object)`, when you are done with an object.

## Callbacks

A callback is a JavaScript function, or `null` to remove it. The `UserData` parameter does not exist in JavaScript, neither for the method nor for the function.

```js
processor.SetProgressCallback((progress, phase) => progress > 0.5);   // returns Abort
processor.Query((value) => ({ Doubled: value * 2, Known: true }), 21);
```

* The function gets the `in` parameters of the function type. It returns the `out` and `return` parameters: one directly, several as an object. Results that are missing are 0, `false` or empty.
* An exception in the function reaches the caller of the method that triggered it. Until then, no other callback runs.
* The library can call the function twice for an array or string result, once for the size and once for the data.
* An object that is passed to the function is only valid during the call. Acquire it to keep it.
* The binding keeps the function until you call `ClearCallbacks()` on the object that it was passed to, because it cannot know when the library stops using it. After that, the library can still call it, but nothing happens.
* Function types without a `UserData` parameter share one function per type. The last one wins.
* If the library calls a callback from another thread, nothing runs, and the next method call throws an error.

If a callback gets the address of a buffer as an integer, `wrapper.ReadMemory(address, length)` copies the bytes to a buffer, and `wrapper.WriteMemory(address, bytes)` writes a `Uint8Array`. The address and the length are not checked.

## Component injection

Pass the wrapper object of the other component. The addon needs the generated headers of that component in its include path.

```js
calculation.InjectComponent("Numbers", numbers);
```

## Not supported

* Methods and function types that use a struct of an imported component. They throw an error.
* Function types that return a class, and methods with two callbacks of the same function type. They only accept `null`.
