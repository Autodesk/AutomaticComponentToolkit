// Tests the Node.js binding of KitchenSink: node KitchenSink_Example.js <path of the KitchenSink library>
"use strict";

const assert = require("assert");
const path = require("path");
const loadKitchenSink = require(path.join(__dirname, "build", "kitchensink_nodeaddon.node"));

if (process.argv.length !== 3) {
	console.error("usage: node KitchenSink_Example.js <path of the KitchenSink library>");
	process.exit(1);
}
const wrapper = new loadKitchenSink(path.resolve(process.argv[2]));

const MAX_UINT64 = "18446744073709551615";
const MIN_INT64 = "-9223372036854775808";
let passed = 0;
let failed = 0;

function test(name, run) {
	try {
		run();
		passed++;
	} catch (error) {
		failed++;
		console.error("FAILED " + name + ": " + error.message);
	}
}

const vec3 = (...coordinates) => ({ Coordinates: coordinates });
const same = assert.deepStrictEqual;

const scalars = wrapper.CreateScalars();
const enums = wrapper.CreateEnums();
const structs = wrapper.CreateStructs();
const arrays = wrapper.CreateArrays();
const factory = wrapper.CreateFactory();
const processor = wrapper.CreateProcessor();

test("version", () => same(wrapper.GetVersion(), { Major: 1, Minor: 2, Micro: 3 }));

// Scalars. 64 bit integers and pointers are returned as strings.
test("EchoAll", () => {
	const values = [true, 255, 65535, 4294967295, MAX_UINT64, -128, -32768, -2147483648, MIN_INT64, 0.5, 0.125];
	same(Object.values(scalars.EchoAll(...values)), values);
});
test("64 bit integers as BigInt", () => {
	same(scalars.EchoUInt64(2n ** 64n - 1n), MAX_UINT64);
	same(scalars.EchoInt64(-(2n ** 63n)), MIN_INT64);
	assert.throws(() => scalars.EchoUInt64(2n ** 64n), /out of range/);
	assert.throws(() => scalars.EchoUInt64(-1n), /out of range/);
});
test("64 bit integers as number", () => same([scalars.EchoUInt64(5), scalars.EchoInt64(-5)], ["5", "-5"]));
test("64 bit integers of a wrong type", () => {
	assert.throws(() => scalars.EchoUInt64({}), /Expected string, number or BigInt/);
	assert.throws(() => scalars.EchoUInt64(), /Expected string, number or BigInt/);
});
test("pointers", () => same([scalars.EchoPointer("123456"), scalars.EchoPointer(123456n), scalars.EchoPointerOut(98765)], ["123456", "123456", "98765"]));
test("strings", () => {
	same(scalars.Concat("ab", "cd"), { Joined: "abcd", Length: 4 });
	same(scalars.Concat("", ""), { Joined: "", Length: 0 });
	same(scalars.EchoString("h\u00e9\u2713"), "h\u00e9\u2713");
});
test("errors", () => {
	assert.throws(() => scalars.ThrowError(true), /KitchenSink Error/);
	scalars.ThrowError(false);
	scalars.NoParams();
});
test("enums", () => same([enums.NextColor(wrapper.eColor_Blue), enums.EchoLevel(wrapper.eLevel_High)], [wrapper.eColor_Red, wrapper.eLevel_High]));

// Structs
const everything = {
	BoolValue: true, UInt8Value: 200, UInt16Value: 1, UInt32Value: 4000000000, UInt64Value: MAX_UINT64,
	Int8Value: -1, Int16Value: -2, Int32Value: -3, Int64Value: "-5", SingleValue: 0.5, DoubleValue: 1e300, PointerValue: "4096"
};
test("structs", () => {
	same(structs.ScaleVec3(vec3(1, 2, 3), 2), vec3(2, 4, 6));
	same(structs.EchoMixed({ Id: 7, Weight: 1.5, Active: true, Tint: 2 }), { Id: 7, Weight: 1.5, Active: true, Tint: 2 });
	same(structs.EchoAllScalars(everything), everything);
	same(structs.EchoAllScalars({ ...everything, UInt64Value: 2n ** 64n - 1n, Int64Value: -5n, PointerValue: 4096n }), everything);
	same(structs.IdentityTransform().Fields, [[1, 0, 0, 0], [0, 1, 0, 0], [0, 0, 1, 0]]);
	assert.throws(() => structs.ScaleVec3({}, 2), /Coordinates/);
});

