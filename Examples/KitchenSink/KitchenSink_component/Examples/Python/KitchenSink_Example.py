"""Tests the Python binding of KitchenSink: python3 KitchenSink_Example.py <path of the KitchenSink library>"""

import ctypes
import gc
import os
import sys

sys.path.append(os.path.join(os.path.dirname(os.path.realpath(__file__)), "..", "..", "Bindings", "Python"))
import KitchenSink as K

MAX_UINT64 = 2**64 - 1
failures = 0
passed = 0


def check(name, actual, expected):
	global failures, passed
	if actual == expected:
		passed += 1
	else:
		failures += 1
		print("FAILED {}: got {!r}, expected {!r}".format(name, actual, expected))


def errorCode(function):
	"""Returns the error code of the exception that the function raises, or 0."""
	try:
		function()
	except K.EKitchenSinkException as e:
		return e._code
	return 0


def vec3(x, y, z):
	return K.Vec3((ctypes.c_float * 3)(x, y, z))


def coordinates(value):
	return list(value.Coordinates)


def testScalars(wrapper):
	scalars = wrapper.CreateScalars()
	values = (True, 255, 65535, 2**32 - 1, MAX_UINT64, -128, -32768, -2**31, -2**63, 0.5, 0.125)
	check("EchoAll", scalars.EchoAll(*values), values)
	check("NegateBool", scalars.NegateBool(True), False)
	check("EchoPointer", scalars.EchoPointer(123456), 123456)
	check("EchoPointerOut", scalars.EchoPointerOut(98765), 98765)
	check("Concat", scalars.Concat("ab", "cd"), ("abcd", 4))
	check("Concat with empty strings", scalars.Concat("", ""), ("", 0))
	check("EchoString", scalars.EchoString("h\u00e9\u2713"), "h\u00e9\u2713")
	check("ThrowError", errorCode(lambda: scalars.ThrowError(True)) != 0, True)
	check("ThrowError without failure", errorCode(lambda: scalars.ThrowError(False)), 0)


def testEnums(wrapper):
	enums = wrapper.CreateEnums()
	check("NextColor", enums.NextColor(K.Color.Blue), K.Color.Red)
	check("EchoLevel", enums.EchoLevel(K.Level.High), K.Level.High)


def testStructs(wrapper):
	structs = wrapper.CreateStructs()
	check("ScaleVec3", coordinates(structs.ScaleVec3(vec3(1, 2, 3), 2)), [2, 4, 6])
	mixed = structs.EchoMixed(K.Mixed(7, 1.5, True, K.Color.Blue))
	check("EchoMixed", (mixed.Id, mixed.Weight, mixed.Active, mixed.Tint), (7, 1.5, True, K.Color.Blue))
	everything = K.AllScalars(True, 200, 1, 2, MAX_UINT64, -1, -2, -3, -5, 0.5, 1e300, 4096)
	result = structs.EchoAllScalars(everything)
	names = [field[0] for field in K.AllScalars._fields_]
	check("EchoAllScalars", [getattr(result, name) for name in names], [getattr(everything, name) for name in names])
	fields = structs.IdentityTransform().Fields
	check("IdentityTransform", [list(column) for column in fields], [[1, 0, 0, 0], [0, 1, 0, 0], [0, 0, 1, 0]])


def testArrays(wrapper):
	arrays = wrapper.CreateArrays()
	for name in ["UInt8", "UInt16", "UInt32", "UInt64", "Int8", "Int16", "Int32", "Int64", "Single", "Double"]:
		check("CountUp" + name, getattr(arrays, "CountUp" + name)(3), [0, 1, 2])
		check("Sum" + name, getattr(arrays, "Sum" + name)([1, 2, 3]), 6)
	check("Sum of an empty array", arrays.SumUInt32([]), 0)
	check("EmptyUInt32", arrays.EmptyUInt32(), [])
	check("EmptyVec3", arrays.EmptyVec3(), [])
	check("ReverseUInt8", arrays.ReverseUInt8([1, 2, 3]), ([3, 2, 1], 3))
	check("ReverseUInt8 into a given buffer", arrays.ReverseUInt8([1, 2, 3], [0, 0, 0]), ([3, 2, 1], 3))
	check("MakeVec3Grid", [coordinates(value) for value in arrays.MakeVec3Grid(2)], [[0, 0, 0], [1, 2, 3]])
	check("SumVec3", coordinates(arrays.SumVec3([vec3(1, 2, 3), vec3(10, 20, 30)])), [11, 22, 33])
	mixed = arrays.MakeMixed(3)
	check("MakeMixed", [(m.Id, m.Weight, m.Active, m.Tint) for m in mixed], [(0, 0, False, 0), (1, 0.5, True, 1), (2, 1, False, 2)])
	check("SumMixedWeights", arrays.SumMixedWeights(mixed), 0.5)
	check("large array", arrays.SumUInt32(arrays.CountUpUInt32(100000)), 4999950000)
	check("GlobalCountUp", wrapper.GlobalCountUp(3), [0, 1, 2])
	check("GlobalMakeVec3Grid", len(wrapper.GlobalMakeVec3Grid(2)), 2)


