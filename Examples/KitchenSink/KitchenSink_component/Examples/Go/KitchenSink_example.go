// Hand-written test for the KitchenSink Go binding.
// Exercises every IDL construct of KitchenSink.xml. The exit code is non-zero if a test fails.
//
//	KitchenSink_example path/to/kitchensink.so

package main

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"runtime"
	"strings"

	kitchensink "../../Bindings/Go"
)

var passed int
var failures []string

func test(name string, run func()) {
	defer func() {
		if problem := recover(); problem != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", name, problem))
		} else {
			passed++
		}
	}()
	run()
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func equal(actual, expected interface{}) {
	if !reflect.DeepEqual(actual, expected) {
		panic(fmt.Sprintf("expected %v, got %v", expected, actual))
	}
}

func fails(err error) {
	if err == nil {
		panic("expected an error")
	}
}

func main() {
	wrapper, err := kitchensink.LoadLibrary(os.Args[1])
	check(err)

	testLibrary(wrapper)
	testScalars(wrapper)
	testEnumsAndStructs(wrapper)
	testArrays(wrapper)
	testClasses(wrapper)
	testCallbacks(wrapper)

	runtime.GC()
	wrapper.Unload()
	runtime.GC()

	fmt.Printf("KitchenSink Go: %d passed, %d failed\n", passed, len(failures))
	for _, failure := range failures {
		fmt.Println("  FAIL ", failure)
	}
	if len(failures) > 0 {
		os.Exit(1)
	}
}

func testLibrary(wrapper kitchensink.Wrapper) {
	test("GetVersion", func() {
		major, minor, micro, err := wrapper.GetVersion()
		check(err)
		equal([]uint32{major, minor, micro}, []uint32{1, 2, 3})
		check(wrapper.CheckBinaryVersion())
	})
	test("GetPrereleaseInfo", func() {
		has, info, err := wrapper.GetPrereleaseInfo()
		check(err)
		equal(has, true)
		equal(info, "alpha")
	})
	test("Global methods", func() {
		sum, err := wrapper.GlobalAdd(2, 40)
		check(err)
		equal(sum, uint32(42))
		scaled, err := wrapper.GlobalScaleVec3(kitchensink.Vec3{Coordinates: [3]float32{1, 2, 3}})
		check(err)
		equal(scaled.Coordinates, [3]float32{2, 4, 6})
		values, err := wrapper.GlobalCountUp(4, nil)
		check(err)
		equal(values, []uint32{0, 1, 2, 3})
		grid, err := wrapper.GlobalMakeVec3Grid(2, nil)
		check(err)
		equal(grid[1].Coordinates, [3]float32{1, 2, 3})
	})
}

func testScalars(wrapper kitchensink.Wrapper) {
	scalars, err := wrapper.CreateScalars()
	check(err)
	test("Scalars.EchoAll", func() {
		b, u8, u16, u32, u64, i8, i16, i32, i64, f32, f64, err := scalars.EchoAll(true, 255, 65535, math.MaxUint32, math.MaxUint64,
			-128, -32768, math.MinInt32, math.MinInt64, 0.5, 0.125)
		check(err)
		equal([]interface{}{b, u8, u16, u32, u64, i8, i16, i32, i64, f32, f64}, []interface{}{true, uint8(255), uint16(65535), uint32(math.MaxUint32),
			uint64(math.MaxUint64), int8(-128), int16(-32768), int32(math.MinInt32), int64(math.MinInt64), float32(0.5), 0.125})
	})
	test("Scalars.EchoPointer", func() {
		value, err := scalars.EchoPointer(123456)
		check(err)
		equal(value, uintptr(123456))
		value, err = scalars.EchoPointerOut(98765)
		check(err)
		equal(value, uintptr(98765))
	})
	test("Scalars.Concat", func() {
		joined, length, err := scalars.Concat("ab", "cd")
		check(err)
		equal(joined, "abcd")
		equal(length, uint32(4))
	})
	test("Scalars.Concat with empty strings", func() {
		joined, length, err := scalars.Concat("", "")
		check(err)
		equal(joined, "")
		equal(length, uint32(0))
	})
	test("Scalars.EchoString", func() {
		// the lengths fill the size classes of the Go allocator, so a missing terminator is noticed
		for _, value := range []string{"héllo wörld ✓", strings.Repeat("x", 100000), strings.Repeat("a", 8), strings.Repeat("b", 16), strings.Repeat("c", 32)} {
			for i := 0; i < 200; i++ {
				result, err := scalars.EchoString(value)
				check(err)
				equal(result, value)
			}
		}
	})
	test("Scalars.ThrowError", func() {
		check(scalars.ThrowError(false))
		fails(scalars.ThrowError(true))
		check(scalars.NoParams())
	})
}

