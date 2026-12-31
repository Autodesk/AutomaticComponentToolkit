package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNodeMethodImplementation(t *testing.T) {
	callback := func(name string, functionType string) ComponentDefinitionParam {
		return ComponentDefinitionParam{ParamName: name, ParamType: "functiontype", ParamClass: functionType, ParamPass: "in"}
	}
	userData := ComponentDefinitionParam{ParamName: "UserData", ParamType: "pointer", ParamPass: "in"}
	component := ComponentDefinition{
		NameSpace: "Lib",
		Global:    ComponentDefinitionGlobal{BaseClassName: "Base", InjectionMethod: "InjectComponent"},
		Functions: []ComponentDefinitionFunctionType{
			{FunctionName: "DataCallback", Params: []ComponentDefinitionParam{userData}},
			{FunctionName: "PlainCallback", Params: []ComponentDefinitionParam{{ParamName: "Value", ParamType: "uint32", ParamPass: "in"}}},
			{FunctionName: "ForeignCallback", Params: []ComponentDefinitionParam{{ParamName: "Value", ParamType: "struct", ParamClass: "Other:Point", ParamPass: "in"}}},
		},
		ImportedComponentDefinitions: map[string]ComponentDefinition{
			"Other": {NameSpace: "Other", Global: ComponentDefinitionGlobal{SymbolLookupMethod: "GetSymbols"}},
		},
	}
	tests := []struct {
		name       string
		params     []ComponentDefinitionParam
		expected   []string
		unexpected []string
	}{
		{"callback with user data", []ComponentDefinitionParam{callback("Callback", "DataCallback"), userData, {ParamName: "Count", ParamType: "uint32", ParamPass: "in"}},
			[]string{"callbacks.Add(\"DataCallback\", args[0], true) ? NodeCallback_DataCallback : nullptr", "callbacks.GetUserData()", "args[1]->IsUint32()", "callbacks.Keep();"}, []string{"args[2]"}},
		{"callback without user data", []ComponentDefinitionParam{callback("Callback", "PlainCallback"), userData},
			[]string{"callbacks.Add(\"PlainCallback\", args[0], false)", "ReadUInt64(isolate, args[1]"}, []string{"callbacks.GetUserData()"}},
		{"unsupported callback", []ComponentDefinitionParam{callback("Callback", "ForeignCallback")},
			[]string{"is not supported by the Node.js binding", "(instanceHandle, nullptr)"}, []string{"NodeCallback_"}},
		{"two callbacks of one type", []ComponentDefinitionParam{callback("First", "PlainCallback"), callback("Second", "PlainCallback")},
			[]string{"(instanceHandle, nullptr, nullptr)"}, []string{"NodeCallback_"}},
		{"optional class", []ComponentDefinitionParam{{ParamName: "Item", ParamType: "optionalclass", ParamClass: "Base", ParamPass: "in"}, {ParamName: "Result", ParamType: "optionalclass", ParamClass: "Base", ParamPass: "return"}},
			[]string{"ReadInstance(isolate, args[0], true, false,", "CLibBaseClass::NewDerivedInstance(wrapperTable, hReturnResult, CLibBase::NewInstance)"}, []string{"did not return an object"}},
		{"imported class", []ComponentDefinitionParam{{ParamName: "Item", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "in"}, {ParamName: "Result", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "return"}},
			[]string{"ReadInstance(isolate, args[0], false, true,", "NewImportedInstance(isolate, wrapperTable, \"Other\", hReturnResult)", "did not return an object"}, []string{"Other:Thing"}},
		{"imported struct", []ComponentDefinitionParam{{ParamName: "Item", ParamType: "struct", ParamClass: "Other:Point", ParamPass: "in"}},
			[]string{"uses a struct of an imported component"}, []string{"Other:Point"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var buffer bytes.Buffer
			w := LanguageWriter{Writer: &buffer, IndentString: "  "}
			if err := writeNodeMethodImplementation(component, ComponentDefinitionMethod{MethodName: "Run", Params: test.params}, w, "Lib", "Base", false); err != nil {
				t.Fatal(err)
			}
			generated := buffer.String()
			for _, expected := range test.expected {
				if !strings.Contains(generated, expected) {
					t.Errorf("%q is missing in:\n%s", expected, generated)
				}
			}
			for _, unexpected := range test.unexpected {
				if strings.Contains(generated, unexpected) {
					t.Errorf("%q must not be in:\n%s", unexpected, generated)
				}
			}
		})
	}
}

func TestNodeFunctionTypes(t *testing.T) {
	param := func(paramType string, class string, pass string) []ComponentDefinitionParam {
		return []ComponentDefinitionParam{{ParamName: "Value", ParamType: paramType, ParamClass: class, ParamPass: pass}}
	}
	tests := []struct {
		params    []ComponentDefinitionParam
		supported bool
		signature string
	}{
		{param("string", "", "in"), true, "(const char * pValue)"},
		{param("string", "", "out"), true, "(Lib_uint32 nValueSize, Lib_uint32 * pValueNeeded, char * pValue)"},
		{param("basicarray", "uint8", "in"), true, "(Lib_uint64 nValueCount, const Lib_uint8 * pValue)"},
		{param("structarray", "Point", "return"), true, "(Lib_uint64 nValueSize, Lib_uint64 * pValueNeeded, sLibPoint * pValue)"},
		{param("enum", "Color", "return"), true, "(eLibColor * pValue)"},
		{param("class", "Other:Thing", "in"), true, "(LibHandle pValue)"},
		{param("class", "Thing", "return"), false, ""},
		{param("struct", "Other:Point", "in"), false, ""},
	}
	for _, test := range tests {
		functionType := ComponentDefinitionFunctionType{FunctionName: "Callback", Params: test.params}
		if supported := isNodeFunctionTypeSupported(functionType); supported != test.supported {
			t.Errorf("isNodeFunctionTypeSupported(%v) = %t", test.params, supported)
		}
		if !test.supported {
			continue
		}
		var buffer bytes.Buffer
		if err := writeNodeCallback(functionType, LanguageWriter{Writer: &buffer, IndentString: "  "}, "Lib"); err != nil {
			t.Fatal(err)
		}
		if expected := "static void NodeCallback_Callback" + test.signature + "\n"; !strings.Contains(buffer.String(), expected) {
			t.Errorf("%q is missing in:\n%s", expected, buffer.String())
		}
	}
}
