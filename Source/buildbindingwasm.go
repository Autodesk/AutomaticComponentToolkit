/*++

Copyright (C) 2024 Autodesk Inc. (Original Author)

All rights reserved.

Redistribution and use in source and binary forms, with or without modification,
are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright notice,
this list of conditions and the following disclaimer in the documentation
and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

--*/

//////////////////////////////////////////////////////////////////////////////////////////////////////
// buildbindingwasm.go
// functions to generate WASM bindings which rely on emscripten
// It produces a bindings.cpp file which needs to be compiled using emcc / em++ and needs cpp bindings
// in path
//////////////////////////////////////////////////////////////////////////////////////////////////////

package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Store the wasm binding path (could be useful later)
var wasmBindingFile = ""

// Type mapping (More things should move here)
func ResolveCppType(paramType string, componentdefinition ComponentDefinition) string {
	switch paramType {
	case "string":
		return "std::string"
	case "bool":
		return "bool"
	case "pointer":
		// raw pointers cannot cross embind, JavaScript sees them as 64 bit integers
		return "uint64_t"
	default:
		return fmt.Sprintf("%s_%s", componentdefinition.NameSpace, paramType)
	}
}

// shouldSkipMethod checks if a method should be skipped based on its parameter names.
func shouldSkipMethod(method ComponentDefinitionMethod) bool {
	for _, param := range method.Params {
		if param.ParamName == "SymbolLookupMethod" || param.ParamName == "SymbolAddressMethod" {
			return true // Found a parameter that triggers the skip, so we can return immediately.
		}
	}
	return false // No parameters matched, do not skip.
}

// wasmTypedArrayName returns the JS typed array constructor for a basic element type, or "" if there is none
func wasmTypedArrayName(elementType string) string {
	switch elementType {
	case "uint8":
		return "Uint8Array"
	case "int8":
		return "Int8Array"
	case "uint16":
		return "Uint16Array"
	case "int16":
		return "Int16Array"
	case "uint32":
		return "Uint32Array"
	case "int32":
		return "Int32Array"
	case "uint64":
		return "BigUint64Array"
	case "int64":
		return "BigInt64Array"
	case "single":
		return "Float32Array"
	case "double":
		return "Float64Array"
	}
	return ""
}

// wasmBasicArrayToJSExpr returns the C++ expression converting a std::vector of basic values to a JS value
func wasmBasicArrayToJSExpr(elementType string, varName string) string {
	if name := wasmTypedArrayName(elementType); name != "" {
		return fmt.Sprintf("wasmTypedArrayToJS(\"%s\", %s)", name, varName)
	}
	return fmt.Sprintf("wasmPlainArrayToJS(%s)", varName)
}

// GenerateArrayHelpers emits the helpers that convert C++ vectors to JS arrays
func GenerateArrayHelpers() string {
	return `// Copies a block of arithmetic values into a new JS typed array (a copy, safe against memory growth)
template <typename T>
static emscripten::val wasmTypedArrayFromPointer(const char* typedArrayName, const T* values, size_t count) {
    emscripten::val ctor = emscripten::val::global(typedArrayName);
    if (count == 0 || values == nullptr) {
        return ctor.new_(0);
    }
    return ctor.new_(emscripten::val(emscripten::typed_memory_view(count, values)));
}

template <typename T>
static emscripten::val wasmTypedArrayToJS(const char* typedArrayName, const std::vector<T>& values) {
    return wasmTypedArrayFromPointer(typedArrayName, values.data(), values.size());
}

// Converts a vector of values without a typed array equivalent to a plain JS array
template <typename T>
static emscripten::val wasmPlainArrayToJS(const std::vector<T>& values) {
    emscripten::val result = emscripten::val::array();
    for (const auto& value : values) {
        result.call<void>("push", value);
    }
    return result;
}

`
}

// wasmMemberLayout describes how one struct member is exposed in a typed array
type wasmMemberLayout struct {
	Name       string
	CType      string // C++ type of one element in the typed array
	TypedArray string // JS typed array constructor
	Count      int    // number of elements per struct (rows * columns)
	ReadExpr   string // C++ expression template to read element, %s is the element access expression
	WriteExpr  string // C++ expression template to convert a typed array element to the member type, %s is the element
}

func wasmMemberElementCount(m ComponentDefinitionMember) int {
	rows, columns := m.Rows, m.Columns
	if rows < 1 {
		rows = 1
	}
	if columns < 1 {
		columns = 1
	}
	return rows * columns
}

// wasmMemberAccessors returns the C++ expressions addressing every element of a member in C memory order
func wasmMemberAccessors(m ComponentDefinitionMember, structVar string) []string {
	result := []string{}
	base := fmt.Sprintf("%s.m_%s", structVar, m.Name)
	if m.Rows > 0 && m.Columns > 0 {
		for c := 0; c < m.Columns; c++ {
			for r := 0; r < m.Rows; r++ {
				result = append(result, fmt.Sprintf("%s[%d][%d]", base, c, r))
			}
		}
	} else if m.Rows > 0 || m.Columns > 0 {
		n := m.Rows
		if n == 0 {
			n = m.Columns
		}
		for i := 0; i < n; i++ {
			result = append(result, fmt.Sprintf("%s[%d]", base, i))
		}
	} else {
		result = append(result, base)
	}
	return result
}

func wasmMemberLayoutOf(m ComponentDefinitionMember, component ComponentDefinition) wasmMemberLayout {
	layout := wasmMemberLayout{Name: m.Name, Count: wasmMemberElementCount(m)}
	switch m.Type {
	case "bool":
		layout.CType, layout.TypedArray = "uint8_t", "Uint8Array"
		layout.ReadExpr, layout.WriteExpr = "static_cast<uint8_t>(%s)", "(%s) != 0"
	case "enum":
		layout.CType, layout.TypedArray = "int32_t", "Int32Array"
		layout.ReadExpr, layout.WriteExpr = "static_cast<int32_t>(%s)", fmt.Sprintf("static_cast<e%s>(%%s)", m.Class)
	case "pointer":
		layout.CType, layout.TypedArray = "uint64_t", "BigUint64Array"
		layout.ReadExpr, layout.WriteExpr = "static_cast<uint64_t>(reinterpret_cast<uintptr_t>(%s))", "reinterpret_cast<void*>(static_cast<uintptr_t>(%s))"
	default:
		layout.CType = fmt.Sprintf("%s_%s", component.NameSpace, m.Type)
		layout.TypedArray = wasmTypedArrayName(m.Type)
		layout.ReadExpr, layout.WriteExpr = "%s", "%s"
	}
	return layout
}

// wasmFlatStructLayout returns the shared element layout if all members of a struct have the same numeric type.
// Such structs have no padding and are exchanged as one interleaved typed array.
func wasmFlatStructLayout(s ComponentDefinitionStruct, component ComponentDefinition) (wasmMemberLayout, int, bool) {
	stride := 0
	var shared wasmMemberLayout
	for i, m := range s.Members {
		if m.Type == "bool" || m.Type == "enum" || m.Type == "pointer" || wasmTypedArrayName(m.Type) == "" {
			return shared, 0, false
		}
		if i == 0 {
			shared = wasmMemberLayoutOf(m, component)
		} else if m.Type != s.Members[0].Type {
			return shared, 0, false
		}
		stride += wasmMemberElementCount(m)
	}
	return shared, stride, stride > 0
}

