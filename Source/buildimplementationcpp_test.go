package main

import (
	"testing"
)

func TestBuildOutCacheTemplateParameters(t *testing.T) {
	name := ComponentDefinitionParam{ParamName: "Name", ParamType: "string", ParamPass: "out"}
	tests := []struct {
		name            string
		classIdentifier string
		params          []ComponentDefinitionParam
		expected        string
	}{
		{"class return", "", []ComponentDefinitionParam{name, {ParamName: "Instance", ParamType: "class", ParamClass: "Variable", ParamPass: "return"}}, "std::string, IBase*"},
		{"optional class return", "", []ComponentDefinitionParam{name, {ParamName: "Instance", ParamType: "optionalclass", ParamClass: "Variable", ParamPass: "return"}}, "std::string, IBase*"},
		{"class return with class identifier", "Lib", []ComponentDefinitionParam{name, {ParamName: "Instance", ParamType: "class", ParamClass: "Variable", ParamPass: "return"}}, "std::string, ILibBase*"},
		{"class out", "", []ComponentDefinitionParam{name, {ParamName: "Instance", ParamType: "class", ParamClass: "Variable", ParamPass: "out"}}, "std::string, IVariable*"},
		{"in parameters are skipped", "", []ComponentDefinitionParam{{ParamName: "Index", ParamType: "uint32", ParamPass: "in"}, name}, "std::string"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := buildOutCacheTemplateParameters(ComponentDefinitionMethod{Params: test.params}, "Test", "Base", test.classIdentifier)
			if err != nil {
				t.Fatal(err)
			}
			if actual != test.expected {
				t.Errorf("got %q, expected %q", actual, test.expected)
			}
		})
	}
}
