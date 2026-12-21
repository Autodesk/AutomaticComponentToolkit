// Hand-written test for the KitchenSink WASM bindings.
// Exercises every IDL construct of KitchenSink.xml. Run with: node KitchenSink_Test.mjs
// Exit code is non-zero if a test fails. Features that the WASM binding does not support yet are listed as
// known gaps (KNOWN_GAPS) and reported, but do not fail the run.

import initModule from './kitchensinkBinding.js';

const mod = await initModule();
const wrapper = new mod.CWrapper();

let passed = 0;
const failures = [];
const gaps = [];

function test(name, fn) {
	try {
		const result = fn();
		if (result === false) {
			failures.push(`${name}: returned false`);
		} else {
			passed++;
		}
	} catch (e) {
		failures.push(`${name}: ${e && e.message ? e.message : e}`);
	}
}

function knownGap(name, reason, probe) {
	// A known gap passes silently when the feature appears, so the entry can be removed
	let works = false;
	try { works = probe() === true; } catch (e) { works = false; }
	if (works) {
		failures.push(`${name}: now works, remove it from the known gaps (${reason})`);
	} else {
		gaps.push(`${name}: ${reason}`);
	}
}

function equal(actual, expected, what) {
	if (actual !== expected) {
		throw new Error(`${what ?? 'value'}: expected ${String(expected)} (${typeof expected}), got ${String(actual)} (${typeof actual})`);
	}
	return true;
}

function close(actual, expected, what, epsilon = 1e-5) {
	if (Math.abs(actual - expected) > epsilon) {
		throw new Error(`${what ?? 'value'}: expected ${expected}, got ${actual}`);
	}
	return true;
}

function sameArray(actual, expected, what) {
	if (actual.length !== expected.length) {
		throw new Error(`${what ?? 'array'}: expected length ${expected.length}, got ${actual.length}`);
	}
	for (let i = 0; i < expected.length; i++) {
		if (actual[i] !== expected[i]) {
			throw new Error(`${what ?? 'array'}[${i}]: expected ${String(expected[i])}, got ${String(actual[i])}`);
		}
	}
	return true;
}

function throwsError(fn) {
	try { fn(); } catch (e) { return true; }
	throw new Error('expected an exception');
}

// ------------------------------------------------------------------ library level
test('GetVersion', () => {
	const v = wrapper.GetVersion();
	equal(v.Major, 1, 'Major'); equal(v.Minor, 2, 'Minor'); equal(v.Micro, 3, 'Micro');
});
test('GetPrereleaseInfo', () => {
	const r = wrapper.GetPrereleaseInfo();
	equal(r.return, true); equal(r.PreReleaseInfo, 'alpha');
});
test('GetBuildInfo', () => {
	const r = wrapper.GetBuildInfo();
	equal(r.return, true); equal(r.BuildInformation, 'test');
});
test('GlobalAdd', () => equal(wrapper.GlobalAdd(2, 40), 42));
test('GlobalScaleVec3 (flat struct)', () => {
	const r = wrapper.GlobalScaleVec3(vec3(1, 2, 3));
	sameArray([r.get_Coordinates0(), r.get_Coordinates1(), r.get_Coordinates2()], [2, 4, 6]);
});
test('GlobalCountUp (basicarray out from a global method)', () => {
	const r = wrapper.GlobalCountUp(4);
	equal(r.Values instanceof Uint32Array, true, 'type'); sameArray(r.Values, [0, 1, 2, 3]);
});
test('GlobalMakeVec3Grid (structarray out from a global method)', () => {
	const r = wrapper.GlobalMakeVec3Grid(2);
	equal(r.Values instanceof Float32Array, true, 'type'); sameArray(r.Values, [0, 0, 0, 1, 2, 3]);
});

function vec3(x, y, z) {
	const v = new mod.sVec3();
	v.set_Coordinates0(x); v.set_Coordinates1(y); v.set_Coordinates2(z);
	return v;
}

