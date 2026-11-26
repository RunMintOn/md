package main

/*
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <stdint.h>
#include <stdlib.h>
char *mdDocumentTypes(const char *plist, size_t length);
char *mdDefaultApp(const char *identifier, int *isMD, char **path);
void mdSetDefaultApp(const char *identifier, const char *path, uintptr_t callback);
void mdSetMoveToActiveSpace(uintptr_t window);
void mdSetAppearance(int appearance);
void mdLoadDockIcon(void);
*/
import "C"

import (
	_ "embed"
	"encoding/json"
	"runtime/cgo"
	"sync"
	"unsafe"
)

// Use the same document types in the settings and in the signed app bundle.
//
//go:embed Info.plist
var bundlePlist string

var documentTypes = sync.OnceValue(func() []documentType {
	info := C.mdDocumentTypes((*C.char)(unsafe.Pointer(unsafe.StringData(bundlePlist))), C.size_t(len(bundlePlist)))
	defer C.free(unsafe.Pointer(info))
	var types []documentType
	if err := json.Unmarshal([]byte(C.GoString(info)), &types); err != nil {
		panic("invalid document types in Info.plist: " + err.Error())
	}
	return types
})

func currentDefaultApp(identifier string) defaultHandler {
	id := C.CString(identifier)
	defer C.free(unsafe.Pointer(id))
	var isMD C.int
	var path *C.char
	name := C.mdDefaultApp(id, &isMD, &path)
	defer C.free(unsafe.Pointer(name))
	defer C.free(unsafe.Pointer(path))
	return defaultHandler{name: C.GoString(name), path: C.GoString(path), isMD: isMD != 0}
}

func setDefaultApp(identifier, path string, done func(string, bool)) {
	id := C.CString(identifier)
	defer C.free(unsafe.Pointer(id))
	app := C.CString(path)
	defer C.free(unsafe.Pointer(app))
	C.mdSetDefaultApp(id, app, C.uintptr_t(cgo.NewHandle(done)))
}

//export mdDefaultChanged
func mdDefaultChanged(callback C.uintptr_t, message *C.char, cancelled C.int) {
	h := cgo.Handle(callback)
	defer h.Delete()
	h.Value().(func(string, bool))(C.GoString(message), cancelled != 0)
}

func setMoveToActiveSpace(window uintptr) { C.mdSetMoveToActiveSpace(C.uintptr_t(window)) }

func (a *application) applyAppearance() {
	C.mdSetAppearance(C.int(a.prefs.Appearance))
}

func loadDockIcon() { C.mdLoadDockIcon() }
