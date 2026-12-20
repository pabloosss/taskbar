package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")

func call(s string, a ...uintptr) uintptr { r, _, _ := u.NewProc(s).Call(a...); return r }
func ptr[T any](p *T) uintptr             { return uintptr(unsafe.Pointer(p)) }

type rect struct{ l, t, r, b int32 }
type wc struct {
	style                            uint32
	proc                             uintptr
	a, b                             int32
	instance, icon, cursor, bg, menu uintptr
	name                             *uint16
}
type bitmap struct {
	size         uint32
	w, h         int32
	planes, bits uint16
	rest         [6]uint32
}

var info = bitmap{40, 800, -480, 1, 32, [6]uint32{}}
var blit = syscall.NewLazyDLL("gdi32.dll").NewProc("StretchDIBits")
var win uintptr
var area rect

func resize() {
	call("SystemParametersInfoW", 48, 0, ptr(&area), 0)
	call("SetWindowPos", win, ^uintptr(0), uintptr(area.r-800), uintptr(area.b-int32(height())), 800, uintptr(height()), 0x50)
}
func paint(w uintptr) {
	render()
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
	}
	dc := call("GetDC", w)
	blit.Call(dc, 0, 0, 800, 480, 0, 0, 800, 480, ptr(&img.Pix[0]), ptr(&info), 0, 0xcc0020)
	call("ReleaseDC", w, dc)
}

var frames int

func proc(w, m, a, b uintptr) uintptr {
	switch m {
	case 275:
		step()
		frames++
		if frames%20 == 0 {
			save()
		}
		paint(w)
	case 513:
		x, y := int(b&65535), int(b>>16)
		for _, v := range buttons {
			if x >= v.x && x < v.x+v.w && y >= v.y && y < v.y+v.h {
				if v.id == 9 {
					call("DestroyWindow", w)
					return 0
				}
				if v.id == 8 {
					call("ShowWindow", w, 6)
					return 0
				}
				click(v.id)
				if v.id == 1 {
					resize()
				}
				save()
				paint(w)
				return 0
			}
		}
		call("ReleaseCapture")
		call("SendMessageW", w, 161, 2, 0)
	case 2:
		save()
		call("PostQuitMessage", 0)
	default:
		return call("DefWindowProcW", w, m, a, b)
	}
	return 0
}
func main() {
	runtime.LockOSThread()
	load()
	name, _ := syscall.UTF16PtrFromString("Szlak Rycerza")
	inst, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	c := wc{proc: syscall.NewCallback(proc), instance: inst, name: name, cursor: call("LoadCursorW", 0, 32512)}
	if call("RegisterClassW", ptr(&c)) == 0 {
		return
	}
	win = call("CreateWindowExW", 8, ptr(name), ptr(name), 0x80020000, 0, 0, 800, 200, 0, 0, inst, 0)
	if win == 0 {
		return
	}
	resize()
	paint(win)
	call("SetTimer", win, 1, 100, 0)
	var msg [8]uintptr
	for int32(call("GetMessageW", ptr(&msg), 0, 0, 0)) > 0 {
		call("TranslateMessage", ptr(&msg))
		call("DispatchMessageW", ptr(&msg))
	}
}