// ------------------------------------------------------------------ scalars
const scalars = wrapper.CreateScalars();
test('Scalars.AddAll', () => close(scalars.AddAll(true, 1, 2, 3, 4n, -1, -2, -3, -4n, 0.5, 0.25), 1 + 1 + 2 + 3 + 4 - 1 - 2 - 3 - 4 + 0.5 + 0.25, 'sum'));
test('Scalars.EchoAll', () => {
	const o = scalars.EchoAll(true, 255, 65535, 4294967295, 18446744073709551615n, -128, -32768, -2147483648, -9223372036854775808n, 0.5, 0.125);
	equal(o.OutBoolValue, true); equal(o.OutUInt8Value, 255); equal(o.OutUInt16Value, 65535); equal(o.OutUInt32Value, 4294967295);
	equal(o.OutUInt64Value, 18446744073709551615n); equal(o.OutInt8Value, -128); equal(o.OutInt16Value, -32768);
	equal(o.OutInt32Value, -2147483648); equal(o.OutInt64Value, -9223372036854775808n); equal(o.OutSingleValue, 0.5); equal(o.OutDoubleValue, 0.125);
});
test('Scalars.NegateBool', () => equal(scalars.NegateBool(true), false) && equal(scalars.NegateBool(false), true));
test('Scalars.EchoUInt64', () => equal(scalars.EchoUInt64(18446744073709551615n), 18446744073709551615n));
test('Scalars.EchoInt64', () => equal(scalars.EchoInt64(-9223372036854775808n), -9223372036854775808n));
test('Scalars.EchoPointer', () => equal(scalars.EchoPointer(123456n), 123456n));
test('Scalars.EchoPointerOut', () => equal(scalars.EchoPointerOut(98765n).Result, 98765n));
test('Scalars.Concat', () => { const o = scalars.Concat('ab', 'cd'); equal(o.Joined, 'abcd'); equal(o.return, 4); });
test('Scalars.Concat with empty strings', () => { const o = scalars.Concat('', ''); equal(o.Joined, ''); equal(o.return, 0); });
test('Scalars.EchoString (unicode)', () => equal(scalars.EchoString('héllo wörld ✓'), 'héllo wörld ✓'));
test('Scalars.EchoString (long)', () => { const s = 'x'.repeat(100000); equal(scalars.EchoString(s), s); });
test('Scalars.NoParams', () => { scalars.NoParams(); });
test('Scalars.ThrowError(false) returns', () => { scalars.ThrowError(false); });
test('Scalars.ThrowError(true) throws', () => throwsError(() => scalars.ThrowError(true)));
test('Library still works after an exception', () => equal(scalars.NegateBool(true), false));

// ------------------------------------------------------------------ enums
const enums = wrapper.CreateEnums();
test('Enums.NextColor wraps around', () => {
	equal(enums.NextColor(mod.eColor.Red), mod.eColor.Green);
	equal(enums.NextColor(mod.eColor.Blue), mod.eColor.Red);
});
test('Enums.EchoLevel keeps gaps in values', () => {
	for (const level of [mod.eLevel.Low, mod.eLevel.Medium, mod.eLevel.High]) {
		equal(enums.EchoLevel(level).Result, level);
	}
	equal(mod.eLevel.High.value, 100, 'High');
});

