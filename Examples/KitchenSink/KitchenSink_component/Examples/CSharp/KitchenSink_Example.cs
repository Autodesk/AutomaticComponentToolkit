// Tests the C# binding of KitchenSink. The library must be next to the program as kitchensink.dll.

using System;
using System.Collections.Generic;
using System.Linq;
using KitchenSink;

namespace KitchenSink_Example
{
	class KitchenSink_Example
	{
		static int passed = 0;
		static int failed = 0;

		static void Test(string name, Action run)
		{
			try {
				run();
				passed++;
			} catch (Exception e) {
				failed++;
				Console.WriteLine("FAILED " + name + ": " + e);
			}
		}

		static void Same<T>(T actual, T expected)
		{
			if (!EqualityComparer<T>.Default.Equals(actual, expected))
				throw new Exception("got " + actual + ", expected " + expected);
		}

		static void SameList<T>(IEnumerable<T> actual, params T[] expected)
		{
			if (!actual.SequenceEqual(expected))
				throw new Exception("got [" + string.Join(", ", actual) + "], expected [" + string.Join(", ", expected) + "]");
		}

		static E Throws<E>(Action run) where E : Exception
		{
			try {
				run();
			} catch (E e) {
				return e;
			}
			throw new Exception("no " + typeof(E).Name);
		}

		static sVec3 Vec3(float x, float y, float z)
		{
			return new sVec3 { Coordinates = new float[] { x, y, z } };
		}

		static void TestScalars()
		{
			var scalars = Wrapper.CreateScalars();
			Test("EchoAll", () => {
				scalars.EchoAll(true, 255, 65535, UInt32.MaxValue, UInt64.MaxValue, -128, -32768, Int32.MinValue, Int64.MinValue, 0.5f, 0.125,
					out bool b, out byte u8, out UInt16 u16, out UInt32 u32, out UInt64 u64, out sbyte i8, out Int16 i16, out Int32 i32, out Int64 i64, out float f, out double d);
				Same((b, u8, u16, u32, u64), (true, (byte) 255, (UInt16) 65535, UInt32.MaxValue, UInt64.MaxValue));
				Same((i8, i16, i32, i64, f, d), ((sbyte) -128, (Int16) (-32768), Int32.MinValue, Int64.MinValue, 0.5f, 0.125));
			});
			Test("pointers", () => {
				Same(scalars.EchoPointer(123456), 123456UL);
				scalars.EchoPointerOut(98765, out UInt64 result);
				Same(result, 98765UL);
			});
			Test("strings", () => {
				Same(scalars.Concat("ab", "cd", out string joined), 4u);
				Same(joined, "abcd");
				Same(scalars.Concat("", "", out joined), 0u);
				Same(joined, "");
				Same(scalars.EchoString("h\u00e9\u2713"), "h\u00e9\u2713");
			});
			Test("errors", () => {
				Throws<EKitchenSinkException>(() => scalars.ThrowError(true));
				scalars.ThrowError(false);
				scalars.NoParams();
			});
			Test("enums", () => {
				var enums = Wrapper.CreateEnums();
				Same(enums.NextColor(eColor.Blue), eColor.Red);
				enums.EchoLevel(eLevel.High, out eLevel level);
				Same(level, eLevel.High);
			});
		}

		static void TestStructs()
		{
			var structs = Wrapper.CreateStructs();
			Test("ScaleVec3", () => SameList(structs.ScaleVec3(Vec3(1, 2, 3), 2).Coordinates, 2f, 4f, 6f));
			Test("EchoMixed", () => {
				foreach (bool active in new[] { true, false }) {
					structs.EchoMixed(new sMixed { Id = 7, Weight = 1.5, Active = active, Tint = eColor.Blue }, out sMixed mixed);
					Same((mixed.Id, mixed.Weight, mixed.Active, mixed.Tint), (7u, 1.5, active, eColor.Blue));
				}
			});
			Test("EchoBeam", () => {
				var beam = structs.EchoBeam(new sBeam { Indices = new UInt32[] { 1, 2 }, Radii = new double[] { 0.5, 1.5 }, CapModes = new[] { eLevel.Low, eLevel.High } });
				SameList(beam.Indices, 1u, 2u);
				SameList(beam.Radii, 0.5, 1.5);
				SameList(beam.CapModes, eLevel.Low, eLevel.High);
			});
			Test("EchoAllScalars", () => {
				var all = new sAllScalars {
					BoolValue = true, UInt8Value = 200, UInt16Value = 1, UInt32Value = 2, UInt64Value = UInt64.MaxValue, Int8Value = -1,
					Int16Value = -2, Int32Value = -3, Int64Value = -5, SingleValue = 0.5f, DoubleValue = 1e300, PointerValue = 4096
				};
				structs.EchoAllScalars(all, out sAllScalars result);
				Same(result, all);
			});
			Test("IdentityTransform", () => {
				var fields = structs.IdentityTransform().Fields;
				SameList(fields[0], 1f, 0f, 0f, 0f);
				SameList(fields[1], 0f, 1f, 0f, 0f);
				SameList(fields[2], 0f, 0f, 1f, 0f);
			});
		}

