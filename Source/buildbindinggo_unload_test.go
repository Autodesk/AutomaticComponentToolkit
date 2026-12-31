package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestGoUnloadLibrary(t *testing.T) {
	component := ComponentDefinition{NameSpace: "Lib", BaseName: "lib", Version: "1.0.0"}
	var buffer bytes.Buffer
	if err := writeGoCDefinitions(component, LanguageWriter{Writer: &buffer, IndentString: "\t"}); err != nil {
		t.Fatal(err)
	}
	code := buffer.String()
	unload := code[strings.Index(code, "void unloadLibLibrary"):]
	if !strings.Contains(unload, "pWrapperTable = (sLibDynamicWrapperTable *) nLibraryHandle;") {
		t.Errorf("unloadLibLibrary does not use its handle:\n%s", unload)
	}
	if strings.Contains(unload, "malloc") {
		t.Errorf("unloadLibLibrary allocates a new wrapper table:\n%s", unload)
	}
}

func TestGoWrapperUnloadMethod(t *testing.T) {
	const unloadMethod = "func (wrapper *Wrapper) Unload() {"
	tests := []struct {
		name     string
		methods  []ComponentDefinitionMethod
		expected bool
	}{
		{"regular component", nil, true},
		{"component with its own Unload method", []ComponentDefinitionMethod{{MethodName: "Unload"}}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			component := ComponentDefinition{NameSpace: "Lib", BaseName: "lib", Version: "1.0.0"}
			component.Global.BaseClassName = "Base"
			component.Global.ReleaseMethod = "Release"
			component.Global.Methods = test.methods
			var buffer bytes.Buffer
			if err := buildGoWrapper(component, LanguageWriter{Writer: &buffer, IndentString: "\t"}); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(buffer.String(), unloadMethod) != test.expected {
				t.Errorf("Unload method generated: %v, expected %v", !test.expected, test.expected)
			}
		})
	}
}
