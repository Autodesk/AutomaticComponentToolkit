package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A minimal library with the C ABI of the component in rustTestComponent. It misbehaves on request: with the
// environment variable RUSTTEST_CORRUPT it writes values into enumerations that do not exist.
const rustTestLibrary = `
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>

#define EXPORT __attribute__((visibility("default")))

#pragma pack(1)
typedef struct { uint8_t Flag; int32_t Mode; int32_t Modes[2]; double Amount; } Packet;
typedef struct { Packet Inner; } Wrapped;
#pragma pack()

typedef void * Handle;
typedef struct { int refs; } Worker;
typedef void (*Notify)(Handle, int32_t, const char *, uint64_t, const uint8_t *, void *, bool *);
typedef void (*Stateless)(double);
typedef void (*Bulk)(uint64_t, uint64_t *, uint8_t *, void *);

EXPORT int32_t rusttest_getversion(uint32_t * a, uint32_t * b, uint32_t * c) { *a = 1; *b = 2; *c = 3; return 0; }

EXPORT int32_t rusttest_getlasterror(Handle h, uint32_t size, uint32_t * needed, char * buffer, bool * has) {
  if (needed) *needed = 1;
  if (buffer && size >= 1) buffer[0] = 0;
  if (has) *has = false;
  return 0;
}

EXPORT int32_t rusttest_acquireinstance(Handle h) { ((Worker *) h)->refs++; return 0; }
EXPORT int32_t rusttest_releaseinstance(Handle h) {
  Worker * w = (Worker *) h;
  if (w->refs <= 0) return 5;
  if (--w->refs == 0) free(w);
  return 0;
}
EXPORT int32_t rusttest_createworker(Handle * out) {
  Worker * w = malloc(sizeof(Worker));
  w->refs = 1;
  *out = w;
  return 0;
}
EXPORT int32_t rusttest_base_classtypeid(Handle h, uint64_t * out) { *out = 0; return 0; }

// calls the callback with a valid enumeration, an unknown one (which must not reach the closure) and null pointers,
// and checks that the callback leaves the reference count as it was
EXPORT int32_t rusttest_worker_setnotify(Handle h, Notify cb, void * user) {
  Worker * w = (Worker *) h;
  int before = w->refs;
  uint8_t data[3] = {1, 2, 3};
  bool stop = false, ignored = false;
  cb(h, 1, "hello", 3, data, user, &stop);
  if (w->refs != before) return 5;
  cb(h, 99, "unknown", 0, NULL, user, &ignored);
  if (w->refs != before) return 5;
  cb(h, 0, NULL, 0, NULL, user, &ignored);
  if (w->refs != before) return 5;
  return stop ? 5 : 0;
}

EXPORT int32_t rusttest_worker_setstateless(Handle h, Stateless cb) { cb(2.5); return 0; }

EXPORT int32_t rusttest_worker_setbulk(Handle h, Bulk cb, void * user) {
  uint64_t needed = 0;
  cb(0, &needed, NULL, user);
  if (needed != 4) return 5;
  uint8_t buffer[4] = {0, 0, 0, 0};
  uint64_t filled = needed;
  cb(4, &filled, buffer, user);
  return (buffer[0] == 9 && buffer[3] == 6) ? 0 : 5;
}

static void fill(Packet * p, int index) {
  p->Flag = (uint8_t) (7 + index);
  p->Mode = 1;
  p->Modes[0] = 0;
  p->Modes[1] = 1;
  p->Amount = 2.5 + index;
  if (getenv("RUSTTEST_CORRUPT") && index == 1) p->Modes[1] = 42;
  if (getenv("RUSTTEST_CORRUPT") && index == 0) p->Modes[0] = 77;
}

EXPORT int32_t rusttest_worker_getpacket(Handle h, Packet * out) { fill(out, 0); return 0; }
EXPORT int32_t rusttest_worker_getpackets(Handle h, uint64_t size, uint64_t * needed, Packet * out) {
  if (needed) *needed = 2;
  if (out) {
    if (size < 2) return 4;
    fill(&out[0], 0);
    fill(&out[1], 1);
  }
  return 0;
}
EXPORT int32_t rusttest_worker_getwrapped(Handle h, Wrapped * out) { fill(&out->Inner, 0); return 0; }
`

