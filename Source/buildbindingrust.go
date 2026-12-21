/*++

Copyright (C) 2026 Autodesk Inc.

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
// buildbindingrust.go
// functions to generate dynamic Rust bindings of a library's API in form of explicitly loaded
// function handles.
//
// The generated crate exposes
//  - a Wrapper type that loads the shared library from an explicit path (like the other bindings),
//  - one struct per class (derived classes dereference to their parent class, the base class
//    releases the instance when it is dropped),
//  - plain Rust enums and #[repr(C)] structs,
//  - an Error type carrying the error code and the message reported by the library.
// Every method returns a Result and follows the usual Rust naming conventions (snake_case).
//////////////////////////////////////////////////////////////////////////////////////////////////////

package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode"
)

var rustKeywords = map[string]bool{
	"as": true, "break": true, "const": true, "continue": true, "crate": true, "else": true, "enum": true,
	"extern": true, "false": true, "fn": true, "for": true, "if": true, "impl": true, "in": true, "let": true,
	"loop": true, "match": true, "mod": true, "move": true, "mut": true, "pub": true, "ref": true,
	"return": true, "self": true, "Self": true, "static": true, "struct": true, "super": true, "trait": true,
	"true": true, "type": true, "unsafe": true, "use": true, "where": true, "while": true, "async": true,
	"await": true, "dyn": true, "abstract": true, "become": true, "box": true, "do": true, "final": true,
	"macro": true, "override": true, "priv": true, "typeof": true, "unsized": true, "virtual": true,
	"yield": true, "try": true,
}

// rl writes a line of already formatted text. Percent signs must not be interpreted as format verbs.
func rl(w LanguageWriter, line string) {
	w.Writeln(strings.ReplaceAll(line, "%", "%%"))
}

// rustDoc makes IDL text safe to be written into a single line of a Rust doc comment.
func rustDoc(text string) string {
	return strings.TrimSpace(sanitizeCommentText(text, "\n"))
}

// rustSnakeCase converts a CamelCase IDL name into a snake_case Rust identifier.
func rustSnakeCase(name string) string {
	runes := []rune(name)
	var b strings.Builder
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				// a plural acronym such as "IDs" keeps its trailing "s" and is not split
				if nextLower && runes[i+1] == 's' && (i+2 >= len(runes) || !unicode.IsLower(runes[i+2])) {
					nextLower = false
				}
				if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
					b.WriteRune('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if rustKeywords[s] {
		s += "_"
	}
	return s
}

// rustTypeName turns a class name from the IDL (that might refer to another component) into a Rust type name.
func rustTypeName(className string) string {
	if namespace, name, ok := rustImportedClass(className); ok {
		return strings.ToLower(namespace) + "::" + name
	}
	return className
}

// rustImportedClass splits the name of a class of an imported component ("Namespace:Class").
func rustImportedClass(className string) (string, string, bool) {
	parts := strings.SplitN(className, ":", 2)
	if len(parts) == 2 && len(parts[0]) > 0 {
		return parts[0], parts[1], true
	}
	return "", className, false
}

// rustImportedNamespaces returns the namespaces of the imported components in a stable order.
func rustImportedNamespaces(component ComponentDefinition) []string {
	namespaces := []string{}
	for _, importComponent := range component.ImportComponents {
		namespaces = append(namespaces, importComponent.Namespace)
	}
	return namespaces
}

// rustErrorConst returns the expression for a well known error code of the component.
func rustErrorConst(component ComponentDefinition, name string, fallback int) string {
	for _, e := range component.Errors.Errors {
		if e.Name == name {
			return "error_code::" + name
		}
	}
	return fmt.Sprintf("%d", fallback)
}

func findRustGlobalMethod(component ComponentDefinition, name string) (ComponentDefinitionMethod, bool) {
	if len(name) == 0 {
		return ComponentDefinitionMethod{}, false
	}
	for _, method := range component.Global.Methods {
		if method.MethodName == name {
			return method, true
		}
	}
	return ComponentDefinitionMethod{}, false
}

// Reserved top-level identifiers in the generated Rust crate root.
var rustReservedTopLevelNames = map[string]bool{
	"Handle": true, "Error": true, "Result": true, "Wrapper": true, "Class": true,
	"Api": true, "Inner": true, "InstanceLock": true, "Library": true,
	"Mutex": true, "Arc": true, "c_void": true, "c_char": true, "ptr": true, "fmt": true,
	"dynlib": true, "private": true, "error_code": true,
}

// Reserved snake_case method names generated on Wrapper.
var rustReservedGlobalMethods = map[string]bool{
	"new":                       true,
	"from_symbol_lookup_method": true,
	"check_binary_version":      true,
}

// Reserved snake_case method names generated on class structs.
var rustReservedClassMethods = map[string]bool{
	"handle":        true,
	"inner_arc":     true,
	"from_handle":   true,
	"from_raw":      true,
	"from_borrowed": true,
	"into_base":     true,
	"is":            true,
	"downcast":      true,
	"into_kind":     true,
}

// validateRustNames checks that no IDL type or method name collides with identifiers
// generated by the Rust binding.
func validateRustNames(component ComponentDefinition) error {
	importedNamespaces := map[string]bool{}
	for _, ns := range rustImportedNamespaces(component) {
		importedNamespaces[strings.ToLower(ns)] = true
	}

	declaredTypes := map[string]string{}
	checkTypeName := func(kind, name string) error {
		if rustReservedTopLevelNames[name] {
			return fmt.Errorf("Rust binding: %s \"%s\" collides with a reserved identifier of the generated crate", kind, name)
		}
		if importedNamespaces[name] {
			return fmt.Errorf("Rust binding: %s \"%s\" collides with an imported component crate name", kind, name)
		}
		declaredTypes[name] = kind
		return nil
	}

	for _, e := range component.Errors.Errors {
		if e.Name == "SUCCESS" || rustKeywords[e.Name] {
			return fmt.Errorf("Rust binding: error \"%s\" collides with a reserved identifier in error_code", e.Name)
		}
	}

	for _, e := range component.Enums {
		if err := checkTypeName("enum", e.Name); err != nil {
			return err
		}
		for _, opt := range e.Options {
			if rustKeywords[opt.Name] {
				return fmt.Errorf("Rust binding: enum option \"%s::%s\" is a reserved Rust keyword", e.Name, opt.Name)
			}
		}
	}
	for _, s := range component.Structs {
		if err := checkTypeName("struct", s.Name); err != nil {
			return err
		}
		seenFields := map[string]string{}
		for _, m := range s.Members {
			fieldName := rustSnakeCase(m.Name)
			if prev, ok := seenFields[fieldName]; ok {
				return fmt.Errorf("Rust binding: struct member \"%s.%s\" collides with \"%s.%s\" (both map to \"%s\")", s.Name, m.Name, s.Name, prev, fieldName)
			}
			seenFields[fieldName] = m.Name
		}
	}
	for _, c := range component.Classes {
		if err := checkTypeName("class", c.ClassName); err != nil {
			return err
		}
	}
	for _, f := range component.Functions {
		if err := checkTypeName("functiontype", f.FunctionName); err != nil {
			return err
		}
	}

	for _, s := range component.Structs {
		if rustStructNeedsRaw(component, s.Name) {
			rawName := rustRawStructName(s.Name)
			if existingKind, ok := declaredTypes[rawName]; ok {
				return fmt.Errorf("Rust binding: %s \"%s\" collides with generated raw struct \"%s\" for struct \"%s\"", existingKind, rawName, rawName, s.Name)
			}
			if rustReservedTopLevelNames[rawName] {
				return fmt.Errorf("Rust binding: generated raw struct \"%s\" for struct \"%s\" collides with a reserved identifier", rawName, s.Name)
			}
		}
	}

	if rustHasClassTypeId(component) {
		for _, c := range component.Classes {
			if len(rustParentClassName(component, c)) > 0 && c.ClassName == "Other" {
				return fmt.Errorf("Rust binding: derived class \"Other\" collides with the generated \"Other\" variant of *Kind enums")
			}
			if len(rustDescendants(component, c)) > 0 {
				kindName := c.ClassName + "Kind"
				if existingKind, ok := declaredTypes[kindName]; ok {
					return fmt.Errorf("Rust binding: %s \"%s\" collides with generated enum \"%s\" for class \"%s\"", existingKind, kindName, kindName, c.ClassName)
				}
				if rustReservedTopLevelNames[kindName] {
					return fmt.Errorf("Rust binding: generated enum \"%s\" for class \"%s\" collides with a reserved identifier", kindName, c.ClassName)
				}
			}
		}
	}

	reservedGlobal := map[string]bool{}
	for k, v := range rustReservedGlobalMethods {
		reservedGlobal[k] = v
	}
	if len(component.Global.InjectionMethod) > 0 {
		for _, ns := range rustImportedNamespaces(component) {
			reservedGlobal["inject_"+strings.ToLower(ns)] = true
		}
	}

	seenGlobal := map[string]string{}
	for _, method := range component.Global.Methods {
		rustName := rustSnakeCase(method.MethodName)
		if reservedGlobal[rustName] {
			return fmt.Errorf("Rust binding: global method \"%s\" (Rust \"%s\") collides with a generated method on Wrapper", method.MethodName, rustName)
		}
		if prev, ok := seenGlobal[rustName]; ok {
			return fmt.Errorf("Rust binding: global method \"%s\" collides with \"%s\" (both map to \"%s\")", method.MethodName, prev, rustName)
		}
		seenGlobal[rustName] = method.MethodName

		if method.MethodName != component.Global.InjectionMethod {
			if _, _, ok := rustCallbackMethodSpecs(component, method); ok {
				rawName := rustName + "_raw"
				if reservedGlobal[rawName] {
					return fmt.Errorf("Rust binding: generated callback method \"%s\" for global method \"%s\" collides with a generated method on Wrapper", rawName, method.MethodName)
				}
				if prev, ok := seenGlobal[rawName]; ok {
					return fmt.Errorf("Rust binding: generated callback method \"%s\" for global method \"%s\" collides with \"%s\"", rawName, method.MethodName, prev)
				}
				seenGlobal[rawName] = method.MethodName + " (_raw)"
			}
		}
	}

	classTypeIdRustName := ""
	if rustHasClassTypeId(component) {
		classTypeIdRustName = rustSnakeCase(component.Global.ClassTypeIdMethod)
	}

	for _, class := range component.Classes {
		isDerived := len(rustParentClassName(component, class)) > 0
		seenClass := map[string]string{}
		for _, method := range class.Methods {
			rustName := rustSnakeCase(method.MethodName)
			if rustReservedClassMethods[rustName] {
				return fmt.Errorf("Rust binding: method \"%s::%s\" (Rust \"%s\") collides with a generated method on %s", class.ClassName, method.MethodName, rustName, class.ClassName)
			}
			if isDerived && classTypeIdRustName != "" && rustName == classTypeIdRustName {
				return fmt.Errorf("Rust binding: method \"%s::%s\" (Rust \"%s\") shadows the base class type id method used by is/downcast/into_kind", class.ClassName, method.MethodName, rustName)
			}
			if prev, ok := seenClass[rustName]; ok {
				return fmt.Errorf("Rust binding: method \"%s::%s\" collides with \"%s::%s\" (both map to \"%s\")", class.ClassName, method.MethodName, class.ClassName, prev, rustName)
			}
			seenClass[rustName] = method.MethodName

			if _, _, ok := rustCallbackMethodSpecs(component, method); ok {
				rawName := rustName + "_raw"
				if rustReservedClassMethods[rawName] {
					return fmt.Errorf("Rust binding: generated callback method \"%s\" for \"%s::%s\" collides with a generated method on %s", rawName, class.ClassName, method.MethodName, class.ClassName)
				}
				if prev, ok := seenClass[rawName]; ok {
					return fmt.Errorf("Rust binding: generated callback method \"%s\" for \"%s::%s\" collides with \"%s::%s\"", rawName, class.ClassName, method.MethodName, class.ClassName, prev)
				}
				seenClass[rawName] = method.MethodName + " (_raw)"
			}
		}
	}

	return nil
}

// BuildBindingRustDynamic builds dynamic Rust bindings of a library's API in form of explicitly loaded
// function handles.
func BuildBindingRustDynamic(component ComponentDefinition, outputFolder string, outputFolderExample string, indentString string) error {
	if err := validateRustNames(component); err != nil {
		return err
	}

	forceRecreation := false

	libraryname := component.LibraryName

	srcFolder := path.Join(outputFolder, "src")
	err := os.MkdirAll(srcFolder, os.ModePerm)
	if err != nil {
		return err
	}

	rustLibFile := path.Join(srcFolder, "lib.rs")
	log.Printf("Creating \"%s\"", rustLibFile)
	libfile, err := CreateLanguageFile(rustLibFile, indentString)
	if err != nil {
		return err
	}
	libfile.WriteCLicenseHeader(component,
		fmt.Sprintf("This is an autogenerated Rust file in order to allow an easy\n use of %s", libraryname),
		true)
	err = buildRustBinding(component, libfile)
	if err != nil {
		return err
	}

	cargoFile := path.Join(outputFolder, "Cargo.toml")
	log.Printf("Creating \"%s\"", cargoFile)
	cargofile, err := CreateLanguageFile(cargoFile, indentString)
	if err != nil {
		return err
	}
	buildRustCargo(component, cargofile)

	if len(outputFolderExample) > 0 {
		crateName := strings.ToLower(component.NameSpace)

		exampleCargoFile := path.Join(outputFolderExample, "Cargo.toml")
		if forceRecreation || !FileExists(exampleCargoFile) {
			log.Printf("Creating \"%s\"", exampleCargoFile)
			examplecargofile, err := CreateLanguageFile(exampleCargoFile, indentString)
			if err != nil {
				return err
			}
			buildRustExampleCargo(component, examplecargofile)
		} else {
			log.Printf("Omitting recreation of Rust example \"%s\"", exampleCargoFile)
		}

		exampleFile := path.Join(outputFolderExample, fmt.Sprintf("%s_example.rs", component.NameSpace))
		if forceRecreation || !FileExists(exampleFile) {
			log.Printf("Creating \"%s\"", exampleFile)
			examplefile, err := CreateLanguageFile(exampleFile, indentString)
			if err != nil {
				return err
			}
			examplefile.WriteCLicenseHeader(component,
				fmt.Sprintf("This is an autogenerated Rust application that demonstrates the\n usage of the Rust bindings of %s", libraryname),
				true)
			err = buildRustExample(component, examplefile, crateName)
			if err != nil {
				return err
			}
		} else {
			log.Printf("Omitting recreation of Rust example \"%s\"", exampleFile)
		}
	}

	return nil
}

func buildRustCargo(component ComponentDefinition, w LanguageWriter) {
	rl(w, "[package]")
	rl(w, fmt.Sprintf("name = \"%s\"", strings.ToLower(component.NameSpace)))
	rl(w, fmt.Sprintf("version = \"%s\"", component.Version))
	rl(w, "edition = \"2021\"")
	// older compilers build the crate too, but warn about nested unsafe blocks
	rl(w, "rust-version = \"1.65\"")
	rl(w, fmt.Sprintf("description = %s", strconv.Quote("Rust bindings of "+component.LibraryName)))
	if len(component.ImportComponents) > 0 {
		rl(w, "")
		rl(w, "[dependencies]")
		for _, namespace := range rustImportedNamespaces(component) {
			rl(w, fmt.Sprintf("%s = { path = \"../../../%s_component/Bindings/Rust\" }", strings.ToLower(namespace), namespace))
		}
	}
}

func buildRustExampleCargo(component ComponentDefinition, w LanguageWriter) {
	crateName := strings.ToLower(component.NameSpace)
	rl(w, "[package]")
	rl(w, fmt.Sprintf("name = \"%s_example\"", crateName))
	rl(w, "version = \"0.1.0\"")
	rl(w, "edition = \"2021\"")
	rl(w, "")
	rl(w, "[dependencies]")
	rl(w, fmt.Sprintf("%s = { path = \"../../Bindings/Rust\" }", crateName))
	for _, namespace := range rustImportedNamespaces(component) {
		rl(w, fmt.Sprintf("%s = { path = \"../../../%s_component/Bindings/Rust\" }", strings.ToLower(namespace), namespace))
	}
	rl(w, "")
	rl(w, "[[bin]]")
	rl(w, fmt.Sprintf("name = \"%s_example\"", crateName))
	rl(w, fmt.Sprintf("path = \"%s_example.rs\"", component.NameSpace))
}

func buildRustExample(component ComponentDefinition, w LanguageWriter, crateName string) error {
	rl(w, fmt.Sprintf("use %s::Wrapper;", crateName))
	rl(w, "use std::env;")
	rl(w, "use std::process;")
	rl(w, "")
	rl(w, "fn main() {")
	rl(w, "  let args: Vec<String> = env::args().collect();")
	usage := fmt.Sprintf("<path to the %s library>", component.BaseName)
	for _, namespace := range rustImportedNamespaces(component) {
		usage += fmt.Sprintf(" <path to the %s library>", namespace)
	}
	rl(w, fmt.Sprintf("  if args.len() < %d {", 2+len(component.ImportComponents)))
	rl(w, fmt.Sprintf("    eprintln!(\"usage: {} %s\", args[0]);", usage))
	rl(w, "    process::exit(1);")
	rl(w, "  }")
	rl(w, "  let wrapper = Wrapper::new(&args[1]).unwrap_or_else(|e| {")
	rl(w, "    eprintln!(\"{}\", e);")
	rl(w, "    process::exit(1);")
	rl(w, "  });")
	rl(w, "")
	if len(component.Global.VersionMethod) > 0 {
		rl(w, fmt.Sprintf("  let (major, minor, micro) = wrapper.%s().expect(\"could not query the version\");", rustSnakeCase(component.Global.VersionMethod)))
		mutable := ""
		if len(component.Global.PrereleaseMethod) > 0 || len(component.Global.BuildinfoMethod) > 0 {
			mutable = "mut "
		}
		rl(w, fmt.Sprintf("  let %sversion = format!(\"%s.version = {}.{}.{}\", major, minor, micro);", mutable, component.BaseName))
		if len(component.Global.PrereleaseMethod) > 0 {
			rl(w, fmt.Sprintf("  let (has_info, info) = wrapper.%s().expect(\"could not query the prerelease information\");", rustSnakeCase(component.Global.PrereleaseMethod)))
			rl(w, "  if has_info {")
			rl(w, "    version.push_str(&format!(\"-{}\", info));")
			rl(w, "  }")
		}
		if len(component.Global.BuildinfoMethod) > 0 {
			rl(w, fmt.Sprintf("  let (has_info, info) = wrapper.%s().expect(\"could not query the build information\");", rustSnakeCase(component.Global.BuildinfoMethod)))
			rl(w, "  if has_info {")
			rl(w, "    version.push_str(&format!(\"+{}\", info));")
			rl(w, "  }")
		}
		rl(w, "  println!(\"{}\", version);")
	} else {
		if len(component.ImportComponents) == 0 {
			rl(w, "  let _ = wrapper;")
		}
		rl(w, fmt.Sprintf("  println!(\"%s library loaded\");", component.BaseName))
	}
	// load and inject the imported components
	for i, namespace := range rustImportedNamespaces(component) {
		lower := strings.ToLower(namespace)
		rl(w, "")
		rl(w, fmt.Sprintf("  let %s = %s::Wrapper::new(&args[%d]).unwrap_or_else(|e| {", lower, lower, 2+i))
		rl(w, "    eprintln!(\"{}\", e);")
		rl(w, "    process::exit(1);")
		rl(w, "  });")
		if imported, ok := component.ImportedComponentDefinitions[namespace]; ok && len(imported.Global.VersionMethod) > 0 {
			rl(w, fmt.Sprintf("  let (major, minor, micro) = %s.%s().expect(\"could not query the version\");", lower, rustSnakeCase(imported.Global.VersionMethod)))
			rl(w, fmt.Sprintf("  println!(\"%s.version = {}.{}.{}\", major, minor, micro);", imported.BaseName))
		}
		if imported, ok := component.ImportedComponentDefinitions[namespace]; ok && len(imported.Global.SymbolLookupMethod) > 0 && len(component.Global.InjectionMethod) > 0 {
			rl(w, fmt.Sprintf("  wrapper.inject_%s(&%s).expect(\"could not inject the component\");", lower, lower))
		}
	}
	rl(w, "}")
	return nil
}

const rustDynlibTemplate = `use std::ffi::CString;
use std::fmt;
use std::mem;
use std::os::raw::{c_char, c_void};
use std::ptr;
use std::sync::Arc;

#[cfg(unix)]
mod dynlib {
  use super::*;
  use std::ffi::CStr;
  type DynResult<T> = std::result::Result<T, String>;
  #[cfg_attr(any(target_os = "linux", target_os = "android"), link(name = "dl"))]
  extern "C" {
    fn dlopen(filename: *const c_char, flag: i32) -> *mut c_void;
    fn dlsym(handle: *mut c_void, symbol: *const c_char) -> *mut c_void;
    fn dlclose(handle: *mut c_void) -> i32;
    fn dlerror() -> *const c_char;
  }
  const RTLD_NOW: i32 = 2;
  pub struct Library {
    handle: *mut c_void,
  }
  impl Library {
    pub unsafe fn new(path: &str) -> DynResult<Self> {
      let cpath = CString::new(path).map_err(|_| "library path contains NUL".to_string())?;
      let handle = dlopen(cpath.as_ptr(), RTLD_NOW);
      if handle.is_null() {
        return Err(last_error());
      }
      Ok(Self { handle })
    }
    pub unsafe fn get(&self, symbol: &str) -> DynResult<*mut c_void> {
      let csym = CString::new(symbol).map_err(|_| "symbol contains NUL".to_string())?;
      let sym = dlsym(self.handle, csym.as_ptr());
      if sym.is_null() {
        return Err(last_error());
      }
      Ok(sym)
    }
  }
  impl Drop for Library {
    fn drop(&mut self) {
      unsafe {
        if !self.handle.is_null() {
          dlclose(self.handle);
        }
      }
    }
  }
  fn last_error() -> String {
    unsafe {
      let err = dlerror();
      if err.is_null() {
        "unknown dlerror".to_string()
      } else {
        CStr::from_ptr(err).to_string_lossy().into_owned()
      }
    }
  }
}

#[cfg(windows)]
mod dynlib {
  use super::*;
  use std::ffi::OsStr;
  use std::os::windows::ffi::OsStrExt;
  type DynResult<T> = std::result::Result<T, String>;
  type HModule = *mut c_void;
  #[link(name = "kernel32")]
  extern "system" {
    fn LoadLibraryW(lpLibFileName: *const u16) -> HModule;
    fn GetProcAddress(hModule: HModule, lpProcName: *const c_char) -> *mut c_void;
    fn FreeLibrary(hModule: HModule) -> i32;
    fn GetLastError() -> u32;
  }
  pub struct Library {
    handle: HModule,
  }
  impl Library {
    pub unsafe fn new(path: &str) -> DynResult<Self> {
      if path.contains('\0') {
        return Err("library path contains NUL".to_string());
      }
      let wide: Vec<u16> = OsStr::new(path).encode_wide().chain(Some(0)).collect();
      let handle = LoadLibraryW(wide.as_ptr());
      if handle.is_null() {
        return Err(last_error());
      }
      Ok(Self { handle })
    }
    pub unsafe fn get(&self, symbol: &str) -> DynResult<*mut c_void> {
      let csym = CString::new(symbol).map_err(|_| "symbol contains NUL".to_string())?;
      let sym = GetProcAddress(self.handle, csym.as_ptr());
      if sym.is_null() {
        return Err(last_error());
      }
      Ok(sym)
    }
  }
  impl Drop for Library {
    fn drop(&mut self) {
      unsafe {
        if !self.handle.is_null() {
          FreeLibrary(self.handle);
        }
      }
    }
  }
  fn last_error() -> String {
    let code = unsafe { GetLastError() };
    format!("Win32 error {}", code)
  }
}

use dynlib::Library;

/// Raw handle of an instance living inside of the library.
pub type Handle = *mut c_void;

/// Converts a buffer filled by the library (including the trailing zero) into a String.
#[allow(dead_code)]
fn string_from_buffer(buffer: &[u8], filled: u32) -> String {
  let length = (filled as usize).saturating_sub(1).min(buffer.len());
  String::from_utf8_lossy(&buffer[..length]).into_owned()
}
`

// rustBasicType returns the Rust type of the basic IDL types.
func rustBasicType(paramType string) (string, error) {
	switch paramType {
	case "uint8":
		return "u8", nil
	case "uint16":
		return "u16", nil
	case "uint32":
		return "u32", nil
	case "uint64":
		return "u64", nil
	case "int8":
		return "i8", nil
	case "int16":
		return "i16", nil
	case "int32":
		return "i32", nil
	case "int64":
		return "i64", nil
	case "bool":
		return "bool", nil
	case "single":
		return "f32", nil
	case "double":
		return "f64", nil
	case "pointer":
		return "*mut c_void", nil
	}
	return "", fmt.Errorf("invalid basic type \"%s\" for Rust", paramType)
}

func rustZeroValue(paramType string) string {
	switch paramType {
	case "bool":
		return "false"
	case "single", "double":
		return "0.0"
	case "pointer":
		return "ptr::null_mut()"
	}
	return "0"
}

func isRustBasicType(paramType string) bool {
	_, err := rustBasicType(paramType)
	return err == nil
}

// rustStructMemberType returns the type of a member of a #[repr(C)] struct.
func rustStructMemberType(member ComponentDefinitionMember) (string, error) {
	var typeString string
	var err error
	switch member.Type {
	case "enum", "struct":
		typeString = rustTypeName(member.Class)
	default:
		typeString, err = rustBasicType(member.Type)
		if err != nil {
			return "", err
		}
	}
	rows := member.Rows
	cols := member.Columns
	if rows == 0 {
		rows = 1
	}
	if cols == 0 {
		cols = 1
	}
	if rows == 1 && cols == 1 {
		return typeString, nil
	}
	if cols == 1 {
		return fmt.Sprintf("[%s; %d]", typeString, rows), nil
	}
	// same index order as the other bindings: [column][row]
	return fmt.Sprintf("[[%s; %d]; %d]", typeString, rows, cols), nil
}

// rustTypeFromCParamType maps the type of a parameter of the C ABI to the type used in the function table.
func rustTypeFromCParamType(cType string, component ComponentDefinition) string {
	nameSpace := component.NameSpace
	t := strings.TrimSpace(cType)
	isConst := strings.HasPrefix(t, "const ")
	if isConst {
		t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
	}
	isPtr := strings.HasSuffix(t, "*")
	if isPtr {
		t = strings.TrimSpace(strings.TrimSuffix(t, "*"))
	}

	base := ""
	switch {
	case t == "char":
		base = "c_char"
	case t == "bool":
		base = "bool"
	case strings.HasSuffix(t, "_uint8"):
		base = "u8"
	case strings.HasSuffix(t, "_uint16"):
		base = "u16"
	case strings.HasSuffix(t, "_uint32"):
		base = "u32"
	case strings.HasSuffix(t, "_uint64"):
		base = "u64"
	case strings.HasSuffix(t, "_int8"):
		base = "i8"
	case strings.HasSuffix(t, "_int16"):
		base = "i16"
	case strings.HasSuffix(t, "_int32"):
		base = "i32"
	case strings.HasSuffix(t, "_int64"):
		base = "i64"
	case strings.HasSuffix(t, "_single"):
		base = "f32"
	case strings.HasSuffix(t, "_double"):
		base = "f64"
	case strings.HasSuffix(t, "_pvoid"):
		// the typedef already is a void pointer, a pointer to it is a pointer to a pointer
		base = "*mut c_void"
	case strings.HasPrefix(t, "e"+nameSpace):
		// enumerations travel as plain integers and are converted by the wrappers
		base = "i32"
	case strings.HasPrefix(t, "s"+nameSpace):
		base = rustTypeName(strings.TrimPrefix(t, "s"+nameSpace))
	case strings.HasPrefix(t, nameSpace+"_"):
		base = "Handle"
	case strings.HasPrefix(t, nameSpace):
		base = rustTypeName(strings.TrimPrefix(t, nameSpace))
	default:
		if mapped, ok := rustImportedCType(t, component); ok {
			base = mapped
		} else {
			base = t
		}
	}

	if isPtr {
		if isConst {
			return "*const " + base
		}
		return "*mut " + base
	}
	return base
}

// rustImportedCType maps a C ABI type belonging to an imported component (enum, struct, handle, or callback).
func rustImportedCType(cType string, component ComponentDefinition) (string, bool) {
	for _, namespace := range rustImportedNamespaces(component) {
		lower := strings.ToLower(namespace)
		switch {
		case strings.HasPrefix(cType, "e"+namespace):
			return "i32", true
		case strings.HasPrefix(cType, "s"+namespace):
			return lower + "::" + strings.TrimPrefix(cType, "s"+namespace), true
		case strings.HasPrefix(cType, namespace+"_"):
			return "Handle", true
		case strings.HasPrefix(cType, namespace):
			return lower + "::" + strings.TrimPrefix(cType, namespace), true
		}
	}
	return "", false
}

func rustCParamTypes(method ComponentDefinitionMethod, component ComponentDefinition, className string) ([]string, error) {
	nameSpace := component.NameSpace
	types := []string{}
	for _, p := range method.Params {
		cParams, err := generateCCPPParameter(p, className, method.MethodName, nameSpace, false)
		if err != nil {
			return nil, err
		}
		for _, cParam := range cParams {
			types = append(types, rustTypeFromCParamType(cParam.ParamType, component))
		}
	}
	return types, nil
}

func buildRustBinding(component ComponentDefinition, w LanguageWriter) error {
	NameSpace := component.NameSpace

	if len(component.Classes) > 0 && len(component.Global.BaseClassName) == 0 {
		return fmt.Errorf("the Rust binding requires a base class for the component %s", NameSpace)
	}

	for _, line := range strings.Split(rustDynlibTemplate, "\n") {
		rl(w, line)
	}
	if len(component.ImportComponents) > 0 || len(component.Functions) > 0 {
		rl(w, "use std::sync::Mutex;")
		rl(w, "")
	}

	buildRustErrors(component, w)
	buildRustEnums(component, w)
	err := buildRustStructs(component, w)
	if err != nil {
		return err
	}
	err = buildRustFunctionTypes(component, w)
	if err != nil {
		return err
	}
	err = buildRustApi(component, w)
	if err != nil {
		return err
	}
	if rustHasClassTypeId(component) {
		rl(w, "mod private {")
		rl(w, "  pub trait Sealed {}")
		rl(w, "}")
		rl(w, "")
		rl(w, "/// Implemented by all classes of the library. Allows to narrow an instance to a more specific class")
		rl(w, fmt.Sprintf("/// with `%s::is` and `downcast`, which Rust cannot do automatically for returned instances.", rustTypeName(component.Global.BaseClassName)))
		rl(w, "pub trait Class: private::Sealed + Sized {")
		rl(w, "  #[doc(hidden)]")
		rl(w, "  const TYPE_IDS: &'static [u64];")
		rl(w, "  #[doc(hidden)]")
		rl(w, "  const TYPE_ID: u64;")
		rl(w, "  #[doc(hidden)]")
		rl(w, fmt.Sprintf("  fn from_base(base: %s) -> Self;", rustTypeName(component.Global.BaseClassName)))
		rl(w, "}")
		rl(w, "")
	}
	for _, class := range component.Classes {
		err = buildRustClass(component, class, w)
		if err != nil {
			return err
		}
	}
	return buildRustWrapper(component, w)
}

func buildRustErrors(component ComponentDefinition, w LanguageWriter) {
	NameSpace := component.NameSpace

	rl(w, "/// Error codes reported by the library.")
	rl(w, "pub mod error_code {")
	rl(w, "  pub const SUCCESS: i32 = 0;")
	for _, e := range component.Errors.Errors {
		rl(w, fmt.Sprintf("  pub const %s: i32 = %d;", e.Name, e.Code))
	}
	rl(w, "}")
	rl(w, "")
	rl(w, fmt.Sprintf("/// Error returned by the %s library or by the Rust binding.", NameSpace))
	rl(w, "#[derive(Clone, PartialEq, Eq)]")
	rl(w, "pub struct Error {")
	rl(w, "  pub code: i32,")
	rl(w, "  pub message: String,")
	rl(w, "}")
	rl(w, "")
	rl(w, "impl Error {")
	rl(w, "  pub fn new(code: i32, message: impl Into<String>) -> Self {")
	rl(w, "    Self { code, message: message.into() }")
	rl(w, "  }")
	rl(w, "")
	rl(w, "  /// Name of the error code.")
	rl(w, "  pub fn name(&self) -> &'static str {")
	rl(w, "    match self.code {")
	rl(w, "      error_code::SUCCESS => \"SUCCESS\",")
	seenName := map[int]bool{0: true}
	for _, e := range component.Errors.Errors {
		if seenName[e.Code] {
			continue
		}
		seenName[e.Code] = true
		rl(w, fmt.Sprintf("      error_code::%s => \"%s\",", e.Name, e.Name))
	}
	rl(w, "      _ => \"UNKNOWN\",")
	rl(w, "    }")
	rl(w, "  }")
	rl(w, "")
	rl(w, "  /// Generic description of the error code.")
	rl(w, "  pub fn description(&self) -> &'static str {")
	rl(w, "    match self.code {")
	rl(w, "      error_code::SUCCESS => \"success\",")
	seenDesc := map[int]bool{0: true}
	for _, e := range component.Errors.Errors {
		if seenDesc[e.Code] {
			continue
		}
		seenDesc[e.Code] = true
		rl(w, fmt.Sprintf("      error_code::%s => %s,", e.Name, strconv.Quote(rustDoc(e.Description))))
	}
	rl(w, "      _ => \"unknown error\",")
	rl(w, "    }")
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")
	rl(w, "impl fmt::Display for Error {")
	rl(w, "  fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {")
	rl(w, "    let message = if self.message.is_empty() { self.description() } else { self.message.as_str() };")
	rl(w, fmt.Sprintf("    write!(f, \"%sError {} ({}): {}\", self.name(), self.code, message)", NameSpace))
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")
	rl(w, "// Debug prints the readable message, so that `unwrap()` and `fn main() -> Result<()>` report useful text.")
	rl(w, "impl fmt::Debug for Error {")
	rl(w, "  fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {")
	rl(w, "    fmt::Display::fmt(self, f)")
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")
	rl(w, "impl std::error::Error for Error {}")
	rl(w, "")
	for _, namespace := range rustImportedNamespaces(component) {
		lower := strings.ToLower(namespace)
		rl(w, fmt.Sprintf("impl From<%s::Error> for Error {", lower))
		rl(w, fmt.Sprintf("  fn from(e: %s::Error) -> Self {", lower))
		rl(w, "    Error::new(e.code, e.message)")
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
	}
	rl(w, "pub type Result<T> = std::result::Result<T, Error>;")
	rl(w, "")
}

func buildRustEnums(component ComponentDefinition, w LanguageWriter) {
	invalidCast := rustErrorConst(component, "INVALIDCAST", 3)
	for _, enum := range component.Enums {
		name := rustTypeName(enum.Name)
		rl(w, "#[allow(non_camel_case_types)]")
		rl(w, "#[repr(i32)]")
		rl(w, "#[derive(Debug, Copy, Clone, PartialEq, Eq)]")
		rl(w, fmt.Sprintf("pub enum %s {", name))
		for _, option := range enum.Options {
			rl(w, fmt.Sprintf("  %s = %d,", option.Name, option.Value))
		}
		rl(w, "}")
		rl(w, "")
		rl(w, fmt.Sprintf("impl %s {", name))
		rl(w, "  #[doc(hidden)]")
		rl(w, "  #[allow(dead_code)]")
		rl(w, "  pub fn from_raw(value: i32) -> Result<Self> {")
		rl(w, "    match value {")
		seen := map[int]bool{}
		for _, option := range enum.Options {
			if seen[option.Value] {
				continue
			}
			seen[option.Value] = true
			rl(w, fmt.Sprintf("      %d => Ok(%s::%s),", option.Value, name, option.Name))
		}
		rl(w, fmt.Sprintf("      _ => Err(Error::new(%s, \"invalid enumeration value for %s\")),", invalidCast, name))
		rl(w, "    }")
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
	}
}

// rustStructLayout returns the fixed-byte size, pointer count, alignment, and whether the natural layout of C
// yields the same layout as the packed C ABI (i.e. whether no padding would be inserted).
func rustStructLayout(component ComponentDefinition, name string) (uint64, uint64, uint64, bool) {
	if ns, structName, ok := rustImportedClass(name); ok {
		if imported, exists := component.ImportedComponentDefinitions[ns]; exists {
			return rustStructLayout(imported, structName)
		}
		return 0, 0, 1, false
	}
	var structure *ComponentDefinitionStruct
	for i := range component.Structs {
		if component.Structs[i].Name == name {
			structure = &component.Structs[i]
		}
	}
	if structure == nil {
		return 0, 0, 1, false
	}
	var fixedBytes, ptrCount, maxAlign uint64 = 0, 0, 1
	natural := true
	for _, m := range structure.Members {
		var size, ptrs, align uint64
		switch m.Type {
		case "uint8", "int8", "bool":
			size, align = 1, 1
		case "uint16", "int16":
			size, align = 2, 2
		case "uint32", "int32", "single", "enum":
			size, align = 4, 4
		case "uint64", "int64", "double":
			size, align = 8, 8
		case "struct":
			var nested bool
			size, ptrs, align, nested = rustStructLayout(component, m.Class)
			if !nested {
				align = 1
				natural = false
			}
		default:
			// pointers depend on the platform
			ptrs, align = 1, 8
			natural = false
		}
		count := uint64(1)
		if m.Rows > 0 {
			count *= uint64(m.Rows)
		}
		if m.Columns > 0 {
			count *= uint64(m.Columns)
		}
		if ptrCount > 0 || fixedBytes%align != 0 {
			natural = false
		}
		fixedBytes += size * count
		ptrCount += ptrs * count
		if align > maxAlign {
			maxAlign = align
		}
	}
	if ptrCount > 0 || fixedBytes%maxAlign != 0 {
		natural = false
	}
	return fixedBytes, ptrCount, maxAlign, natural
}

func buildRustStructs(component ComponentDefinition, w LanguageWriter) error {
	for _, s := range component.Structs {
		// the C ABI of ACT components packs structs without padding (#pragma pack(1)). Where the natural layout of
		// C has no padding either, a plain repr(C) struct is used, which allows to borrow its fields.
		fixedBytes, ptrCount, _, natural := rustStructLayout(component, s.Name)
		if natural {
			rl(w, "#[repr(C)]")
		} else {
			rl(w, "#[repr(C, packed)]")
		}
		rl(w, "#[derive(Debug, Copy, Clone, PartialEq)]")
		rl(w, fmt.Sprintf("pub struct %s {", rustTypeName(s.Name)))
		for _, m := range s.Members {
			memberType, err := rustStructMemberType(m)
			if err != nil {
				return err
			}
			rl(w, fmt.Sprintf("  pub %s: %s,", rustSnakeCase(m.Name), memberType))
		}
		rl(w, "}")
		rl(w, "")
		rl(w, "// the size has to match the packed layout of the C ABI")
		sizeExpr := fmt.Sprintf("%d", fixedBytes)
		if ptrCount > 0 {
			ptrExpr := "std::mem::size_of::<*mut c_void>()"
			if ptrCount > 1 {
				ptrExpr = fmt.Sprintf("%d * %s", ptrCount, ptrExpr)
			}
			if fixedBytes == 0 {
				sizeExpr = ptrExpr
			} else {
				sizeExpr = fmt.Sprintf("%d + %s", fixedBytes, ptrExpr)
			}
		}
		rl(w, fmt.Sprintf("const _: () = assert!(std::mem::size_of::<%s>() == %s);", rustTypeName(s.Name), sizeExpr))
		rl(w, "")
		if rustStructNeedsRaw(component, s.Name) {
			if err := buildRustRawStruct(component, s, natural, w); err != nil {
				return err
			}
		}
	}
	return nil
}

// rustStructNeedsRaw tells whether a struct contains enumerations (directly or through other structs). The library
// may write any integer into an enumeration member, which is not a valid value of a Rust enum. Such structs are
// received into a twin with integer members, whose values are checked on conversion.
func rustStructNeedsRaw(component ComponentDefinition, name string) bool {
	if ns, structName, ok := rustImportedClass(name); ok {
		if imported, exists := component.ImportedComponentDefinitions[ns]; exists {
			return rustStructNeedsRaw(imported, structName)
		}
		return false
	}
	for _, s := range component.Structs {
		if s.Name != name {
			continue
		}
		for _, m := range s.Members {
			if m.Type == "enum" || (m.Type == "struct" && m.Class != name && rustStructNeedsRaw(component, m.Class)) {
				return true
			}
		}
	}
	return false
}

func rustRawStructName(name string) string {
	if namespace, structName, ok := rustImportedClass(name); ok {
		return strings.ToLower(namespace) + "::Raw" + structName
	}
	return "Raw" + rustTypeName(name)
}

// rustCheckedExpr builds the expression converting the (possibly nested array of) raw value to the checked one.
func rustCheckedExpr(component ComponentDefinition, m ComponentDefinitionMember, value string) string {
	rows, cols := m.Rows, m.Columns
	if rows == 0 {
		rows = 1
	}
	if cols == 0 {
		cols = 1
	}
	convert := func(v string) string {
		switch {
		case m.Type == "enum":
			return fmt.Sprintf("%s::from_raw(%s)?", rustTypeName(m.Class), v)
		case m.Type == "struct" && rustStructNeedsRaw(component, m.Class):
			return fmt.Sprintf("%s.into_checked()?", v)
		}
		return v
	}
	rowsOf := func(v string) string {
		if rows == 1 {
			return convert(v)
		}
		return fmt.Sprintf("{ let row = %s; let mut out = Vec::with_capacity(%d); for item in row { out.push(%s); } out.try_into().map_err(|_| Error::new(__act_invalid_cast, \"array size\"))? }", v, rows, convert("item"))
	}
	if cols == 1 {
		return rowsOf(value)
	}
	return fmt.Sprintf("{ let columns = %s; let mut out = Vec::with_capacity(%d); for column in columns { out.push(%s); } out.try_into().map_err(|_| Error::new(__act_invalid_cast, \"array size\"))? }", value, cols, rowsOf("column"))
}

func buildRustRawStruct(component ComponentDefinition, s ComponentDefinitionStruct, natural bool, w LanguageWriter) error {
	name := rustTypeName(s.Name)
	raw := rustRawStructName(s.Name)
	invalidCast := rustErrorConst(component, "INVALIDCAST", 3)
	rl(w, fmt.Sprintf("/// %s as written by the library: enumerations are plain integers until they are checked.", name))
	rl(w, "#[doc(hidden)]")
	if natural {
		rl(w, "#[repr(C)]")
	} else {
		rl(w, "#[repr(C, packed)]")
	}
	rl(w, "#[derive(Copy, Clone)]")
	rl(w, fmt.Sprintf("pub struct %s {", raw))
	for _, m := range s.Members {
		member := m
		var memberType string
		switch {
		case m.Type == "enum":
			member.Type = "int32"
			t, err := rustStructMemberType(member)
			if err != nil {
				return err
			}
			memberType = t
		case m.Type == "struct" && rustStructNeedsRaw(component, m.Class):
			if ns, sn, ok := rustImportedClass(m.Class); ok {
				member.Class = ns + ":Raw" + sn
			} else {
				member.Class = "Raw" + m.Class
			}
			t, err := rustStructMemberType(member)
			if err != nil {
				return err
			}
			memberType = t
		default:
			t, err := rustStructMemberType(m)
			if err != nil {
				return err
			}
			memberType = t
		}
		rl(w, fmt.Sprintf("  pub %s: %s,", rustSnakeCase(m.Name), memberType))
	}
	rl(w, "}")
	rl(w, "")
	rl(w, fmt.Sprintf("impl %s {", raw))
	rl(w, "  #[doc(hidden)]")
	rl(w, "  #[allow(dead_code)]")
	rl(w, fmt.Sprintf("  pub fn into_checked(self) -> Result<%s> {", name))
	hasArray := false
	for _, m := range s.Members {
		if m.Rows > 1 || m.Columns > 1 {
			hasArray = true
		}
	}
	if hasArray {
		rl(w, fmt.Sprintf("    let __act_invalid_cast = %s;", invalidCast))
	}
	rl(w, fmt.Sprintf("    Ok(%s {", name))
	for _, m := range s.Members {
		field := rustSnakeCase(m.Name)
		rl(w, fmt.Sprintf("      %s: %s,", field, rustCheckedExpr(component, m, "self."+field)))
	}
	rl(w, "    })")
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")
	return nil
}

func buildRustFunctionTypes(component ComponentDefinition, w LanguageWriter) error {
	for _, functiontype := range component.Functions {
		types := []string{}
		for _, p := range functiontype.Params {
			cParams, err := generateCCPPParameter(p, "", functiontype.FunctionName, component.NameSpace, false)
			if err != nil {
				return err
			}
			for _, cParam := range cParams {
				types = append(types, rustTypeFromCParamType(cParam.ParamType, component))
			}
		}
		rl(w, fmt.Sprintf("/// %s", rustDoc(functiontype.FunctionDescription)))
		rl(w, "///")
		rl(w, "/// The function is called by the library and has to follow the C ABI: it cannot return a `Result`,")
		rl(w, "/// so failures have to be reported through the output parameters. It must not panic, as a panic")
		rl(w, "/// that would unwind into the library aborts the process.")
		rl(w, fmt.Sprintf("pub type %s = unsafe extern \"C\" fn(%s);", rustTypeName(functiontype.FunctionName), strings.Join(types, ", ")))
		rl(w, "")
	}
	return nil
}

type rustExport struct {
	field     string
	signature string
}

func rustExports(component ComponentDefinition) ([]rustExport, error) {
	NameSpace := component.NameSpace
	exports := []rustExport{}
	for _, method := range component.Global.Methods {
		types, err := rustCParamTypes(method, component, "Wrapper")
		if err != nil {
			return nil, err
		}
		exports = append(exports, rustExport{
			field:     GetCExportName(NameSpace, "Wrapper", method, true),
			signature: fmt.Sprintf("unsafe extern \"C\" fn(%s) -> i32", strings.Join(types, ", ")),
		})
	}
	for _, class := range component.Classes {
		for _, method := range class.Methods {
			types, err := rustCParamTypes(method, component, class.ClassName)
			if err != nil {
				return nil, err
			}
			types = append([]string{"Handle"}, types...)
			exports = append(exports, rustExport{
				field:     GetCExportName(NameSpace, class.ClassName, method, false),
				signature: fmt.Sprintf("unsafe extern \"C\" fn(%s) -> i32", strings.Join(types, ", ")),
			})
		}
	}
	return exports, nil
}

func buildRustApi(component ComponentDefinition, w LanguageWriter) error {
	NameSpace := component.NameSpace

	exports, err := rustExports(component)
	if err != nil {
		return err
	}

	rl(w, "/// Table of the functions exported by the library.")
	rl(w, "#[allow(non_snake_case)]")
	rl(w, "struct Api {")
	for _, e := range exports {
		rl(w, fmt.Sprintf("  %s: %s,", e.field, e.signature))
	}
	rl(w, "}")
	rl(w, "")
	rl(w, "impl Api {")
	rl(w, "  /// Loads all functions using a function that resolves the address of a symbol by its name.")
	rl(w, "  #[allow(clippy::missing_transmute_annotations)]")
	rl(w, "  unsafe fn load(lookup: impl Fn(&str) -> std::result::Result<*mut c_void, String>) -> Result<Self> {")
	rl(w, "    let load_symbol = |name: &str| -> Result<*mut c_void> {")
	rl(w, fmt.Sprintf("      lookup(name).map_err(|e| Error::new(%s, e))", rustErrorConst(component, "COULDNOTFINDLIBRARYEXPORT", 7)))
	rl(w, "    };")
	rl(w, "    Ok(Self {")
	for _, e := range exports {
		rl(w, fmt.Sprintf("      %s: mem::transmute(load_symbol(\"%s\")?),", e.field, e.field))
	}
	rl(w, "    })")
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")

	// Shared state of the wrapper and all instances that were created by it
	rl(w, "/// State shared by the wrapper and all instances created through it, so that the library")
	rl(w, "/// stays loaded for as long as any instance is alive.")
	rl(w, "struct Inner {")
	rl(w, "  api: Api,")
	rl(w, "  _lib: Option<Library>,")
	if len(component.Functions) > 0 {
		rl(w, "  /// closures registered as callbacks, kept alive until the wrapper and all instances are dropped")
		rl(w, "  #[allow(dead_code, clippy::type_complexity)]")
		rl(w, "  callbacks: Mutex<Vec<std::boxed::Box<dyn std::any::Any + Send>>>,")
	}
	for _, namespace := range rustImportedNamespaces(component) {
		rl(w, fmt.Sprintf("  imported_%s: Mutex<Option<%s::Wrapper>>,", strings.ToLower(namespace), strings.ToLower(namespace)))
	}
	rl(w, "}")
	rl(w, "")
	rl(w, "// The function table and the library handle are immutable after loading.")
	rl(w, "unsafe impl Send for Inner {}")
	rl(w, "unsafe impl Sync for Inner {}")
	rl(w, "")
	rl(w, "impl Inner {")
	rl(w, "  fn new(api: Api, lib: Option<Library>) -> Arc<Self> {")
	rl(w, "    Arc::new(Self {")
	rl(w, "      api,")
	rl(w, "      _lib: lib,")
	if len(component.Functions) > 0 {
		rl(w, "      callbacks: Mutex::new(Vec::new()),")
	}
	for _, namespace := range rustImportedNamespaces(component) {
		rl(w, fmt.Sprintf("      imported_%s: Mutex::new(None),", strings.ToLower(namespace)))
	}
	rl(w, "    })")
	rl(w, "  }")
	rl(w, "")
	for _, namespace := range rustImportedNamespaces(component) {
		lower := strings.ToLower(namespace)
		rl(w, fmt.Sprintf("  /// Wrapper of the imported component %s, available after it was injected.", namespace))
		rl(w, "  #[allow(dead_code)]")
		rl(w, fmt.Sprintf("  fn imported_%s(&self) -> Result<%s::Wrapper> {", lower, lower))
		rl(w, fmt.Sprintf("    let guard = self.imported_%s.lock().unwrap_or_else(|e| e.into_inner());", lower))
		rl(w, "    guard.clone().ok_or_else(|| {")
		rl(w, "      Error::new(")
		rl(w, fmt.Sprintf("        %s,", rustErrorConst(component, "COULDNOTLOADLIBRARY", 6)))
		rl(w, fmt.Sprintf("        \"the component %s has not been injected\",", namespace))
		rl(w, "      )")
		rl(w, "    })")
		rl(w, "  }")
		rl(w, "")
	}
	rl(w, "  fn check(&self, handle: Handle, code: i32) -> Result<()> {")
	rl(w, "    if code == 0 {")
	rl(w, "      return Ok(());")
	rl(w, "    }")
	rl(w, "    Err(Error::new(code, self.last_error_message(handle)))")
	rl(w, "  }")
	rl(w, "")
	rl(w, "  fn last_error_message(&self, handle: Handle) -> String {")
	errorMethod, ok := findRustGlobalMethod(component, component.Global.ErrorMethod)
	if ok && len(errorMethod.Params) == 3 &&
		errorMethod.Params[0].ParamType == "class" && errorMethod.Params[0].ParamPass == "in" &&
		errorMethod.Params[1].ParamType == "string" && errorMethod.Params[1].ParamPass != "in" &&
		errorMethod.Params[2].ParamType == "bool" && errorMethod.Params[2].ParamPass != "in" {
		exportName := GetCExportName(NameSpace, "Wrapper", errorMethod, true)
		rl(w, "    if handle.is_null() {")
		rl(w, "      return String::new();")
		rl(w, "    }")
		rl(w, "    let mut needed: u32 = 0;")
		rl(w, "    let mut has_error = false;")
		rl(w, fmt.Sprintf("    let code = unsafe { (self.api.%s)(handle, 0, &mut needed, ptr::null_mut(), &mut has_error) };", exportName))
		rl(w, "    if code != 0 || !has_error || needed == 0 {")
		rl(w, "      return String::new();")
		rl(w, "    }")
		rl(w, "    let mut buffer = vec![0u8; needed as usize];")
		rl(w, "    let mut filled: u32 = 0;")
		rl(w, fmt.Sprintf("    let code = unsafe { (self.api.%s)(handle, buffer.len() as u32, &mut filled, buffer.as_mut_ptr() as *mut c_char, &mut has_error) };", exportName))
		rl(w, "    if code != 0 || !has_error {")
		rl(w, "      return String::new();")
		rl(w, "    }")
		rl(w, "    string_from_buffer(&buffer, filled)")
	} else {
		rl(w, "    let _ = handle;")
		rl(w, "    String::new()")
	}
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")

	if component.isMultiThreadedEnv() {
		baseClass := component.baseClass()
		lockExport := GetCExportName(NameSpace, baseClass.ClassName, LockInstanceMethod(), false)
		unlockExport := GetCExportName(NameSpace, baseClass.ClassName, UnlockInstanceMethod(), false)
		rl(w, "/// Holds the lock of an instance of a class with a thread safety option for the duration of a call.")
		rl(w, "struct InstanceLock<'a> {")
		rl(w, "  inner: &'a Inner,")
		rl(w, "  handle: Handle,")
		rl(w, "}")
		rl(w, "")
		rl(w, "impl<'a> InstanceLock<'a> {")
		rl(w, "  fn new(inner: &'a Inner, handle: Handle) -> Result<Self> {")
		rl(w, fmt.Sprintf("    let code = unsafe { (inner.api.%s)(handle) };", lockExport))
		rl(w, "    inner.check(handle, code)?;")
		rl(w, "    Ok(Self { inner, handle })")
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
		rl(w, "impl Drop for InstanceLock<'_> {")
		rl(w, "  fn drop(&mut self) {")
		rl(w, fmt.Sprintf("    unsafe { (self.inner.api.%s)(self.handle) };", unlockExport))
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
	}
	return nil
}

// rustWriteFromRaw writes the constructor that lets another component create instances of this class.
func rustWriteFromRaw(component ComponentDefinition, w LanguageWriter) {
	rl(w, "  /// Creates an instance from a handle returned by the library behind `wrapper`. The instance takes over one")
	rl(w, "  /// reference of the handle. This is meant for bindings of components that import this component.")
	rl(w, "  ///")
	rl(w, "  /// # Safety")
	rl(w, "  /// The handle has to be a valid handle of this class that belongs to the library behind `wrapper`.")
	rl(w, "  #[doc(hidden)]")
	rl(w, "  pub unsafe fn from_raw(wrapper: &Wrapper, handle: Handle) -> Self {")
	rl(w, "    Self::from_handle(wrapper.inner.clone(), handle)")
	rl(w, "  }")
	if acquireMethod, ok := findRustGlobalMethod(component, component.Global.AcquireMethod); ok {
		exportName := GetCExportName(component.NameSpace, "Wrapper", acquireMethod, true)
		rl(w, "")
		rl(w, "  /// Creates an instance from a handle that is only borrowed, for example one that the library passes to a")
		rl(w, "  /// callback. A new reference is acquired, so the instance can be dropped without affecting the caller.")
		rl(w, "  ///")
		rl(w, "  /// # Safety")
		rl(w, "  /// The handle has to be a valid handle of this class that belongs to the library behind `wrapper`.")
		rl(w, "  /// The caller must ensure no other thread concurrently modifies the instance's reference count unless")
		rl(w, "  /// the library's reference counting is thread-safe.")
		rl(w, "  pub unsafe fn from_borrowed(wrapper: &Wrapper, handle: Handle) -> Result<Self> {")
		rl(w, "    let inner = &wrapper.inner;")
		rl(w, fmt.Sprintf("    let code = (inner.api.%s)(handle);", exportName))
		rl(w, "    inner.check(handle, code)?;")
		rl(w, "    Ok(Self::from_handle(inner.clone(), handle))")
		rl(w, "  }")
	}
}

// rustParentClassName returns the IDL name of the class a class derives from, or an empty string for the base class.
func rustParentClassName(component ComponentDefinition, class ComponentDefinitionClass) string {
	if class.ClassName == component.Global.BaseClassName {
		return ""
	}
	if len(class.ParentClass) > 0 {
		return class.ParentClass
	}
	return component.Global.BaseClassName
}

// rustParentClass returns the Rust name of the class a class derives from, or an empty string for the base class.
func rustParentClass(component ComponentDefinition, class ComponentDefinitionClass) string {
	return rustTypeName(rustParentClassName(component, class))
}

func findRustClass(component ComponentDefinition, name string) (ComponentDefinitionClass, bool) {
	for _, class := range component.Classes {
		if class.ClassName == name {
			return class, true
		}
	}
	return ComponentDefinitionClass{}, false
}

// rustHasClassTypeId tells whether the component allows to query the dynamic class of an instance.
func rustHasClassTypeId(component ComponentDefinition) bool {
	if len(component.Classes) == 0 || len(component.Global.BaseClassName) == 0 || len(component.Global.ClassTypeIdMethod) == 0 {
		return false
	}
	if _, ok := findRustClass(component, component.Global.BaseClassName); !ok {
		return false
	}
	return component.classTypeIdMethod().MethodName == component.Global.ClassTypeIdMethod
}

// rustAncestors returns the Rust names of all classes a class derives from, nearest parent first, ending with the base class.
func rustAncestors(component ComponentDefinition, class ComponentDefinitionClass) []string {
	ancestors := []string{}
	current := class
	for {
		parentName := rustParentClassName(component, current)
		if len(parentName) == 0 {
			return ancestors
		}
		ancestors = append(ancestors, rustTypeName(parentName))
		parent, ok := findRustClass(component, parentName)
		if !ok {
			return ancestors
		}
		current = parent
	}
}

// rustDescendants returns all classes that are derived from a class, directly or indirectly.
func rustDescendants(component ComponentDefinition, class ComponentDefinitionClass) []ComponentDefinitionClass {
	result := []ComponentDefinitionClass{}
	for _, candidate := range component.Classes {
		if candidate.ClassName == class.ClassName {
			continue
		}
		for _, ancestor := range rustAncestors(component, candidate) {
			if ancestor == rustTypeName(class.ClassName) {
				result = append(result, candidate)
				break
			}
		}
	}
	return result
}

// rustTypeIds returns the class type ids of a class and of all classes derived from it.
func rustTypeIds(component ComponentDefinition, class ComponentDefinitionClass) []string {
	ids := []string{}
	for _, candidate := range component.Classes {
		isDerived := candidate.ClassName == class.ClassName
		for _, ancestor := range rustAncestors(component, candidate) {
			if ancestor == rustTypeName(class.ClassName) {
				isDerived = true
			}
		}
		if isDerived {
			c := candidate
			id, _ := c.classTypeId(component.NameSpace)
			ids = append(ids, fmt.Sprintf("0x%016X", id))
		}
	}
	return ids
}

func buildRustClass(component ComponentDefinition, class ComponentDefinitionClass, w LanguageWriter) error {
	className := rustTypeName(class.ClassName)
	parent := rustParentClass(component, class)

	if len(class.ClassDescription) > 0 {
		rl(w, fmt.Sprintf("/// %s", rustDoc(class.ClassDescription)))
	} else {
		rl(w, fmt.Sprintf("/// %s class of the %s library.", className, component.NameSpace))
	}

	if len(parent) == 0 {
		rl(w, fmt.Sprintf("pub struct %s {", className))
		rl(w, "  inner: Arc<Inner>,")
		rl(w, "  handle: Handle,")
		rl(w, "}")
		rl(w, "")
		rl(w, fmt.Sprintf("impl %s {", className))
		rl(w, "  #[allow(dead_code)]")
		rl(w, "  fn from_handle(inner: Arc<Inner>, handle: Handle) -> Self {")
		rl(w, "    Self { inner, handle }")
		rl(w, "  }")
		rl(w, "")
		rustWriteFromRaw(component, w)
		rl(w, "")
		rl(w, "  fn inner_arc(&self) -> &Arc<Inner> {")
		rl(w, "    &self.inner")
		rl(w, "  }")
		rl(w, "")
		rl(w, "  /// Raw handle of the instance inside of the library.")
		rl(w, "  pub fn handle(&self) -> Handle {")
		rl(w, "    self.handle")
		rl(w, "  }")
	} else {
		rl(w, fmt.Sprintf("pub struct %s {", className))
		rl(w, fmt.Sprintf("  parent: %s,", parent))
		rl(w, "}")
		rl(w, "")
		rl(w, fmt.Sprintf("impl std::ops::Deref for %s {", className))
		rl(w, fmt.Sprintf("  type Target = %s;", parent))
		rl(w, "")
		rl(w, fmt.Sprintf("  fn deref(&self) -> &%s {", parent))
		rl(w, "    &self.parent")
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
		rl(w, fmt.Sprintf("impl %s {", className))
		rl(w, "  #[allow(dead_code)]")
		rl(w, "  fn from_handle(inner: Arc<Inner>, handle: Handle) -> Self {")
		rl(w, fmt.Sprintf("    Self { parent: %s::from_handle(inner, handle) }", parent))
		rl(w, "  }")
		rl(w, "")
		rustWriteFromRaw(component, w)
	}

	hasTypeId := rustHasClassTypeId(component)
	if hasTypeId {
		baseClassName := rustTypeName(component.Global.BaseClassName)
		classTypeIdMethodName := rustSnakeCase(component.Global.ClassTypeIdMethod)
		rl(w, "")
		if len(parent) == 0 {
			rl(w, fmt.Sprintf("  fn into_base(self) -> %s {", baseClassName))
			rl(w, "    self")
			rl(w, "  }")
			rl(w, "")
			rl(w, "  /// Tells whether the instance is of class `T` or of a class derived from it.")
			rl(w, "  pub fn is<T: Class>(&self) -> bool {")
			rl(w, fmt.Sprintf("    matches!(self.%s(), Ok(id) if T::TYPE_IDS.contains(&id))", classTypeIdMethodName))
			rl(w, "  }")
		} else {
			rl(w, fmt.Sprintf("  fn into_base(self) -> %s {", baseClassName))
			rl(w, "    self.parent.into_base()")
			rl(w, "  }")
		}
		rl(w, "")
		rl(w, "  /// Narrows the instance to class `T` if it is an instance of it, or returns it unchanged otherwise.")
		rl(w, fmt.Sprintf("  pub fn downcast<T: Class>(self) -> std::result::Result<T, %s> {", className))
		rl(w, "    if self.is::<T>() {")
		rl(w, "      Ok(T::from_base(self.into_base()))")
		rl(w, "    } else {")
		rl(w, "      Err(self)")
		rl(w, "    }")
		rl(w, "  }")
		if descendants := rustDescendants(component, class); len(descendants) > 0 {
			kindName := className + "Kind"
			rl(w, "")
			rl(w, "  /// Resolves the most specific class of the instance, to be used in a `match`.")
			rl(w, fmt.Sprintf("  pub fn into_kind(self) -> %s {", kindName))
			rl(w, fmt.Sprintf("    let id = match self.%s() {", classTypeIdMethodName))
			rl(w, "      Ok(id) => id,")
			rl(w, fmt.Sprintf("      Err(_) => return %s::Other(self),", kindName))
			rl(w, "    };")
			for _, d := range descendants {
				dn := rustTypeName(d.ClassName)
				rl(w, fmt.Sprintf("    if id == %s::TYPE_ID {", dn))
				rl(w, fmt.Sprintf("      return %s::%s(%s::from_base(self.into_base()));", kindName, dn, dn))
				rl(w, "    }")
			}
			rl(w, fmt.Sprintf("    %s::Other(self)", kindName))
			rl(w, "  }")
		}
	}

	for _, method := range class.Methods {
		rl(w, "")
		err := writeRustMethod(component, method, w, class.ClassName, false)
		if err != nil {
			return err
		}
	}
	rl(w, "}")
	rl(w, "")

	if hasTypeId {
		if descendants := rustDescendants(component, class); len(descendants) > 0 {
			rl(w, fmt.Sprintf("/// The most specific class of a `%s`, see `%s::into_kind`.", className, className))
			rl(w, fmt.Sprintf("pub enum %sKind {", className))
			for _, d := range descendants {
				rl(w, fmt.Sprintf("  %s(%s),", rustTypeName(d.ClassName), rustTypeName(d.ClassName)))
			}
			rl(w, fmt.Sprintf("  /// The instance is not of a more specific class (or the class is unknown to this binding)."))
			rl(w, fmt.Sprintf("  Other(%s),", className))
			rl(w, "}")
			rl(w, "")
		}
	}

	rl(w, fmt.Sprintf("impl fmt::Debug for %s {", className))
	rl(w, "  fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {")
	rl(w, fmt.Sprintf("    f.debug_struct(\"%s\").field(\"handle\", &self.handle()).finish()", className))
	rl(w, "  }")
	rl(w, "}")
	rl(w, "")

	if hasTypeId {
		// build the nested structure from the base class outwards
		ancestors := rustAncestors(component, class)
		expr := "base"
		for i := len(ancestors) - 2; i >= 0; i-- {
			expr = fmt.Sprintf("%s { parent: %s }", ancestors[i], expr)
		}
		if len(parent) != 0 {
			expr = fmt.Sprintf("%s { parent: %s }", className, expr)
		}
		rl(w, fmt.Sprintf("impl private::Sealed for %s {}", className))
		rl(w, "")
		rl(w, fmt.Sprintf("impl Class for %s {", className))
		rl(w, fmt.Sprintf("  const TYPE_IDS: &'static [u64] = &[%s];", strings.Join(rustTypeIds(component, class), ", ")))
		ownId, _ := class.classTypeId(component.NameSpace)
		rl(w, fmt.Sprintf("  const TYPE_ID: u64 = 0x%016X;", ownId))
		rl(w, "")
		rl(w, fmt.Sprintf("  fn from_base(base: %s) -> Self {", rustTypeName(component.Global.BaseClassName)))
		rl(w, "    "+expr)
		rl(w, "  }")
		rl(w, "}")
		rl(w, "")
	}

	if len(parent) == 0 {
		if releaseMethod, ok := findRustGlobalMethod(component, component.Global.ReleaseMethod); ok {
			exportName := GetCExportName(component.NameSpace, "Wrapper", releaseMethod, true)
			rl(w, fmt.Sprintf("impl Drop for %s {", className))
			rl(w, "  fn drop(&mut self) {")
			rl(w, "    if !self.handle.is_null() {")
			rl(w, fmt.Sprintf("      let _ = unsafe { (self.inner.api.%s)(self.handle) };", exportName))
			rl(w, "    }")
			rl(w, "  }")
			rl(w, "}")
			rl(w, "")
		}
	}
	return nil
}

func buildRustWrapper(component ComponentDefinition, w LanguageWriter) error {
	rl(w, fmt.Sprintf("/// Entry point to the %s library. Loads the shared library and gives access to its global functions.", component.NameSpace))
	rl(w, "#[derive(Clone)]")
	rl(w, "pub struct Wrapper {")
	rl(w, "  inner: Arc<Inner>,")
	rl(w, "}")
	rl(w, "")
	rl(w, "impl Wrapper {")
	rl(w, "  /// Loads the library from the given path.")
	rl(w, "  pub fn new(library_path: &str) -> Result<Self> {")
	rl(w, "    let lib = unsafe { Library::new(library_path) }")
	rl(w, fmt.Sprintf("      .map_err(|e| Error::new(%s, e))?;", rustErrorConst(component, "COULDNOTLOADLIBRARY", 6)))
	rl(w, "    let api = unsafe { Api::load(|name| lib.get(name)) }?;")
	rl(w, "    let wrapper = Self { inner: Inner::new(api, Some(lib)) };")
	if len(component.Global.VersionMethod) > 0 {
		rl(w, "    wrapper.check_binary_version()?;")
	}
	rl(w, "    Ok(wrapper)")
	rl(w, "  }")
	if len(component.Global.SymbolLookupMethod) > 0 {
		rl(w, "")
		rl(w, "  /// Creates a wrapper that resolves the functions of the library through the address of its symbol lookup")
		rl(w, "  /// method, as returned by `get_symbol_lookup_method`. This is used to inject a component into another one.")
		rl(w, "  /// The library that provides the symbol lookup method has to stay loaded for as long as the wrapper is used.")
		rl(w, "  ///")
		rl(w, "  /// # Safety")
		rl(w, "  /// `symbol_lookup_method` must be the address of a valid symbol lookup method of a compatible library")
		rl(w, "  /// (`int32 fn(const char*, void**)`), and that library must outlive the wrapper and all objects created from it.")
		rl(w, "  pub unsafe fn from_symbol_lookup_method(symbol_lookup_method: *mut c_void) -> Result<Self> {")
		rl(w, "    if symbol_lookup_method.is_null() {")
		rl(w, fmt.Sprintf("      return Err(Error::new(%s, \"the symbol lookup method is null\"));", rustErrorConst(component, "INVALIDPARAM", 2)))
		rl(w, "    }")
		rl(w, "    type SymbolLookup = unsafe extern \"C\" fn(*const c_char, *mut *mut c_void) -> i32;")
		rl(w, "    let lookup: SymbolLookup = mem::transmute::<*mut c_void, SymbolLookup>(symbol_lookup_method);")
		rl(w, "    let api = unsafe {")
		rl(w, "      Api::load(|name| {")
		rl(w, "        let cname = CString::new(name).map_err(|_| \"symbol contains NUL\".to_string())?;")
		rl(w, "        let mut address: *mut c_void = ptr::null_mut();")
		rl(w, "        let code = lookup(cname.as_ptr(), &mut address);")
		rl(w, "        if code != 0 || address.is_null() {")
		rl(w, "          Err(format!(\"could not find the symbol {} (error {})\", name, code))")
		rl(w, "        } else {")
		rl(w, "          Ok(address)")
		rl(w, "        }")
		rl(w, "      })")
		rl(w, "    }?;")
		rl(w, "    let wrapper = Self { inner: Inner::new(api, None) };")
		if len(component.Global.VersionMethod) > 0 {
			rl(w, "    wrapper.check_binary_version()?;")
		}
		rl(w, "    Ok(wrapper)")
		rl(w, "  }")
	}
	if len(component.Global.VersionMethod) > 0 {
		rl(w, "")
		rl(w, "  /// Checks that the loaded library is compatible with the version this binding was generated for.")
		rl(w, "  #[allow(clippy::absurd_extreme_comparisons)]")
		rl(w, "  fn check_binary_version(&self) -> Result<()> {")
		rl(w, fmt.Sprintf("    const BINDING_VERSION_MAJOR: u32 = %d;", majorVersion(component.Version)))
		rl(w, fmt.Sprintf("    const BINDING_VERSION_MINOR: u32 = %d;", minorVersion(component.Version)))
		rl(w, fmt.Sprintf("    let (major, minor, _micro) = self.%s()?;", rustSnakeCase(component.Global.VersionMethod)))
		rl(w, "    if major != BINDING_VERSION_MAJOR || minor < BINDING_VERSION_MINOR {")
		rl(w, fmt.Sprintf("      return Err(Error::new(%s, \"the loaded library is not compatible with this binding\"));", rustErrorConst(component, "INCOMPATIBLEBINARYVERSION", 8)))
		rl(w, "    }")
		rl(w, "    Ok(())")
		rl(w, "  }")
	}
	for _, method := range component.Global.Methods {
		rl(w, "")
		err := writeRustMethod(component, method, w, "Wrapper", true)
		if err != nil {
			return err
		}
	}
	if len(component.Global.InjectionMethod) > 0 && len(component.ImportComponents) > 0 {
		for _, namespace := range rustImportedNamespaces(component) {
			imported, ok := component.ImportedComponentDefinitions[namespace]
			if !ok || len(imported.Global.SymbolLookupMethod) == 0 {
				continue
			}
			lower := strings.ToLower(namespace)
			rl(w, "")
			rl(w, fmt.Sprintf("  /// Injects the component %s. The wrapper is kept alive for as long as this wrapper is used.", namespace))
			rl(w, fmt.Sprintf("  pub fn inject_%s(&self, component: &%s::Wrapper) -> Result<()> {", lower, lower))
			rl(w, fmt.Sprintf("    let lookup = component.%s()?;", rustSnakeCase(imported.Global.SymbolLookupMethod)))
			rl(w, "    // the lookup method comes from a live wrapper, which is stored below")
			rl(w, fmt.Sprintf("    unsafe { self.%s(\"%s\", lookup)? };", rustSnakeCase(component.Global.InjectionMethod), namespace))
			rl(w, fmt.Sprintf("    *self.inner.imported_%s.lock().unwrap_or_else(|e| e.into_inner()) = Some(component.clone());", lower))
			rl(w, "    Ok(())")
			rl(w, "  }")
		}
	}
	rl(w, "}")
	return nil
}

// rustWrapHandle returns the expression that turns a handle returned by the library into an instance of a class.
// Classes of imported components are created through the wrapper of the component they belong to.
func rustWrapHandle(paramClass string, handle string) string {
	if namespace, name, ok := rustImportedClass(paramClass); ok {
		lower := strings.ToLower(namespace)
		return fmt.Sprintf("unsafe { %s::%s::from_raw(&__act_inner.imported_%s()?, %s) }", lower, name, lower, handle)
	}
	return fmt.Sprintf("%s::from_handle(__act_inner.clone(), %s)", rustTypeName(paramClass), handle)
}

// writeRustMethod writes the safe wrapper of a method of the C ABI.
// rustCallbackSpec describes how the library calls a function type and how that call is passed on to a Rust closure.
type rustCallbackSpec struct {
	cParams       []string // parameters of the extern "C" trampoline
	closureArgs   []string // types of the arguments of the closure
	closureNames  []string // names of the arguments of the closure
	conversions   []string // statements that build the closure arguments from the C parameters
	callArgs      []string // expressions passed to the closure
	returnTypes   []string // types the closure returns
	outPointers   []string // C parameters the returned values are written to
	outEnums      []string // class of the enumeration of an output, or an empty string
	userDataName  string
	usesClassArgs bool
}

// rustCallbackSpecFor maps a function type to a closure. Function types that carry something that cannot be
// expressed safely (arrays or strings returned to the library, structs, several untyped pointers) are not supported,
// as are function types without a pointer for user data, because a closure needs somewhere to be passed through.
func rustCallbackSpecFor(component ComponentDefinition, functiontype ComponentDefinitionFunctionType) (rustCallbackSpec, bool) {
	spec := rustCallbackSpec{}
	_, hasAcquire := findRustGlobalMethod(component, component.Global.AcquireMethod)
	for _, p := range functiontype.Params {
		name := rustSnakeCase(p.ParamName)
		class := rustTypeName(p.ParamClass)
		if _, _, imported := rustImportedClass(p.ParamClass); imported {
			return spec, false
		}
		switch p.ParamPass {
		case "in":
			switch p.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "bool", "single", "double":
				tp, _ := rustBasicType(p.ParamType)
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: %s", name, tp))
				spec.closureArgs = append(spec.closureArgs, tp)
				spec.closureNames = append(spec.closureNames, name)
				spec.callArgs = append(spec.callArgs, name)
			case "enum":
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: i32", name))
				spec.closureArgs = append(spec.closureArgs, class)
				spec.closureNames = append(spec.closureNames, name)
				spec.conversions = append(spec.conversions, fmt.Sprintf("let %s = match %s::from_raw(%s) { Ok(value) => value, Err(_) => return };", name, class, name))
				spec.callArgs = append(spec.callArgs, name)
			case "string":
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: *const c_char", name))
				spec.closureArgs = append(spec.closureArgs, "&str")
				spec.closureNames = append(spec.closureNames, name)
				spec.conversions = append(spec.conversions, fmt.Sprintf("let %s = if %s.is_null() { std::borrow::Cow::Borrowed(\"\") } else { std::ffi::CStr::from_ptr(%s).to_string_lossy() };", name, name, name))
				spec.callArgs = append(spec.callArgs, "&"+name)
			case "class":
				if !hasAcquire {
					return spec, false
				}
				spec.usesClassArgs = true
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: Handle", name))
				spec.closureArgs = append(spec.closureArgs, "&"+class)
				spec.closureNames = append(spec.closureNames, name)
				spec.conversions = append(spec.conversions, fmt.Sprintf("let %s = match %s::from_borrowed(&__act_cb_wrapper, %s) { Ok(value) => value, Err(_) => return };", name, class, name))
				spec.callArgs = append(spec.callArgs, "&"+name)
			case "basicarray":
				tp, err := rustBasicType(p.ParamClass)
				if err != nil || p.ParamClass == "pointer" {
					return spec, false
				}
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s_size: u64", name), fmt.Sprintf("%s_data: *const %s", name, tp))
				spec.closureArgs = append(spec.closureArgs, "&["+tp+"]")
				spec.closureNames = append(spec.closureNames, name)
				spec.conversions = append(spec.conversions, fmt.Sprintf("let %s: &[%s] = if %s_data.is_null() || %s_size == 0 { &[] } else { std::slice::from_raw_parts(%s_data, %s_size as usize) };", name, tp, name, name, name, name))
				spec.callArgs = append(spec.callArgs, name)
			case "pointer":
				if spec.userDataName != "" {
					return spec, false
				}
				spec.userDataName = name
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: *mut c_void", name))
			default:
				return spec, false
			}
		case "out", "return":
			switch p.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "bool", "single", "double":
				tp, _ := rustBasicType(p.ParamType)
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: *mut %s", name, tp))
				spec.returnTypes = append(spec.returnTypes, tp)
				spec.outPointers = append(spec.outPointers, name)
				spec.outEnums = append(spec.outEnums, "")
			case "enum":
				spec.cParams = append(spec.cParams, fmt.Sprintf("%s: *mut i32", name))
				spec.returnTypes = append(spec.returnTypes, class)
				spec.outPointers = append(spec.outPointers, name)
				spec.outEnums = append(spec.outEnums, class)
			default:
				return spec, false
			}
		default:
			return spec, false
		}
	}
	return spec, spec.userDataName != ""
}

// rustClosureType is the type of the closure for a function type, without the bounds.
func (spec rustCallbackSpec) closureType() string {
	result := fmt.Sprintf("FnMut(%s)", strings.Join(spec.closureArgs, ", "))
	switch len(spec.returnTypes) {
	case 0:
	case 1:
		result += " -> " + spec.returnTypes[0]
	default:
		result += fmt.Sprintf(" -> (%s)", strings.Join(spec.returnTypes, ", "))
	}
	return result
}

// rustCallbackMethodSpecs returns the specifications of the function type parameters of a method when the method can
// be offered with closures: it needs at least one function type and one pointer for user data, which is handed to
// every callback of the method.
func rustCallbackMethodSpecs(component ComponentDefinition, method ComponentDefinitionMethod) (map[string]rustCallbackSpec, string, bool) {
	specs := map[string]rustCallbackSpec{}
	userData := ""
	for _, p := range method.Params {
		switch {
		case p.ParamPass == "in" && p.ParamType == "functiontype":
			var found *ComponentDefinitionFunctionType
			for i := range component.Functions {
				if component.Functions[i].FunctionName == p.ParamClass {
					found = &component.Functions[i]
				}
			}
			if found == nil {
				return nil, "", false
			}
			spec, ok := rustCallbackSpecFor(component, *found)
			if !ok {
				return nil, "", false
			}
			specs[p.ParamName] = spec
		case p.ParamPass == "in" && p.ParamType == "pointer":
			if userData != "" {
				return nil, "", false
			}
			userData = p.ParamName
		}
	}
	if len(specs) == 0 || userData == "" {
		return nil, "", false
	}
	return specs, userData, true
}

type rustCallbackMode int

const (
	rustCallbackNone rustCallbackMode = iota // plain function, unsafe if it takes raw pointers or callbacks
	rustCallbackRaw                          // the unsafe function with the C ABI callbacks, next to a closure variant
	rustCallbackSafe                         // closures instead of callbacks and user data
)

// writeRustMethod writes a method. Methods that take callbacks and a pointer for user data are written twice: with
// closures, which is safe, and as an unsafe function with the callbacks of the C ABI, suffixed with _raw.
func rustCallbackWrite(spec rustCallbackSpec, index int, value string) string {
	pointer := spec.outPointers[index]
	if spec.outEnums[index] != "" {
		value += " as i32"
	}
	return fmt.Sprintf("  if !%s.is_null() { *%s = %s; }", pointer, pointer, value)
}

func writeRustMethod(component ComponentDefinition, method ComponentDefinitionMethod, w LanguageWriter, className string, isGlobal bool) error {
	if method.MethodName != component.Global.InjectionMethod {
		if _, _, ok := rustCallbackMethodSpecs(component, method); ok {
			if err := writeRustMethodMode(component, method, w, className, isGlobal, rustCallbackSafe); err != nil {
				return err
			}
			rl(w, "")
			return writeRustMethodMode(component, method, w, className, isGlobal, rustCallbackRaw)
		}
	}
	return writeRustMethodMode(component, method, w, className, isGlobal, rustCallbackNone)
}

func writeRustMethodMode(component ComponentDefinition, method ComponentDefinitionMethod, w LanguageWriter, className string, isGlobal bool, mode rustCallbackMode) error {
	var callbackSpecs map[string]rustCallbackSpec
	callbackUserData := ""
	if mode != rustCallbackNone {
		callbackSpecs, callbackUserData, _ = rustCallbackMethodSpecs(component, method)
	}
	NameSpace := component.NameSpace
	exportName := GetCExportName(NameSpace, className, method, isGlobal)

	var parameters []string
	var declarations []string
	var callArgs []string
	var initCallArgs []string
	var initLines []string
	var postLines []string
	var rawParams []string
	var returnTypes []string
	var returnValues []string
	var inDocs []string
	var outDocs []string
	requiresInitCall := false

	invalidParam := rustErrorConst(component, "INVALIDPARAM", 2)

	for _, param := range method.Params {
		name := rustSnakeCase(param.ParamName)
		class := rustTypeName(param.ParamClass)
		doc := rustDoc(param.ParamDescription)

		if mode == rustCallbackSafe && param.ParamPass == "in" {
			if param.ParamName == callbackUserData {
				// the closures carry the user data
				callArgs = append(callArgs, "__act_cb_user_data")
				initCallArgs = append(initCallArgs, "__act_cb_user_data")
				continue
			}
			if spec, ok := callbackSpecs[param.ParamName]; ok {
				inDocs = append(inDocs, fmt.Sprintf("/// * `%s` - %s The closure is kept alive for as long as the wrapper exists.", name, doc))
				bound := spec.closureType()
				parameters = append(parameters, fmt.Sprintf("%s: impl %s + Send + 'static", name, bound))
				callArgs = append(callArgs, "__act_"+name+"_trampoline")
				initCallArgs = append(initCallArgs, "__act_"+name+"_trampoline")
				continue
			}
		}

		switch param.ParamPass {
		case "in":
			inDocs = append(inDocs, fmt.Sprintf("/// * `%s` - %s", name, doc))
			switch param.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "bool", "single", "double", "pointer":
				tp, _ := rustBasicType(param.ParamType)
				if param.ParamType == "pointer" {
					rawParams = append(rawParams, name)
				}
				parameters = append(parameters, fmt.Sprintf("%s: %s", name, tp))
				callArgs = append(callArgs, name)
				initCallArgs = append(initCallArgs, name)
			case "string":
				parameters = append(parameters, fmt.Sprintf("%s: &str", name))
				declarations = append(declarations, fmt.Sprintf("let __act_c_%s = CString::new(%s)", name, name))
				declarations = append(declarations, fmt.Sprintf("  .map_err(|_| Error::new(%s, \"the string parameter %s contains a NUL byte\"))?;", invalidParam, name))
				callArgs = append(callArgs, fmt.Sprintf("__act_c_%s.as_ptr()", name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("__act_c_%s.as_ptr()", name))
			case "enum":
				parameters = append(parameters, fmt.Sprintf("%s: %s", name, class))
				callArgs = append(callArgs, fmt.Sprintf("%s as i32", name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("%s as i32", name))
			case "struct":
				parameters = append(parameters, fmt.Sprintf("%s: &%s", name, class))
				callArgs = append(callArgs, name)
				initCallArgs = append(initCallArgs, name)
			case "basicarray":
				tp, err := rustBasicType(class)
				if err != nil {
					return fmt.Errorf("%v for %s.%s (%s)", err, className, method.MethodName, param.ParamName)
				}
				parameters = append(parameters, fmt.Sprintf("%s: &[%s]", name, tp))
				callArgs = append(callArgs, fmt.Sprintf("%s.len() as u64, %s.as_ptr()", name, name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("%s.len() as u64, %s.as_ptr()", name, name))
			case "structarray":
				parameters = append(parameters, fmt.Sprintf("%s: &[%s]", name, class))
				callArgs = append(callArgs, fmt.Sprintf("%s.len() as u64, %s.as_ptr()", name, name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("%s.len() as u64, %s.as_ptr()", name, name))
			case "class":
				parameters = append(parameters, fmt.Sprintf("%s: &%s", name, class))
				callArgs = append(callArgs, fmt.Sprintf("%s.handle()", name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("%s.handle()", name))
			case "optionalclass":
				parameters = append(parameters, fmt.Sprintf("%s: Option<&%s>", name, class))
				callArgs = append(callArgs, fmt.Sprintf("%s.map_or(ptr::null_mut(), |c| c.handle())", name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("%s.map_or(ptr::null_mut(), |c| c.handle())", name))
			case "functiontype":
				rawParams = append(rawParams, name)
				parameters = append(parameters, fmt.Sprintf("%s: %s", name, class))
				callArgs = append(callArgs, name)
				initCallArgs = append(initCallArgs, name)
			default:
				return fmt.Errorf("invalid method parameter type \"%s\" for %s.%s (%s)", param.ParamType, className, method.MethodName, param.ParamName)
			}

		case "out", "return":
			outDocs = append(outDocs, fmt.Sprintf("/// * `%s` - %s", name, doc))
			outVar := "__act_out_" + name
			switch param.ParamType {
			case "uint8", "uint16", "uint32", "uint64", "int8", "int16", "int32", "int64", "bool", "single", "double", "pointer":
				tp, _ := rustBasicType(param.ParamType)
				declarations = append(declarations, fmt.Sprintf("let mut %s: %s = %s;", outVar, tp, rustZeroValue(param.ParamType)))
				callArgs = append(callArgs, fmt.Sprintf("&mut %s", outVar))
				initCallArgs = append(initCallArgs, fmt.Sprintf("&mut %s", outVar))
				returnTypes = append(returnTypes, tp)
				returnValues = append(returnValues, outVar)
			case "enum":
				declarations = append(declarations, fmt.Sprintf("let mut %s: i32 = 0;", outVar))
				callArgs = append(callArgs, fmt.Sprintf("&mut %s", outVar))
				initCallArgs = append(initCallArgs, fmt.Sprintf("&mut %s", outVar))
				returnTypes = append(returnTypes, class)
				returnValues = append(returnValues, fmt.Sprintf("%s::from_raw(%s)?", class, outVar))
			case "struct":
				if rustStructNeedsRaw(component, param.ParamClass) {
					raw := rustRawStructName(param.ParamClass)
					declarations = append(declarations, fmt.Sprintf("let mut %s: %s = unsafe { mem::zeroed() };", outVar, raw))
					callArgs = append(callArgs, fmt.Sprintf("(&mut %s as *mut %s).cast::<%s>()", outVar, raw, class))
					initCallArgs = append(initCallArgs, fmt.Sprintf("(&mut %s as *mut %s).cast::<%s>()", outVar, raw, class))
					returnTypes = append(returnTypes, class)
					returnValues = append(returnValues, fmt.Sprintf("%s.into_checked()?", outVar))
				} else {
					declarations = append(declarations, fmt.Sprintf("let mut %s: %s = unsafe { mem::zeroed() };", outVar, class))
					callArgs = append(callArgs, fmt.Sprintf("&mut %s", outVar))
					initCallArgs = append(initCallArgs, fmt.Sprintf("&mut %s", outVar))
					returnTypes = append(returnTypes, class)
					returnValues = append(returnValues, outVar)
				}
			case "string":
				requiresInitCall = true
				declarations = append(declarations, fmt.Sprintf("let mut __act_needed_%s: u32 = 0;", name))
				declarations = append(declarations, fmt.Sprintf("let mut __act_filled_%s: u32 = 0;", name))
				declarations = append(declarations, fmt.Sprintf("let mut __act_buffer_%s: Vec<u8> = Vec::new();", name))
				initCallArgs = append(initCallArgs, fmt.Sprintf("0, &mut __act_needed_%s, ptr::null_mut()", name))
				initLines = append(initLines, fmt.Sprintf("__act_buffer_%s.resize(__act_needed_%s as usize, 0);", name, name))
				callArgs = append(callArgs, fmt.Sprintf("__act_buffer_%s.len() as u32, &mut __act_filled_%s, __act_buffer_%s.as_mut_ptr() as *mut c_char", name, name, name))
				returnTypes = append(returnTypes, "String")
				returnValues = append(returnValues, fmt.Sprintf("string_from_buffer(&__act_buffer_%s, __act_filled_%s)", name, name))
			case "basicarray", "structarray":
				var elementType, zero string
				bufferType, bufferPtr, resultExpr := "", "", ""
				if param.ParamType == "basicarray" {
					tp, err := rustBasicType(class)
					if err != nil {
						return fmt.Errorf("%v for %s.%s (%s)", err, className, method.MethodName, param.ParamName)
					}
					elementType = tp
					zero = "Default::default()"
					if class == "pointer" {
						zero = "ptr::null_mut()"
					}
				} else {
					elementType = class
					zero = "unsafe { mem::zeroed() }"
					if rustStructNeedsRaw(component, param.ParamClass) {
						bufferType = rustRawStructName(param.ParamClass)
						bufferPtr = fmt.Sprintf(".cast::<%s>()", class)
						if _, _, imported := rustImportedClass(param.ParamClass); imported {
							resultExpr = ".into_iter().map(|v| v.into_checked().map_err(Error::from)).collect::<Result<Vec<_>>>()?"
						} else {
							resultExpr = fmt.Sprintf(".into_iter().map(%s::into_checked).collect::<Result<Vec<_>>>()?", bufferType)
						}
					}
				}
				if bufferType == "" {
					bufferType = elementType
				}
				requiresInitCall = true
				declarations = append(declarations, fmt.Sprintf("let mut __act_needed_%s: u64 = 0;", name))
				declarations = append(declarations, fmt.Sprintf("let mut __act_buffer_%s: Vec<%s> = Vec::new();", name, bufferType))
				initCallArgs = append(initCallArgs, fmt.Sprintf("0, &mut __act_needed_%s, ptr::null_mut()", name))
				initLines = append(initLines, fmt.Sprintf("__act_buffer_%s.resize(__act_needed_%s as usize, %s);", name, name, zero))
				callArgs = append(callArgs, fmt.Sprintf("__act_buffer_%s.len() as u64, &mut __act_needed_%s, __act_buffer_%s.as_mut_ptr()%s", name, name, name, bufferPtr))
				postLines = append(postLines, fmt.Sprintf("__act_buffer_%s.truncate(__act_needed_%s as usize);", name, name))
				returnTypes = append(returnTypes, fmt.Sprintf("Vec<%s>", elementType))
				returnValues = append(returnValues, fmt.Sprintf("__act_buffer_%s%s", name, resultExpr))
			case "class":
				declarations = append(declarations, fmt.Sprintf("let mut %s: Handle = ptr::null_mut();", outVar))
				callArgs = append(callArgs, fmt.Sprintf("&mut %s", outVar))
				initCallArgs = append(initCallArgs, fmt.Sprintf("&mut %s", outVar))
				returnTypes = append(returnTypes, class)
				returnValues = append(returnValues, rustWrapHandle(param.ParamClass, outVar))
			case "optionalclass":
				declarations = append(declarations, fmt.Sprintf("let mut %s: Handle = ptr::null_mut();", outVar))
				callArgs = append(callArgs, fmt.Sprintf("&mut %s", outVar))
				initCallArgs = append(initCallArgs, fmt.Sprintf("&mut %s", outVar))
				returnTypes = append(returnTypes, fmt.Sprintf("Option<%s>", class))
				returnValues = append(returnValues, fmt.Sprintf("if %s.is_null() { None } else { Some(%s) }", outVar, rustWrapHandle(param.ParamClass, outVar)))
			default:
				return fmt.Errorf("invalid method parameter type \"%s\" for %s.%s (%s)", param.ParamType, className, method.MethodName, param.ParamName)
			}

		default:
			return fmt.Errorf("invalid method parameter passing \"%s\" for %s.%s (%s)", param.ParamPass, className, method.MethodName, param.ParamName)
		}
	}

	if mode == rustCallbackSafe {
		names := []string{}
		for _, param := range method.Params {
			if _, ok := callbackSpecs[param.ParamName]; ok {
				names = append(names, param.ParamName)
			}
		}
		usesClasses := false
		for _, n := range names {
			usesClasses = usesClasses || callbackSpecs[n].usesClassArgs
		}
		declarations = append(declarations, "#[allow(clippy::type_complexity)]")
		declarations = append(declarations, "struct CallbackState {")
		if usesClasses {
			declarations = append(declarations, "  inner: std::sync::Weak<Inner>,")
		}
		for _, n := range names {
			declarations = append(declarations, fmt.Sprintf("  %s: Mutex<std::boxed::Box<dyn %s + Send>>,", rustSnakeCase(n), callbackSpecs[n].closureType()))
		}
		declarations = append(declarations, "}")
		for _, n := range names {
			spec := callbackSpecs[n]
			field := rustSnakeCase(n)
			declarations = append(declarations, fmt.Sprintf("unsafe extern \"C\" fn __act_%s_trampoline(%s) {", field, strings.Join(spec.cParams, ", ")))
			declarations = append(declarations, fmt.Sprintf("  if %s.is_null() { return; }", spec.userDataName))
			declarations = append(declarations, fmt.Sprintf("  let __act_cb_state = &*(%s as *const CallbackState);", spec.userDataName))
			if spec.usesClassArgs {
				declarations = append(declarations, "  let __act_cb_inner = match __act_cb_state.inner.upgrade() { Some(inner) => inner, None => return };")
				declarations = append(declarations, "  let __act_cb_wrapper = Wrapper { inner: __act_cb_inner };")
			}
			for _, c := range spec.conversions {
				declarations = append(declarations, "  "+c)
			}
			declarations = append(declarations, "  let __act_cb_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {")
			declarations = append(declarations, fmt.Sprintf("    let mut __act_callback = __act_cb_state.%s.lock().unwrap_or_else(|e| e.into_inner());", field))
			declarations = append(declarations, fmt.Sprintf("    (*__act_callback)(%s)", strings.Join(spec.callArgs, ", ")))
			declarations = append(declarations, "  }));")
			declarations = append(declarations, "  // a panic must not unwind into the library")
			if len(spec.outPointers) == 0 {
				declarations = append(declarations, "  if __act_cb_result.is_err() { std::process::abort(); }")
			} else {
				declarations = append(declarations, "  let __act_cb_values = match __act_cb_result { Ok(values) => values, Err(_) => std::process::abort() };")
			}
			switch len(spec.outPointers) {
			case 0:
			case 1:
				declarations = append(declarations, rustCallbackWrite(spec, 0, "__act_cb_values"))
			default:
				for i := range spec.outPointers {
					declarations = append(declarations, rustCallbackWrite(spec, i, fmt.Sprintf("__act_cb_values.%d", i)))
				}
			}
			declarations = append(declarations, "}")
		}
		fields := []string{}
		if usesClasses {
			fields = append(fields, "inner: Arc::downgrade(__act_inner)")
		}
		for _, n := range names {
			fields = append(fields, fmt.Sprintf("%s: Mutex::new(std::boxed::Box::new(%s))", rustSnakeCase(n), rustSnakeCase(n)))
		}
		declarations = append(declarations, fmt.Sprintf("let __act_cb_state = std::boxed::Box::new(CallbackState { %s });", strings.Join(fields, ", ")))
		declarations = append(declarations, "let __act_cb_user_data = (&*__act_cb_state as *const CallbackState) as *mut c_void;")
		postLines = append(postLines, "__act_inner.callbacks.lock().unwrap_or_else(|e| e.into_inner()).push(__act_cb_state as std::boxed::Box<dyn std::any::Any + Send>);")
	}

	isUnsafe := false
	safetyDoc := ""
	if len(rawParams) > 0 {
		isUnsafe = true
	}
	if isGlobal && len(component.Global.AcquireMethod) > 0 && method.MethodName == component.Global.AcquireMethod {
		isUnsafe = true
		safetyDoc = "Increments the reference count of an instance without locking it. The caller must ensure no other thread concurrently modifies the instance's reference count and must pair it with a matching release."
	}
	if isGlobal && len(component.Global.ReleaseMethod) > 0 && method.MethodName == component.Global.ReleaseMethod {
		isUnsafe = true
		safetyDoc = "Decrements the reference count of an instance that is still owned by Rust and will be released again on drop. Only call this if a matching extra reference was previously acquired."
	}
	if !isGlobal && component.isMultiThreadedEnv() {
		if method.MethodName == LockInstanceMethod().MethodName {
			isUnsafe = true
			safetyDoc = "Locks the instance's internal mutex directly. The caller must not already hold the lock on this thread and must pair it with the corresponding unlock call."
		} else if method.MethodName == UnlockInstanceMethod().MethodName {
			isUnsafe = true
			safetyDoc = "Unlocks the instance's internal mutex directly. The caller must currently hold the lock on this thread."
		}
	}
	if isGlobal && len(method.MethodName) > 0 && method.MethodName == component.Global.InjectionMethod && len(component.ImportComponents) > 0 {
		namespaceParam, symbolParam := "", ""
		for _, p := range method.Params {
			if p.ParamType == "string" && namespaceParam == "" {
				namespaceParam = rustSnakeCase(p.ParamName)
			}
			if p.ParamType == "pointer" && symbolParam == "" {
				symbolParam = rustSnakeCase(p.ParamName)
			}
		}
		if namespaceParam != "" && symbolParam != "" {
			couldNotLoad := rustErrorConst(component, "COULDNOTLOADLIBRARY", 6)
			postLines = append(postLines, fmt.Sprintf("match %s {", namespaceParam))
			for _, namespace := range rustImportedNamespaces(component) {
				lower := strings.ToLower(namespace)
				postLines = append(postLines, fmt.Sprintf("  \"%s\" => {", namespace))
				postLines = append(postLines, fmt.Sprintf("    let mut __act_slot = __act_inner.imported_%s.lock().unwrap_or_else(|e| e.into_inner());", lower))
				postLines = append(postLines, "    if __act_slot.is_some() {")
				postLines = append(postLines, fmt.Sprintf("      return Err(Error::new(%s, \"the component %s has already been injected\"));", couldNotLoad, namespace))
				postLines = append(postLines, "    }")
				postLines = append(postLines, fmt.Sprintf("    *__act_slot = Some(unsafe { %s::Wrapper::from_symbol_lookup_method(%s) }?);", lower, symbolParam))
				postLines = append(postLines, "  }")
			}
			postLines = append(postLines, fmt.Sprintf("  _ => return Err(Error::new(%s, format!(\"unknown namespace {}\", %s))),", couldNotLoad, namespaceParam))
			postLines = append(postLines, "}")
			isUnsafe = true
			safetyDoc = "The symbol lookup method must be valid for the imported component, and its library must stay loaded for as long as this wrapper is used. Prefer the safe `inject_*` functions."
		}
	}

	var returnType, returnExpr string
	switch len(returnTypes) {
	case 0:
		returnType = "()"
		returnExpr = "Ok(())"
	case 1:
		returnType = returnTypes[0]
		returnExpr = fmt.Sprintf("Ok(%s)", returnValues[0])
		if v := returnValues[0]; strings.HasSuffix(v, "?") && strings.Count(v, "?") == 1 {
			returnExpr = strings.TrimSuffix(v, "?")
		}
	default:
		returnType = fmt.Sprintf("(%s)", strings.Join(returnTypes, ", "))
		returnExpr = fmt.Sprintf("Ok((%s))", strings.Join(returnValues, ", "))
	}

	// Documentation
	if len(method.MethodDescription) > 0 {
		rl(w, fmt.Sprintf("  /// %s", rustDoc(method.MethodDescription)))
	} else {
		rl(w, fmt.Sprintf("  /// Calls %s.", method.MethodName))
	}
	if mode == rustCallbackSafe {
		rl(w, "  ///")
		rl(w, fmt.Sprintf("  /// The callbacks are closures. They may be called from any thread the library uses, and must not panic out of the"))
		rl(w, fmt.Sprintf("  /// closure: a panic aborts the process, as it cannot unwind through the library. See `%s_raw` for the variant", rustSnakeCase(method.MethodName)))
		rl(w, "  /// with the callbacks of the C ABI and a pointer for user data.")
	}
	if mode == rustCallbackRaw {
		rl(w, "  ///")
		rl(w, fmt.Sprintf("  /// This is the variant with the callbacks of the C ABI, `%s` takes closures instead.", rustSnakeCase(method.MethodName)))
	}
	if len(inDocs) > 0 {
		rl(w, "  ///")
		rl(w, "  /// # Arguments")
		for _, line := range inDocs {
			rl(w, "  "+line)
		}
	}
	if len(outDocs) > 0 {
		rl(w, "  ///")
		rl(w, "  /// # Returns")
		for _, line := range outDocs {
			rl(w, "  "+line)
		}
	}

	if len(safetyDoc) > 0 {
		rl(w, "  ///")
		rl(w, "  /// # Safety")
		rl(w, "  /// "+safetyDoc)
	} else if len(rawParams) > 0 {
		rl(w, "  ///")
		rl(w, "  /// # Safety")
		rl(w, fmt.Sprintf("  /// The library passes %s on to callbacks or uses it as is: callback functions must follow the C ABI,", strings.Join(rawParams, ", ")))
		rl(w, "  /// must not panic, and pointers must stay valid for as long as the library may use them.")
	}

	// Signature
	signature := "&self"
	if len(parameters) > 0 {
		signature += ", " + strings.Join(parameters, ", ")
	}
	if len(parameters) >= 7 {
		rl(w, "  #[allow(clippy::too_many_arguments)]")
	}
	switch rustSnakeCase(method.MethodName) {
	case "clone", "default", "drop", "next", "from_str", "add", "sub", "mul", "div", "neg", "not", "eq", "cmp", "hash":
		rl(w, "  #[allow(clippy::should_implement_trait)]")
	}
	unsafeKeyword := ""
	if isUnsafe {
		unsafeKeyword = "unsafe "
	}
	functionName := rustSnakeCase(method.MethodName)
	if mode == rustCallbackRaw {
		functionName += "_raw"
	}
	rl(w, fmt.Sprintf("  pub %sfn %s(%s) -> Result<%s> {", unsafeKeyword, functionName, signature, returnType))

	handleExpr := "ptr::null_mut()"
	if isGlobal {
		rl(w, "    let __act_inner = &self.inner;")
	} else {
		rl(w, "    let __act_inner = self.inner_arc();")
		rl(w, "    let __act_handle = self.handle();")
		handleExpr = "__act_handle"
		callArgs = append([]string{"__act_handle"}, callArgs...)
		initCallArgs = append([]string{"__act_handle"}, initCallArgs...)
	}
	for _, line := range declarations {
		rl(w, "    "+line)
	}

	// classes with a thread safety option are locked for the duration of the call, like in the other bindings
	if !isGlobal && component.isMultiThreadedEnv() {
		if class, ok := findRustClass(component, className); ok {
			option := component.getRealThreadSafetyOption(&class)
			if (option == eThreadSafetySoft && requiresInitCall) || option == eThreadSafetyStrict {
				rl(w, "    let __act_lock = InstanceLock::new(__act_inner, __act_handle)?;")
			}
		}
	}

	if requiresInitCall {
		rl(w, fmt.Sprintf("    let __act_code = unsafe { (__act_inner.api.%s)(%s) };", exportName, strings.Join(initCallArgs, ", ")))
		rl(w, fmt.Sprintf("    __act_inner.check(%s, __act_code)?;", handleExpr))
		for _, line := range initLines {
			rl(w, "    "+line)
		}
	}
	rl(w, fmt.Sprintf("    let __act_code = unsafe { (__act_inner.api.%s)(%s) };", exportName, strings.Join(callArgs, ", ")))
	rl(w, fmt.Sprintf("    __act_inner.check(%s, __act_code)?;", handleExpr))
	for _, line := range postLines {
		rl(w, "    "+line)
	}
	rl(w, "    "+returnExpr)
	rl(w, "  }")
	return nil
}