// GenerateStructArrayHelpers emits, for every struct used in a structarray parameter, the functions converting
// std::vector<struct> from and to JS values:
//   - structs whose members all have the same numeric type use one interleaved typed array
//   - all other structs use an object with one typed array per member (struct of arrays)
func GenerateStructArrayHelpers(component ComponentDefinition) string {
	used := map[string]bool{}
	collect := func(method ComponentDefinitionMethod) {
		for _, p := range method.Params {
			if p.ParamType == "structarray" {
				used[p.ParamClass] = true
			}
		}
	}
	for _, class := range component.Classes {
		for _, method := range class.Methods {
			collect(method)
		}
	}
	for _, method := range component.Global.Methods {
		collect(method)
	}

	var b strings.Builder
	for _, s := range component.Structs {
		if !used[s.Name] {
			continue
		}
		structType := "s" + s.Name
		if flat, stride, ok := wasmFlatStructLayout(s, component); ok {
			b.WriteString(fmt.Sprintf("// %s: interleaved %s, %d values per struct\n", s.Name, flat.TypedArray, stride))
			b.WriteString(fmt.Sprintf("static emscripten::val wasmStructsToJS_%s(const std::vector<%s>& values) {\n", s.Name, structType))
			b.WriteString(fmt.Sprintf("    static_assert(sizeof(%s) == %d * sizeof(%s), \"struct must be tightly packed\");\n", structType, stride, flat.CType))
			b.WriteString(fmt.Sprintf("    return wasmTypedArrayFromPointer(\"%s\", reinterpret_cast<const %s*>(values.data()), values.size() * %d);\n", flat.TypedArray, flat.CType, stride))
			b.WriteString("}\n\n")
			b.WriteString(fmt.Sprintf("[[maybe_unused]] static std::vector<%s> wasmStructsFromJS_%s(const emscripten::val& js) {\n", structType, s.Name))
			b.WriteString(fmt.Sprintf("    std::vector<%s> flat = emscripten::convertJSArrayToNumberVector<%s>(js);\n", flat.CType, flat.CType))
			b.WriteString(fmt.Sprintf("    if (flat.size() %% %d != 0) {\n", stride))
			b.WriteString(fmt.Sprintf("        throw std::invalid_argument(\"%s array length must be a multiple of %d\");\n", s.Name, stride))
			b.WriteString("    }\n")
			b.WriteString(fmt.Sprintf("    std::vector<%s> values(flat.size() / %d);\n", structType, stride))
			b.WriteString("    if (!flat.empty()) {\n")
			b.WriteString("        std::memcpy(static_cast<void*>(values.data()), flat.data(), flat.size() * sizeof(flat[0]));\n")
			b.WriteString("    }\n")
			b.WriteString("    return values;\n")
			b.WriteString("}\n\n")
			continue
		}

		b.WriteString(fmt.Sprintf("// %s: one typed array per member\n", s.Name))
		b.WriteString(fmt.Sprintf("static emscripten::val wasmStructsToJS_%s(const std::vector<%s>& values) {\n", s.Name, structType))
		b.WriteString("    emscripten::val result = emscripten::val::object();\n")
		for _, m := range s.Members {
			layout := wasmMemberLayoutOf(m, component)
			b.WriteString("    {\n")
			b.WriteString(fmt.Sprintf("        std::vector<%s> column;\n", layout.CType))
			b.WriteString(fmt.Sprintf("        column.reserve(values.size() * %d);\n", layout.Count))
			b.WriteString("        for (const auto& v : values) {\n")
			for _, access := range wasmMemberAccessors(m, "v") {
				b.WriteString(fmt.Sprintf("            column.push_back(%s);\n", fmt.Sprintf(layout.ReadExpr, access)))
			}
			b.WriteString("        }\n")
			b.WriteString(fmt.Sprintf("        result.set(\"%s\", wasmTypedArrayToJS(\"%s\", column));\n", m.Name, layout.TypedArray))
			b.WriteString("    }\n")
		}
		b.WriteString("    return result;\n")
		b.WriteString("}\n\n")

		b.WriteString(fmt.Sprintf("[[maybe_unused]] static std::vector<%s> wasmStructsFromJS_%s(const emscripten::val& js) {\n", structType, s.Name))
		b.WriteString(fmt.Sprintf("    std::vector<%s> values;\n", structType))
		b.WriteString("    bool sized = false;\n")
		for _, m := range s.Members {
			layout := wasmMemberLayoutOf(m, component)
			b.WriteString("    {\n")
			b.WriteString(fmt.Sprintf("        std::vector<%s> column = emscripten::convertJSArrayToNumberVector<%s>(js[\"%s\"]);\n", layout.CType, layout.CType, m.Name))
			b.WriteString(fmt.Sprintf("        if (column.size() %% %d != 0) {\n", layout.Count))
			b.WriteString(fmt.Sprintf("            throw std::invalid_argument(\"%s.%s length must be a multiple of %d\");\n", s.Name, m.Name, layout.Count))
			b.WriteString("        }\n")
			b.WriteString(fmt.Sprintf("        size_t count = column.size() / %d;\n", layout.Count))
			b.WriteString("        if (!sized) {\n")
			b.WriteString("            values.resize(count);\n")
			b.WriteString("            sized = true;\n")
			b.WriteString("        } else if (values.size() != count) {\n")
			b.WriteString(fmt.Sprintf("            throw std::invalid_argument(\"%s: all member arrays must describe the same number of structs\");\n", s.Name))
			b.WriteString("        }\n")
			b.WriteString("        for (size_t i = 0; i < count; i++) {\n")
			for k, access := range wasmMemberAccessors(m, "values[i]") {
				element := fmt.Sprintf("column[i * %d + %d]", layout.Count, k)
				b.WriteString(fmt.Sprintf("            %s = %s;\n", access, fmt.Sprintf(layout.WriteExpr, element)))
			}
			b.WriteString("        }\n")
			b.WriteString("    }\n")
		}
		b.WriteString("    return values;\n")
		b.WriteString("}\n\n")
	}
	return b.String()
}

// wasmMethodHasCallback returns true if a method has a functiontype parameter
func wasmMethodHasCallback(m ComponentDefinitionMethod) bool {
	for _, p := range m.Params {
		if p.ParamType == "functiontype" {
			return true
		}
	}
	return false
}

// wasmIsUserDataParam returns true for the pointer parameter that carries the user data of a callback
func wasmIsUserDataParam(p ComponentDefinitionParam) bool {
	return p.ParamType == "pointer" && (p.ParamPass == "in" || p.ParamPass == "") && strings.Contains(strings.ToLower(p.ParamName), "userdata")
}

