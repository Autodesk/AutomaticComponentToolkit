# ![ACT logo](../../Documentation/images/ACT_logo_50px.png) Automatic Component Toolkit

## Tutorial: Usage of the `threadsafetyoption`class parameter


## Table of Contents

- [1. Problem](#1-problem)
- [2. Solution](#2-solution)
- [3. Example](#3-example)
- [4. Support](#4-support)

# 1. Problem
The Automatic Component Toolkit (ACT) has an issue with thread safety when returning strings (arrays) from
functions or methods, especially in the C++ Binding/Implementation. The problem arises from the caching mechanism
used in ACT. When API functions or methods that return strings are executed concurrently from multiple
threads in the library consumer code, it can result in crashes.

# 2. Solution
### 2.1. Overview
To address the thread safety issue described above, a new parameter called `threadsafetyoption` has been introduced.
This parameter ensures thread safety by adding mutex locking mechanisms on the library implementation side.

### 2.2. Details
The `threadsafetyoption` parameter can be set to `none`, `soft` or `strict` value:
- `none`: Does nothing. When used in child class ACT will copy `ThreadSafetyOption` from parent.
- `soft`: The binding side will call the lock mechanism only when a string is returned from an API function.
- `strict`: The binding side will call the lock mechanism every time, regardless of what is returned from the function.

When the `threadsafetyoption` attribute in the component class is set to `soft` or `strict`,
the implementation will derive from a base class that includes mutex locking mechanisms.
This solution ensures thread safety both when a single pointer on the binding side is shared across threads,
and when different pointers that point to the same object on the implementation side are used in different threads.
Additionally, error handling mechanisms are in place to unlock the mutex in case of exception propagation, preventing deadlocks.

### 2.3 Rules
* The base class can have the `threadsafetyoption` parameter set to `soft` or `strict`.
* If a child class has the `threadsafetyoption` parameter set to `soft` or `strict`,
its parent class must also have the `threadsafetyoption` parameter set to `soft` or `strict`, or the parent must be the base class.
* The `threadsafetyoption` parameter in a child class cannot be less strict than the parent's `threadsafetyoption` parameter.

# 3. Example
### 3.1. Component definition
In the `threadSafeLibrary.xml` file, there are three classes defined with the same methods but different `threadsafetyoption` values:
- `StringReturner` with `threadsafetyoption` set to `none`.
- `SoftStringReturner` with `threadsafetyoption` set to `soft`.
- `StrictStringReturner`: with `threadsafetyoption` set to `strict`.

```xml
<class name="StringReturner" threadsafetyoption="none">
	<method name="GetString" description="Returns a string">
		<param name="Value" type="string" pass="return"/>
	</method>
	<method name="ThreadSafetyCheck" description="Function that may crash when called from different threads at the same time"></method>
</class>
<class name="SoftStringReturner" threadsafetyoption="soft">
    <method name="GetString" description="Returns a string">
		<param name="Value" type="string" pass="return"/>
	</method>
	<method name="ThreadSafetyCheck" description="Function that may crash when called from different threads at the same time"></method>
</class>
<class name="StrictStringReturner" threadsafetyoption="strict">
	<method name="GetString" description="Returns a string">
		<param name="Value" type="string" pass="return"/>
	</method>
	<method name="ThreadSafetyCheck" description="Function that shouldn't crash when called from different threads at the same time"></method>
</class>
```

Each class has the following methods:
- `GetString` which simply returns a random string.
- `ThreadSafetyCheck` which returns nothing but may crash when executed from different threads simultaneously, as no thread safety mechanism is provided in the library implementation.

### 3.2. Usage
Let's consider below cpp example from `LibThreadSafe_example.cpp`.

```cpp
#include <cstdlib>
#include <functional>
#include <iostream>
#include <string>
#include <thread>
#include <vector>
#include "libthreadsafe_dynamic.hpp"

const int THREADS = 5;
const int CALLS = 2000;

void runInThreads(const std::function<void()>& call)
{
	std::vector<std::thread> threads;
	for (int i = 0; i < THREADS; ++i) {
		threads.emplace_back([&call]() {
			for (int j = 0; j < CALLS; ++j) {
				call();
			}
		});
	}
	for (auto& thread : threads) {
		thread.join();
	}
}

template<typename Returner>
void testStringReturn(Returner& returner)
{
	runInThreads([&returner]() {
		if (returner->GetString() != "Get random string") {
			std::cout << "Error: GetString returned a wrong string." << std::endl;
			std::exit(1);
		}
	});
}

template<typename Returner>
void testThreadSafetyCheck(Returner& returner)
{
	runInThreads([&returner]() { returner->ThreadSafetyCheck(); });
}

int main(int argc, char ** argv)
{
	try
	{
		if (argc != 2) {
			std::cout << "Usage: " << argv[0] << " path/to/libthreadsafe-library" << std::endl;
			return 1;
		}
		auto wrapper = LibThreadSafe::CWrapper::loadLibrary(argv[1]);

		LibThreadSafe::PStringReturner stringReturner = wrapper->CreateStringReturner();
		LibThreadSafe::PSoftStringReturner softStringReturner = wrapper->CreateSoftStringReturner();
		LibThreadSafe::PStrictStringReturner strictStringReturner = wrapper->CreateStrictStringReturner();

		// "none": only safe in one thread
		stringReturner->GetString();
		stringReturner->ThreadSafetyCheck();

		// "soft": methods that return strings are safe in several threads
		testStringReturn(softStringReturner);

		// "strict": all methods are safe in several threads
		testStringReturn(strictStringReturner);
		testThreadSafetyCheck(strictStringReturner);

		std::cout << "Passed." << std::endl;
	}
	catch (std::exception &e)
	{
		std::cout << e.what() << std::endl;
		return 1;
	}
	return 0;
}
```

The example only runs the combinations that are safe:

| | `testStringReturn` | `testThreadSafetyCheck` |
|---|---|---|
| `stringReturner` (`none`) | can crash | can crash |
| `softStringReturner` (`soft`) | safe | can crash |
| `strictStringReturner` (`strict`) | safe | safe |

With `soft`, the instance on the library side is only locked by methods that return strings. With `strict`, every method locks it.

# 4. Support
Currently, the `threadsafetyoption` parameter is supported only for Cpp/CppDynamic bindings and Cpp implementation.