// Arrays
const elementTypes = {
	UInt8: Uint8Array, UInt16: Uint16Array, UInt32: Uint32Array, UInt64: BigUint64Array, Int8: Int8Array,
	Int16: Int16Array, Int32: Int32Array, Int64: BigInt64Array, Single: Float32Array, Double: Float64Array
};
for (const [name, TypedArray] of Object.entries(elementTypes)) {
	test("arrays of " + name, () => {
		const is64Bit = name.endsWith("Int64");
		same(arrays["CountUp" + name](3).map(Number), [0, 1, 2]);
		same(Number(arrays["Sum" + name](is64Bit ? ["1", "2", "3"] : [1, 2, 3])), 6);
		same(Number(arrays["Sum" + name](TypedArray.from(is64Bit ? [1n, 2n, 3n] : [1, 2, 3]))), 6);
	});
}
test("part of a typed array", () => same(arrays.SumUInt8(Uint8Array.from([1, 2, 3, 4]).subarray(1, 3)), "5"));
test("empty arrays", () => same([arrays.SumUInt32([]), arrays.SumUInt32(new Uint32Array(0)), arrays.EmptyUInt32(), arrays.EmptyVec3()], ["0", "0", [], []]));
test("wrong arrays", () => {
	assert.throws(() => arrays.SumUInt32(5), /Expected array/);
	assert.throws(() => arrays.SumUInt32(["a"]), /Expected number/);
});
test("array in and out", () => same(arrays.ReverseUInt8([1, 2, 3]), { Reversed: [3, 2, 1], Count: 3 }));
test("struct arrays", () => {
	same(arrays.MakeVec3Grid(2), [vec3(0, 0, 0), vec3(1, 2, 3)]);
	same(arrays.SumVec3([vec3(1, 2, 3), vec3(10, 20, 30)]), vec3(11, 22, 33));
	same(arrays.MakeMixed(2), [{ Id: 0, Weight: 0, Active: false, Tint: 0 }, { Id: 1, Weight: 0.5, Active: true, Tint: 1 }]);
	same(arrays.SumMixedWeights(arrays.MakeMixed(3)), 0.5);
});
test("large array", () => same(arrays.SumUInt32(arrays.CountUpUInt32(100000)), "4999950000"));
test("global functions", () => {
	same(wrapper.GlobalAdd(2, 3), 5);
	same(wrapper.GlobalCountUp(3), [0, 1, 2]);
	same(wrapper.GlobalMakeVec3Grid(2).length, 2);
});

// Classes
test("derived class", () => {
	const shape = factory.CreateShape(3);
	same(shape.constructor.name, "KitchenSinkTriangle3");
	same(typeof shape.GetHeight(), "number");
	same(shape.GetName(), "Triangle");
	same(factory.CreateShape(4).constructor.name, "KitchenSinkSquare");
});
test("class parameters", () => {
	same(factory.CreateTriangle(2).GetHeight().toFixed(3), "1.732");
	same(factory.Describe(factory.CreateSquare(1)), "Square with 4 corners");
	for (const invalid of [null, undefined, 5, {}, wrapper])
		assert.throws(() => factory.Describe(invalid), /Expected object/);
});
test("optional classes", () => {
	same(factory.MaybeCreateSquare(false), null);
	same(factory.MaybeCreateSquare(true).GetCorners(), 4);
	same([factory.IsNothing(null), factory.IsNothing(undefined), factory.IsNothing(factory.CreateSquare(1))], [true, true, false]);
	assert.throws(() => factory.IsNothing({}), /Expected object/);
});

