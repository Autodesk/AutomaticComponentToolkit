// Tests the Java binding of KitchenSink: java KitchenSink_Example <path of the KitchenSink library>

import com.sun.jna.Pointer;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;
import kitchensink.*;

public class KitchenSink_Example {

	interface TestCode {
		void run() throws Exception;
	}

	static int passed = 0;
	static int failed = 0;

	static void test(String name, TestCode code) {
		try {
			code.run();
			passed++;
		} catch (Throwable e) {
			failed++;
			System.out.println("FAILED " + name + ": " + e);
		}
	}

	static void same(Object actual, Object expected) {
		if (!Objects.deepEquals(actual, expected)) {
			throw new AssertionError("got " + show(actual) + ", expected " + show(expected));
		}
	}

	static String show(Object value) {
		String text = java.util.Arrays.deepToString(new Object[] { value });
		return text.substring(1, text.length() - 1);
	}

	static <E extends Throwable> E fails(Class<E> type, TestCode code) throws Exception {
		try {
			code.run();
		} catch (Throwable e) {
			if (type.isInstance(e)) {
				return type.cast(e);
			}
			throw new AssertionError("unexpected exception", e);
		}
		throw new AssertionError("no " + type.getSimpleName());
	}

	static Vec3 vec3(float x, float y, float z) {
		Vec3 result = new Vec3();
		result.Coordinates = new float[] { x, y, z };
		return result;
	}

	static void testScalars(KitchenSinkWrapper wrapper) throws Exception {
		Scalars scalars = wrapper.createScalars();
		test("echoAll", () -> {
			Scalars.EchoAllResult all = scalars.echoAll(true, (byte) 255, (char) 65535, -1, -1L, (byte) -128, (short) -32768, Integer.MIN_VALUE, Long.MIN_VALUE, 0.5f, 0.125);
			same(new Object[] { all.OutBoolValue, all.OutUInt8Value, all.OutUInt16Value, all.OutUInt32Value, all.OutUInt64Value },
				new Object[] { true, (byte) 255, (char) 65535, -1, -1L });
			same(new Object[] { all.OutInt8Value, all.OutInt16Value, all.OutInt32Value, all.OutInt64Value, all.OutSingleValue, all.OutDoubleValue },
				new Object[] { (byte) -128, (short) -32768, Integer.MIN_VALUE, Long.MIN_VALUE, 0.5f, 0.125 });
		});
		test("pointers", () -> {
			same(scalars.echoPointer(new Pointer(123456)), new Pointer(123456));
			same(scalars.echoPointerOut(new Pointer(98765)), new Pointer(98765));
		});
		test("strings", () -> {
			Scalars.ConcatResult result = scalars.concat("ab", "cd");
			same(new Object[] { result.Joined, result.Length }, new Object[] { "abcd", 4 });
			same(scalars.concat("", "").Joined, "");
			same(scalars.echoString("h\u00e9\u2713"), "h\u00e9\u2713");
		});
		test("errors", () -> {
			fails(KitchenSinkException.class, () -> scalars.throwError(true));
			scalars.throwError(false);
			scalars.noParams();
		});
		test("enums", () -> {
			Enums enums = wrapper.createEnums();
			same(enums.nextColor(KitchenSinkWrapper.Color.eBlue), KitchenSinkWrapper.Color.eRed);
			same(enums.echoLevel(KitchenSinkWrapper.Level.eHigh), KitchenSinkWrapper.Level.eHigh);
		});
	}

	static void testStructs(KitchenSinkWrapper wrapper) throws Exception {
		Structs structs = wrapper.createStructs();
		test("scaleVec3", () -> same(structs.scaleVec3(vec3(1, 2, 3), 2).Coordinates, new float[] { 2, 4, 6 }));
		test("echoMixed", () -> {
			Mixed mixed = new Mixed();
			mixed.Id = 7;
			mixed.Weight = 1.5;
			mixed.Active = true;
			mixed.Tint = KitchenSinkWrapper.COLOR_BLUE;
			Mixed result = structs.echoMixed(mixed);
			same(new Object[] { result.Id, result.Weight, result.Active, result.Tint }, new Object[] { 7, 1.5, true, KitchenSinkWrapper.COLOR_BLUE });
		});
		test("echoAllScalars", () -> {
			AllScalars all = new AllScalars();
			all.BoolValue = true;
			all.UInt8Value = (byte) 200;
			all.UInt16Value = (char) 60000;
			all.UInt32Value = 2;
			all.UInt64Value = -1;
			all.Int8Value = -1;
			all.Int16Value = -2;
			all.Int32Value = -3;
			all.Int64Value = -5;
			all.SingleValue = 0.5f;
			all.DoubleValue = 1e300;
			all.PointerValue = new Pointer(4096);
			AllScalars result = structs.echoAllScalars(all);
			for (java.lang.reflect.Field field : AllScalars.class.getFields()) {
				same(field.get(result), field.get(all));
			}
		});
	}

