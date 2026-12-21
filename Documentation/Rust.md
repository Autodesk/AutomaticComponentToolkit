# Rust bindings

ACT generates a Rust crate that loads a component at run time (`dlopen`/`LoadLibrary`), like the other dynamic bindings. Rust is a binding language only; ACT does not generate implementation stubs in Rust.

## Generating

Add a binding to the component description:

```xml
<bindings>
  <binding language="Rust" indentation="2spaces" />
</bindings>
```

ACT writes `Bindings/Rust/Cargo.toml` and `Bindings/Rust/src/lib.rs`. The crate has no dependencies besides other generated crates of imported components. Add it to your project as a path dependency:

```toml
[dependencies]
libprimes = { path = "LibPrimes_component/Bindings/Rust" }
```

Unless ACT is called with `-suppressexamples`, ACT also writes a small application to `Examples/Rust`.

## Requirements

Rust 1.65 or newer. Older compilers down to 1.57 build the crates but warn about nested `unsafe` blocks.

## Using a component

```rust
use libprimes::Wrapper;

fn main() -> libprimes::Result<()> {
    let wrapper = Wrapper::new("path/to/libprimes")?; // the platform's file extension is not added
    let (major, minor, micro) = wrapper.get_version()?;
    println!("version {major}.{minor}.{micro}");
    let calculator = wrapper.create_factorization_calculator()?;
    calculator.set_value(735)?;
    calculator.calculate()?;
    for factor in calculator.get_prime_factors()? {
        let (prime, multiplicity) = (factor.prime, factor.multiplicity);
        println!("{prime}^{multiplicity}");
    }
    Ok(())
}
```

* Function names are snake case (`GetPrimeFactors` becomes `get_prime_factors`). Names that are keywords in Rust get a trailing underscore. IDL type or method names that collide with generated crate items (such as `Result`, `Error`, `Wrapper`, `Handle`, `Class`, `new`, `handle`, `is`, `downcast`, `into_kind`) are rejected during code generation.
* `return` and `out` parameters are returned: a single value as is, several as a tuple. Every call returns `Result<T>`.
* Instances are released when they are dropped. They keep the library loaded for as long as any of them is alive.
* Strings are `&str` in and `String` out; arrays are slices in and `Vec` out.

### Errors

`Error` has the public fields `code` and `message`. Its `Display` output reads `<Namespace>Error NAME (code): message`. The codes are available as constants in the `error_code` module.

### Types

| IDL | Rust |
| --- | --- |
| `uint8`...`int64`, `single`, `double`, `bool` | `u8`...`i64`, `f32`, `f64`, `bool` |
| `pointer` | `*mut c_void` |
| `enum` | a Rust `enum` with explicit values |
| `struct` | `#[repr(C)]` struct, or `#[repr(C, packed)]` where C would add padding |
| `rows`/`columns` members | `[T; rows]` or `[[T; rows]; columns]`, indexed `[column][row]` like the other bindings |

Structs of the C ABI are packed without padding. A packed struct cannot be borrowed field by field: copy the field into a local first, as in the example above.

Enumerations written by the library are checked before they reach your code. A value that the binding does not know yields an error with the code for an invalid cast.

## Classes

Classes are structs that dereference to their parent class, so the methods of the parent are available on the child. Every class implements `Class`, which carries the type identifiers used for run-time type checks:

* `instance.is::<Giraffe>()` tells whether an instance is, or derives from, a class.
* `instance.downcast::<Giraffe>()` consumes the instance and returns `Result<Giraffe, Animal>`.
* `animal.into_kind()` returns an enum with a variant per derived class, to be used in a `match`.

These need a `classtypeidmethod` in the IDL.

## Threads

Class instances are neither `Send` nor `Sync`: ACT's C ABI does not guarantee thread-safe reference counting (`AcquireInstance`/`ReleaseInstance` are not guaranteed atomic across existing C++ stubs and Pascal implementations) or locking on `Base` methods across all implementations. Methods on classes declared with `threadsafetyoption="strict"` or `threadsafetyoption="soft"` still acquire the instance lock, matching the C++ dynamic binding.

## Callbacks

A function type with a user data pointer, used by a method that takes the callback and the pointer, is offered with closures:

```rust
let calls = Arc::new(AtomicUsize::new(0));
let counter = calls.clone();
writer.set_progress_callback(move |progress, _identifier| {
    counter.fetch_add(1, Ordering::SeqCst);
    progress > 0.5 // the value returned for an `out` or `return` parameter is written back
})?;
```

* Parameters of the function type become closure arguments (strings as `&str`, arrays as slices, enumerations checked, classes as borrowed references). `out` and `return` parameters become the return value of the closure, a tuple if there are several.
* The closure has to be `Send + 'static`. Several callbacks of one method share state through an `Arc<Mutex<..>>`.
* ACT's IDL does not distinguish callbacks that the library retains (setters, factories) from callbacks only invoked during the call, so **every** call to a closure-taking method keeps its closure state alive in the `Wrapper` until the wrapper and all instances created from it are dropped. This prevents use-after-free when a callback is replaced (even from inside a running callback), but means calling a closure-taking method in a loop accumulates one closure state per call until the wrapper is dropped. For hot loops or short-lived synchronous callbacks, use the `unsafe` `<name>_raw` variant instead. Do not capture the `Wrapper` or class instances in a closure, as that creates a reference cycle that keeps the library from ever unloading.
* The library may call the closure from any thread. Calls of one callback are serialised, so the closure must not cause the same callback to be called again while it runs.
* A panic in the closure aborts the process, because it cannot unwind through the library.

The same method exists with the callbacks of the C ABI as `<name>_raw`. It is `unsafe` and takes the function pointer and the user data. Function types that cannot be mapped (no user data pointer, arrays or structs that the callback has to fill) are only available this way, under their normal name. Callback functions have to be `unsafe extern "C" fn`, must not panic, and anything they are given has to outlive the registration.

## Injection

If a component imports another one, the binding of the importing component depends on the binding of the imported one. Load both and pass the imported wrapper:

```rust
let numbers = numbers::Wrapper::new(numbers_path)?;
let wrapper = calculation::Wrapper::new(calculation_path)?;
wrapper.inject_numbers(&numbers)?;
```

`inject_<namespace>` keeps the imported wrapper alive. The injection function of the IDL (named by `injectionmethod`, `inject_component` in the example) takes the raw symbol lookup method and is `unsafe`.

## Platforms and status

The binding is tested on macOS (arm64) and in the Linux image of the CI, and its Windows code path is checked with `cargo check --target x86_64-pc-windows-gnu`. Generated crates build without warnings with `cargo clippy`.

The `enumarray` parameter type is accepted by the IDL but no binding of ACT generates it, so the Rust binding does not either.
