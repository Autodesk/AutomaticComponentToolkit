/*++

Copyright (C) 2025 Thread-safe library developers

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of Thread-safe library.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use libthreadsafe::*;

fn main() -> Result<()> {
    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap())?;
    let sr = wrapper.create_string_returner()?;
    let soft = wrapper.create_soft_string_returner()?;
    let strict = wrapper.create_strict_string_returner()?;
    println!("created: {} {} {}", sr.get_string()?, soft.get_string()?, strict.get_string()?);
    sr.thread_safety_check()?;
    soft.thread_safety_check()?;
    strict.thread_safety_check()?;
    println!("done");
    Ok(())
}
