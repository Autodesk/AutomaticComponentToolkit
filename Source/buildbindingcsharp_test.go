package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCSharpBinding(t *testing.T) {
	component := ComponentDefinition{
		NameSpace: "Lib",
		BaseName:  "lib",
		Structs: []ComponentDefinitionStruct{{Name: "Flags", Members: []ComponentDefinitionMember{
			{Name: "Single", Type: "bool"},
			{Name: "Row", Type: "bool", Rows: 2},
			{Name: "Grid", Type: "bool", Rows: 2, Columns: 3},
		}}},
		Functions: []ComponentDefinitionFunctionType{
			{FunctionName: "ProgressCallback", FunctionDescription: "Reports a value < 1", Params: []ComponentDefinitionParam{
				{ParamName: "Progress", ParamType: "double", ParamPass: "in"},
				{ParamName: "Abort", ParamType: "bool", ParamPass: "return"},
			}},
			{FunctionName: "ForeignCallback", Params: []ComponentDefinitionParam{{ParamName: "Instance", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "in"}}},
		},
		Classes: []ComponentDefinitionClass{{ClassName: "Base", Methods: []ComponentDefinitionMethod{
			{MethodName: "ClassTypeId", Params: []ComponentDefinitionParam{{ParamName: "ClassTypeId", ParamType: "uint64", ParamPass: "return"}}},
			{MethodName: "SetProgress", Params: []ComponentDefinitionParam{{ParamName: "Callback", ParamType: "functiontype", ParamClass: "ProgressCallback", ParamPass: "in"}}},
			{MethodName: "SetForeign", Params: []ComponentDefinitionParam{{ParamName: "Callback", ParamType: "functiontype", ParamClass: "ForeignCallback", ParamPass: "in"}}},
			{MethodName: "Exchange", Params: []ComponentDefinitionParam{
				{ParamName: "Item", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "in"},
				{ParamName: "Result", ParamType: "class", ParamClass: "Other:Thing", ParamPass: "return"},
			}},
		}}},
		Global: ComponentDefinitionGlobal{
			BaseClassName:     "Base",
			AcquireMethod:     "Acquire",
			ReleaseMethod:     "Release",
			ClassTypeIdMethod: "ClassTypeId",
			InjectionMethod:   "Inject",
			Methods: []ComponentDefinitionMethod{{MethodName: "Inject", Params: []ComponentDefinitionParam{
				{ParamName: "NameSpace", ParamType: "string", ParamPass: "in"},
				{ParamName: "SymbolAddressMethod", ParamType: "pointer", ParamPass: "in"},
			}}},
		},
	}
	var buffer bytes.Buffer
	w := LanguageWriter{Writer: &buffer, IndentString: "  "}
	if err := buildBindingCSharpImplementation(component, w, "Lib", "lib"); err != nil {
		t.Fatal(err)
	}
	generated := buffer.String()
	for _, expected := range []string{
		"Flags.Single = intFlags.Single != 0;",
		"Flags.Row[rowIndex] = intFlags.Row[rowIndex] != 0;",
		"Flags.Grid[colIndex][rowIndex] = intFlags.Grid[colIndex * 2 + rowIndex] != 0;",
		"intFlags.Single = (Byte) (Flags.Single ? 1 : 0);",
		"intFlags.Row[rowIndex] = (Byte) (Flags.Row[rowIndex] ? 1 : 0);",
		"intFlags.Grid[colIndex * 2 + rowIndex] = (Byte) (Flags.Grid[colIndex][rowIndex] ? 1 : 0);",
		"/// Reports a value &lt; 1\n",
		"public delegate bool ProgressCallback (Double AProgress);",
		"public void SetProgress (IntPtr ACallback)",
		"public void SetProgress (ProgressCallback ACallback)",
		"public void SetForeign (IntPtr ACallback)",
		"public global::Other.CThing Exchange (global::Other.CThing AItem)",
		"return global::Other.Internal.OtherWrapper.PolymorphicFactory<global::Other.CThing>(newResult);",
		"Internal.LibWrapper.Inject (byteNameSpace, ASymbolAddressMethod)",
	} {
		if !strings.Contains(generated, expected) {
			t.Errorf("%q is missing in:\n%s", expected, generated)
		}
	}
	for _, unexpected := range []string{"ForeignCallback", "not supported"} {
		if strings.Contains(generated, unexpected) {
			t.Errorf("%q must not be in:\n%s", unexpected, generated)
		}
	}
}
