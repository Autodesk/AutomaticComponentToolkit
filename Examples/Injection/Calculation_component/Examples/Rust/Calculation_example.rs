/*++

Copyright (C) 2019 Calculation developers

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of Calculation library.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use calculation::Wrapper;
fn main() -> calculation::Result<()> {
    let a: Vec<String> = std::env::args().collect();
    let wrapper = Wrapper::new(&a[1])?;
    let (ma, mi, mc) = wrapper.get_version()?;
    println!("Calculation version: {}.{}.{}", ma, mi, mc);
    let numbers = numbers::Wrapper::new(&a[2])?;
    let (ma, mi, mc) = numbers.get_version()?;
    println!("Numbers version: {}.{}.{}", ma, mi, mc);
    wrapper.inject_component("Numbers", numbers.get_symbol_lookup_method()?)?;
    let calc = wrapper.create_calculator()?;
    calc.enlist_variable(&numbers.create_variable(10.0)?)?;
    calc.enlist_variable(&numbers.create_variable(5.0)?)?;
    let s = calc.add()?.get_value()?;
    println!("   sum={}", s);
    assert_eq!(s, 15.0);
    calc.get_enlisted_variable(1)?.set_value(15.0)?;
    let s = calc.add()?.get_value()?;
    println!("newSum={}", s);
    assert_eq!(s, 25.0);
    // the shortcut generated for imported components: wrapper.numbers() gives access to the injected wrapper
    println!("multiply={}", calc.multiply()?.get_value()?);
    Ok(())
}
