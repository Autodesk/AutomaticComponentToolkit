package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRustSnakeCase(t *testing.T) {
	tests := map[string]string{
		"GetVersion":          "get_version",
		"SetProgressCallback": "set_progress_callback",
		"ClassTypeId":         "class_type_id",
		"ByteData":            "byte_data",
		"Value":               "value",
		"Type":                "type_", // a keyword of Rust
		"Match":               "match_",
		"X2Y":                 "x2_y",
	}
	for input, expected := range tests {
		if got := rustSnakeCase(input); got != expected {
			t.Errorf("rustSnakeCase(%q) = %q, expected %q", input, got, expected)
		}
	}
}

func TestRustBasicType(t *testing.T) {
	tests := map[string]string{
		"uint8": "u8", "uint16": "u16", "uint32": "u32", "uint64": "u64",
		"int8": "i8", "int16": "i16", "int32": "i32", "int64": "i64",
		"bool": "bool", "single": "f32", "double": "f64", "pointer": "*mut c_void",
	}
	for input, expected := range tests {
		got, err := rustBasicType(input)
		if err != nil || got != expected {
			t.Errorf("rustBasicType(%q) = %q, %v, expected %q", input, got, err, expected)
		}
	}
	if _, err := rustBasicType("string"); err == nil {
		t.Error("rustBasicType(\"string\") should fail")
	}
}

func rustTestStruct(name string, members ...ComponentDefinitionMember) ComponentDefinitionStruct {
	return ComponentDefinitionStruct{Name: name, Members: members}
}

func TestRustStructLayout(t *testing.T) {
	component := ComponentDefinition{Structs: []ComponentDefinitionStruct{
		// no padding: the natural layout of C is the packed layout
		rustTestStruct("Position", ComponentDefinitionMember{Name: "Coordinates", Type: "single", Rows: 3}),
		// the double needs padding after the byte in C, the ABI of ACT packs it
		rustTestStruct("Mixed",
			ComponentDefinitionMember{Name: "Flag", Type: "uint8"},
			ComponentDefinitionMember{Name: "Value", Type: "double"}),
		// a matrix is stored by column
		rustTestStruct("Transform", ComponentDefinitionMember{Name: "Fields", Type: "single", Rows: 3, Columns: 4}),
		rustTestStruct("Aligned",
			ComponentDefinitionMember{Name: "A", Type: "uint32", Rows: 2},
			ComponentDefinitionMember{Name: "B", Type: "double", Rows: 2}),
	}}
	tests := []struct {
		name    string
		size    uint64
		natural bool
	}{
		{"Position", 12, true},
		{"Mixed", 9, false},
		{"Transform", 48, true},
		{"Aligned", 24, true},
	}
	for _, test := range tests {
		size, _, natural := rustStructLayout(component, test.name)
		if size != test.size || natural != test.natural {
			t.Errorf("rustStructLayout(%s) = %d, %v, expected %d, %v", test.name, size, natural, test.size, test.natural)
		}
	}
}

func TestRustStructMemberType(t *testing.T) {
	tests := []struct {
		member   ComponentDefinitionMember
		expected string
	}{
		{ComponentDefinitionMember{Type: "uint32"}, "u32"},
		{ComponentDefinitionMember{Type: "single", Rows: 3}, "[f32; 3]"},
		// [column][row], like the other bindings
		{ComponentDefinitionMember{Type: "single", Rows: 3, Columns: 4}, "[[f32; 3]; 4]"},
		{ComponentDefinitionMember{Type: "enum", Class: "Mode"}, "Mode"},
		{ComponentDefinitionMember{Type: "struct", Class: "Position", Rows: 2}, "[Position; 2]"},
	}
	for _, test := range tests {
		got, err := rustStructMemberType(test.member)
		if err != nil || got != test.expected {
			t.Errorf("rustStructMemberType(%+v) = %q, %v, expected %q", test.member, got, err, test.expected)
		}
	}
}

func TestRustStructNeedsRaw(t *testing.T) {
	component := ComponentDefinition{Structs: []ComponentDefinitionStruct{
		rustTestStruct("Plain", ComponentDefinitionMember{Name: "A", Type: "uint32"}),
		rustTestStruct("WithEnum", ComponentDefinitionMember{Name: "Mode", Type: "enum", Class: "Mode"}),
		rustTestStruct("Nested", ComponentDefinitionMember{Name: "Inner", Type: "struct", Class: "WithEnum"}),
		rustTestStruct("NestedPlain", ComponentDefinitionMember{Name: "Inner", Type: "struct", Class: "Plain"}),
	}}
	expected := map[string]bool{"Plain": false, "WithEnum": true, "Nested": true, "NestedPlain": false, "Unknown": false}
	for name, want := range expected {
		if got := rustStructNeedsRaw(component, name); got != want {
			t.Errorf("rustStructNeedsRaw(%s) = %v, expected %v", name, got, want)
		}
	}
}

