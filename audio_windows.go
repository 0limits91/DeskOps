package main

import (
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// volume principale di Windows letto con Core Audio (IAudioEndpointVolume), senza librerie esterne.
var (
	audioVol  atomic.Int64 // 0-100, -1 se non si sa
	audioMute atomic.Bool

	procCoCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	clsidMMDeviceEnum    = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidMMDeviceEnum      = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidEndpointVolume    = windows.GUID{Data1: 0x5CDF2C82, Data2: 0x841E, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0C, 0xF7, 0x40, 0x78, 0x22, 0x9A}}
)

func init() { audioVol.Store(-1) }

// audioState: volume (0-100, -1 se non disponibile) e muto.
func audioState() (int64, bool) { return audioVol.Load(), audioMute.Load() }

// comCall chiama il metodo n della vtable dell'oggetto COM obj.
func comCall(obj uintptr, n int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Add(unsafe.Pointer(nil), obj))
	fn := *(*uintptr)(unsafe.Add(unsafe.Pointer(nil), vtbl+uintptr(n)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

// startAudioWatch legge volume e muto ogni secondo, su un thread COM tutto suo.
func startAudioWatch() {
	go func() {
		runtime.LockOSThread()
		if windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED) != nil {
			return
		}
		var enum uintptr
		if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnum)), 0, 0x17, // CLSCTX_ALL
			uintptr(unsafe.Pointer(&iidMMDeviceEnum)), uintptr(unsafe.Pointer(&enum))); r != 0 {
			return
		}
		for {
			readVolume(enum)
			time.Sleep(time.Second)
		}
	}()
}

// readVolume: il dispositivo predefinito si rilegge ogni volta, così segue cuffie e casse quando cambiano.
func readVolume(enum uintptr) {
	var dev, vol uintptr
	if comCall(enum, 4, 0, 0, uintptr(unsafe.Pointer(&dev))) != 0 { // GetDefaultAudioEndpoint(eRender, eConsole)
		audioVol.Store(-1)
		return
	}
	defer comCall(dev, 2)
	if comCall(dev, 3, uintptr(unsafe.Pointer(&iidEndpointVolume)), 0x17, 0, uintptr(unsafe.Pointer(&vol))) != 0 { // Activate
		audioVol.Store(-1)
		return
	}
	defer comCall(vol, 2)
	var level float32
	var mute int32
	if comCall(vol, 9, uintptr(unsafe.Pointer(&level))) == 0 { // GetMasterVolumeLevelScalar
		audioVol.Store(int64(level*100 + 0.5))
	}
	if comCall(vol, 15, uintptr(unsafe.Pointer(&mute))) == 0 { // GetMute
		audioMute.Store(mute != 0)
	}
}
