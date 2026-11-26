package main

/*
#cgo LDFLAGS: -framework JavaScriptCore -framework AppKit
#include <JavaScriptCore/JavaScriptCore.h>
#include <stdlib.h>
#include <stdint.h>
void *mdRaster(const void *input, size_t size, size_t *length, double *width);
*/
import "C"

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image/png"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets
var assets embed.FS

const rendererIdle = 30 * time.Second

type javascript struct {
	asset        string
	ctx          C.JSGlobalContextRef
	idleDeadline time.Time
}

func (j *javascript) render(function string, args ...any) (string, error) {
	j.idleDeadline = time.Now().Add(rendererIdle)
	if j.ctx == nil {
		script, err := assets.ReadFile("assets/" + j.asset)
		if err != nil {
			return "", err
		}
		j.ctx = C.JSGlobalContextCreate(nil)
		if mygo.App.IsReady() {
			j.scheduleRelease(rendererIdle)
		}
		if _, err := j.eval(string(script)); err != nil {
			return "", err
		}
	}
	arg, err := json.Marshal(args)
	if err != nil {
		return "", err
	}
	return j.eval(fmt.Sprintf("%s(...%s)", function, arg))
}

func (j *javascript) scheduleRelease(after time.Duration) {
	time.AfterFunc(after, func() {
		mygo.RunOnMain(func() {
			if remaining := j.releaseIfIdle(time.Now()); remaining > 0 {
				j.scheduleRelease(remaining)
			}
		})
	})
}

func (j *javascript) releaseIfIdle(now time.Time) time.Duration {
	if remaining := j.idleDeadline.Sub(now); remaining > 0 {
		return remaining
	}
	C.JSGlobalContextRelease(j.ctx)
	j.ctx = nil
	return 0
}

func (j *javascript) eval(expression string) (string, error) {
	str := C.CString(expression)
	defer C.free(unsafe.Pointer(str))
	script := C.JSStringCreateWithUTF8CString(str)
	defer C.JSStringRelease(script)
	var exception C.JSValueRef
	res := C.JSEvaluateScript(j.ctx, script, nil, nil, 1, &exception)
	if exception != nil {
		return "", fmt.Errorf("%s", j.string(exception))
	}
	return j.string(res), nil
}

func (j *javascript) string(value C.JSValueRef) string {
	s := C.JSValueToStringCopy(j.ctx, value, nil)
	defer C.JSStringRelease(s)
	buff := make([]byte, int(C.JSStringGetMaximumUTF8CStringSize(s)))
	n := C.JSStringGetUTF8CString(s, (*C.char)(unsafe.Pointer(&buff[0])), C.size_t(len(buff)))
	return string(buff[:int(n)-1])
}

func rasterDiagram(svg string) (*ui.Bitmap, float32, error) {
	data, width, err := nativePNG([]byte(svg))
	if err != nil {
		return nil, 0, err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, err
	}
	return ui.NewBitmap(img), width, nil
}

func nativePNG(input []byte) ([]byte, float32, error) {
	var size C.size_t
	var width C.double
	data := C.mdRaster(unsafe.Pointer(unsafe.SliceData(input)), C.size_t(len(input)), &size, &width)
	if data == nil {
		return nil, 0, fmt.Errorf("could not decode image")
	}
	defer C.free(data)
	return C.GoBytes(data, C.int(size)), float32(width), nil
}