// ------------------------------------------------------------------ structs
const structs = wrapper.CreateStructs();
test('Structs.ScaleVec3', () => {
	const r = structs.ScaleVec3(vec3(1, 2, 3), 2);
	sameArray([r.get_Coordinates0(), r.get_Coordinates1(), r.get_Coordinates2()], [2, 4, 6]);
});
test('Structs.EchoMixed', () => {
	const v = new mod.sMixed();
	v.set_Id(7); v.set_Weight(1.5); v.set_Active(true); v.set_Tint(mod.eColor.Green);
	const r = structs.EchoMixed(v).Result;
	equal(r.get_Id(), 7); equal(r.get_Weight(), 1.5); equal(r.get_Active(), true); equal(r.get_Tint(), mod.eColor.Green);
});
test('Structs.EchoBeam (array members and enum array)', () => {
	const v = new mod.sBeam();
	v.set_Indices0(1); v.set_Indices1(2); v.set_Radii0(1.5); v.set_Radii1(2.5);
	v.set_CapModes0(mod.eLevel.Low); v.set_CapModes1(mod.eLevel.High);
	const r = structs.EchoBeam(v);
	equal(r.get_Indices0(), 1); equal(r.get_Indices1(), 2); equal(r.get_Radii0(), 1.5); equal(r.get_Radii1(), 2.5);
	equal(r.get_CapModes0(), mod.eLevel.Low); equal(r.get_CapModes1(), mod.eLevel.High);
});
test('Structs.EchoAllScalars', () => {
	const v = new mod.sAllScalars();
	v.set_BoolValue(true); v.set_UInt8Value(200); v.set_UInt16Value(60000); v.set_UInt32Value(4000000000);
	v.set_UInt64Value(18446744073709551615n); v.set_Int8Value(-100); v.set_Int16Value(-30000); v.set_Int32Value(-2000000000);
	v.set_Int64Value(-9223372036854775807n); v.set_SingleValue(0.5); v.set_DoubleValue(1e300); v.set_PointerValue(4096n);
	const r = structs.EchoAllScalars(v).Result;
	equal(r.get_BoolValue(), true); equal(r.get_UInt8Value(), 200); equal(r.get_UInt16Value(), 60000); equal(r.get_UInt32Value(), 4000000000);
	equal(r.get_UInt64Value(), 18446744073709551615n); equal(r.get_Int8Value(), -100); equal(r.get_Int16Value(), -30000);
	equal(r.get_Int32Value(), -2000000000); equal(r.get_Int64Value(), -9223372036854775807n); equal(r.get_SingleValue(), 0.5); equal(r.get_DoubleValue(), 1e300); equal(r.get_PointerValue(), 4096n);
});
test('Structs.IdentityTransform (non-square 2D member)', () => {
	const t = structs.IdentityTransform();
	for (let c = 0; c < 3; c++) for (let r = 0; r < 4; r++) equal(t[`get_Fields_${c}_${r}`](), c === r ? 1 : 0, `Fields[${c}][${r}]`);
});
test('Structs.DoubleTransform', () => {
	const o = structs.DoubleTransform(structs.IdentityTransform());
	equal(o.Sum, 3); equal(o.return.get_Fields_2_2(), 2); equal(o.return.get_Fields_2_3(), 0);
});

// ------------------------------------------------------------------ basic arrays
const arrays = wrapper.CreateArrays();
const typedArrays = [
	['UInt8', Uint8Array, false], ['UInt16', Uint16Array, false], ['UInt32', Uint32Array, false], ['UInt64', BigUint64Array, true],
	['Int8', Int8Array, false], ['Int16', Int16Array, false], ['Int32', Int32Array, false], ['Int64', BigInt64Array, true],
	['Single', Float32Array, false], ['Double', Float64Array, false],
];
for (const [name, ctor, isBig] of typedArrays) {
	const number = (n) => (isBig ? BigInt(n) : n);
	test(`Arrays.Sum${name} (typed array in)`, () => {
		const total = arrays[`Sum${name}`](ctor.from([1, 2, 3, 4].map(number)));
		equal(Number(total), 10, 'sum');
	});
	test(`Arrays.CountUp${name} (typed array out)`, () => {
		const r = arrays[`CountUp${name}`](5);
		equal(r.Values instanceof ctor, true, `type ${r.Values && r.Values.constructor && r.Values.constructor.name}`);
		sameArray(r.Values, [0, 1, 2, 3, 4].map(number));
	});
	test(`Arrays.Sum${name} (empty)`, () => equal(Number(arrays[`Sum${name}`](new ctor(0))), 0));
	test(`Arrays.CountUp${name} (empty)`, () => equal(arrays[`CountUp${name}`](0).Values.length, 0));
}
test('Arrays.SumUInt32 accepts a plain JS array', () => equal(Number(arrays.SumUInt32([1, 2, 3])), 6));
test('Arrays.CountUpUInt8 (large)', () => {
	const r = arrays.CountUpUInt8(200);
	equal(r.Values.length, 200); equal(r.Values[199], 199);
});
test('Arrays.CountUpUInt32 (1 million elements)', () => {
	const r = arrays.CountUpUInt32(1000000);
	equal(r.Values.length, 1000000); equal(r.Values[999999], 999999);
});
test('Arrays.SumInt8 (negative values)', () => equal(Number(arrays.SumInt8(Int8Array.from([-5, 3]))), -2));
test('Arrays.ReverseUInt8 (in and out together)', () => {
	const r = arrays.ReverseUInt8(Uint8Array.from([1, 2, 3, 4]));
	sameArray(r.Reversed, [4, 3, 2, 1]); equal(r.return, 4);
});
test('Arrays.EmptyUInt32', () => equal(arrays.EmptyUInt32().Values.length, 0));
test('Output arrays are copies that survive further calls', () => {
	const first = arrays.CountUpUInt32(3).Values;
	arrays.CountUpUInt32(50000);
	sameArray(first, [0, 1, 2]);
});

