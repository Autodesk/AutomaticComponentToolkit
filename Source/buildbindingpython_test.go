package main

import (
	"bytes"
	"strings"
	"testing"
)

func generatePython(t *testing.T, component ComponentDefinition) string {
	var buffer bytes.Buffer
	w := LanguageWriter{Writer: &buffer, IndentString: "    "}
	if err := buildDynamicPythonImplementation(component, w); err != nil {
		t.Fatal(err)
	}
	return buffer.String()
}

func TestPythonCallbacksAndArrays(t *testing.T) {
	component := ComponentDefinition{
		NameSpace: "Lib",
		BaseName:  "lib",
		Version:   "1.0.0",
		Enums: []ComponentDefinitionEnum{
			{Name: "Phase", Options: []ComponentDefinitionEnumOption{{Name: "Started", Value: 0}}},
		},
		Functions: []ComponentDefinitionFunctionType{
			{FunctionName: "ProgressCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Phase", ParamType: "enum", ParamClass: "Phase", ParamPass: "in"},
				{ParamName: "Next", ParamType: "enum", ParamClass: "Phase", ParamPass: "return"},
			}},
			{FunctionName: "BufferCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Input", ParamType: "basicarray", ParamClass: "uint8", ParamPass: "in"},
				{ParamName: "Output", ParamType: "basicarray", ParamClass: "uint8", ParamPass: "out"},
			}},
			{FunctionName: "TextCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Text", ParamType: "string", ParamPass: "in"},
				{ParamName: "Answer", ParamType: "string", ParamPass: "out"},
			}},
		},
		Global: ComponentDefinitionGlobal{
			BaseClassName:     "Base",
			AcquireMethod:     "Acquire",
			ReleaseMethod:     "Release",
			VersionMethod:     "GetVersion",
			ErrorMethod:       "GetLastError",
			ClassTypeIdMethod: "ClassTypeId",
			Methods: []ComponentDefinitionMethod{
				{MethodName: "Convert", Params: []ComponentDefinitionParam{
					{ParamName: "Callback", ParamType: "functiontype", ParamClass: "BufferCallback", ParamPass: "in"},
					{ParamName: "Values", ParamType: "basicarray", ParamClass: "uint8", ParamPass: "out"},
					{ParamName: "Result", ParamType: "basicarray", ParamClass: "uint8", ParamPass: "return"},
				}},
			},
		},
	}
	generated := generatePython(t, component)
	for _, expected := range []string{
		"ProgressCallback = ctypes.CFUNCTYPE(ctypes.c_void_p, ctypes.c_int32, ctypes.POINTER(ctypes.c_int32))\n",
		"BufferCallback = ctypes.CFUNCTYPE(ctypes.c_void_p, ctypes.c_uint64, ctypes.POINTER(ctypes.c_uint8), ctypes.c_uint64, ctypes.POINTER(ctypes.c_uint64), ctypes.POINTER(ctypes.c_uint8))\n",
		"TextCallback = ctypes.CFUNCTYPE(ctypes.c_void_p, ctypes.c_char_p, ctypes.c_uint64, ctypes.POINTER(ctypes.c_uint64), ctypes.POINTER(ctypes.c_char))\n",
		"if CallbackFunc is None:\n",
		"CallbackFunc = BufferCallback()\n",
		"pValuesBuffer = (ctypes.c_uint8*len(Values))(*Values) if Values else None\n",
		"pResultBuffer = None\n",
	} {
		if !strings.Contains(generated, expected) {
			t.Errorf("%q is missing in:\n%s", expected, generated)
		}
	}
}