const rustTestProgram = `
use rusttest::*;
use std::ffi::c_void;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex};

static STATELESS: AtomicU64 = AtomicU64::new(0);

unsafe extern "C" fn stateless(value: f64) {
    STATELESS.store(value.to_bits(), Ordering::SeqCst);
}

unsafe extern "C" fn bulk(_size: u64, needed: *mut u64, buffer: *mut u8, _user: *mut c_void) {
    if buffer.is_null() {
        *needed = 4;
    } else {
        for (i, v) in [9u8, 8, 7, 6].iter().enumerate() {
            *buffer.add(i) = *v;
        }
    }
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let wrapper = Wrapper::new(&args[1]).unwrap();
    assert_eq!(wrapper.get_version().unwrap(), (1, 2, 3));
    let worker = wrapper.create_worker().unwrap();

    if args.get(2).map(|s| s.as_str()) == Some("panic") {
        worker.set_notify(|_, _, _, _| panic!("boom")).unwrap();
        println!("survived a panic in a callback");
        return;
    }

    // closure with state, enumeration, string, array and a borrowed class argument; the library checks the
    // reference count after each call, and the closure calls back into the library through the borrowed worker
    let seen = Arc::new(Mutex::new(Vec::new()));
    let sink = seen.clone();
    worker
        .set_notify(move |source, mode, text, data| {
            let packet = source.get_packet().unwrap();
            let flag = packet.flag;
            sink.lock().unwrap().push((mode, text.to_string(), data.to_vec(), flag));
            false
        })
        .unwrap();
    assert_eq!(
        *seen.lock().unwrap(),
        vec![(Mode::Slow, "hello".to_string(), vec![1u8, 2, 3], 7), (Mode::Fast, String::new(), vec![], 7)],
        "the call with an unknown enumeration must be skipped"
    );

    // the value returned by the closure reaches the library
    let error = worker.set_notify(|_, _, _, _| true).unwrap_err();
    assert_eq!(error.code, 5);

    // setting a callback again replaces the closure, and many calls keep the reference counts balanced
    for _ in 0..2000 {
        worker.set_notify(|source, _, _, _| source.get_packet().is_err()).unwrap();
    }

    // callbacks without user data and with arrays to fill are only available as unsafe functions
    unsafe {
        worker.set_stateless(stateless).unwrap();
        worker.set_bulk(bulk, std::ptr::null_mut()).unwrap();
    }
    assert_eq!(f64::from_bits(STATELESS.load(Ordering::SeqCst)), 2.5);

    // structs with enumerations: single, array and nested
    let packet = worker.get_packet().unwrap();
    let (flag, mode, modes, amount) = (packet.flag, packet.mode, packet.modes, packet.amount);
    assert_eq!((flag, mode, modes, amount), (7, Mode::Slow, [Mode::Fast, Mode::Slow], 2.5));
    let packets = worker.get_packets().unwrap();
    assert_eq!(packets.len(), 2);
    let second = packets[1].flag;
    assert_eq!(second, 8);
    let wrapped = worker.get_wrapped().unwrap();
    let inner = wrapped.inner;
    let inner_mode = inner.mode;
    assert_eq!(inner_mode, Mode::Slow);

    // values the library writes into enumerations that do not exist are reported, in every kind of struct result
    std::env::set_var("RUSTTEST_CORRUPT", "1");
    for error in [
        worker.get_packet().err().expect("an invalid enumeration in a struct"),
        worker.get_packets().err().expect("an invalid enumeration in an array of structs"),
        worker.get_wrapped().err().expect("an invalid enumeration in a nested struct"),
    ] {
        assert_eq!(error.code, error_code::INVALIDCAST);
    }
    println!("ALL OK");
}
`

func TestRustRuntimeAgainstCLibrary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a C compiler")
	}
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Skip("cargo is not available")
	}
	compiler, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("cc is not available")
	}
	crate, _ := generateRustTestComponent(t)
	dir := t.TempDir()

	extension := ".so"
	if runtime.GOOS == "darwin" {
		extension = ".dylib"
	}
	source := filepath.Join(dir, "rusttest.c")
	library := filepath.Join(dir, "rusttest"+extension)
	if err := os.WriteFile(source, []byte(rustTestLibrary), 0644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(compiler, "-shared", "-fPIC", "-fvisibility=hidden", "-o", library, source).CombinedOutput(); err != nil {
		t.Fatalf("the test library does not compile:\n%s", output)
	}

	program := filepath.Join(dir, "program")
	if err := os.MkdirAll(filepath.Join(program, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	manifest := "[package]\nname = \"rusttest_program\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nrusttest = { path = \"" + filepath.ToSlash(crate) + "\" }\n"
	if err := os.WriteFile(filepath.Join(program, "Cargo.toml"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(program, "src", "main.rs"), []byte(rustTestProgram), 0644); err != nil {
		t.Fatal(err)
	}
	environment := append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
	build := exec.Command(cargo, "build", "--quiet")
	build.Dir = program
	build.Env = environment
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the test program does not compile:\n%s", output)
	}
	binary := filepath.Join(dir, "target", "debug", "rusttest_program")

	run := exec.Command(binary, library)
	run.Env = environment
	output, err := run.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "ALL OK") {
		t.Fatalf("the test program failed (%v):\n%s", err, output)
	}

	// a panic in a closure must not unwind into the library: the process aborts
	panicking := exec.Command(binary, library, "panic")
	panicking.Env = environment
	output, err = panicking.CombinedOutput()
	if err == nil || strings.Contains(string(output), "survived") {
		t.Fatalf("a panic in a callback should abort the process, got %v:\n%s", err, output)
	}
}