// ------------------------------------------------------------------ struct arrays: interleaved typed arrays
test('Arrays.MakeVec3Grid (flat float struct out)', () => {
	const r = arrays.MakeVec3Grid(3);
	equal(r.Values instanceof Float32Array, true, 'type'); sameArray(r.Values, [0, 0, 0, 1, 2, 3, 2, 4, 6]);
});
test('Arrays.MakeVec2Grid', () => sameArray(arrays.MakeVec2Grid(3).Values, [0, 0, 1, 2, 2, 4]));
test('Arrays.MakeTriangles (flat uint32 struct out)', () => {
	const r = arrays.MakeTriangles(2);
	equal(r.Values instanceof Uint32Array, true, 'type'); sameArray(r.Values, [0, 1, 2, 1, 2, 3]);
});
test('Arrays.SumVec3 (flat float struct in)', () => {
	const r = arrays.SumVec3(Float32Array.from([1, 2, 3, 10, 20, 30]));
	sameArray([r.get_Coordinates0(), r.get_Coordinates1(), r.get_Coordinates2()], [11, 22, 33]);
});
test('Arrays.SumTriangles (flat uint32 struct in)', () => equal(Number(arrays.SumTriangles(Uint32Array.from([1, 2, 3, 4, 5, 6]))), 21));
test('Arrays.MakeTransforms (flat struct with 2D member)', () => {
	const r = arrays.MakeTransforms(2);
	equal(r.Values.length, 24, 'length'); equal(r.Values[11], 0); equal(r.Values[12], 1); equal(r.Values[23], 1);
});
test('Arrays.EmptyVec3', () => equal(arrays.EmptyVec3().Values.length, 0));
test('Arrays.SumVec3 rejects a length that is not a multiple of the struct size', () => throwsError(() => arrays.SumVec3(Float32Array.from([1, 2]))));
test('Arrays.MakeVec3Grid (100000 structs)', () => {
	const r = arrays.MakeVec3Grid(100000);
	equal(r.Values.length, 300000); equal(r.Values[299999], 3 * 99999);
});

// ------------------------------------------------------------------ struct arrays: one typed array per member
test('Arrays.MakeMixed (heterogeneous struct out)', () => {
	const r = arrays.MakeMixed(4).Values;
	sameArray(r.Id, [0, 1, 2, 3]); sameArray(r.Weight, [0, 0.5, 1, 1.5]); sameArray(r.Active, [0, 1, 0, 1]);
	sameArray(r.Tint, [0, 1, 2, 0]);
	equal(r.Id instanceof Uint32Array, true, 'Id type'); equal(r.Weight instanceof Float64Array, true, 'Weight type');
});
test('Arrays.SumMixedWeights (heterogeneous struct in)', () => {
	const total = arrays.SumMixedWeights({ Id: [1, 2, 3], Weight: [10, 20, 30], Active: [1, 0, 1], Tint: [0, 1, 2] });
	equal(total, 40);
});
test('Arrays.SumMixedWeights rejects members of different lengths', () => throwsError(() => arrays.SumMixedWeights({ Id: [1, 2], Weight: [10], Active: [1], Tint: [0] })));
test('Arrays.MakeBeams (array members and enum arrays)', () => {
	const r = arrays.MakeBeams(2).Values;
	sameArray(r.Indices, [0, 1, 1, 2]); sameArray(r.Radii, [1, 2, 1, 2]);
	sameArray(r.CapModes, [mod.eLevel.Low.value, mod.eLevel.High.value, mod.eLevel.Low.value, mod.eLevel.High.value]);
});
test('Arrays.MakeAllScalars (every scalar type)', () => {
	const r = arrays.MakeAllScalars(3).Values;
	sameArray(r.BoolValue, [0, 1, 0]); sameArray(r.UInt8Value, [0, 1, 2]); sameArray(r.UInt64Value, [0n, 1n, 2n]);
	sameArray(r.Int64Value, [0n, 1n, 2n]); sameArray(r.SingleValue, [0, 1, 2]); sameArray(r.DoubleValue, [0, 1, 2]);
	sameArray(r.PointerValue, [0n, 1n, 2n]);
});
test('Arrays.MakeMixed (empty)', () => equal(arrays.MakeMixed(0).Values.Id.length, 0));

