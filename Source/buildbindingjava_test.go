package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestJavaTypedCallbacks(t *testing.T) {
	param := func(name string, paramType string, class string, pass string) ComponentDefinitionParam {
		return ComponentDefinitionParam{ParamName: name, ParamType: paramType, ParamClass: class, ParamPass: pass}
	}
	component := ComponentDefinition{
		NameSpace: "Lib",
		Global:    ComponentDefinitionGlobal{BaseClassName: "Base", AcquireMethod: "Acquire"},
		Functions: []ComponentDefinitionFunctionType{
			{FunctionName: "ProgressCallback", Params: []ComponentDefinitionParam{param("Progress", "double", "", "in"), param("Abort", "bool", "", "return")}},
			{FunctionName: "ShareCallback", Params: []ComponentDefinitionParam{
				param("Item", "class", "Base", "in"), param("Codes", "basicarray", "uint16", "out"), param("Text", "string", "", "out")}},
			{FunctionName: "ForeignCallback", Params: []ComponentDefinitionParam{param("Item", "class", "Other:Thing", "in")}},
		},
	}
	var buffer bytes.Buffer
	if err := writeJavaTypedCallbacks(component, LanguageWriter{Writer: &buffer, IndentString: "  "}); err != nil {
		t.Fatal(err)
	}
	generated := buffer.String()
	for _, expected := range []string{
		"boolean call(double progress) throws LibException;",
		"public ProgressCallback createProgressCallback(ProgressCallbackFunction typedFunction) {",
		"abort.setByte(0, (byte) (valueAbort ? 1 : 0));",
		"public char[] Codes;",
		"ShareCallbackResult call(Base item) throws LibException;",
		"lib_acquire.invokeInt(new java.lang.Object[]{item})",
		"codesBuffer.setShort((long) i * 2, (short) valueCodes[i]);",
		"writeCallbackString(valueText, textBufferSize, textNeededBuffer, textBuffer);",
	} {
		if !strings.Contains(generated, expected) {
			t.Errorf("%q is missing in:\n%s", expected, generated)
		}
	}
	if strings.Contains(generated, "ForeignCallback") {
		t.Errorf("ForeignCallback must not be in:\n%s", generated)
	}
}

func TestJavaMemoryAccess(t *testing.T) {
	for _, test := range []struct{ paramType, read, write string }{
		{"uint16", "(char) p.getShort(4)", "p.setShort(4, (short) v)"},
		{"bool", "p.getByte(4) != 0", "p.setByte(4, (byte) (v ? 1 : 0))"},
		{"enum", "p.getInt(4)", "p.setInt(4, v)"},
		{"pointer", "p.getPointer(4)", "p.setPointer(4, v)"},
	} {
		if read := getJavaMemoryRead(test.paramType, "p", "4"); read != test.read {
			t.Errorf("read of %s is %q", test.paramType, read)
		}
		if write := getJavaMemoryWrite(test.paramType, "p", "4", "v"); write != test.write {
			t.Errorf("write of %s is %q", test.paramType, write)
		}
	}
}
