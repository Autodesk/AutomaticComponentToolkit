/*++

Copyright (C) 2019 PrimeDevelopers

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of Prime Numbers Library.
 It only needs the example library of this component.

Interface version: 1.2.0

*/

use libprimes::*;
use std::sync::atomic::{AtomicBool, Ordering};

static ABORT_REQUESTED: AtomicBool = AtomicBool::new(false);

unsafe extern "C" fn progress(p: f32, should_abort: *mut bool) {
    println!("Progress = {}%", (p * 100.0).round());
    if !should_abort.is_null() && p > 0.5 {
        *should_abort = true;
        ABORT_REQUESTED.store(true, Ordering::SeqCst);
    }
}
unsafe extern "C" fn quiet(_p: f32, _a: *mut bool) {}
fn main() -> Result<()> {
    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap())?;
    let (a, b, c) = wrapper.get_version()?;
    println!("LibPrimes version: {}.{}.{}", a, b, c);
    let f = wrapper.create_factorization_calculator()?;
    f.set_value(735)?;
    // SAFETY: the callback follows the C ABI and does not panic
    unsafe { f.set_progress_callback(progress)? };
    // like the python example, the callback aborts once progress exceeds 50%. The result has to
    // agree with what the callback requested (an implementation might not report progress at all).
    match f.calculate() {
        Err(e) => {
            println!("{}", e);
            assert_eq!(e.name(), "CALCULATIONABORTED");
            assert!(ABORT_REQUESTED.load(Ordering::SeqCst));
        }
        Ok(()) => assert!(!ABORT_REQUESTED.load(Ordering::SeqCst)),
    }
    // without abort the calculation completes
    unsafe { f.set_progress_callback(quiet)? };
    f.calculate()?;
    let factors = f.get_prime_factors()?;
    let text: Vec<String> = factors.iter().map(|p| { let (pr, m) = (p.prime, p.multiplicity); format!("{}^{}", pr, m) }).collect();
    println!("{} = {}", f.get_value()?, text.join(" * "));
    assert_eq!(text.join(" * "), "3^1 * 5^1 * 7^2");
    Ok(())
}