const rustTestComponent = `<?xml version="1.0" encoding="UTF-8"?>
<component xmlns="http://schemas.autodesk.com/netfabb/automaticcomponenttoolkit/2018"
	libraryname="Rust Test Library" namespace="RustTest" copyright="Test" year="2025" basename="rusttest" version="1.2.3">
	<license><line value="Test." /></license>
	<bindings><binding language="Rust" indentation="2spaces" /></bindings>
	<errors>
		<error name="NOTIMPLEMENTED" code="1" description="not implemented" />
		<error name="INVALIDPARAM" code="2" description="invalid parameter" />
		<error name="INVALIDCAST" code="3" description="invalid cast" />
		<error name="BUFFERTOOSMALL" code="4" description="buffer too small" />
		<error name="GENERICEXCEPTION" code="5" description="generic exception" />
		<error name="COULDNOTLOADLIBRARY" code="6" description="could not load" />
		<error name="COULDNOTFINDLIBRARYEXPORT" code="7" description="no export" />
		<error name="INCOMPATIBLEBINARYVERSION" code="8" description="incompatible" />
	</errors>
	<enum name="Mode">
		<option name="Fast" value="0" />
		<option name="Slow" value="1" />
	</enum>
	<struct name="Packet">
		<member name="Flag" type="uint8" />
		<member name="Mode" type="enum" class="Mode" />
		<member name="Modes" type="enum" class="Mode" rows="2" />
		<member name="Amount" type="double" />
	</struct>
	<struct name="Wrapped">
		<member name="Inner" type="struct" class="Packet" />
	</struct>
	<functiontype name="Notify" description="Notification with user data">
		<param name="Source" type="class" class="Worker" pass="in" description="the worker" />
		<param name="Mode" type="enum" class="Mode" pass="in" description="the mode" />
		<param name="Text" type="string" pass="in" description="a text" />
		<param name="Data" type="basicarray" class="uint8" pass="in" description="some data" />
		<param name="UserData" type="pointer" pass="in" description="user data" />
		<param name="Stop" type="bool" pass="return" description="whether to stop" />
	</functiontype>
	<functiontype name="Stateless" description="Callback without user data">
		<param name="Value" type="double" pass="in" description="a value" />
	</functiontype>
	<functiontype name="Bulk" description="Callback that fills an array">
		<param name="Output" type="basicarray" class="uint8" pass="out" description="the output" />
		<param name="UserData" type="pointer" pass="in" description="user data" />
	</functiontype>
	<class name="Base">
		<method name="ClassTypeId" description="Get Class Type Id">
			<param name="ClassTypeId" type="uint64" pass="return" description="Class type" />
		</method>
	</class>
	<class name="Worker" parent="Base">
		<method name="SetNotify" description="Sets a notification">
			<param name="Callback" type="functiontype" class="Notify" pass="in" description="the callback" />
			<param name="UserData" type="pointer" pass="in" description="user data" />
		</method>
		<method name="SetStateless" description="Sets a callback without user data">
			<param name="Callback" type="functiontype" class="Stateless" pass="in" description="the callback" />
		</method>
		<method name="SetBulk" description="Sets a callback that returns arrays">
			<param name="Callback" type="functiontype" class="Bulk" pass="in" description="the callback" />
			<param name="UserData" type="pointer" pass="in" description="user data" />
		</method>
		<method name="GetPacket" description="Returns a packet">
			<param name="Packet" type="struct" class="Packet" pass="return" description="the packet" />
		</method>
		<method name="GetPackets" description="Returns packets">
			<param name="Packets" type="structarray" class="Packet" pass="out" description="the packets" />
		</method>
		<method name="GetWrapped" description="Returns a nested struct">
			<param name="Wrapped" type="struct" class="Wrapped" pass="return" description="the packet" />
		</method>
	</class>
	<global baseclassname="Base" acquiremethod="AcquireInstance" releasemethod="ReleaseInstance" versionmethod="GetVersion" errormethod="GetLastError" classtypeidmethod="ClassTypeId">
		<method name="GetVersion" description="version">
			<param name="Major" type="uint32" pass="out" description="major" />
			<param name="Minor" type="uint32" pass="out" description="minor" />
			<param name="Micro" type="uint32" pass="out" description="micro" />
		</method>
		<method name="GetLastError" description="last error">
			<param name="Instance" type="class" class="Base" pass="in" description="instance" />
			<param name="ErrorMessage" type="string" pass="out" description="message" />
			<param name="HasError" type="bool" pass="return" description="has error" />
		</method>
		<method name="AcquireInstance" description="acquire">
			<param name="Instance" type="class" class="Base" pass="in" description="instance" />
		</method>
		<method name="ReleaseInstance" description="release">
			<param name="Instance" type="class" class="Base" pass="in" description="instance" />
		</method>
		<method name="CreateWorker" description="creates a worker">
			<param name="Instance" type="class" class="Worker" pass="return" description="worker" />
		</method>
	</global>
</component>
`

