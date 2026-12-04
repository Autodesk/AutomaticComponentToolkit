/*++

Copyright (C) 2025 Thread-safe library developers

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of Thread-safe library.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use libthreadsafe::*;
use std::sync::Arc;
fn main() -> Result<()> {
    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap())?;
    let sr = Arc::new(wrapper.create_string_returner()?);
    let soft = Arc::new(wrapper.create_soft_string_returner()?);
    let strict = Arc::new(wrapper.create_strict_string_returner()?);
    println!("created: {} {} {}", sr.get_string()?, soft.get_string()?, strict.get_string()?);
    let mut handles = vec![];
    for _ in 0..5 {
        let s = strict.clone();
        handles.push(std::thread::spawn(move || { for _ in 0..10000 { s.get_string().unwrap(); s.thread_safety_check().unwrap(); } }));
    }
    for h in handles { h.join().unwrap(); }
    println!("threads done");
    Ok(())
}