		static void TestArrays()
		{
			var arrays = Wrapper.CreateArrays();
			Test("arrays of integers", () => {
				arrays.CountUpUInt8(3, out byte[] u8);
				SameList(u8, (byte) 0, (byte) 1, (byte) 2);
				Same(arrays.SumUInt8(u8), 3UL);
				arrays.CountUpInt64(3, out Int64[] i64);
				SameList(i64, 0L, 1L, 2L);
				Same(arrays.SumInt64(new Int64[] { -5, 3 }), -2L);
			});
			Test("arrays of floating point numbers", () => {
				arrays.CountUpSingle(3, out float[] single);
				SameList(single, 0f, 1f, 2f);
				Same(arrays.SumDouble(new double[] { 0.5, 1 }), 1.5);
			});
			Test("empty arrays", () => {
				Same(arrays.SumUInt32(new UInt32[0]), 0UL);
				arrays.EmptyUInt32(out UInt32[] values);
				Same(values.Length, 0);
				arrays.EmptyVec3(out sVec3[] vectors);
				Same(vectors.Length, 0);
			});
			Test("ReverseUInt8", () => {
				Same(arrays.ReverseUInt8(new byte[] { 1, 2, 3 }, out byte[] reversed), 3u);
				SameList(reversed, (byte) 3, (byte) 2, (byte) 1);
			});
			Test("struct arrays", () => {
				arrays.MakeVec3Grid(2, out sVec3[] grid);
				SameList(grid[1].Coordinates, 1f, 2f, 3f);
				SameList(arrays.SumVec3(new[] { Vec3(1, 2, 3), Vec3(10, 20, 30) }).Coordinates, 11f, 22f, 33f);
				arrays.MakeMixed(3, out sMixed[] mixed);
				SameList(mixed.Select(m => (m.Id, m.Weight, m.Active, m.Tint)), (0u, 0.0, false, eColor.Red), (1u, 0.5, true, eColor.Green), (2u, 1.0, false, eColor.Blue));
				Same(arrays.SumMixedWeights(mixed), 0.5);
			});
			Test("global functions", () => {
				Same(Wrapper.GlobalAdd(2, 3), 5u);
				Wrapper.GlobalCountUp(3, out UInt32[] values);
				SameList(values, 0u, 1u, 2u);
			});
		}

		static void TestClasses()
		{
			var factory = Wrapper.CreateFactory();
			Test("derived class", () => {
				Same(factory.CreateShape(3).GetType(), typeof(CTriangle3));
				Same(factory.CreateShape(4).GetName(), "Square");
			});
			Test("class parameters", () => {
				factory.CreateTriangle(2, out CTriangle3 triangle);
				Same(Math.Round(triangle.GetHeight(), 3), 1.732);
				Same(factory.Describe(factory.CreateSquare(1)), "Square with 4 corners");
			});
			Test("optional classes", () => {
				// An optional object that does not exist has no handle
				Same(factory.MaybeCreateSquare(false).GetHandle(), IntPtr.Zero);
				Same(factory.MaybeCreateSquare(true).GetCorners(), 4u);
				factory.MaybeCreateShape(false, out CShape nothing);
				Same(nothing.GetHandle(), IntPtr.Zero);
				factory.MaybeCreateShape(true, out CShape shape);
				Same(shape.GetCorners(), 4u);
				Same(factory.IsNothing(null), true);
				Same(factory.IsNothing(nothing), true);
				Same(factory.IsNothing(shape), false);
			});
		}

