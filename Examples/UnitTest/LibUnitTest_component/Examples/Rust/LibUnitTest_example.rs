/*++

Copyright (C) 2018 Autodesk

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of ACT UnitTest FrameWork.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use libunittest::*;
fn main() -> Result<()> {
    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap())?;
    let (a, b, c) = wrapper.get_version()?;
    println!("libunittest.version = {}.{}.{}", a, b, c);
    let t = wrapper.create_test_classs()?;
    t.set_value(2.5)?;
    assert_eq!(t.value()?, 2.5);
    let r = t.unit_test1(255, 65535, u32::MAX, u64::MAX)?;
    println!("{:?}", r);
    assert_eq!(r, (255, 65535, u32::MAX, u64::MAX));
    let r = t.unit_test2(-128, -32768, i32::MIN, i64::MIN)?;
    assert_eq!(r, (-128, -32768, i32::MIN, i64::MIN));
    let r = t.unit_test3(true, 1.5, -2.25, TestEnum::Option20)?;
    println!("{:?}", r);
    let (s1, s2) = t.unit_test4("héllo wörld")?;
    println!("{:?} {:?}", s1, s2);
    Ok(())
}