func testEnumsAndStructs(wrapper kitchensink.Wrapper) {
	enums, err := wrapper.CreateEnums()
	check(err)
	structs, err := wrapper.CreateStructs()
	check(err)
	test("Enums", func() {
		next, err := enums.NextColor(kitchensink.Color_Blue)
		check(err)
		equal(next, kitchensink.Color(kitchensink.Color_Red))
		level, err := enums.EchoLevel(kitchensink.Level_High)
		check(err)
		equal(level, kitchensink.Level(kitchensink.Level_High))
	})
	test("Structs.EchoMixed", func() {
		value := kitchensink.Mixed{Id: 7, Weight: 1.5, Active: true, Tint: kitchensink.Color_Green}
		result, err := structs.EchoMixed(value)
		check(err)
		equal(result, value)
	})
	test("Structs.EchoBeam", func() {
		value := kitchensink.Beam{Indices: [2]uint32{1, 2}, Radii: [2]float64{1.5, 2.5}, CapModes: [2]kitchensink.Level{kitchensink.Level_Low, kitchensink.Level_High}}
		result, err := structs.EchoBeam(value)
		check(err)
		equal(result, value)
	})
	test("Structs.EchoAllScalars", func() {
		value := kitchensink.AllScalars{BoolValue: true, UInt8Value: 200, UInt16Value: 60000, UInt32Value: 4000000000, UInt64Value: math.MaxUint64,
			Int8Value: -100, Int16Value: -30000, Int32Value: -2000000000, Int64Value: math.MinInt64, SingleValue: 0.5, DoubleValue: 1e300, PointerValue: 4096}
		result, err := structs.EchoAllScalars(value)
		check(err)
		equal(result, value)
	})
	test("Structs with a 2D member", func() {
		identity, err := structs.IdentityTransform()
		check(err)
		equal(identity.Fields, [3][4]float32{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}})
		sum, doubled, err := structs.DoubleTransform(identity)
		check(err)
		equal(sum, float32(3))
		equal(doubled.Fields[2], [4]float32{0, 0, 2, 0})
	})
}

func testArrays(wrapper kitchensink.Wrapper) {
	arrays, err := wrapper.CreateArrays()
	check(err)
	test("Arrays in", func() {
		sum, err := arrays.SumUInt8([]uint8{1, 2, 3})
		check(err)
		equal(sum, uint64(6))
		signed, err := arrays.SumInt64([]int64{-5, 3})
		check(err)
		equal(signed, int64(-2))
		double, err := arrays.SumDouble([]float64{0.5, 1})
		check(err)
		equal(double, 1.5)
	})
	test("Empty arrays in", func() {
		for _, values := range [][]uint32{nil, {}} {
			sum, err := arrays.SumUInt32(values)
			check(err)
			equal(sum, uint64(0))
		}
	})
	test("Arrays out", func() {
		bytes, err := arrays.CountUpUInt8(3, nil)
		check(err)
		equal(bytes, []uint8{0, 1, 2})
		floats, err := arrays.CountUpSingle(3, make([]float32, 10)) // the slice is reused
		check(err)
		equal(floats, []float32{0, 1, 2})
		many, err := arrays.CountUpUInt32(1000000, nil)
		check(err)
		equal(many[999999], uint32(999999))
	})
	test("Empty arrays out", func() {
		values, err := arrays.EmptyUInt32(nil)
		check(err)
		equal(len(values), 0)
		structs, err := arrays.EmptyVec3(nil)
		check(err)
		equal(len(structs), 0)
		mixed, err := arrays.MakeMixed(0, nil)
		check(err)
		equal(len(mixed), 0)
	})
	test("Arrays.ReverseUInt8", func() {
		reversed, count, err := arrays.ReverseUInt8([]uint8{1, 2, 3}, nil)
		check(err)
		equal(reversed, []uint8{3, 2, 1})
		equal(count, uint32(3))
	})
	test("Struct arrays without padding", func() {
		grid, err := arrays.MakeVec3Grid(3, nil)
		check(err)
		equal(grid[2].Coordinates, [3]float32{2, 4, 6})
		sum, err := arrays.SumVec3(grid)
		check(err)
		equal(sum.Coordinates, [3]float32{3, 6, 9})
		triangles, err := arrays.MakeTriangles(2, nil)
		check(err)
		equal(triangles[1].Indices, [3]uint32{1, 2, 3})
	})
	test("Struct arrays with mixed members", func() {
		mixed, err := arrays.MakeMixed(4, nil)
		check(err)
		equal(mixed[3], kitchensink.Mixed{Id: 3, Weight: 1.5, Active: true, Tint: kitchensink.Color_Red})
		sum, err := arrays.SumMixedWeights(mixed)
		check(err)
		equal(sum, 2.0) // the active ones
		beams, err := arrays.MakeBeams(2, nil)
		check(err)
		equal(beams[1], kitchensink.Beam{Indices: [2]uint32{1, 2}, Radii: [2]float64{1, 2}, CapModes: [2]kitchensink.Level{kitchensink.Level_Low, kitchensink.Level_High}})
		scalars, err := arrays.MakeAllScalars(3, nil)
		check(err)
		equal(scalars[2].UInt64Value, uint64(2))
		equal(scalars[2].PointerValue, uintptr(2))
	})
}