// ------------------------------------------------------------------ class hierarchy
const factory = wrapper.CreateFactory();
test('Factory.CreateSquare returns the most derived class', () => {
	const s = factory.CreateSquare(3);
	equal(s.GetName(), 'Square'); equal(s.GetCorners(), 4); equal(s.GetArea(), 9); equal(s.GetPerimeter(), 12);
});
test('Factory.CreateShape downcasts to the concrete type', () => {
	const t = factory.CreateShape(3);
	equal(t.GetName(), 'Triangle'); equal(typeof t.GetHeight, 'function', 'GetHeight');
	const s = factory.CreateShape(4);
	equal(typeof s.GetArea, 'function', 'GetArea');
});
test('Factory.CreateTriangle (class as out parameter)', () => {
	const o = factory.CreateTriangle(2);
	close(o.Instance.GetHeight(), Math.sqrt(3), 'height'); equal(o.Instance.GetPerimeter(), 6);
});
test('Factory.Describe accepts any shape', () => {
	equal(factory.Describe(factory.CreateSquare(1)), 'Square with 4 corners');
	equal(factory.Describe(factory.CreateShape(3)), 'Triangle with 3 corners');
});
test('Factory.MaybeCreateSquare', () => {
	equal(factory.MaybeCreateSquare(false), null); equal(factory.MaybeCreateSquare(true) !== null, true);
});
test('Factory.MaybeCreateShape', () => {
	equal(factory.MaybeCreateShape(false).Instance, null); equal(factory.MaybeCreateShape(true).Instance !== null, true);
});
test('Factory.IsNothing', () => {
	equal(factory.IsNothing(null), true); equal(factory.IsNothing(factory.CreateSquare(1)), false);
});
test('Factory.SameInstance', () => {
	const a = factory.CreateSquare(1);
	equal(factory.SameInstance(a, a), true); equal(factory.SameInstance(a, factory.CreateSquare(1)), false);
});
test('Factory.ColorOfShape (enum return together with a class parameter)', () => {
	equal(factory.ColorOfShape(factory.CreateSquare(1)).value, 1);
	equal(factory.ColorOfShape(factory.CreateShape(3)).value, 2);
});
test('Factory.CreateShape(5) throws', () => throwsError(() => factory.CreateShape(5)));
test('Polygon.SetSideLength through the derived class', () => {
	const s = factory.CreateSquare(1); s.SetSideLength(5);
	equal(s.GetArea(), 25);
});

test('A struct created in JS is zero initialised', () => {
	const v = new mod.sVec3();
	equal(v.get_Coordinates0(), 0); equal(v.get_Coordinates1(), 0); equal(v.get_Coordinates2(), 0);
	v.delete();
});

// ------------------------------------------------------------------ thread safety option
const counter = wrapper.CreateCounter();
test('Counter (class with a thread safety option)', () => equal(counter.Increment(), 1) && equal(counter.Increment(), 2));
test('Protected lock methods are not exposed', () => equal(counter._lockInstance, undefined));