		static void TestCallbacks()
		{
			var processor = Wrapper.CreateProcessor();
			TransformCallback timesTen = (value, userData) => value * 10;

			Test("stored callback", () => {
				var progress = new List<(double, ePhase, UInt64)>();
				processor.SetProgressCallback((value, phase, userData) => { progress.Add((value, phase, userData)); return false; }, 5);
				GC.Collect();
				GC.WaitForPendingFinalizers();
				Same(processor.Run(), 3u);
				SameList(progress, (0.0, ePhase.Started, 5UL), (0.5, ePhase.Running, 5UL), (1.0, ePhase.Finished, 5UL));
				processor.SetProgressCallback((value, phase, userData) => true, 0);
				Same(processor.Run(), 1u);
				processor.SetProgressCallback(null, 0);
				processor.ClearCallbacks();
				Same(processor.Run(), 3u);
				Same(progress.Count, 3);
			});
			Test("callback results", () => {
				Same(processor.TransformAll(timesTen, 0, new UInt32[] { 1, 2, 3 }), 60UL);
				Same(processor.TwoCallbacks(timesTen, (value, userData) => value > 5, 0, 7), 1070UL);
				Same(processor.Query((UInt32 value, out UInt32 doubled, UInt64 userData) => { doubled = value * 2; return true; }, 0, 21), 42u);
				Same(processor.AskCallback((float value, out bool stop) => { stop = value > 1; }, 2), true);
			});
			Test("named callbacks", () => {
				processor.AddNamedCallback("ten", timesTen, 0);
				processor.AddNamedCallback("two", (value, userData) => value * 2, 0);
				Same((processor.CallNamed("ten", 4), processor.CallNamed("two", 4)), (40u, 8u));
			});
			Test("callback with string, struct, array and pointer", () => {
				bool called = false;
				Same(processor.Notify((text, point, samples, address, userData) => {
					called = true;
					Same(text, "hello");
					SameList(point.Coordinates, 1f, 2f, 3f);
					SameList(samples, 1.5f, 2.5f);
					Same((address, userData), (4096UL, 77UL));
					return true;
				}, 77), true);
				Same(called, true);
			});
			Test("callback with an object", () => {
				UInt32 count = 0;
				CBase kept = null;
				Same(processor.NotifyObject((instance, userData) => { kept = instance; count = ((CCounter) instance).Increment(); }, 0), 43u);
				Same(count, 42u);
				// The object has its own reference, so it can be used after the call
				Same(((CCounter) kept).Increment(), 44u);
			});
			Test("callback with the address of a buffer", () => {
				Same(processor.LendBuffer((address, size, userData) => {
					var bytes = new byte[size];
					System.Runtime.InteropServices.Marshal.Copy((IntPtr) (long) address, bytes, 0, (int) size);
					SameList(bytes, (byte) 1, (byte) 2, (byte) 3, (byte) 4);
				}, 0), 10u);
			});
			Test("callback with arrays", () => {
				BufferCallback addOne = (byte[] input, out byte[] output, UInt64 userData) => { output = input.Select(value => (byte) (value + 1)).ToArray(); return (UInt64) input.Length; };
				processor.TransformBytes(addOne, 0, new byte[] { 1, 2, 3 }, out byte[] result);
				SameList(result, (byte) 2, (byte) 3, (byte) 4);
				processor.TransformBytesAnnounced(addOne, 0, new byte[] { 1, 2, 3 }, out result);
				SameList(result, (byte) 2, (byte) 3, (byte) 4);
				processor.FillValues((CBase owner, UInt32 count, out UInt32[] values) => { values = Enumerable.Range(0, (int) count).Select(i => (UInt32) (i * i)).ToArray(); }, 4, out UInt32[] squares);
				SameList(squares, 0u, 1u, 4u, 9u);
			});
			Test("exception in a callback", () => {
				Same(Throws<InvalidOperationException>(() => processor.TransformAll((value, userData) => throw new InvalidOperationException("from the callback"), 0, new UInt32[] { 1, 2 })).Message, "from the callback");
				Same(processor.TransformAll(timesTen, 0, new UInt32[] { 1 }), 10UL);
			});
			Test("nested callbacks", () => {
				Same(processor.TransformAll((value, userData) => (UInt32) processor.TransformAll(timesTen, 0, new UInt32[] { value }), 0, new UInt32[] { 1, 2 }), 30UL);
			});
			Test("missing callback", () => {
				Throws<EKitchenSinkException>(() => processor.TransformAll(null, 0, new UInt32[] { 1 }));
			});
			Test("function pointer", () => {
				Throws<EKitchenSinkException>(() => processor.TransformAll(IntPtr.Zero, 0, new UInt32[] { 1 }));
			});
			Test("many callbacks", () => {
				UInt64 sum = 0;
				for (UInt32 i = 0; i < 20000; i++) {
					UInt32 offset = i;
					sum += processor.TransformAll((value, userData) => value + offset, 0, new UInt32[] { 1 });
					if (i % 1000 == 0)
						processor.ClearCallbacks();
				}
				Same(sum, 200010000UL);
			});
		}

		static int Main()
		{
			Wrapper.GetVersion(out UInt32 major, out UInt32 minor, out UInt32 micro);
			Console.WriteLine("KitchenSink version: {0}.{1}.{2}", major, minor, micro);
			TestScalars();
			TestStructs();
			TestArrays();
			TestClasses();
			TestCallbacks();
			GC.Collect();
			GC.WaitForPendingFinalizers();
			Console.WriteLine("KitchenSink C#: {0} passed, {1} failed", passed, failed);
			return failed == 0 ? 0 : 1;
		}
	}
}
