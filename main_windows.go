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

var info = bitmap{40, width, -expanded, 1, 32, [6]uint32{}}
var blit = syscall.NewLazyDLL("gdi32.dll").NewProc("StretchDIBits")
var win uintptr
var area rect

var screenW, screenH int
var cursor struct{ x, y int32 }
var message [8]uintptr
var frames int

func resize() {
	call("SystemParametersInfoW", 48, 0, ptr(&area), 0)
	screenW = min(width, int(area.r-area.l), int(area.b-area.t)*width/height())
	if screenW < 1 {
		screenW = width
	}
	screenH = height() * screenW / width
	call("SetWindowPos", win, ^uintptr(0), uintptr(int(area.r)-screenW), uintptr(int(area.b)-screenH), uintptr(screenW), uintptr(screenH), 0x50)
}
func paint(w uintptr) {
	if screenH == 0 || call("IsIconic", w) != 0 {
		return
	}
	call("GetCursorPos", ptr(&cursor))
	call("ScreenToClient", w, ptr(&cursor))
	mouseX, mouseY = int(cursor.x)*width/screenW, int(cursor.y)*height()/screenH
	render()
	data := img.Pix[:img.Stride*height()]
	for i := 0; i < len(data); i += 4 {
		data[i], data[i+2] = data[i+2], data[i]
	}
	dc := call("GetDC", w)
	info.h = -int32(height())
	blit.Call(dc, 0, 0, uintptr(screenW), uintptr(screenH), 0, 0, width, uintptr(height()), ptr(&img.Pix[0]), ptr(&info), 0, 0xcc0020)
	call("ReleaseDC", w, dc)
}
func dispatch(id int, fast bool) {
	old := height()
	if fast {
		quick(id)
	} else {
		click(id)
	}
	if old != height() {
		resize()
	}
	save()
	paint(win)
}
func proc(w, m, a, b uintptr) uintptr {
	switch m {
	case 275: // WM_TIMER
		for i := 0; i < g.Speed; i++ {
			step()
		}
		if opening > 0 {
			opening--
		}
		if noticeTicks > 0 {
			noticeTicks--
		}
		frames++
		if frames%40 == 0 {
			save()
		}
		paint(w)
	case 514: // WM_LBUTTONUP
		if dragFrom != 0 {
			x, y := int(int16(b))*width/screenW, int(int16(b>>16))*height()/screenH
			drop(at(x, y).id)
			call("ReleaseCapture")
			save()
			paint(w)
		}
	case 533: // WM_CAPTURECHANGED
		dragFrom = 0
	case 256:
		if dragFrom != 0 {
			dragFrom = 0
			call("ReleaseCapture")
		}
		if b&(1<<30) == 0 {
			id := map[uintptr]int{27: closePanel, 32: pauseButton, 'E': heroTab, 'S': vaultTab, 'K': forgeTab, 'M': mapTab, 'T': speedButton, 'C': chestTab, 'I': tierTab, 'D': legacyTab, 'P': toggleLoop, 'B': shopTab, 'R': talentsTab, 'U': skillsTab, '1': 620, '2': 621, '3': 622}[a]
			if id != 0 {
				dispatch(id, false)
			}
		}
	case 513, 516:
		if screenH == 0 {
			return 0
		}
		x, y := int(b&65535)*width/screenW, int(b>>16&65535)*height()/screenH
		v := at(x, y)
		if v.id != 0 {
			if m == 513 && v.id == quit {
				call("DestroyWindow", w)
				return 0
			}
			if m == 513 && v.id == minimize {
				call("ShowWindow", w, 6)
				return 0
			}
			if m == 513 && pick(v.id) {
				call("SetCapture", w)
			}
			dispatch(v.id, m == 516)
		} else if m == 513 && y < compact {
			call("ReleaseCapture")
			call("SendMessageW", w, 161, 2, 0)
		}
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
	title, _ := syscall.UTF16PtrFromString("Szlak Rycerza")
	if other := call("FindWindowW", ptr(title), ptr(title)); other != 0 {
		call("ShowWindow", other, 9)
		call("SetForegroundWindow", other)
		return
	}
	load()
	call("SetProcessDPIAware")
	name, _ := syscall.UTF16PtrFromString("Szlak Rycerza")
	inst, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	c := wc{proc: syscall.NewCallback(proc), instance: inst, icon: call("LoadIconW", inst, 1), name: name, cursor: call("LoadCursorW", 0, 32512)}
	if call("RegisterClassW", ptr(&c)) == 0 {
		return
	}
	win = call("CreateWindowExW", 8, ptr(name), ptr(name), 0x80020000, 0, 0, width, compact, 0, 0, inst, 0)
	if win == 0 {
		return
	}
	resize()
	paint(win)
	call("SetTimer", win, 1, 50, 0)

	for int32(call("GetMessageW", ptr(&message), 0, 0, 0)) > 0 {
		call("TranslateMessage", ptr(&message))
		call("DispatchMessageW", ptr(&message))
	}
}
