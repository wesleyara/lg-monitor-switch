package main

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// No Windows o próprio app registra o atalho global com RegisterHotKey numa
// thread dedicada, que recebe WM_HOTKEY e chama toggle().

const (
	wmHotkey     = 0x0312
	wmApp        = 0x8000
	modNoRepeat  = 0x4000
	hotkeyAtomID = 1
)

var (
	procRegisterHotKey    = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey  = user32.NewProc("UnregisterHotKey")
	procGetMessage        = user32.NewProc("GetMessageW")
	procPostThreadMessage = user32.NewProc("PostThreadMessageW")
	procPeekMessage       = user32.NewProc("PeekMessageW")
)

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

var (
	hkOnce   sync.Once
	hkThread uint32
	hkReq    = make(chan string)
	hkResp   = make(chan error)
)

func hotkeySupported() bool { return true }

func startHotkeyThread() {
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		hkThread = windows.GetCurrentThreadId()
		// Garante que a fila de mensagens da thread exista.
		var m winMsg
		procPeekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 0)
		close(ready)

		registered := false
		for {
			r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			switch m.Message {
			case wmHotkey:
				go func() {
					if err := toggle(); err != nil {
						log.Printf("atalho: %v", err)
					}
				}()
			case wmApp:
				id := <-hkReq
				if registered {
					procUnregisterHotKey.Call(0, hotkeyAtomID)
					registered = false
				}
				h, ok := hotkeyByID(id)
				if !ok {
					hkResp <- nil
					continue
				}
				r, _, err := procRegisterHotKey.Call(0, hotkeyAtomID, uintptr(h.Mods|modNoRepeat), uintptr(h.VK))
				if r == 0 {
					hkResp <- fmt.Errorf("%s já está em uso por outro programa (%v)", h.Label, err)
					continue
				}
				registered = true
				hkResp <- nil
			}
		}
	}()
	<-ready
}

// applyHotkey registra o atalho (ou remove, com hotkeyNone).
func applyHotkey(id string) error {
	hkOnce.Do(startHotkeyThread)
	if r, _, err := procPostThreadMessage.Call(uintptr(hkThread), wmApp, 0, 0); r == 0 {
		return fmt.Errorf("PostThreadMessage: %v", err)
	}
	hkReq <- id
	return <-hkResp
}