	static void testArrays(KitchenSinkWrapper wrapper) throws Exception {
		kitchensink.Arrays arrays = wrapper.createArrays();
		test("arrays of integers", () -> {
			same(arrays.countUpUInt8(3), new byte[] { 0, 1, 2 });
			same(arrays.countUpUInt16(3), new char[] { 0, 1, 2 });
			same(arrays.countUpInt64(3), new long[] { 0, 1, 2 });
			same(arrays.sumUInt8(new byte[] { 1, 2, 3 }), 6L);
			same(arrays.sumUInt16(new char[] { 1, 2, 60000 }), 60003L);
			same(arrays.sumInt64(new long[] { -5, 3 }), -2L);
		});
		test("arrays of floating point numbers", () -> {
			same(arrays.countUpSingle(3), new float[] { 0, 1, 2 });
			same(arrays.sumDouble(new double[] { 0.5, 1 }), 1.5);
		});
		test("empty arrays", () -> {
			same(arrays.sumUInt32(new int[0]), 0L);
			same(arrays.emptyUInt32(), new int[0]);
			same(arrays.emptyVec3().length, 0);
		});
		test("reverseUInt8", () -> {
			kitchensink.Arrays.ReverseUInt8Result result = arrays.reverseUInt8(new byte[] { 1, 2, 3 });
			same(result.Reversed, new byte[] { 3, 2, 1 });
			same(result.Count, 3);
		});
		test("struct arrays", () -> {
			same(arrays.makeVec3Grid(2)[1].Coordinates, new float[] { 1, 2, 3 });
			same(arrays.sumVec3(new Vec3[] { vec3(1, 2, 3), vec3(10, 20, 30) }).Coordinates, new float[] { 11, 22, 33 });
			same(arrays.sumMixedWeights(arrays.makeMixed(3)), 0.5);
		});
		test("global functions", () -> {
			same(wrapper.globalAdd(2, 3), 5);
			same(wrapper.globalCountUp(3), new int[] { 0, 1, 2 });
		});
	}

	static void testClasses(KitchenSinkWrapper wrapper) throws Exception {
		Factory factory = wrapper.createFactory();
		test("derived class", () -> {
			same(factory.createShape(3).getClass(), Triangle3.class);
			same(factory.createShape(4).getName(), "Square");
		});
		test("class parameters", () -> {
			same(Math.round(factory.createTriangle(2).getHeight() * 1000), 1732L);
			same(factory.describe(factory.createSquare(1)), "Square with 4 corners");
			fails(KitchenSinkException.class, () -> factory.describe(null));
		});
		test("optional classes", () -> {
			same(factory.maybeCreateSquare(false), null);
			same(factory.maybeCreateSquare(true).getCorners(), 4);
			same(factory.isNothing(null), true);
			same(factory.isNothing(factory.createSquare(1)), false);
		});
	}

