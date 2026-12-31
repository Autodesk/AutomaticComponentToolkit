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
			[]string{"extern void progressCallback(Lib_double, eLibPhase, bool *, eLibPhase *);"}, []string{"textCallback"}},
		{"trampolines", func(w LanguageWriter) error { return buildGoFuncs(component, w) },
			[]string{
				"type ProgressCallbackFunc = func(progress float64, phase Phase, abort *bool, next *Phase)",
				"func progressCallback(progress C.Lib_double, phase C.eLibPhase, abort *C.bool, next *C.eLibPhase) {",
				"type TextCallbackFunc = func(text string)",
			}, []string{"//export textCallback"}},
		{"supported callback parameter", func(w LanguageWriter) error {
			return writeGoMethod(component, setCallback("ProgressCallback"), w, "Lib", "lib", "Wrapper", true)
		}, []string{"registerProgressCallbackFunc(callback)", "wrapper.LibraryHandle, _callbackPtr)", "_callbackRestore()"}, []string{"&callback"}},
		{"unsupported callback parameter", func(w LanguageWriter) error {
			return writeGoMethod(component, setCallback("TextCallback"), w, "Lib", "lib", "Wrapper", true)
		}, []string{"return makeError(LIB_ERROR_NOTIMPLEMENTED)", "wrapper.LibraryHandle, nil)"}, []string{"&callback"}},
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