func generateRustTestComponent(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "rusttest.xml")
	if err := os.WriteFile(file, []byte(rustTestComponent), 0644); err != nil {
		t.Fatal(err)
	}
	component, err := ReadComponentDefinition(file, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := component.CheckComponentDefinition(); err != nil {
		t.Fatal(err)
	}
	crate := filepath.Join(dir, "Bindings", "Rust")
	if err := BuildBindingRustDynamic(component, crate, "", "  "); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(crate, "src", "lib.rs"))
	if err != nil {
		t.Fatal(err)
	}
	return crate, string(source)
}

func TestRustGeneratedBinding(t *testing.T) {
	_, source := generateRustTestComponent(t)

	expected := []string{
		// enumerations in structs are received as integers and checked
		"pub struct RawPacket {",
		"fn into_checked(self) -> Result<Packet>",
		"pub struct RawWrapped {",
		"(&mut packet as *mut RawPacket).cast::<Packet>()",
		"into_iter().map(RawPacket::into_checked)",
		// the struct has a padding in C, the ABI of ACT does not
		"#[repr(C, packed)]",
		"const _: () = assert!(std::mem::size_of::<Packet>() == 21);",
		// callbacks with user data come in a safe variant with closures and an unsafe raw variant
		"pub fn set_notify(&self, callback: impl FnMut(&Worker, Mode, &str, &[u8]) -> bool + Send + 'static) -> Result<()>",
		"pub unsafe fn set_notify_raw(&self, callback: Notify, user_data: *mut c_void) -> Result<()>",
		"std::panic::catch_unwind",
		// without user data a closure has nowhere to live: only the raw callback is offered, as unsafe
		"pub unsafe fn set_stateless(&self, callback: Stateless) -> Result<()>",
		// arrays that are filled for the library are not mapped to closures
		"pub unsafe fn set_bulk(&self, callback: Bulk, user_data: *mut c_void) -> Result<()>",
		// only classes declared with the strict thread safety option are Sync
		"unsafe impl Send for Base {}",
	}
	for _, e := range expected {
		if !strings.Contains(source, e) {
			t.Errorf("the generated binding does not contain %q", e)
		}
	}
	for _, unexpected := range []string{"fn set_bulk_raw", "fn set_stateless_raw", "unsafe impl Sync for Base"} {
		if strings.Contains(source, unexpected) {
			t.Errorf("the generated binding should not contain %q", unexpected)
		}
	}
}

func TestRustGeneratedCargo(t *testing.T) {
	crate, _ := generateRustTestComponent(t)
	cargo, err := os.ReadFile(filepath.Join(crate, "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range []string{`name = "rusttest"`, `version = "1.2.3"`, `rust-version = "1.65"`, `description = "Rust bindings of Rust Test Library"`} {
		if !strings.Contains(string(cargo), e) {
			t.Errorf("Cargo.toml does not contain %q:\n%s", e, cargo)
		}
	}
}

// the generated crate has to compile without warnings, which needs cargo
func TestRustGeneratedBindingCompiles(t *testing.T) {
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo is not available")
	}
	crate, _ := generateRustTestComponent(t)
	command := exec.Command("cargo", "clippy", "--quiet", "--", "-D", "warnings")
	command.Dir = crate
	command.Env = append(os.Environ(), "CARGO_TARGET_DIR="+t.TempDir())
	output, err := command.CombinedOutput()
	if err != nil {
		if strings.Contains(string(output), "no such command: `clippy`") {
			command = exec.Command("cargo", "check", "--quiet")
			command.Dir = crate
			command.Env = append(os.Environ(), "CARGO_TARGET_DIR="+t.TempDir())
			output, err = command.CombinedOutput()
		}
		if err != nil {
			t.Fatalf("the generated crate does not compile:\n%s", output)
		}
	}
}