// wasmFunctionTypeSupported checks whether a callback type can be implemented by a JS function.
// Supported: scalars, bool, enum, pointer, string, struct, class and basicarray of typed array elements as input,
// scalars, bool, enum, pointer and basicarray of typed array elements as output or return value.
// A UserData parameter carries the JS function. Callback types without one use a single slot per callback type instead.
func wasmFunctionTypeSupported(f ComponentDefinitionFunctionType) bool {
	for _, p := range f.Params {
		switch p.ParamPass {
		case "in", "":
			switch p.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "single", "double", "bool", "string", "pointer":
			case "enum", "struct":
				// The JS wrappers of enums and structs only exist for the component's own types
				if strings.Contains(p.ParamClass, ":") {
					return false
				}
			case "basicarray":
				if wasmTypedArrayName(p.ParamClass) == "" {
					return false
				}
			case "class":
				// Classes of an injected component have no polymorphic factory in this binding
				if strings.Contains(p.ParamClass, ":") {
					return false
				}
			default:
				return false
			}
		case "out", "return":
			switch p.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "single", "double", "bool", "pointer":
			case "enum":
				if strings.Contains(p.ParamClass, ":") {
					return false
				}
			case "basicarray":
				if wasmTypedArrayName(p.ParamClass) == "" {
					return false
				}
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}

// wasmFunctionTypeHasUserData tells whether a callback type has a user data parameter to carry its JS function
func wasmFunctionTypeHasUserData(f ComponentDefinitionFunctionType) bool {
	for _, p := range f.Params {
		if wasmIsUserDataParam(p) {
			return true
		}
	}
	return false
}

func wasmFindFunctionType(component ComponentDefinition, name string) (ComponentDefinitionFunctionType, bool) {
	for _, f := range component.Functions {
		if f.FunctionName == name {
			return f, true
		}
	}
	return ComponentDefinitionFunctionType{}, false
}

// wasmCallbackSupported checks that every callback of a method is supported, and that the method has a
// user data parameter if one of its callback types carries user data
func wasmCallbackSupported(m ComponentDefinitionMethod, component ComponentDefinition) bool {
	hasUserData := false
	needsUserData := false
	seenTypes := map[string]bool{}
	for _, p := range m.Params {
		if wasmIsUserDataParam(p) {
			hasUserData = true
		}
		if p.ParamType == "functiontype" {
			// the JS function of a callback type is looked up by the type name, so two parameters of one type would share a function
			if seenTypes[p.ParamClass] {
				return false
			}
			seenTypes[p.ParamClass] = true
			f, found := wasmFindFunctionType(component, p.ParamClass)
			if !found || !wasmFunctionTypeSupported(f) {
				return false
			}
			if wasmFunctionTypeHasUserData(f) {
				needsUserData = true
			}
		}
	}
	return hasUserData || !needsUserData
}

// wasmMethodUsesCallbackContext tells whether any callback of the method is carried by the user data
func wasmMethodUsesCallbackContext(m ComponentDefinitionMethod, component ComponentDefinition) bool {
	for _, p := range m.Params {
		if p.ParamType == "functiontype" {
			if f, found := wasmFindFunctionType(component, p.ParamClass); found && wasmFunctionTypeHasUserData(f) {
				return true
			}
		}
	}
	return false
}

// wasmClassHasCallbackOwner tells whether a class (or the global wrapper) gets a ClearCallbacks function: it has a bound
// method that registers callbacks with a user data context, and no method of that name of its own
func wasmClassHasCallbackOwner(methods []ComponentDefinitionMethod, component ComponentDefinition) bool {
	uses := false
	for _, m := range methods {
		if m.MethodName == "ClearCallbacks" {
			return false
		}
		if !m.isExtraBaseClassmethod() && wasmMethodSupported(m, component) && wasmMethodUsesCallbackContext(m, component) {
			uses = true
		}
	}
	return uses
}

// GenerateCallbackHelpers emits the context that holds JS functions, and one static trampoline per supported callback type.
// The C library calls the trampoline with the user data pointer that was given together with the callback,
// which points to the context of the call that set the callback.
func GenerateCallbackHelpers(component ComponentDefinition) string {
	supported := []ComponentDefinitionFunctionType{}
	for _, f := range component.Functions {
		if wasmFunctionTypeSupported(f) {
			supported = append(supported, f)
		}
	}
	if len(supported) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString(`// Holds the JS functions of one call that sets callbacks. It is passed to the library as user data and stays alive
// until the same method of the same object is called again (callbacks are replaced) or the module ends.
struct WasmCallbackContext {
    std::map<std::string, emscripten::val> functions;
};

static std::map<std::pair<const void*, std::string>, std::unique_ptr<WasmCallbackContext>>& wasmCallbackRegistry() {
    static std::map<std::pair<const void*, std::string>, std::unique_ptr<WasmCallbackContext>> registry;
    return registry;
}

static void wasmStoreCallbacks(const void* owner, const std::string& method, std::unique_ptr<WasmCallbackContext> context) {
    wasmCallbackRegistry()[std::make_pair(owner, method)] = std::move(context);
}

static void wasmClearCallbacks(const void* owner, const std::string& method) {
    wasmCallbackRegistry().erase(std::make_pair(owner, method));
}

// ClearCallbacks() of a JS object: releases the JS functions that were registered through that object. The (small) context
// itself stays alive, because the library may still hold its address: a late call from the library finds no function and
// returns quietly, see the trampolines.
static void wasmReleaseOwnerFunctions(const void* owner) {
    for (auto& entry : wasmCallbackRegistry()) {
        if (entry.first.first == owner && entry.second) {
            entry.second->functions.clear();
        }
    }
}

template <class T> static void wasmClearCallbacksOf(const T& self) {
    wasmReleaseOwnerFunctions(static_cast<const void*>(self.handle()));
}

template <class T> static void wasmClearCallbacksOfGlobal(const T& self) {
    wasmReleaseOwnerFunctions(&self);
}

// Replaces (or removes) the callbacks of a method after the library call returned. If the call threw, the library keeps
// the previous callbacks and their user data, so the previous context must stay alive and the new one is dropped.
struct WasmCallbackCommit {
    const void* owner;
    std::string method;
    std::unique_ptr<WasmCallbackContext> context;
    int exceptionsAtStart;
    WasmCallbackCommit(const void* o, const std::string& m, std::unique_ptr<WasmCallbackContext> c)
        : owner(o), method(m), context(std::move(c)), exceptionsAtStart(std::uncaught_exceptions()) {}
    ~WasmCallbackCommit() {
        if (std::uncaught_exceptions() > exceptionsAtStart) {
            return;
        }
        if (context && !context->functions.empty()) {
            wasmStoreCallbacks(owner, method, std::move(context));
        } else {
            wasmClearCallbacks(owner, method);
        }
    }
};

`)
	needsGlobal := false
	for _, f := range supported {
		if !wasmFunctionTypeHasUserData(f) {
			needsGlobal = true
		}
	}
	if needsGlobal {
		b.WriteString(`// Callback types without user data cannot carry a context, there is one JS function per callback type
static std::map<std::string, emscripten::val>& wasmGlobalCallbacks() {
    static std::map<std::string, emscripten::val> callbacks;
    return callbacks;
}

// Sets (or removes) the function of such a callback type for the duration of a library call. If the call threw, the
// library keeps its previous callback, so the previous function is restored.
struct WasmGlobalCallbackGuard {
    std::string name;
    bool hadPrevious;
    emscripten::val previous;
    int exceptionsAtStart;
    WasmGlobalCallbackGuard(const std::string& n, const emscripten::val& function)
        : name(n), hadPrevious(false), previous(emscripten::val::undefined()), exceptionsAtStart(std::uncaught_exceptions()) {
        auto found = wasmGlobalCallbacks().find(name);
        if (found != wasmGlobalCallbacks().end()) {
            hadPrevious = true;
            previous = found->second;
        }
        if (function.isNull() || function.isUndefined()) {
            wasmGlobalCallbacks().erase(name);
        } else {
            wasmGlobalCallbacks()[name] = function;
        }
    }
    ~WasmGlobalCallbackGuard() {
        if (std::uncaught_exceptions() > exceptionsAtStart) {
            if (hadPrevious) {
                wasmGlobalCallbacks()[name] = previous;
            } else {
                wasmGlobalCallbacks().erase(name);
            }
        }
    }
};

`)
	}
	b.WriteString(fmt.Sprintf(`// A library hands a class instance to a callback as a handle that it keeps ownership of. Wrap it into an object of
// its dynamic type and take a reference, so that the JS object owns one reference and releases it with delete().
[[maybe_unused]] static CWrapper& wasmCallbackWrapper() {
    static CWrapper wrapper;
    return wrapper;
}

template <typename T, typename H>
[[maybe_unused]] static std::shared_ptr<T> wasmClassFromHandle(H handle) {
    if (handle == nullptr) {
        return std::shared_ptr<T>();
    }
    C%s* instance = wasmCallbackWrapper().polymorphicFactory(handle);
    if (instance == nullptr) {
        return std::shared_ptr<T>();
    }
    wasmCallbackWrapper().%s(instance);
    // the holder releases the reference again if the object is not of the expected class
    std::shared_ptr<C%s> holder(instance);
    return std::dynamic_pointer_cast<T>(holder);
}

`, component.Global.BaseClassName, component.Global.AcquireMethod, component.Global.BaseClassName))
	b.WriteString(`// Some callbacks receive the address of a buffer as an integer (for example a write callback that gets the address and
// the size of the bytes to write). These helpers let JS copy bytes from and to such an address, without having to export HEAPU8.
// Addresses and lengths may be a Number or a BigInt (the callbacks of the library receive 64 bit integers as BigInt)
static double wasmNumberFromJS(const emscripten::val& value) {
    return emscripten::val::global("Number")(value).as<double>();
}

static emscripten::val wasmReadMemory(const emscripten::val& address, const emscripten::val& length) {
    return wasmTypedArrayFromPointer("Uint8Array", reinterpret_cast<const uint8_t*>(static_cast<uintptr_t>(wasmNumberFromJS(address))), static_cast<size_t>(wasmNumberFromJS(length)));
}

static void wasmWriteMemory(const emscripten::val& address, const emscripten::val& bytes) {
    std::vector<uint8_t> values = emscripten::convertJSArrayToNumberVector<uint8_t>(bytes);
    if (!values.empty()) {
        std::memcpy(reinterpret_cast<void*>(static_cast<uintptr_t>(wasmNumberFromJS(address))), values.data(), values.size());
    }
}

`)

	for _, f := range supported {
		type result struct {
			Param ComponentDefinitionParam
			Names []string
		}
		cParams := []string{}
		jsArgs := []string{}
		results := []result{}
		userDataArg := ""
		keyPtr, keySize := "", "" // first input array, identifies the operation of a size query and the data call after it
		index := 0
		for _, p := range f.Params {
			parts, err := generateCCPPParameter(p, "", f.FunctionName, component.NameSpace, true)
			if err != nil {
				continue
			}
			names := []string{}
			for _, part := range parts {
				name := fmt.Sprintf("a%d", index)
				index++
				names = append(names, name)
				cParams = append(cParams, fmt.Sprintf("%s %s", part.ParamType, name))
			}
			switch p.ParamPass {
			case "out", "return":
				results = append(results, result{Param: p, Names: names})
			default:
				switch p.ParamType {
				case "pointer":
					if wasmIsUserDataParam(p) {
						userDataArg = names[0]
					} else {
						jsArgs = append(jsArgs, fmt.Sprintf("static_cast<uint64_t>(reinterpret_cast<uintptr_t>(%s))", names[0]))
					}
				case "string":
					jsArgs = append(jsArgs, fmt.Sprintf("std::string(%s ? %s : \"\")", names[0], names[0]))
				case "struct":
					jsArgs = append(jsArgs, fmt.Sprintf("([&]() { s%sWrapper wrapper; wrapper.value = *%s; return wrapper; })()", p.ParamClass, names[0]))
				case "basicarray":
					if keyPtr == "" {
						keyPtr, keySize = names[1], names[0]
					}
					jsArgs = append(jsArgs, fmt.Sprintf("wasmTypedArrayFromPointer(\"%s\", %s, static_cast<size_t>(%s))", wasmTypedArrayName(p.ParamClass), names[1], names[0]))
				case "class":
					// The library keeps ownership of the handle it passes to a callback: take a reference so that the JS object owns one
					jsArgs = append(jsArgs, fmt.Sprintf("wasmClassFromHandle<C%s>(%s)", p.ParamClass, names[0]))
				default:
					jsArgs = append(jsArgs, names[0])
				}
			}
		}

		b.WriteString(fmt.Sprintf("// Calls the JS function given for %s\n", f.FunctionName))
		b.WriteString(fmt.Sprintf("static void wasmCallback_%s(%s) {\n", f.FunctionName, strings.Join(cParams, ", ")))
		if userDataArg != "" {
			b.WriteString(fmt.Sprintf("    WasmCallbackContext* context = reinterpret_cast<WasmCallbackContext*>(%s);\n    if (context == nullptr) return;\n", userDataArg))
			b.WriteString(fmt.Sprintf("    auto found = context->functions.find(\"%s\");\n    if (found == context->functions.end()) return; // no function registered any more, nothing can be reported through C\n    emscripten::val callback = found->second;\n", f.FunctionName))
		} else {
			b.WriteString(fmt.Sprintf("    auto found = wasmGlobalCallbacks().find(\"%s\");\n    if (found == wasmGlobalCallbacks().end()) return; // the function was removed\n    emscripten::val callback = found->second;\n", f.FunctionName))
		}
		if len(results) > 0 {
			b.WriteString(fmt.Sprintf("    emscripten::val result = callback(%s);\n", strings.Join(jsArgs, ", ")))
		} else {
			b.WriteString(fmt.Sprintf("    callback(%s);\n", strings.Join(jsArgs, ", ")))
		}
		for _, r := range results {
			value := "result"
			if len(results) > 1 {
				value = fmt.Sprintf("result[\"%s\"]", r.Param.ParamName)
			}
			switch r.Param.ParamType {
			case "pointer":
				b.WriteString(fmt.Sprintf("    if (%s) *%s = reinterpret_cast<void*>(static_cast<uintptr_t>(%s.as<uint64_t>()));\n", r.Names[0], r.Names[0], value))
			case "basicarray":
				// Same protocol as the C library: the needed count is always reported, data is only copied if the buffer is large enough.
				// A library may pass a capacity that is smaller than the size it announced in the preceding size query for the same
				// input (lib3mf does when wrapping keys). The announced size then counts as capacity for the one data call with the
				// same input that follows. Without an input array there is nothing to tie the two calls together: the capacity rules.
				elementType := fmt.Sprintf("%s_%s", component.NameSpace, r.Param.ParamClass)
				b.WriteString("    {\n")
				if keyPtr != "" {
					b.WriteString("        static std::pair<const void*, uint64_t> announcedFor(nullptr, 0);\n        static uint64_t announced = 0;\n")
				}
				// a function that reports an error may return no array at all: that is an empty array, not a TypeError
				b.WriteString(fmt.Sprintf("        emscripten::val outValue = %s;\n", value))
				b.WriteString(fmt.Sprintf("        std::vector<%s> values;\n        if (!outValue.isUndefined() && !outValue.isNull()) values = emscripten::convertJSArrayToNumberVector<%s>(outValue);\n", elementType, elementType))
				b.WriteString(fmt.Sprintf("        if (%s) *%s = static_cast<uint64_t>(values.size());\n", r.Names[1], r.Names[1]))
				b.WriteString(fmt.Sprintf("        if (%s) {\n            uint64_t capacity = %s;\n", r.Names[2], r.Names[0]))
				if keyPtr != "" {
					b.WriteString(fmt.Sprintf("            if (announced != 0 && announcedFor == std::make_pair(static_cast<const void*>(%s), static_cast<uint64_t>(%s))) capacity = std::max<uint64_t>(capacity, announced);\n            announced = 0;\n", keyPtr, keySize))
				}
				b.WriteString(fmt.Sprintf("            if (values.size() > capacity) throw std::length_error(\"the function returned more elements than the buffer of the library can hold\");\n            if (!values.empty()) std::memcpy(%s, values.data(), values.size() * sizeof(%s));\n        }", r.Names[2], elementType))
				if keyPtr != "" {
					b.WriteString(fmt.Sprintf(" else if (%s) {\n            announced = static_cast<uint64_t>(values.size());\n            announcedFor = std::make_pair(static_cast<const void*>(%s), static_cast<uint64_t>(%s));\n        }", r.Names[1], keyPtr, keySize))
				}
				b.WriteString("\n    }\n")
			default:
				b.WriteString(fmt.Sprintf("    if (%s) *%s = %s.as<std::remove_pointer<decltype(%s)>::type>();\n", r.Names[0], r.Names[0], value, r.Names[0]))
			}
		}
		b.WriteString("}\n\n")
	}
	return b.String()
}

// wasmSharedPtrType returns the C++ shared pointer type for a class parameter,
// qualified with the namespace of an injected component if the class belongs to one (e.g. Numbers::PVariable)
func wasmSharedPtrType(paramClass string) string {
	ns, className, _ := decomposeParamClassNameCPP(paramClass)
	return fmt.Sprintf("%sP%s", ns, className)
}

// wasmClassParamExpr wraps a shared pointer into the classParam helper of the namespace owning the class
func wasmClassParamExpr(paramClass string, argName string) string {
	ns, className, _ := decomposeParamClassNameCPP(paramClass)
	if ns == "" {
		return fmt.Sprintf("classParam(%s)", argName)
	}
	return fmt.Sprintf("%sclassParam<%sC%s>(%s)", ns, ns, className, argName)
}

// wasmUsesImportedValueType tells whether a method has an enum or struct parameter that belongs to an imported component
// (class="Namespace:Name"). The JS wrappers of enums and structs are only generated for the component's own types,
// so such methods are not exposed. Classes of imported components are supported.
func wasmUsesImportedValueType(m ComponentDefinitionMethod) bool {
	for _, p := range m.Params {
		switch p.ParamType {
		case "enum", "enumarray", "struct", "structarray":
			if strings.Contains(p.ParamClass, ":") {
				return true
			}
		}
	}
	return false
}

// wasmMethodSupported tells whether a method is exposed to JS at all
func wasmMethodSupported(m ComponentDefinitionMethod, component ComponentDefinition) bool {
	if shouldSkipMethod(m) || wasmUsesImportedValueType(m) || wasmUsesImportedClass(m) || wasmUsesUnsupportedArray(m) {
		return false
	}
	return !wasmMethodHasCallback(m) || wasmCallbackSupported(m, component)
}

// wasmUsesImportedClass tells whether a method has a class parameter that belongs to an imported component. The classes of
// an imported component are bound by the binding of that component, and two bindings cannot be linked into one module
// (both register CBase and CWrapper), so such a method cannot be called from JS.
func wasmUsesImportedClass(m ComponentDefinitionMethod) bool {
	for _, p := range m.Params {
		if (p.ParamType == "class" || p.ParamType == "optionalclass") && strings.Contains(p.ParamClass, ":") {
			return true
		}
	}
	return false
}

// wasmUsesUnsupportedArray tells whether a method has an array that cannot be exchanged with JS: arrays of bool, pointer,
// or enum (no typed array, and the C++ binding cannot pass a std::vector<bool>), and arrays that are returned
func wasmUsesUnsupportedArray(m ComponentDefinitionMethod) bool {
	for _, p := range m.Params {
		switch p.ParamType {
		case "basicarray":
			if wasmTypedArrayName(p.ParamClass) == "" || p.ParamPass == "return" {
				return true
			}
		case "enumarray":
			return true
		case "structarray":
			if p.ParamPass == "return" {
				return true
			}
		}
	}
	return false
}

func wasmSkipReason(m ComponentDefinitionMethod) string {
	if shouldSkipMethod(m) {
		return "symbol lookup method"
	}
	if wasmUsesImportedValueType(m) {
		return "enum or struct parameter of an imported component"
	}
	if wasmUsesImportedClass(m) {
		return "class parameter of an imported component (not bound in this module)"
	}
	if wasmUsesUnsupportedArray(m) {
		return "array of bool, pointer or enum, or an array that is returned"
	}
	return "callback with unsupported parameter types"
}

// Check if a static wrapper is needed
func NeedsStaticWrapper(m ComponentDefinitionMethod, component ComponentDefinition) bool {
	// 1) Methods with out-params are handled by the out-param wrapper
	for _, p := range m.Params {
		if p.ParamPass == "out" {
			return false
		}
	}
	if !wasmMethodSupported(m, component) {
		return false
	}
	// 1b) Methods with callbacks need a wrapper
	if wasmMethodHasCallback(m) {
		return true
	}
	// 2) If it returns a struct or structarray, wrap it
	for _, p := range m.Params {
		if p.ParamPass == "return" &&
			(p.ParamType == "struct" || p.ParamType == "structarray" || p.ParamType == "pointer") {
			return true
		}
	}
	// 3) If it takes a struct/array/class as input, wrap it
	for _, p := range m.Params {
		if (p.ParamPass == "" || p.ParamPass == "in") &&
			(p.ParamType == "struct" || p.ParamType == "structarray" || p.ParamType == "basicarray" || p.ParamType == "pointer" || p.ParamType == "class" || p.ParamType == "optionalclass") {
			return true
		}
	}
	// otherwise no wrapper needed
	return false
}

// Returns true if we need to emit an out-param wrapper
func NeedsOutParamWrapper(m ComponentDefinitionMethod, component ComponentDefinition) bool {
	if !wasmMethodSupported(m, component) {
		return false
	}
	for _, p := range m.Params {
		if p.ParamPass == "out" && p.ParamType != "functiontype" {
			return true
		}
	}
	return false
}

// wasmMemberRead returns the C++ expression that reads a struct member element as the type exposed to JS
func wasmMemberRead(m ComponentDefinitionMember, access string) string {
	if m.Type == "pointer" {
		return fmt.Sprintf("static_cast<uint64_t>(reinterpret_cast<uintptr_t>(%s))", access)
	}
	return access
}

// wasmMemberWrite returns the C++ expression that converts a JS value to the member type
func wasmMemberWrite(m ComponentDefinitionMember, value string) string {
	if m.Type == "pointer" {
		return fmt.Sprintf("reinterpret_cast<void*>(static_cast<uintptr_t>(%s))", value)
	}
	return value
}

type wasmPointerElement struct {
	Suffix string // suffix of the accessor and JS key
	Access string // C++ access expression on "value"
}

// wasmPointerMemberElements lists the accessors of a pointer member, named like the accessors of other members
func wasmPointerMemberElements(m ComponentDefinitionMember) []wasmPointerElement {
	accessors := wasmMemberAccessors(m, "value")
	result := []wasmPointerElement{}
	for k, access := range accessors {
		suffix := ""
		if m.Rows > 0 && m.Columns > 0 {
			suffix = fmt.Sprintf("_%d_%d", k/m.Rows, k%m.Rows)
		} else if m.Rows > 0 || m.Columns > 0 {
			suffix = fmt.Sprintf("%d", k)
		}
		result = append(result, wasmPointerElement{Suffix: suffix, Access: access})
	}
	return result
}

// Generate wrapper structs
func GenerateStructWrappers(componentdefinition ComponentDefinition) string {
	var builder strings.Builder

	for _, s := range componentdefinition.Structs {
		builder.WriteString(fmt.Sprintf("struct s%sWrapper {\n", s.Name))
		builder.WriteString(fmt.Sprintf("    s%s value{};\n", s.Name))

		for _, m := range s.Members {
			typeString := ""
			if m.Type == "enum" {
				typeString = fmt.Sprintf("e%s", m.Class)
			} else {
				typeString = ResolveCppType(m.Type, componentdefinition)
			}

			if m.Type == "pointer" {
				// raw pointers are exposed as 64 bit integers
				for _, e := range wasmPointerMemberElements(m) {
					builder.WriteString(fmt.Sprintf("    uint64_t get_%s%s() const { return %s; }\n", m.Name, e.Suffix, wasmMemberRead(m, e.Access)))
					builder.WriteString(fmt.Sprintf("    void set_%s%s(uint64_t v) { %s = %s; }\n", m.Name, e.Suffix, e.Access, wasmMemberWrite(m, "v")))
				}
				continue
			}
			if m.Rows > 0 || m.Columns > 0 {
				if m.Rows > 0 && m.Columns > 0 {
					// 2D Array
					for i := 0; i < m.Columns; i++ {
						for j := 0; j < m.Rows; j++ {
							builder.WriteString(fmt.Sprintf("    %s get_%s_%d_%d() const { return value.m_%s[%d][%d]; }\n",
								typeString, m.Name, i, j, m.Name, i, j))
							builder.WriteString(fmt.Sprintf("    void set_%s_%d_%d(%s v) { value.m_%s[%d][%d] = v; }\n",
								m.Name, i, j, typeString, m.Name, i, j))
						}
					}
				} else {
					// 1D Array
					n := m.Rows
					if n == 0 {
						n = m.Columns
					}
					for i := 0; i < n; i++ {
						builder.WriteString(fmt.Sprintf("    %s get_%s%d() const { return value.m_%s[%d]; }\n",
							typeString, m.Name, i, m.Name, i))
						builder.WriteString(fmt.Sprintf("    void set_%s%d(%s v) { value.m_%s[%d] = v; }\n",
							m.Name, i, typeString, m.Name, i))
					}
				}
			} else {
				// Scalar
				builder.WriteString(fmt.Sprintf("    %s get_%s() const { return value.m_%s; }\n",
					typeString, m.Name, m.Name))
				builder.WriteString(fmt.Sprintf("    void set_%s(%s v) { value.m_%s = v; }\n",
					m.Name, typeString, m.Name))
			}
		}

		// toStruct
		builder.WriteString(fmt.Sprintf("\n    s%s toStruct() const { return value; }\n", s.Name))

		// fromStruct
		builder.WriteString(fmt.Sprintf("\n    static s%sWrapper fromStruct(const emscripten::val &js) {\n", s.Name))
		builder.WriteString(fmt.Sprintf("        s%sWrapper wrapper;\n", s.Name))
		for _, m := range s.Members {
			typeString := ""
			if m.Type == "enum" {
				typeString = fmt.Sprintf("e%s", m.Class)
			} else {
				typeString = ResolveCppType(m.Type, componentdefinition)
			}

			if m.Type == "pointer" {
				for _, e := range wasmPointerMemberElements(m) {
					builder.WriteString(fmt.Sprintf("        wrapper.%s = %s;\n", e.Access, wasmMemberWrite(m, fmt.Sprintf("js[\"%s%s\"].as<uint64_t>()", m.Name, e.Suffix))))
				}
				continue
			}
			if m.Rows > 0 || m.Columns > 0 {
				if m.Rows > 0 && m.Columns > 0 {
					// 2D Array
					for i := 0; i < m.Rows; i++ {
						for j := 0; j < m.Columns; j++ {
							builder.WriteString(fmt.Sprintf("        wrapper.value.m_%s[%d][%d] = js[\"%s_%d_%d\"].as<%s>();\n",
								m.Name, j, i, m.Name, j, i, typeString))
						}
					}
				} else {
					// 1D Array
					n := m.Rows
					if n == 0 {
						n = m.Columns
					}
					for i := 0; i < n; i++ {
						builder.WriteString(fmt.Sprintf("        wrapper.value.m_%s[%d] = js[\"%s%d\"].as<%s>();\n",
							m.Name, i, m.Name, i, typeString))
					}
				}
			} else {
				// Scalar
				builder.WriteString(fmt.Sprintf("        wrapper.value.m_%s = js[\"%s\"].as<%s>();\n",
					m.Name, m.Name, typeString))
			}
		}
		builder.WriteString("        return wrapper;\n")
		builder.WriteString("    }\n")

		builder.WriteString("};\n\n")
	}

	return builder.String()
}

// Generate necessary Cpp headers
func GenerateCppHeader(componentdefinition ComponentDefinition) string {
	var builder strings.Builder

	builder.WriteString("#include <cstdint>\n")
	builder.WriteString("#include <type_traits>\n")
	builder.WriteString("#include <utility>\n")
	builder.WriteString("#include <vector>\n")
	builder.WriteString("#include <string>\n")
	builder.WriteString("#include <cstring>\n")
	builder.WriteString("#include <algorithm>\n")
	builder.WriteString("#include <exception>\n")
	builder.WriteString("#include <stdexcept>\n")
	builder.WriteString("#include <map>\n")
	builder.WriteString("#include <memory>\n")
	builder.WriteString("#include <emscripten.h>\n")
	builder.WriteString("#include <emscripten/bind.h>\n")
	builder.WriteString(fmt.Sprintf("#include \"Cpp/%s_implicit.hpp\"\n", componentdefinition.BaseName))
	builder.WriteString("\n")
	builder.WriteString("using namespace emscripten;\n")
	builder.WriteString(fmt.Sprintf("using namespace %s;\n\n", componentdefinition.NameSpace))

	return builder.String()
}

// A common function to generate method wrappers (struct, struct arrays, class pointers and globals)
func generateMethodWrappers(
	component ComponentDefinition,
	isOutParam bool,
) string {
	var result strings.Builder

	emitOne := func(method ComponentDefinitionMethod, className string, isGlobal bool) {
		// 1. Predicate check
		if isOutParam && !NeedsOutParamWrapper(method, component) {
			return
		}
		if !isOutParam && !NeedsStaticWrapper(method, component) {
			return
		}

		hasCallbacks := wasmMethodHasCallback(method)

		methodName := method.MethodName
		// Return type
		var returnType string
		if isOutParam {
			returnType = "emscripten::val"
		} else {
			returnType = "void"
			for _, p := range method.Params {
				if p.ParamPass == "return" {
					if p.ParamType == "struct" {
						returnType = fmt.Sprintf("s%sWrapper", p.ParamClass)
					} else if p.ParamType == "class" || p.ParamType == "optionalclass" {
						returnType = wasmSharedPtrType(p.ParamClass)
					} else if p.ParamType == "enum" {
						returnType = fmt.Sprintf("e%s", p.ParamClass)
					} else if p.ParamType == "basicarray" {
						returnType = fmt.Sprintf("std::vector<%s_%s>", component.NameSpace, p.ParamClass)
					} else {
						returnType = ResolveCppType(p.ParamType, component)
					}
					break
				}
			}
		}

		// Function name and signature
		result.WriteString("static ")
		result.WriteString(returnType)
		result.WriteString(" wrap_")
		result.WriteString(className)
		result.WriteString("_")
		result.WriteString(methodName)
		result.WriteString("(")
		// For class: CClass &self
		result.WriteString(fmt.Sprintf("C%s &self", className))
		// Params (excluding return and (if out) out-params)
		var paramList []string
		for _, p := range method.Params {
			if p.ParamPass == "return" || (isOutParam && p.ParamPass == "out") {
				continue
			}
			if hasCallbacks && wasmIsUserDataParam(p) {
				// the user data carries the JS function, JS code does not need it
				continue
			}
			switch p.ParamType {
			case "functiontype":
				paramList = append(paramList, fmt.Sprintf("const emscripten::val& %s", p.ParamName))
			case "struct":
				paramList = append(paramList, fmt.Sprintf("const s%sWrapper& %s", p.ParamClass, p.ParamName))
			case "structarray":
				paramList = append(paramList, fmt.Sprintf("const emscripten::val& %s", p.ParamName))
			case "basicarray":
				// JS array or typed array
				paramList = append(paramList, fmt.Sprintf("const emscripten::val& %s", p.ParamName))
			case "enum":
				paramList = append(paramList, fmt.Sprintf("const e%s& %s", p.ParamClass, p.ParamName))
			case "class", "optionalclass":
				paramList = append(paramList, fmt.Sprintf("%s& %s", wasmSharedPtrType(p.ParamClass), p.ParamName))
			default:
				paramList = append(paramList, fmt.Sprintf("const %s& %s", ResolveCppType(p.ParamType, component), p.ParamName))
			}
		}
		// Append param list (comma logic)
		if len(paramList) > 0 {
			result.WriteString(", ")
			result.WriteString(strings.Join(paramList, ", "))
		}
		result.WriteString(") {\n")

		// convert input arrays (JS array or typed array) to C++ vectors
		for _, p := range method.Params {
			if p.ParamPass == "out" || p.ParamPass == "return" {
				continue
			}
			switch p.ParamType {
			case "structarray":
				result.WriteString(fmt.Sprintf("    std::vector<s%s> converted_%s = wasmStructsFromJS_%s(%s);\n", p.ParamClass, p.ParamName, p.ParamClass, p.ParamName))
			case "basicarray":
				result.WriteString(fmt.Sprintf("    std::vector<%s_%s> converted_%s = emscripten::convertJSArrayToNumberVector<%s_%s>(%s);\n", component.NameSpace, p.ParamClass, p.ParamName, component.NameSpace, p.ParamClass, p.ParamName))
			}
		}

		if hasCallbacks {
			usesContext := wasmMethodUsesCallbackContext(method, component)
			if usesContext {
				result.WriteString("    auto callbackContext = std::make_unique<WasmCallbackContext>();\n")
			}
			for _, p := range method.Params {
				if p.ParamType != "functiontype" {
					continue
				}
				f, _ := wasmFindFunctionType(component, p.ParamClass)
				result.WriteString(fmt.Sprintf("    %s::%s callback_%s = nullptr;\n", component.NameSpace, p.ParamClass, p.ParamName))
				if !wasmFunctionTypeHasUserData(f) {
					// one function per callback type: set it for this call, and restore the previous one if the call throws
					result.WriteString(fmt.Sprintf("    WasmGlobalCallbackGuard guard_%s(\"%s\", %s);\n", p.ParamName, p.ParamClass, p.ParamName))
				}
				result.WriteString(fmt.Sprintf("    if (!%s.isNull() && !%s.isUndefined()) {\n", p.ParamName, p.ParamName))
				if wasmFunctionTypeHasUserData(f) {
					result.WriteString(fmt.Sprintf("        callbackContext->functions[\"%s\"] = %s;\n", p.ParamClass, p.ParamName))
				}
				result.WriteString(fmt.Sprintf("        callback_%s = &wasmCallback_%s;\n", p.ParamName, p.ParamClass))
				result.WriteString("    }\n")
			}
			if usesContext {
				// The context is handed to the registry when the method returns, but only if the library call succeeded
				result.WriteString("    [[maybe_unused]] void* callbackUserData = callbackContext->functions.empty() ? nullptr : callbackContext.get();\n")
				// The registry slot is the library object, the method and the string arguments: a method like AddKeyWrappingCallback(ConsumerID, ...)
				// keeps one callback per consumer in the library, so every consumer needs its own context
				result.WriteString(fmt.Sprintf("    std::string callbackKey = \"%s\";\n", method.MethodName))
				for _, p := range method.Params {
					if p.ParamType == "string" && (p.ParamPass == "in" || p.ParamPass == "") {
						result.WriteString(fmt.Sprintf("    callbackKey += '\\x1f';\n    callbackKey += %s;\n", p.ParamName))
					}
				}
				owner := "static_cast<const void*>(self.handle())"
				if isGlobal {
					owner = "&self"
				}
				result.WriteString(fmt.Sprintf("    WasmCallbackCommit callbackCommit(%s, callbackKey, std::move(callbackContext));\n", owner))
			} else {
				result.WriteString("    [[maybe_unused]] void* callbackUserData = nullptr;\n")
			}
		}

		if isOutParam {
			result.WriteString("    emscripten::val output = emscripten::val::object();\n")
			// Out param declarations
			for _, p := range method.Params {
				if p.ParamPass == "out" {
					paramType := ""
					if p.ParamType == "struct" {
						paramType = fmt.Sprintf("s%sWrapper", p.ParamClass)
					} else if p.ParamType == "structarray" {
						paramType = fmt.Sprintf("std::vector<s%s>", p.ParamClass)
					} else if p.ParamType == "basicarray" {
						paramType = fmt.Sprintf("std::vector<%s_%s>", component.NameSpace, p.ParamClass)
					} else if p.ParamType == "enum" {
						paramType = fmt.Sprintf("e%s", p.ParamClass)
					} else if p.ParamType == "class" {
						paramType = wasmSharedPtrType(p.ParamClass)
					} else if p.ParamType == "optionalclass" {
						paramType = wasmSharedPtrType(p.ParamClass)
					} else if p.ParamType == "pointer" {
						paramType = "void*"
					} else {
						paramType = ResolveCppType(p.ParamType, component)
					}
					if p.ParamType == "pointer" {
						result.WriteString(fmt.Sprintf("    %s %s = nullptr;\n", paramType, p.ParamName))
					} else {
						result.WriteString(fmt.Sprintf("    %s %s;\n", paramType, p.ParamName))
					}
				}
			}
		}

		// Compose call args
		var callArgs []string
		for _, p := range method.Params {
			if p.ParamPass == "return" {
				continue
			}
			if isOutParam && p.ParamPass == "out" {
				if p.ParamType == "struct" {
					callArgs = append(callArgs, fmt.Sprintf("%s.value", p.ParamName))
				} else {
					callArgs = append(callArgs, p.ParamName)
				}
			} else if hasCallbacks && wasmIsUserDataParam(p) {
				callArgs = append(callArgs, "callbackUserData")
			} else {
				switch p.ParamType {
				case "functiontype":
					callArgs = append(callArgs, fmt.Sprintf("callback_%s", p.ParamName))
				case "struct":
					callArgs = append(callArgs, fmt.Sprintf("%s.toStruct()", p.ParamName))
				case "structarray", "basicarray":
					callArgs = append(callArgs, fmt.Sprintf("converted_%s", p.ParamName))
				case "pointer":
					callArgs = append(callArgs, fmt.Sprintf("reinterpret_cast<void*>(static_cast<uintptr_t>(%s))", p.ParamName))
				case "class", "optionalclass":
					callArgs = append(callArgs, wasmClassParamExpr(p.ParamClass, p.ParamName))
				default:
					callArgs = append(callArgs, p.ParamName)
				}
			}
		}

		// Call expr (class/global)
		var callExpr string
		callExpr = fmt.Sprintf("self.%s(%s)", methodName, strings.Join(callArgs, ", "))

		// Output assignment
		if isOutParam {
			var returnVar string
			for _, p := range method.Params {
				if p.ParamPass == "return" {
					returnVar = "return_value"
					break
				}
			}
			if returnVar != "" {
				returnStructClass := ""
				returnIsPointer := false
				for _, p := range method.Params {
					if p.ParamPass == "return" && p.ParamType != "string" {
						if p.ParamType == "struct" {
							returnStructClass = p.ParamClass
						} else if p.ParamType == "pointer" {
							returnIsPointer = true
						}
						break
					}
				}
				if returnIsPointer {
					result.WriteString(fmt.Sprintf("    void* %s = %s;\n", returnVar, callExpr))
				} else if returnStructClass != "" {
					// ResolveCppType has no usable name for structs; return through the embind wrapper
					result.WriteString(fmt.Sprintf("    s%sWrapper %s;\n", returnStructClass, returnVar))
					result.WriteString(fmt.Sprintf("    %s.value = %s;\n", returnVar, callExpr))
				} else {
					// class, enum and string results: deduce the type (ResolveCppType has no type name for class and enum)
					result.WriteString(fmt.Sprintf("    auto %s = %s;\n", returnVar, callExpr))
				}
				if returnIsPointer {
					result.WriteString(fmt.Sprintf("    output.set(\"return\", static_cast<uint64_t>(reinterpret_cast<uintptr_t>(%s)));\n", returnVar))
				} else {
					result.WriteString(fmt.Sprintf("    output.set(\"return\", %s);\n", returnVar))
				}
			} else {
				result.WriteString(fmt.Sprintf("    %s;\n", callExpr))
			}
			for _, p := range method.Params {
				if p.ParamPass == "out" {
					if p.ParamType == "structarray" {
						// typed array (numeric structs) or object of typed arrays, one per member
						result.WriteString(fmt.Sprintf("    output.set(\"%s\", wasmStructsToJS_%s(%s));\n", p.ParamName, p.ParamClass, p.ParamName))
					} else if p.ParamType == "basicarray" {
						// typed array for numeric element types
						result.WriteString(fmt.Sprintf("    output.set(\"%s\", %s);\n", p.ParamName, wasmBasicArrayToJSExpr(p.ParamClass, p.ParamName)))
					} else if p.ParamType == "pointer" {
						result.WriteString(fmt.Sprintf("    output.set(\"%s\", static_cast<uint64_t>(reinterpret_cast<uintptr_t>(%s)));\n", p.ParamName, p.ParamName))
					} else {
						result.WriteString(fmt.Sprintf("    output.set(\"%s\", %s);\n", p.ParamName, p.ParamName))
					}
				}
			}
			result.WriteString("    return output;\n")
		} else {
			retType := "void"
			retIsStruct := false
			retIsPointer := false
			for _, p := range method.Params {
				if p.ParamPass == "return" {
					if p.ParamType == "pointer" {
						retIsPointer = true
					}
					if p.ParamType == "struct" {
						retIsStruct = true
						retType = fmt.Sprintf("s%sWrapper", p.ParamClass)
					} else {
						retType = ResolveCppType(p.ParamType, component)
					}
					break
				}
			}
			if retType != "void" {
				result.WriteString(fmt.Sprintf("    auto result = %s;\n", callExpr))
				if retIsPointer {
					result.WriteString("    return static_cast<uint64_t>(reinterpret_cast<uintptr_t>(result));\n")
				} else if retIsStruct {
					result.WriteString(fmt.Sprintf("    %s wrapper;\n", retType))
					result.WriteString("    wrapper.value = result;\n")
					result.WriteString("    return wrapper;\n")
				} else {
					result.WriteString("    return result;\n")
				}
			} else {
				result.WriteString(fmt.Sprintf("    %s;\n", callExpr))
			}
		}
		result.WriteString("}\n\n")
	}

	// Instance methods
	for _, class := range component.Classes {
		for _, method := range class.Methods {
			emitOne(method, class.ClassName, false)
		}
	}
	// Global methods
	for _, method := range component.Global.Methods {
		emitOne(method, "Wrapper", true)
	}
	return result.String()
}

// Call to generate static method wrappers
func GenerateStaticMethodWrappers(component ComponentDefinition) string {
	return generateMethodWrappers(component, false)
}

// Call to generate out param method wrappers
func GenerateOutParamMethodWrappers(component ComponentDefinition) string {
	return generateMethodWrappers(component, true)
}

// Actual binding block
func GenerateEmscriptenBindings(component ComponentDefinition) string {
	var result strings.Builder

	result.WriteString("// ================== Emscripten Bindings ==================\n")
	result.WriteString("EMSCRIPTEN_BINDINGS(" + component.NameSpace + ") {\n")

	for _, f := range component.Functions {
		if wasmFunctionTypeSupported(f) {
			result.WriteString("    // Copy bytes from and to an address that a callback received as an integer\n")
			result.WriteString("    function(\"ReadMemory\", &wasmReadMemory);\n")
			result.WriteString("    function(\"WriteMemory\", &wasmWriteMemory);\n\n")
			break
		}
	}

	if len(component.Enums) > 0 {
		result.WriteString("    // Enums\n")
		for _, e := range component.Enums {
			result.WriteString(fmt.Sprintf("    enum_<e%s>(\"e%s\")\n", e.Name, e.Name))
			for _, opt := range e.Options {
				result.WriteString(fmt.Sprintf("        .value(\"%s\", e%s::%s)\n", opt.Name, e.Name, opt.Name))
			}
			result.WriteString("    ;\n")
		}
		result.WriteString("\n")
	}

	if len(component.Structs) > 0 {
		result.WriteString("    // Structs as exposed JS classes\n")
		for _, s := range component.Structs {
			result.WriteString(fmt.Sprintf("    class_<s%sWrapper>(\"s%s\")\n", s.Name, s.Name))
			result.WriteString("        .constructor<>()\n")
			result.WriteString(fmt.Sprintf("        .class_function(\"fromStruct\", &s%sWrapper::fromStruct)\n", s.Name))

			for _, m := range s.Members {
				if m.Rows > 0 || m.Columns > 0 {
					if m.Rows > 0 && m.Columns > 0 {
						for i := 0; i < m.Columns; i++ {
							for j := 0; j < m.Rows; j++ {
								result.WriteString(fmt.Sprintf("        .function(\"get_%s_%d_%d\", &s%sWrapper::get_%s_%d_%d)\n", m.Name, i, j, s.Name, m.Name, i, j))
								result.WriteString(fmt.Sprintf("        .function(\"set_%s_%d_%d\", &s%sWrapper::set_%s_%d_%d)\n", m.Name, i, j, s.Name, m.Name, i, j))
							}
						}
					} else {
						size := m.Rows
						if m.Rows == 0 {
							size = m.Columns
						}
						for i := 0; i < size; i++ {
							result.WriteString(fmt.Sprintf("        .function(\"get_%s%d\", &s%sWrapper::get_%s%d)\n", m.Name, i, s.Name, m.Name, i))
							result.WriteString(fmt.Sprintf("        .function(\"set_%s%d\", &s%sWrapper::set_%s%d)\n", m.Name, i, s.Name, m.Name, i))
						}
					}
				} else {
					result.WriteString(fmt.Sprintf("        .function(\"get_%s\", &s%sWrapper::get_%s)\n", m.Name, s.Name, m.Name))
					result.WriteString(fmt.Sprintf("        .function(\"set_%s\", &s%sWrapper::set_%s)\n", m.Name, s.Name, m.Name))
				}
			}
			result.WriteString("    ;\n")
		}
		result.WriteString("\n")
	}

	result.WriteString("    // Binding Methods\n")
	for _, cls := range component.Classes {
		base := fmt.Sprintf("C%s", cls.ClassName)
		if cls.ParentClass != "" {
			result.WriteString(fmt.Sprintf("    class_<%s, base<C%s>>(\"%s\")\n", base, cls.ParentClass, base))
		} else {
			result.WriteString(fmt.Sprintf("    class_<%s>(\"%s\")\n", base, base))
		}
		result.WriteString(fmt.Sprintf("        .smart_ptr<std::shared_ptr<%s>>(\"shared_ptr<%s>\")\n", base, base))

		for _, method := range cls.Methods {
			if method.isExtraBaseClassmethod() {
				// _lockInstance/_unlockInstance are protected C++ implementation details
				continue
			}
			if !wasmMethodSupported(method, component) {
				result.WriteString(fmt.Sprintf("        // .function(\"%s\", &wrap_%s_%s) // Skipped: %s\n", method.MethodName, cls.ClassName, method.MethodName, wasmSkipReason(method)))
				continue
			}

			wrapperName := fmt.Sprintf("wrap_%s_%s", cls.ClassName, method.MethodName)
			if NeedsStaticWrapper(method, component) || NeedsOutParamWrapper(method, component) {
				result.WriteString(fmt.Sprintf("        .function(\"%s\", &%s)\n", method.MethodName, wrapperName))
			} else {
				result.WriteString(fmt.Sprintf("        .function(\"%s\", &C%s::%s)\n", method.MethodName, cls.ClassName, method.MethodName))
			}
		}
		if wasmClassHasCallbackOwner(cls.Methods, component) {
			result.WriteString(fmt.Sprintf("        .function(\"ClearCallbacks\", &wasmClearCallbacksOf<%s>)\n", base))
		}
		result.WriteString("    ;\n")
	}

	result.WriteString("    // CWrapper global bindings\n")
	result.WriteString("    class_<CWrapper>(\"CWrapper\")\n")
	result.WriteString("        .constructor<>()\n")
	for _, method := range component.Global.Methods {
		if shouldSkipMethod(method) {
			result.WriteString(fmt.Sprintf("        // .function(\"%s\", &CWrapper::%s) // Explicitly skipped (Returns a void pointer)\n", method.MethodName, method.MethodName))
			continue
		}

		if !wasmMethodSupported(method, component) {
			result.WriteString(fmt.Sprintf("        // .function(\"%s\", &wrap_Wrapper_%s) // Skipped: %s\n", method.MethodName, method.MethodName, wasmSkipReason(method)))
			continue
		}

		wrapperName := fmt.Sprintf("wrap_Wrapper_%s", method.MethodName)
		if NeedsStaticWrapper(method, component) || NeedsOutParamWrapper(method, component) {
			result.WriteString(fmt.Sprintf("        .function(\"%s\", &%s)\n", method.MethodName, wrapperName))
		} else {
			result.WriteString(fmt.Sprintf("        .function(\"%s\", &CWrapper::%s)\n", method.MethodName, method.MethodName))
		}
	}
	if wasmClassHasCallbackOwner(component.Global.Methods, component) {
		result.WriteString("        .function(\"ClearCallbacks\", &wasmClearCallbacksOfGlobal<CWrapper>)\n")
	}
	result.WriteString("    ;\n")

	result.WriteString("}\n")
	return result.String()
}

// In line with other bindings, generate a simple enough example
func BuildWASMExampleMJS(componentdefinition ComponentDefinition, w LanguageWriter, outputFolder string) error {
	NameSpace := componentdefinition.NameSpace
	BaseName := componentdefinition.BaseName

	versionFunc := componentdefinition.Global.VersionMethod
	if versionFunc == "" {
		versionFunc = "GetVersion"
	}

	wasmJS := fmt.Sprintf("%sBinding.js", BaseName)

	w.Writeln("// Autogenerated minimal ES module example for %s WASM", NameSpace)
	w.Writeln("// Run with: node example.mjs")
	w.Writeln("")
	w.Writeln("import initModule from './%s';", wasmJS)
	w.Writeln("")
	w.Writeln("console.log('Running %s WASM Example...');", NameSpace)
	w.Writeln("")
	w.Writeln("const mod = await initModule(); // MODULARIZE + EXPORT_ES6 default export")
	w.Writeln("console.log('✅ %s WASM module initialized');", NameSpace)
	w.Writeln("")
	w.Writeln("const wrapper = new mod.CWrapper();")
	// the version method returns its out parameters as an object keyed by their names, which the IDL does not fix
	versionNames := []string{"Major", "Minor", "Micro"}
	for _, method := range componentdefinition.Global.Methods {
		if method.MethodName == versionFunc {
			names := []string{}
			for _, param := range method.Params {
				if param.ParamPass == "out" {
					names = append(names, param.ParamName)
				}
			}
			if len(names) == 3 {
				versionNames = names
			}
		}
	}
	w.Writeln("const { %s, %s, %s } = wrapper.%s();", versionNames[0], versionNames[1], versionNames[2], versionFunc)
	w.Writeln("console.log('%s version: ' + %s + '.' + %s + '.' + %s);", NameSpace, versionNames[0], versionNames[1], versionNames[2])
	w.Writeln("")
	w.Writeln("")
	w.Writeln("// 64 bit integers and pointers are exchanged as BigInt (for example 42n).")
	w.Writeln("// Objects returned by the library are handles to C++ objects: call .delete() when you are done with them.")
	w.Writeln("// C++ exceptions surface as JavaScript errors, the library's error message is in e.message.")

	// Demonstrate object creation, error handling and cleanup with the first factory method of the library
	for _, method := range componentdefinition.Global.Methods {
		if len(method.Params) == 1 && method.Params[0].ParamPass == "return" && method.Params[0].ParamType == "class" {
			w.Writeln("")
			w.Writeln("let instance = null;")
			w.Writeln("try {")
			w.Writeln("\tinstance = wrapper.%s();", method.MethodName)
			w.Writeln("\tconsole.log('Created an instance with %s');", method.MethodName)
			w.Writeln("\t// call methods of the instance here")
			w.Writeln("} catch (e) {")
			w.Writeln("\tconsole.error('%s failed: ' + e.message);", method.MethodName)
			w.Writeln("} finally {")
			w.Writeln("\tif (instance) instance.delete();")
			w.Writeln("}")
			break
		}
	}
	w.Writeln("")
	w.Writeln("wrapper.delete();")
	return nil
}

// Python script that builds the component and its WASM binding with Emscripten and runs the examples
const wasmBuildScript = `#!/usr/bin/env python3
# Autogenerated by the Automatic Component Toolkit.
#
# Builds the component implementation together with the generated WASM binding
# using Emscripten (em++ must be on the PATH), then runs every .mjs file in this
# folder with node.
#
#   python3 buildExample.py [--env web,worker,node] [--opt=-O3] [--no-run]
#
# Required flags for the generated binding: --bind (embind),
# -sEXCEPTION_CATCHING_ALLOWED=['*'] (errors are thrown as C++ exceptions) and
# -sMODULARIZE/-sEXPORT_ES6 (the examples import the module as an ES module).
# 64 bit integers and pointers are exposed as BigInt, which needs no extra flag.
import sys
import subprocess
from pathlib import Path
import uuid
import shutil
import argparse

def find_prog(name):
    from shutil import which
    p = which(name)
    if not p:
        sys.exit(f"error: could not find '{name}' on PATH.")
    return p

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--env", default="web,worker,node", help="Emscripten ENVIRONMENT (default runs in browsers, workers and node)")
    parser.add_argument("--opt", default="-O3", help="optimisation flag")
    parser.add_argument("--no-run", action="store_true", help="only build, do not run the .mjs files")
    args = parser.parse_args()

    script_dir = Path(__file__).parent.resolve()          # .../Examples/WASM
    component_root = script_dir.parent.parent             # .../*_component
    if not component_root.name.endswith("_component"):
        sys.exit("fatal: expected *_component/Examples/WASM layout")

    impl_dir = component_root / "Implementations" / "Cpp"
    interfaces_dir = impl_dir / "Interfaces"
    stub_dir = impl_dir / "Stub"
    bindings_wasm_dir = component_root / "Bindings" / "WASM"
    bindings_include_dir = component_root / "Bindings"   # for "Cpp/<Base>_implicit.hpp"

    # find exactly one *_bindings.cpp
    bindings_cpp_list = list(bindings_wasm_dir.glob("*_bindings.cpp"))
    if len(bindings_cpp_list) != 1:
        sys.exit("fatal: expected exactly one *_bindings.cpp in Bindings/WASM/")
    bindings_cpp = bindings_cpp_list[0]

    # derive output name: rtti_bindings.cpp -> rttiBinding.js/.wasm
    wasm_base = bindings_cpp.stem.replace("_bindings", "") + "Binding"

    # every generated interface source (exception, wrapper and, if the component has a journal method, journal)
    iface_src = sorted(interfaces_dir.glob("*.cpp"))
    stub_srcs = sorted(stub_dir.glob("*.cpp"))

    # sanity
    for p in iface_src + [*stub_srcs, bindings_cpp]:
        if not p.exists():
            sys.exit(f"fatal: missing source: {p}")

    emxx = find_prog("em++")   # before the temporary directory exists, so a missing toolchain leaves nothing behind

    # temp build dir
    build_dir = script_dir / f"build_{uuid.uuid4().hex[:12]}"
    build_dir.mkdir(parents=True, exist_ok=True)

    target_js = build_dir / f"{wasm_base}.js"
    out_js = script_dir / f"{wasm_base}.js"
    out_wasm = script_dir / f"{wasm_base}.wasm"

    compile_flags = [
        "-std=c++17",
        args.opt,
        "-I", str(stub_dir),
        "-I", str(interfaces_dir),
        "-I", str(bindings_include_dir),   # resolves #include "Cpp/<Base>_implicit.hpp"
    ]

    link_flags = [
        "-sWASM=1",
        "-sMODULARIZE=1",
        "-sEXPORT_ES6=1",
        "-sUSE_ES6_IMPORT_META=1",
        f"-sENVIRONMENT={args.env}",
        "-sALLOW_MEMORY_GROWTH=1",
        "--bind",
        "-sEXCEPTION_CATCHING_ALLOWED=['*']",
        "-sASSERTIONS=1",
        "--no-entry",
        "--emit-tsd", str(build_dir / f"{wasm_base}.d.ts"),
    ]

    cmd = [str(emxx)] + compile_flags + ["-o", str(target_js)]
    cmd += [str(p) for p in stub_srcs + iface_src + [bindings_cpp]]
    cmd += link_flags

    print("Running:\n ", " \\\n    ".join(cmd))
    try:
        subprocess.check_call(cmd, cwd=script_dir)
    except subprocess.CalledProcessError as e:
        print(f"\nBuild failed ({e.returncode}). Keeping {build_dir} for inspection.", file=sys.stderr)
        sys.exit(1)

    # copy artifacts next to example and clean temp
    built_js = target_js
    built_wasm = target_js.with_suffix(".wasm")
    if not built_js.exists() or not built_wasm.exists():
        print(f"\nBuild did not produce expected outputs:\n  {built_js}\n  {built_wasm}", file=sys.stderr)
        sys.exit(1)

    shutil.copy2(built_js, out_js)
    shutil.copy2(built_wasm, out_wasm)
    built_dts = build_dir / f"{wasm_base}.d.ts"
    if built_dts.exists():
        shutil.copy2(built_dts, script_dir / built_dts.name)   # TypeScript declarations

    try:
        shutil.rmtree(build_dir)
    except Exception:
        pass

    print(f"\n✓ Built {out_js.name} and {out_wasm.name} into {script_dir}")

    if args.no_run:
        return

    # Run all .mjs examples in this folder
    node = find_prog("node")
    mjs_files = sorted(script_dir.glob("*.mjs"))
    if not mjs_files:
        print("No .mjs files found to run.")
        return

    print("\nRunning .mjs examples:")
    for mjs in mjs_files:
        print(f"  node {mjs.name}")
        try:
            # inherit stdio so you see example output live
            subprocess.check_call([node, str(mjs)], cwd=script_dir)
        except subprocess.CalledProcessError as e:
            print(f"\nExample failed: {mjs.name} (exit {e.returncode})", file=sys.stderr)
            sys.exit(e.returncode)

    print("\n✓ All .mjs examples ran successfully.")

if __name__ == "__main__":
    main()`

// Write buildExample.py next to the generated example
func BuildWASMBuildScript(outputFolder string) error {
	scriptName := path.Join(outputFolder, "buildExample.py")
	log.Printf("Creating %q", scriptName)
	return os.WriteFile(scriptName, []byte(wasmBuildScript), 0755)
}

// Assembly the binding to a single Cpp
func BuildWASMBinding(componentdefinition ComponentDefinition, outputFolder string, outputFolderExample string, indentString string) error {
	// Step 1: Generate the header block
	header := GenerateCppHeader(componentdefinition)

	// Step 2: Generate the struct wrapper section
	structWrappers := GenerateArrayHelpers() + GenerateStructWrappers(componentdefinition) + GenerateStructArrayHelpers(componentdefinition) + GenerateCallbackHelpers(componentdefinition)

	// Step 3: Static Method Wrappers (without out-params)
	staticWrappers := GenerateStaticMethodWrappers(componentdefinition)

	// Step 4: Static Method Wrappers for out-params
	outParamWrappers := GenerateOutParamMethodWrappers(componentdefinition)

	// Step 5: Generate the Emscripten bindings block (currently commented out)
	bindingsBlock := GenerateEmscriptenBindings(componentdefinition)

	// Determine the output filename based on the library's base name
	outputFileName := filepath.Join(outputFolder, fmt.Sprintf("%s_bindings.cpp", componentdefinition.BaseName))

	// Create the file
	file, err := os.Create(outputFileName)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", outputFileName, err)
	}
	defer file.Close()

	// Write license header
	writeLicenseHeaderEx(file, componentdefinition, "C++ Emscripten wrapper for WebAssembly", true, "/*", "*/")

	// Write the header
	if _, err := file.WriteString(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write the struct wrappers
	if _, err := file.WriteString(structWrappers); err != nil {
		return fmt.Errorf("failed to write struct wrappers: %w", err)
	}

	// Write the static wrappers (normal)
	if _, err := file.WriteString(staticWrappers); err != nil {
		return fmt.Errorf("failed to write static wrappers: %w", err)
	}

	// Write the static wrappers (out-param methods)
	if _, err := file.WriteString(outParamWrappers); err != nil {
		return fmt.Errorf("failed to write out-param static wrappers: %w", err)
	}

	// Write the Emscripten bindings block
	if _, err := file.WriteString(bindingsBlock); err != nil {
		return fmt.Errorf("failed to write Emscripten bindings block: %w", err)
	}

	// Done
	fmt.Printf("Successfully generated WASM bindings with name : %s\n", outputFileName)

	// Now examples
	if len(outputFolderExample) > 0 {
		exampleMJS := path.Join(outputFolderExample, componentdefinition.NameSpace+"_Example.mjs")
		log.Printf("Creating %q", exampleMJS)

		exFile, err := CreateLanguageFile(exampleMJS, indentString)
		if err != nil {
			return err
		}
		exFile.WriteJavaScriptLicenseHeader(
			componentdefinition,
			fmt.Sprintf("This is an autogenerated Node.js application that demonstrates the\n usage of the WebAssembly bindings of %s", componentdefinition.LibraryName),
			true,
		)

		if err := BuildWASMExampleMJS(componentdefinition, exFile, outputFolderExample); err != nil {
			return err
		}

		if err := BuildWASMBuildScript(outputFolderExample); err != nil {
			return err
		}
	}

	return nil
}