// Callbacks. The user data parameter is hidden.
test("stored callback", () => {
	const calls = [];
	processor.SetProgressCallback((value, phase) => { calls.push([value, phase]); return false; });
	if (global.gc)
		global.gc();
	same(processor.Run(), 3);
	same(calls, [[0, wrapper.ePhase_Started], [0.5, wrapper.ePhase_Running], [1, wrapper.ePhase_Finished]]);
	processor.SetProgressCallback(() => true);
	same(processor.Run(), 1);
	processor.SetProgressCallback(() => {});
	same(processor.Run(), 3);
	processor.SetProgressCallback(null);
	same(processor.Run(), 3);
	same(calls.length, 3);
});
test("callback results", () => {
	same(processor.TransformAll((value) => value * 10, [1, 2, 3]), "60");
	same(processor.Query((value) => ({ Doubled: value * 2, Known: true }), 21), 42);
	same(processor.TwoCallbacks((value) => value * 10, (value) => value > 5, 7), "1070");
	same(processor.AskCallback((value) => value > 1, 2), true);
	same(processor.AskCallback((value) => value > 1, 0.5), false);
});
test("named callbacks", () => {
	processor.AddNamedCallback("ten", (value) => value * 10);
	processor.AddNamedCallback("two", (value) => value * 2);
	same([processor.CallNamed("ten", 4), processor.CallNamed("two", 4)], [40, 8]);
});
test("callback with string, struct, array and pointer", () => {
	let received;
	same(processor.Notify((...parameters) => { received = parameters; return true; }), true);
	same(received, ["hello", vec3(1, 2, 3), [1.5, 2.5], "4096"]);
});
test("callback with an object", () => {
	let count;
	same(processor.NotifyObject((instance) => { same(instance.constructor.name, "KitchenSinkCounter"); count = instance.Increment(); }), 43);
	same(count, 42);
});
test("callback with the address of a buffer", () => {
	let bytes;
	same(processor.LendBuffer((address, size) => {
		bytes = Array.from(wrapper.ReadMemory(address, size));
		wrapper.WriteMemory(address, Uint8Array.from([1, 1, 1, 1]));
	}), 4);
	same(bytes, [1, 2, 3, 4]);
});
test("callback with arrays", () => {
	const addOne = (input) => ({ Output: Uint8Array.from(input, (value) => value + 1), Status: input.length });
	same(processor.TransformBytes(addOne, [1, 2, 3]), [2, 3, 4]);
	same(processor.TransformBytesAnnounced(addOne, Uint8Array.from([1, 2, 3])), [2, 3, 4]);
	same(processor.FillValues((owner, count) => Array.from({ length: count }, (_, i) => i * i), 4), [0, 1, 4, 9]);
});
test("exception in a callback", () => {
	const expected = new Error("from the callback");
	let calls = 0;
	const fail = () => { calls++; throw expected; };
	assert.throws(() => processor.TransformAll(fail, [1, 2, 3]), (error) => error === expected);
	same(calls, 1);
	assert.throws(() => processor.TransformAll(() => "text", [1]), /Expected number/);
	same(processor.TransformAll((value) => value, [1, 2]), "3");
});
test("nested callbacks", () => {
	const outer = (value) => Number(processor.TransformAll((inner) => inner + 1, [value]));
	same(processor.TransformAll(outer, [1, 2]), "5");
	const caught = (value) => {
		try {
			processor.TransformAll(() => { throw new Error("inner"); }, [value]);
		} catch (error) {
			return 100;
		}
		return 0;
	};
	same(processor.TransformAll(caught, [1, 2]), "200");
});
test("wrong callbacks", () => {
	assert.throws(() => processor.TransformAll(5, [1]), /Expected function or null/);
	assert.throws(() => processor.TransformAll(null, [1]), /KitchenSink Error/);
});
test("ClearCallbacks", () => {
	let calls = 0;
	processor.SetProgressCallback(() => { calls++; return false; });
	processor.ClearCallbacks();
	same(processor.Run(), 3);
	same(calls, 0);
	processor.SetProgressCallback(() => { calls++; processor.ClearCallbacks(); return false; });
	processor.Run();
	same(calls, 1);
	processor.SetProgressCallback(null);
});
test("many callbacks", () => {
	let sum = 0;
	for (let i = 0; i < 20000; i++) {
		sum += Number(processor.TransformAll((value) => value + i, [1]));
		if (i % 1000 === 0)
			processor.ClearCallbacks();
	}
	same(sum, 200010000);
});

console.log("KitchenSink Node.js: " + passed + " passed, " + failed + " failed");
process.exit(failed === 0 ? 0 : 1);
