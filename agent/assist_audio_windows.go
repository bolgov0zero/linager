//go:build windows

package agent

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The sound of the computer: what the default sound card plays, taken with WASAPI in loopback mode (the same thing the mixer of Windows
// sends to the speakers, so the volume knob of the computer does not change what the operator hears of it), mixed to mono, brought to
// 24 kHz and packed with ADPCM (internal/assist/audio.go). COM is called through its tables of methods directly: no cgo, no extra package.
// It is only on while an operator asks for it.
var (
	modOle32             = windows.NewLazySystemDLL("ole32.dll")
	procCoInitializeEx   = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize   = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance = modOle32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = modOle32.NewProc("CoTaskMemFree")
)

var (
	clsidMMDeviceEnumerator = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient         = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient  = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
)

const (
	clsctxAll             = 0x17
	audclntShared         = 0
	audclntLoopback       = 0x00020000
	audclntBufferSilent   = 0x2
	waveFormatPCM         = 1
	waveFormatFloat       = 3
	waveFormatExtensible  = 0xFFFE
	audioBufferHundredNS  = 2_000_000 // 200 ms
	audioPollInterval     = 20 * time.Millisecond
	audioStartTimeout     = 5 * time.Second
	coinitMultithreaded   = 0
	comRPCChangedMode     = 0x80010106
	vtRelease             = 2
	vtEnumGetDefault      = 4 // IMMDeviceEnumerator::GetDefaultAudioEndpoint
	vtDeviceActivate      = 3 // IMMDevice::Activate
	vtClientInitialize    = 3 // IAudioClient::Initialize
	vtClientGetMixFormat  = 8
	vtClientStart         = 10
	vtClientStop          = 11
	vtClientGetService    = 14
	vtCaptureGetBuffer    = 3 // IAudioCaptureClient::GetBuffer
	vtCaptureRelease      = 4
	vtCaptureNextPacket   = 5
	waveFormatHeaderBytes = 18
)

// comCall calls method idx of a COM object (its table of methods is the first word of the object) and returns the HRESULT.
func comCall(obj uintptr, idx int, args ...uintptr) uint32 {
	vtbl := *(*uintptr)(ptrOf(obj))
	fn := *(*uintptr)(unsafe.Add(ptrOf(vtbl), idx*int(unsafe.Sizeof(uintptr(0)))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return uint32(r) //nolint:gosec // an HRESULT is 32 bits
}

func comFailed(hr uint32) bool { return int32(hr) < 0 } //nolint:gosec // the sign bit of an HRESULT

func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, vtRelease)
	}
}

// audioFormat is what the mixer of the sound card plays in.
type audioFormat struct {
	rate, channels, bits int
	float                bool
}

// mixFormat reads a WAVEFORMATEX (or the extensible one) that GetMixFormat returned.
func mixFormat(p uintptr) (audioFormat, error) {
	b := unsafe.Slice((*byte)(ptrOf(p)), waveFormatHeaderBytes+24)
	tag := int(b[0]) | int(b[1])<<8
	f := audioFormat{channels: int(b[2]) | int(b[3])<<8, rate: int(b[4]) | int(b[5])<<8 | int(b[6])<<16 | int(b[7])<<24, bits: int(b[14]) | int(b[15])<<8}
	if tag == waveFormatExtensible {
		// the subformat GUID starts at byte 24; its first word is the format tag
		tag = int(b[24]) | int(b[25])<<8
	}
	switch {
	case tag == waveFormatFloat && f.bits == 32:
		f.float = true
	case tag == waveFormatPCM && f.bits == 16:
	default:
		return f, fmt.Errorf("the sound card plays in a format that is not taken (tag %d, %d bits)", tag, f.bits)
	}
	if f.channels < 1 || f.channels > 16 || f.rate < 8000 || f.rate > 384000 {
		return f, errors.New("the sound card format is out of range")
	}
	return f, nil
}

