/*++

Copyright (C) 2021 ADSK

All rights reserved.

Abstract: Rust example that exercises the Rust bindings of RTTI.
 It only needs the example library of this component.

Interface version: 1.0.0

*/

use rtti::*;
fn main() {
    // exception methods against a missing library (first part of the python example)
    let e = Wrapper::new("nonexistent_library").err().expect("should fail");
    println!("{}", e);
    assert_eq!(e.code, error_code::COULDNOTLOADLIBRARY);
    assert_eq!(e.name(), "COULDNOTLOADLIBRARY");
    assert_eq!(e.description(), "the library could not be loaded");
    assert!(e.message.contains("nonexistent_library"));
    assert!(e.to_string().contains("RTTIError") && e.to_string().contains(&e.code.to_string()));

    let wrapper = Wrapper::new(&std::env::args().nth(1).unwrap()).unwrap();
    let (a, b, c) = wrapper.get_version().unwrap();
    println!("RTTI version: {}.{}.{}", a, b, c);
    let zoo = wrapper.create_zoo().unwrap();
    let iter = zoo.iterator().unwrap();
    let expect = [("Gerald Giraffe", "Giraffe"), ("Timmy Tiger", "Tiger"), ("Tony Tiger", "Tiger"), ("Sebastian Snake", "Snake"),
        ("Tobias Turtle", "Turtle"), ("Theo Turtle", "Turtle"), ("Tomás Turtle", "Turtle"), ("Slytherin Snake", "Snake"),
        ("Travis Tiger", "Tiger"), ("Gary Giraffe", "Giraffe")];
    for (name, kind) in expect {
        let animal = iter.get_next_animal().unwrap().expect("animal");
        assert_eq!(animal.name().unwrap(), name);
        // every kind check from python's isinstance
        let kinds = [("Giraffe", animal.is::<Giraffe>()), ("Tiger", animal.is::<Tiger>()), ("Snake", animal.is::<Snake>()), ("Turtle", animal.is::<Turtle>())];
        for (k, v) in kinds { assert_eq!(v, k == kind, "{} is {}?", name, k); }
        // hierarchy: Giraffe/Tiger are Mammals, Snake/Turtle Reptiles
        assert_eq!(animal.is::<Mammal>(), kind == "Giraffe" || kind == "Tiger");
        assert_eq!(animal.is::<Reptile>(), kind == "Snake" || kind == "Turtle");
        println!("Animal name: {} ({})", name, kind);
        if kind == "Tiger" { animal.downcast::<Tiger>().ok().expect("tiger").roar().unwrap(); }
    }
    assert!(iter.get_next_animal().unwrap().is_none());
    println!("No more Animals\nDone!");
}