	static void testCallbacks(KitchenSinkWrapper wrapper) throws Exception {
		Processor processor = wrapper.createProcessor();
		KitchenSinkWrapper.TransformCallback timesTen = wrapper.createTransformCallback((value, userData) -> value * 10);

		test("stored callback", () -> {
			List<Object> progress = new ArrayList<>();
			processor.setProgressCallback(wrapper.createProgressCallback((value, phase, userData) -> {
				progress.add(value);
				progress.add(phase);
				progress.add(userData);
				return false;
			}), new Pointer(5));
			for (int i = 0; i < 3; i++) {
				System.gc();
				Thread.sleep(20);
			}
			same(processor.run(), 3);
			same(progress.toArray(), new Object[] { 0.0, KitchenSinkWrapper.Phase.eStarted, new Pointer(5), 0.5, KitchenSinkWrapper.Phase.eRunning, new Pointer(5),
				1.0, KitchenSinkWrapper.Phase.eFinished, new Pointer(5) });
			processor.setProgressCallback(wrapper.createProgressCallback((value, phase, userData) -> true), null);
			same(processor.run(), 1);
			processor.setProgressCallback(null, null);
			processor.clearTypedCallbacks();
			same(processor.run(), 3);
			same(progress.size(), 9);
		});
		test("callback results", () -> {
			same(processor.transformAll(timesTen, null, new int[] { 1, 2, 3 }), 60L);
			same(processor.twoCallbacks(timesTen, wrapper.createCheckCallback((value, userData) -> value > 5), null, 7), 1070L);
			same(processor.query(wrapper.createQueryCallback((value, userData) -> {
				KitchenSinkWrapper.QueryCallbackResult result = new KitchenSinkWrapper.QueryCallbackResult();
				result.Doubled = value * 2;
				result.Known = true;
				return result;
			}), null, 21), 42);
			same(processor.askCallback(wrapper.createOutParamCallback((value) -> value > 1), 2), true);
		});
		test("callback with native arguments", () -> {
			KitchenSinkWrapper.TransformCallback callback = (value, userData, result) -> result.setInt(0, value * 3);
			same(processor.transformAll(callback, null, new int[] { 1, 2 }), 9L);
		});
		test("named callbacks", () -> {
			processor.addNamedCallback("ten", timesTen, null);
			processor.addNamedCallback("two", wrapper.createTransformCallback((value, userData) -> value * 2), null);
			same(new Object[] { processor.callNamed("ten", 4), processor.callNamed("two", 4) }, new Object[] { 40, 8 });
		});
		test("callback with string, struct, array and pointer", () -> {
			List<Object> received = new ArrayList<>();
			same(processor.notify_(wrapper.createDescribeCallback((text, point, samples, address, userData) -> {
				received.addAll(List.of(text, point.Coordinates, samples, address, userData));
				return true;
			}), new Pointer(77)), true);
			same(received.toArray(), new Object[] { "hello", new float[] { 1, 2, 3 }, new float[] { 1.5f, 2.5f }, new Pointer(4096), new Pointer(77) });
		});
		test("callback with an object", () -> {
			Base[] kept = new Base[1];
			same(processor.notifyObject(wrapper.createObjectCallback((instance, userData) -> {
				kept[0] = instance;
				same(((Counter) instance).increment(), 42);
			}), null), 43);
			// The object has its own reference, so it can be used after the call
			same(((Counter) kept[0]).increment(), 44);
		});
		test("callback with the address of a buffer", () -> {
			same(processor.lendBuffer(wrapper.createMemoryCallback((address, size, userData) ->
				same(new Pointer(address).getByteArray(0, (int) size), new byte[] { 1, 2, 3, 4 })), null), 10);
		});
		test("callback with arrays", () -> {
			KitchenSinkWrapper.BufferCallback addOne = wrapper.createBufferCallback((input, userData) -> {
				KitchenSinkWrapper.BufferCallbackResult result = new KitchenSinkWrapper.BufferCallbackResult();
				result.Output = new byte[input.length];
				for (int i = 0; i < input.length; i++) {
					result.Output[i] = (byte) (input[i] + 1);
				}
				result.Status = input.length;
				return result;
			});
			same(processor.transformBytes(addOne, null, new byte[] { 1, 2, 3 }), new byte[] { 2, 3, 4 });
			same(processor.transformBytesAnnounced(addOne, null, new byte[] { 1, 2, 3 }), new byte[] { 2, 3, 4 });
			same(processor.fillValues(wrapper.createFillCallback((owner, count) -> {
				int[] values = new int[count];
				for (int i = 0; i < count; i++) {
					values[i] = i * i;
				}
				return values;
			}), 4), new int[] { 0, 1, 4, 9 });
		});
		test("exception in a callback", () -> {
			same(fails(IllegalStateException.class, () -> processor.transformAll(wrapper.createTransformCallback((value, userData) -> {
				throw new IllegalStateException("from the callback");
			}), null, new int[] { 1, 2 })).getMessage(), "from the callback");
			same(processor.transformAll(timesTen, null, new int[] { 1 }), 10L);
		});
		test("nested callbacks", () -> {
			KitchenSinkWrapper.TransformCallback nested = wrapper.createTransformCallback((value, userData) -> (int) processor.transformAll(timesTen, null, new int[] { value }));
			same(processor.transformAll(nested, null, new int[] { 1, 2 }), 30L);
		});
		test("missing callback", () -> fails(KitchenSinkException.class, () -> processor.transformAll(null, null, new int[] { 1 })));
		test("many callbacks", () -> {
			long sum = 0;
			for (int i = 0; i < 5000; i++) {
				int offset = i;
				sum += processor.transformAll(wrapper.createTransformCallback((value, userData) -> value + offset), null, new int[] { 1 });
				if (i % 500 == 0) {
					processor.clearTypedCallbacks();
				}
			}
			same(sum, 12502500L);
		});
	}

	public static void main(String[] args) throws Exception {
		KitchenSinkWrapper wrapper = new KitchenSinkWrapper(args[0]);
		KitchenSinkWrapper.GetVersionResult version = wrapper.getVersion();
		System.out.println("KitchenSink version: " + version.Major + "." + version.Minor + "." + version.Micro);
		testScalars(wrapper);
		testStructs(wrapper);
		testArrays(wrapper);
		testClasses(wrapper);
		testCallbacks(wrapper);
		System.out.println("KitchenSink Java: " + passed + " passed, " + failed + " failed");
		System.exit(failed == 0 ? 0 : 1);
	}
}
