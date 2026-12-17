/*++

Copyright (C) 2019 Calculator developers

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of Calculator library.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use calculator::*;
fn main() -> Result<()> {
    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap())?;
    let (major, minor, micro) = wrapper.get_version()?;
    println!("Calculator version: {}.{}.{}", major, minor, micro);
    let calc = wrapper.create_calculator()?;
    calc.enlist_variable(&wrapper.create_variable(2.0)?)?;
    calc.enlist_variable(&wrapper.create_variable(3.0)?)?;
    let sum = calc.add()?.get_value()?;
    println!("   sum = {}", sum);
    assert_eq!(sum, 5.0);
    println!("Changing the value of the first summand");
    calc.get_enlisted_variable(0)?.set_value(10.0)?;
    let new_sum = calc.add()?.get_value()?;
    println!("newSum = {}", new_sum);
    assert_eq!(new_sum, 13.0);
    Ok(())
}