func testClasses(wrapper kitchensink.Wrapper) {
	factory, err := wrapper.CreateFactory()
	check(err)
	square, err := factory.CreateSquare(3)
	check(err)
	test("Inheritance", func() {
		name, err := square.GetName()
		check(err)
		equal(name, "Square")
		check(square.SetSideLength(5))
		area, err := square.GetArea()
		check(err)
		equal(area, 25.0)
	})
	test("AsDerived", func() {
		shape, err := factory.CreateShape(3)
		check(err)
		derived, err := shape.AsDerived()
		check(err)
		triangle, ok := derived.(kitchensink.Triangle3)
		equal(ok, true)
		runtime.GC()
		corners, err := triangle.GetCorners()
		check(err)
		equal(corners, uint32(3))
		_, err = triangle.GetHeight()
		check(err)
	})
	test("Class parameters", func() {
		description, err := factory.Describe(square.Shape)
		check(err)
		equal(description, "Square with 4 corners")
		same, err := factory.SameInstance(square.Shape, square.Shape)
		check(err)
		equal(same, true)
		triangle, err := factory.CreateTriangle(2)
		check(err)
		height, err := triangle.GetHeight()
		check(err)
		equal(math.Abs(height-math.Sqrt(3)) < 1e-9, true)
	})
	test("Optional classes", func() {
		nothing, err := factory.MaybeCreateSquare(false)
		check(err)
		equal(nothing == nil, true)
		something, err := factory.MaybeCreateShape(true)
		check(err)
		equal(something != nil, true)
		isNothing, err := factory.IsNothing(nil)
		check(err)
		equal(isNothing, true)
		isNothing, err = factory.IsNothing(&square.Shape)
		check(err)
		equal(isNothing, false)
	})
	test("Counter", func() {
		counter, err := wrapper.CreateCounter()
		check(err)
		value, err := counter.Increment()
		check(err)
		equal(value, uint32(1))
		check(counter.Release())
	})
}

func add(summand uint32) kitchensink.TransformCallbackFunc {
	return func(value uint32, userData uintptr, result *uint32) { *result = value + summand }
}

