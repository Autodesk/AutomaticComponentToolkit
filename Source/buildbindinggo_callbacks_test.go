package main

import (
	"bytes"
	"strings"
	"testing"
)

func generateGo(t *testing.T, generate func(w LanguageWriter) error) string {
	var buffer bytes.Buffer
	w := LanguageWriter{Writer: &buffer, IndentString: "\t"}
	if err := generate(w); err != nil {
		t.Fatal(err)
	}
	return buffer.String()
}

func TestGoCallbacks(t *testing.T) {
	component := ComponentDefinition{
		NameSpace: "Lib",
		Functions: []ComponentDefinitionFunctionType{
			{FunctionName: "ProgressCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Progress", ParamType: "double", ParamPass: "in"},
				{ParamName: "Phase", ParamType: "enum", ParamClass: "Phase", ParamPass: "in"},
				{ParamName: "Abort", ParamType: "bool", ParamPass: "out"},
				{ParamName: "Next", ParamType: "enum", ParamClass: "Phase", ParamPass: "return"},
			}},
			{FunctionName: "TextCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Text", ParamType: "string", ParamPass: "in"},
				{ParamName: "Bytes", ParamType: "basicarray", ParamClass: "uint8", ParamPass: "out"},
				{ParamName: "UserData", ParamType: "pointer", ParamPass: "in"},
			}},
			{FunctionName: "ImportedCallback", Params: []ComponentDefinitionParam{
				{ParamName: "Instance", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "in"},
			}},
		},
	}
	setCallback := func(functionType string) ComponentDefinitionMethod {
		return ComponentDefinitionMethod{MethodName: "SetCallback", Params: []ComponentDefinitionParam{
			{ParamName: "Callback", ParamType: "functiontype", ParamClass: functionType, ParamPass: "in"},
		}}
	}

	tests := []struct {
		name       string
		generate   func(w LanguageWriter) error
		expected   []string
		unexpected []string
	}{
		{"forward declarations", func(w LanguageWriter) error { return buildCFuncsForward(component, w) },
			[]string{"extern void progressCallback(Lib_double, eLibPhase, bool *, eLibPhase *);",
				"extern void textCallback(char *, Lib_uint64, Lib_uint64 *, Lib_uint8 *, uintptr_t);"}, []string{"importedCallback"}},
		{"trampolines", func(w LanguageWriter) error { return buildGoFuncs(component, w) },
			[]string{
				"type ProgressCallbackFunc = func(progress float64, phase Phase, abort *bool, next *Phase)",
				"func progressCallback(progress C.Lib_double, phase C.eLibPhase, abort *C.bool, next *C.eLibPhase) {",
				"type TextCallbackFunc = func(text string, bytes *[]uint8, userData uintptr)",
				"_context := findCallbackContext(_userData)",
			}, []string{"//export importedCallback"}},
		{"supported callback parameter", func(w LanguageWriter) error {
			return writeGoMethod(component, setCallback("ProgressCallback"), w, "Lib", "lib", "Wrapper", true)
		}, []string{"_context.progressCallbackFunc = callback", "setProgressCallbackSlot(_context)", "wrapper.LibraryHandle, _callbackPtr)", "_callbackRestore()"}, []string{"(&callback)"}},
		{"callback parameter with user data", func(w LanguageWriter) error {
			method := setCallback("TextCallback")
			method.Params = append(method.Params, ComponentDefinitionParam{ParamName: "UserData", ParamType: "pointer", ParamPass: "in"})
			return writeGoMethod(component, method, w, "Lib", "lib", "Wrapper", true)
		}, []string{"userData = _context.register(userData)", "_context.remove()"}, []string{"Slot"}},
		{"unsupported callback parameter", func(w LanguageWriter) error {
			return writeGoMethod(component, setCallback("ImportedCallback"), w, "Lib", "lib", "Wrapper", true)
		}, []string{"return makeError(LIB_ERROR_NOTIMPLEMENTED)", "wrapper.LibraryHandle, nil)"}, []string{"(&callback)"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code := generateGo(t, test.generate)
			for _, expected := range test.expected {
				if !strings.Contains(code, expected) {
					t.Errorf("%q is missing in:\n%s", expected, code)
				}
			}
			for _, unexpected := range test.unexpected {
				if strings.Contains(code, unexpected) {
					t.Errorf("%q must not be in:\n%s", unexpected, code)
				}
			}
		})
	}
}

func TestGoStructConversion(t *testing.T) {
	member := func(memberType string, rows int) ComponentDefinitionMember {
		return ComponentDefinitionMember{Name: "Member", Type: memberType, Rows: rows}
	}
	tests := []struct {
		name     string
		members  []ComponentDefinitionMember
		expected bool
	}{
		{"homogeneous", []ComponentDefinitionMember{member("single", 3)}, false},
		{"aligned members", []ComponentDefinitionMember{member("double", 0), member("uint32", 2)}, false},
		{"padding between members", []ComponentDefinitionMember{member("uint32", 0), member("double", 0)}, true},
		{"padding at the end", []ComponentDefinitionMember{member("uint64", 0), member("uint32", 0)}, true},
		{"enum", []ComponentDefinitionMember{member("enum", 0)}, true},
		{"pointers", []ComponentDefinitionMember{member("pointer", 0), member("pointer", 0)}, false},
		{"pointer and integer", []ComponentDefinitionMember{member("pointer", 0), member("uint64", 0)}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := needsGoStructConversion(ComponentDefinitionStruct{Name: "Struct", Members: test.members}); actual != test.expected {
				t.Errorf("got %v, expected %v", actual, test.expected)
			}
		})
	}
}