// audioCapture is one capture of the sound: a thread of its own (COM is entered by the thread that uses it).
type audioCapture struct {
	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

// StartAudio begins to send the sound of the computer to sink; it returns an error when there is no sound card or its format is not taken.
func (h *winHost) StartAudio(sink func([]byte)) error { return h.au.start(sink) }

// StopAudio ends it.
func (h *winHost) StopAudio() { h.au.end() }

func (a *audioCapture) start(sink func([]byte)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop != nil {
		return nil
	}
	stop, done := make(chan struct{}), make(chan struct{})
	ready := make(chan error, 1)
	go captureLoop(stop, done, ready, sink)
	select {
	case err := <-ready:
		if err != nil {
			<-done
			return err
		}
	case <-time.After(audioStartTimeout):
		close(stop)
		return errors.New("the sound card did not answer")
	}
	a.stop, a.done = stop, done
	return nil
}

func (a *audioCapture) end() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop == nil {
		return
	}
	close(a.stop)
	<-a.done
	a.stop, a.done = nil, nil
}

func captureLoop(stop <-chan struct{}, done chan<- struct{}, ready chan<- error, sink func([]byte)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(done)
	var enum, dev, client, capture, pwfx uintptr
	hr, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded)
	if !comFailed(uint32(hr)) { //nolint:gosec // an HRESULT
		defer func() { _, _, _ = procCoUninitialize.Call() }()
	} else if uint32(hr) != comRPCChangedMode { //nolint:gosec // an HRESULT
		ready <- fmt.Errorf("COM did not start (%#x)", uint32(hr)) //nolint:gosec // an HRESULT
		return
	}
	defer func() {
		if client != 0 {
			comCall(client, vtClientStop)
		}
		comRelease(capture)
		comRelease(client)
		comRelease(dev)
		comRelease(enum)
		if pwfx != 0 {
			_, _, _ = procCoTaskMemFree.Call(pwfx)
		}
	}()
	fail := func(what string, hr uint32) { ready <- fmt.Errorf("%s (%#x)", what, hr) }
	if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll, uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum))); comFailed(uint32(r)) { //nolint:gosec // an HRESULT
		fail("no audio device enumerator", uint32(r)) //nolint:gosec // an HRESULT
		return
	}
	// the default playback device (eRender, eConsole): loopback takes what it plays
	if hr := comCall(enum, vtEnumGetDefault, 0, 0, uintptr(unsafe.Pointer(&dev))); comFailed(hr) {
		fail("no sound card is playing", hr)
		return
	}
	if hr := comCall(dev, vtDeviceActivate, uintptr(unsafe.Pointer(&iidIAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&client))); comFailed(hr) {
		fail("the sound card cannot be opened", hr)
		return
	}
	if hr := comCall(client, vtClientGetMixFormat, uintptr(unsafe.Pointer(&pwfx))); comFailed(hr) || pwfx == 0 {
		fail("the format of the sound card is unknown", hr)
		return
	}
	format, err := mixFormat(pwfx)
	if err != nil {
		ready <- err
		return
	}
	if hr := comCall(client, vtClientInitialize, audclntShared, audclntLoopback, audioBufferHundredNS, 0, pwfx, 0); comFailed(hr) {
		fail("the sound cannot be taken", hr)
		return
	}
	if hr := comCall(client, vtClientGetService, uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&capture))); comFailed(hr) {
		fail("the capture of the sound cannot be opened", hr)
		return
	}
	if hr := comCall(client, vtClientStart); comFailed(hr) {
		fail("the capture of the sound did not start", hr)
		return
	}
	ready <- nil

	enc := assist.NewAudioEncoder(format.rate, format.channels, format.float)
	align := format.channels * format.bits / 8
	t := time.NewTicker(audioPollInterval)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		for {
			var frames uint32
			if hr := comCall(capture, vtCaptureNextPacket, uintptr(unsafe.Pointer(&frames))); comFailed(hr) || frames == 0 {
				break
			}
			var data uintptr
			var n, flags uint32
			if hr := comCall(capture, vtCaptureGetBuffer, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&flags)), 0, 0); comFailed(hr) {
				break
			}
			raw := make([]byte, int(n)*align)
			if flags&audclntBufferSilent == 0 && data != 0 {
				copy(raw, unsafe.Slice((*byte)(ptrOf(data)), len(raw)))
			} // a silent packet is zeros, so the blocks keep their time
			comCall(capture, vtCaptureRelease, uintptr(n))
			for _, blk := range enc.Write(raw) {
				sink(blk)
			}
		}
	}
}