def testClasses(wrapper):
	factory = wrapper.CreateFactory()
	shape = factory.CreateShape(3)
	check("CreateShape", type(shape), K.Triangle3)
	check("inherited method", shape.GetName(), "Triangle")
	check("class as out", round(factory.CreateTriangle(2).GetHeight(), 3), 1.732)
	check("class as in", factory.Describe(factory.CreateSquare(1)), "Square with 4 corners")
	check("optional class without a result", factory.MaybeCreateSquare(False), None)
	check("optional class with a result", type(factory.MaybeCreateSquare(True)), K.Square)
	check("optional class None", factory.IsNothing(None), True)
	check("optional class", factory.IsNothing(shape), False)


def testCallbacks(wrapper):
	processor = wrapper.CreateProcessor()
	progress = []

	def onProgress(abort, value, phase, userData):
		progress.append((value, K.Phase(phase), userData))
		abort[0] = False
		return 0

	# The library keeps this callback, so it must stay referenced as long as it can be called.
	progressCallback = K.ProgressCallback(onProgress)
	processor.SetProgressCallback(progressCallback, 5)
	gc.collect()
	check("Run", processor.Run(), 3)
	check("progress", progress, [(0, K.Phase.Started, 5), (0.5, K.Phase.Running, 5), (1, K.Phase.Finished, 5)])
	processor.SetProgressCallback(None, 0)
	check("Run without a callback", processor.Run(), 3)
	check("removed callback", len(progress), 3)

	def timesTen(value, userData, result):
		result[0] = value * 10
		return 0

	def isLarge(value, userData, accepted):
		accepted[0] = value > 5
		return 0

	transform = K.TransformCallback(timesTen)
	check("TransformAll", processor.TransformAll(transform, 0, [1, 2, 3]), 60)
	check("TwoCallbacks", processor.TwoCallbacks(transform, K.CheckCallback(isLarge), 0, 7), 1070)
	processor.AddNamedCallback("ten", transform, 0)
	check("CallNamed", processor.CallNamed("ten", 4), 40)
	check("callback None", errorCode(lambda: processor.TransformAll(None, 0, [1])) != 0, True)

	described = []

	def onDescribe(accepted, text, point, count, samples, address, userData):
		described.append((text.decode(), coordinates(point.contents), samples[:count], address, userData))
		accepted[0] = True
		return 0

	check("Notify", processor.Notify(K.DescribeCallback(onDescribe), 77), True)
	check("Notify arguments", described, [("hello", [1, 2, 3], [1.5, 2.5], 4096, 77)])

	objects = []
	notified = processor.NotifyObject(K.ObjectCallback(lambda instance, userData: objects.append(instance) or 0), 0)
	check("NotifyObject", notified, 42)
	check("NotifyObject argument", len(objects) == 1 and bool(objects[0]), True)

	def query(value, doubled, known, userData):
		doubled[0] = value * 2
		known[0] = True
		return 0

	check("Query", processor.Query(K.QueryCallback(query), 0, 21), 42)
	check("LendBuffer", processor.LendBuffer(K.MemoryCallback(lambda address, size, userData: ctypes.memset(address, 1, size) and 0), 0), 4)

	def addOne(inputCount, inputs, outputCount, neededCount, outputs, userData, status):
		if neededCount:
			neededCount[0] = inputCount
		if outputs:
			for i in range(min(inputCount, outputCount)):
				outputs[i] = inputs[i] + 1
		status[0] = inputCount
		return 0

	buffers = K.BufferCallback(addOne)
	check("TransformBytes", processor.TransformBytes(buffers, 0, [1, 2, 3]), [2, 3, 4])
	check("TransformBytesAnnounced", processor.TransformBytesAnnounced(buffers, 0, [1, 2, 3]), [2, 3, 4])

	def fill(owner, count, valueCount, neededCount, values):
		if neededCount:
			neededCount[0] = count
		if values:
			for i in range(min(count, valueCount)):
				values[i] = i * i
		return 0

	check("FillValues", processor.FillValues(K.FillCallback(fill), 4), [0, 1, 4, 9])

	def stopAboveOne(value, shouldStop):
		shouldStop[0] = value > 1
		return 0

	check("AskCallback", processor.AskCallback(K.OutParamCallback(stopAboveOne), 2), True)


def main():
	if len(sys.argv) != 2:
		sys.exit(__doc__)
	wrapper = K.Wrapper(libraryName=os.path.splitext(sys.argv[1])[0])
	print("KitchenSink version: {}.{}.{}".format(*wrapper.GetVersion()))
	for test in [testScalars, testEnums, testStructs, testArrays, testClasses, testCallbacks]:
		test(wrapper)
	gc.collect()
	print("KitchenSink Python: {} passed, {} failed".format(passed, failures))
	if failures:
		sys.exit(1)


if __name__ == "__main__":
	main()
