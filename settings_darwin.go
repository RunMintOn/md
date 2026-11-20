package main

/*
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <stdint.h>
#include <stdlib.h>
char *mdDefaultMarkdownApp(void);
void mdSetDefaultMarkdownApp(uintptr_t callback);
void mdSetAppearance(int appearance);
void mdLoadDockIcon(void);
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"
)

func defaultMarkdownApp() string {
	name := C.mdDefaultMarkdownApp()
	defer C.free(unsafe.Pointer(name))
	return C.GoString(name)
}

func setDefaultMarkdownApp(done func(string)) {
	C.mdSetDefaultMarkdownApp(C.uintptr_t(cgo.NewHandle(done)))
}

//export mdDefaultChanged
func mdDefaultChanged(callback C.uintptr_t, message *C.char) {
	h := cgo.Handle(callback)
	defer h.Delete()
	h.Value().(func(string))(C.GoString(message))
}

func (a *application) applyAppearance() {
	C.mdSetAppearance(C.int(a.prefs.Appearance))
}

func loadDockIcon() { C.mdLoadDockIcon() }