func testCallbacks(wrapper kitchensink.Wrapper) {
	processor, err := wrapper.CreateProcessor()
	check(err)
	call := func(name string, value uint32) uint32 {
		result, err := processor.CallNamed(name, value)
		check(err)
		return result
	}

	test("Processor.SetProgressCallback", func() {
		var phases []kitchensink.Phase
		var data uintptr
		check(processor.SetProgressCallback(func(abort *bool, progress float64, phase kitchensink.Phase, userData uintptr) {
			phases = append(phases, phase)
			data = userData
			*abort = progress >= 0.5
			runtime.GC()
		}, 77))
		steps, err := processor.Run()
		check(err)
		equal(steps, uint32(2))
		equal(phases, []kitchensink.Phase{kitchensink.Phase_Started, kitchensink.Phase_Running})
		equal(data, uintptr(77))
		check(processor.SetProgressCallback(nil, 0))
		steps, err = processor.Run()
		check(err)
		equal(steps, uint32(3))
	})
	test("Processor.TransformAll", func() {
		sum, err := processor.TransformAll(add(10), 0, []uint32{1, 2, 3})
		check(err)
		equal(sum, uint64(36))
		_, err = processor.TransformAll(nil, 0, []uint32{1})
		fails(err)
	})
	test("Processor.Notify", func() {
		accepted, err := processor.Notify(func(accepted *bool, text string, point kitchensink.Vec3, samples []float32, address uintptr, userData uintptr) {
			equal(text, "hello")
			equal(point.Coordinates, [3]float32{1, 2, 3})
			equal(samples, []float32{1.5, 2.5})
			equal(address, uintptr(4096))
			equal(userData, uintptr(5))
			*accepted = true
		}, 5)
		check(err)
		equal(accepted, true)
	})
	test("Processor.Query", func() {
		result, err := processor.Query(func(value uint32, doubled *uint32, known *bool, userData uintptr) {
			*doubled = 2 * value
			*known = true
		}, 0, 21)
		check(err)
		equal(result, uint32(42))
	})
	test("Processor.TwoCallbacks", func() {
		result, err := processor.TwoCallbacks(add(1), func(value uint32, userData uintptr, accepted *bool) { *accepted = value > 5 }, 0, 7)
		check(err)
		equal(result, uint64(1008))
	})
	test("Processor.NotifyObject", func() {
		var kept kitchensink.Counter
		next, err := processor.NotifyObject(func(instance kitchensink.Base, userData uintptr) {
			derived, err := instance.AsDerived()
			check(err)
			kept = derived.(kitchensink.Counter)
			value, err := kept.Increment()
			check(err)
			equal(value, uint32(42))
		}, 0)
		check(err)
		equal(next, uint32(43))
		value, err := kept.Increment() // the Go value has a reference of its own
		check(err)
		equal(value, uint32(44))
	})
	test("Processor.AddNamedCallback keeps one callback per name", func() {
		check(processor.AddNamedCallback("a", add(1), 0))
		check(processor.AddNamedCallback("b", add(2), 0))
		equal([]uint32{call("a", 10), call("b", 10)}, []uint32{11, 12})
		fails(processor.AddNamedCallback("", add(3), 0))
		check(processor.AddNamedCallback("a", add(100), 0))
		equal([]uint32{call("a", 10), call("b", 10)}, []uint32{110, 12})
	})
	test("ClearCallbacks", func() {
		processor.ClearCallbacks()
		call("b", 10) // the library still has the callback, but no Go function runs
		check(processor.AddNamedCallback("b", add(5), 0))
		equal(call("b", 1), uint32(6))
	})
	test("Processor.LendBuffer", func() {
		sum, err := processor.LendBuffer(func(address uint64, size uint64, userData uintptr) {
			equal(address != 0, true)
			equal(size, uint64(4))
		}, 0)
		check(err)
		equal(sum, uint32(10))
	})
	increment := func(input []uint8, output *[]uint8, userData uintptr, status *uint64) {
		for _, value := range input {
			*output = append(*output, value+1)
		}
		*status = uint64(len(*output))
	}
	test("Processor.TransformBytes", func() {
		output, err := processor.TransformBytes(increment, 0, []uint8{1, 2, 3}, nil)
		check(err)
		equal(output, []uint8{2, 3, 4})
		output, err = processor.TransformBytes(increment, 0, nil, nil)
		check(err)
		equal(len(output), 0)
	})
	test("Processor.TransformBytesAnnounced", func() {
		output, err := processor.TransformBytesAnnounced(func(input []uint8, output *[]uint8, userData uintptr, status *uint64) {
			*output = []uint8{1, 2, 3, 4, 5, 6, 7, 8}
			*status = 8
		}, 0, []uint8{9, 9, 9}, nil)
		check(err)
		equal(output, []uint8{1, 2, 3, 4, 5, 6, 7, 8})
		calls := 0
		_, err = processor.TransformBytesAnnounced(func(input []uint8, output *[]uint8, userData uintptr, status *uint64) {
			calls++
			*output = make([]uint8, 2+98*(calls-1)) // more than announced must not be written
			*status = uint64(len(*output))
		}, 0, []uint8{9}, nil)
		fails(err)
	})
	test("Processor.FillValues", func() {
		values, err := processor.FillValues(func(owner kitchensink.Base, count uint32, values *[]uint32) {
			equal(owner.Equal(processor.Base), true)
			for i := uint32(0); i < count; i++ {
				*values = append(*values, i*i)
			}
		}, 5, nil)
		check(err)
		equal(values, []uint32{0, 1, 4, 9, 16})
	})
	test("Processor.AskCallback", func() {
		answer, err := processor.AskCallback(func(input float32, shouldStop *bool) { *shouldStop = input > 1 }, 2)
		check(err)
		equal(answer, true)
	})
}