// ------------------------------------------------------------------ callbacks
const processor = wrapper.CreateProcessor();
test('Processor.Run without a callback', () => equal(processor.Run(), 3));
test('Processor.SetProgressCallback (stored callback, enum and double arguments, bool result)', () => {
	const seen = [];
	processor.SetProgressCallback((progress, phase) => { seen.push([progress, phase.value]); return false; });
	equal(processor.Run(), 3);
	equal(JSON.stringify(seen), JSON.stringify([[0, 0], [0.5, 1], [1, 2]]));
});
test('Processor.SetProgressCallback: the callback can abort', () => {
	let calls = 0;
	processor.SetProgressCallback(() => { calls++; return calls >= 2; });
	equal(processor.Run(), 2); equal(calls, 2);
});
test('Processor.SetProgressCallback replaces the previous callback', () => {
	let first = 0, second = 0;
	processor.SetProgressCallback(() => { first++; return false; });
	processor.SetProgressCallback(() => { second++; return false; });
	processor.Run();
	equal(first, 0); equal(second, 3);
});
test('Processor.SetProgressCallback re-registering from inside a running callback', () => {
	let first = 0, second = 0;
	processor.SetProgressCallback(() => {
		first++;
		processor.SetProgressCallback(() => { second++; return false; });
		return false;
	});
	equal(processor.Run(), 3);
	equal(first, 1); equal(second, 2);
});
test('Processor.SetProgressCallback(null) removes the callback', () => {
	processor.SetProgressCallback(() => true);
	processor.SetProgressCallback(null);
	equal(processor.Run(), 3);
});
test('Processor.TransformAll (immediate callback with an array argument)', () => {
	const sum = processor.TransformAll((value) => value * 10, Uint32Array.from([1, 2, 3]));
	equal(sum, 60n);
});
test('Processor.TransformAll without a callback throws', () => throwsError(() => processor.TransformAll(null, Uint32Array.from([1]))));
test('Processor.AskCallback (callback type without user data)', () => {
	equal(processor.AskCallback((input) => input > 1, 2), true);
	equal(processor.AskCallback((input) => input > 1, 0.5), false);
});
test('Processor.Notify (string, struct, array and pointer arguments)', () => {
	let received;
	const accepted = processor.Notify((text, point, samples, address) => {
		received = {
			text, point: [point.get_Coordinates0(), point.get_Coordinates1(), point.get_Coordinates2()],
			samples: Array.from(samples), isFloat32: samples instanceof Float32Array, address,
		};
		point.delete();
		return true;
	});
	equal(accepted, true);
	equal(received.text, 'hello'); sameArray(received.point, [1, 2, 3]); sameArray(received.samples, [1.5, 2.5]);
	equal(received.isFloat32, true); equal(received.address, 4096n);
});
test('Processor.Query (several results are returned as an object)', () => {
	equal(processor.Query((value) => ({ Doubled: value * 2, Known: true }), 21), 42);
	equal(processor.Query((value) => ({ Doubled: value * 2, Known: false }), 21), 0);
});
test('Processor.TwoCallbacks (two callbacks, one user data)', () => {
	equal(processor.TwoCallbacks((v) => v + 1, (v) => v > 5, 7), 1008n);
	equal(processor.TwoCallbacks((v) => v + 1, (v) => v > 5, 3), 4n);
});
test('A callback that throws surfaces as an exception', () => throwsError(() => processor.TransformAll(() => { throw new Error('boom'); }, Uint32Array.from([1]))));
test('Library still works after a callback threw', () => equal(processor.Run(), 3));
test('Processor.NotifyObject (class argument arrives as its dynamic type)', () => {
	let kind;
	const next = processor.NotifyObject((instance) => {
		kind = instance.constructor.name;
		equal(instance.Increment(), 42);
		instance.delete();
	});
	equal(kind, 'CCounter'); equal(next, 43);
});
test('Processor.NotifyObject: the object outlives the callback when kept', () => {
	let kept;
	processor.NotifyObject((instance) => { kept = instance; });
	equal(kept.Increment(), 43);    // the library already used 42 for its own Increment after the callback
	kept.delete();
});
test('Processor.NotifyObject without a callback throws', () => throwsError(() => processor.NotifyObject(null)));
test('Processor.LendBuffer (ReadMemory and WriteMemory on an address received by a callback)', () => {
	let seen;
	const sum = processor.LendBuffer((address, size) => {
		seen = Array.from(mod.ReadMemory(address, size));          // size is a BigInt, as the library passes it
		mod.WriteMemory(address, Uint8Array.from([10, 20, 30, 40]));
	});
	sameArray(seen, [1, 2, 3, 4]); equal(sum, 100);
});
test('ReadMemory returns a copy that survives memory growth', () => {
	let copy;
	processor.LendBuffer((address, size) => { copy = mod.ReadMemory(address, Number(size)); });
	const big = wrapper.GlobalCountUp ? wrapper.GlobalCountUp(2000000) : null; // forces the heap to grow
	sameArray(Array.from(copy), [1, 2, 3, 4]);
});
test('Processor.TransformBytes (input array, out array, status, two step protocol)', () => {
	const calls = [];
	const result = processor.TransformBytes((input) => {
		calls.push(input.length);
		return { Output: input.map((b) => b + 1), Status: input.length };
	}, Uint8Array.from([1, 2, 3]));
	sameArray(Array.from(result.Output), [2, 3, 4]);
	equal(result.Output instanceof Uint8Array, true);
	equal(calls.length >= 2, true); // the size is asked for before the data is fetched, so the callback runs more than once
});
test('Processor.TransformBytesAnnounced (capacity smaller than the announced size)', () => {
	const result = processor.TransformBytesAnnounced(() => ({ Output: Uint8Array.from([1, 2, 3, 4, 5, 6, 7, 8]), Status: 8 }), Uint8Array.from([9, 9, 9]));
	sameArray(Array.from(result.Output), [1, 2, 3, 4, 5, 6, 7, 8]);
});
test('Processor.TransformBytes: an error without any array (only a status) is an empty result, not a TypeError', () => {
	const result = processor.TransformBytes(() => ({ Status: 0 }), Uint8Array.from([1]));
	equal(result.Output.length, 0);
});
test('Processor.TransformBytesAnnounced: more data than the library can hold is an error, not silent zeros', () => {
	let calls = 0;
	throwsError(() => processor.TransformBytesAnnounced(() => {
		calls++;
		return calls === 1 ? { Output: Uint8Array.of(1, 2), Status: 2 } : { Output: new Uint8Array(100), Status: 100 };
	}, Uint8Array.from([9, 9, 9])));
});
test('Processor.AddNamedCallback keeps one callback per name (two consumers)', () => {
	processor.AddNamedCallback('a', (v) => v + 1);
	processor.AddNamedCallback('b', (v) => v + 2);
	equal(processor.CallNamed('a', 10), 11);      // the callback of a is still alive after b was added
	equal(processor.CallNamed('b', 10), 12);
	processor.AddNamedCallback('a', (v) => v + 100);   // the same name replaces
	equal(processor.CallNamed('a', 10), 110); equal(processor.CallNamed('b', 10), 12);
	processor.AddNamedCallback('a', null);          // null removes
	throwsError(() => processor.CallNamed('a', 1)); equal(processor.CallNamed('b', 1), 3);
});
test('ClearCallbacks releases the JS functions of an object, later library calls are safe, registering again works', () => {
	equal(typeof processor.ClearCallbacks, 'function');
	processor.AddNamedCallback('d', (v) => v + 1);
	equal(processor.CallNamed('d', 1), 2);
	processor.ClearCallbacks();
	processor.CallNamed('d', 1);                          // the library still has the callback, no function runs, no crash
	processor.AddNamedCallback('d', (v) => v + 5);
	equal(processor.CallNamed('d', 1), 6);
	processor.ClearCallbacks(); processor.ClearCallbacks();   // calling it twice is fine
});
test('Processor.AddNamedCallback: a failing registration keeps the previous callback', () => {
	processor.AddNamedCallback('c', (v) => v * 2);
	throwsError(() => processor.AddNamedCallback('', (v) => v));    // the library rejects an empty name
	equal(processor.CallNamed('c', 4), 8);
});
test('Processor.TransformBytes with an empty result', () => {
	const result = processor.TransformBytes(() => ({ Output: new Uint8Array(0), Status: 0 }), Uint8Array.from([1]));
	equal(result.Output.length, 0);
});
test('Processor.TransformBytes accepts a plain array as the out value', () => {
	const result = processor.TransformBytes(() => ({ Output: [9, 8], Status: 2 }), Uint8Array.from([1]));
	sameArray(Array.from(result.Output), [9, 8]);
});
test('Processor.TransformBytes: status zero with data is an error', () => throwsError(() => processor.TransformBytes(() => ({ Output: [1], Status: 0 }), Uint8Array.from([1]))));
test('Processor.FillValues (class argument and a single out array result)', () => {
	let ownerKind;
	const values = processor.FillValues((owner, count) => {
		ownerKind = owner.constructor.name;
		owner.delete();
		return Uint32Array.from({ length: count }, (_, i) => i * i);
	}, 5);
	sameArray(Array.from(values.Values || values), [0, 1, 4, 9, 16]);
	equal(ownerKind, 'CProcessor');
});
test('Processor.FillValues with 100000 values', () => {
	const values = processor.FillValues((owner, count) => { owner.delete(); return new Uint32Array(count).fill(7); }, 100000);
	equal((values.Values || values).length, 100000);
});

// ------------------------------------------------------------------ report
console.log(`KitchenSink WASM: ${passed} passed, ${failures.length} failed, ${gaps.length} known gaps`);
for (const f of failures) console.log(`  FAIL  ${f}`);
for (const g of gaps) console.log(`  GAP   ${g}`);
if (failures.length > 0) {
	process.exit(1);
}
