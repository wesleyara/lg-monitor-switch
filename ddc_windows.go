package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// No Windows o acesso é pela Monitor Configuration API (dxva2), que sempre usa
// o endereço de origem padrão 0x51. Por isso o truque da LG (origem 0x50) não
// é garantido: tentamos o 0xF4 e, em seguida, o 0x60 padrão para a mesma
// entrada.

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	dxva2  = windows.NewLazySystemDLL("dxva2.dll")

	procEnumDisplayMonitors     = user32.NewProc("EnumDisplayMonitors")
	procGetNumberOfPhysical     = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	procGetPhysicalMonitors     = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	procSetVCPFeature           = dxva2.NewProc("SetVCPFeature")
	procDestroyPhysicalMonitors = dxva2.NewProc("DestroyPhysicalMonitors")
)

type physicalMonitor struct {
	Handle      windows.Handle
	Description [128]uint16
}

func detect() (string, error) {
	var names []string
	err := forEachMonitor(func(m physicalMonitor) {
		names = append(names, windows.UTF16ToString(m.Description[:]))
	})
	if len(names) == 0 {
		if err == nil {
			err = fmt.Errorf("nenhum monitor com DDC/CI encontrado")
		}
		return "", err
	}
	return fmt.Sprintf("%v", names), nil
}

// forEachMonitor chama fn para cada monitor físico; retorna o último erro de
// enumeração.
func forEachMonitor(fn func(physicalMonitor)) error {
	var hmons []uintptr
	cb := windows.NewCallback(func(h, _, _, _ uintptr) uintptr {
		hmons = append(hmons, h)
		return 1
	})
	if r, _, err := procEnumDisplayMonitors.Call(0, 0, cb, 0); r == 0 {
		return fmt.Errorf("EnumDisplayMonitors: %v", err)
	}
	var lastErr error
	for _, h := range hmons {
		var n uint32
		if r, _, err := procGetNumberOfPhysical.Call(h, uintptr(unsafe.Pointer(&n))); r == 0 || n == 0 {
			lastErr = fmt.Errorf("GetNumberOfPhysicalMonitors: %v", err)
			continue
		}
		mons := make([]physicalMonitor, n)
		if r, _, err := procGetPhysicalMonitors.Call(h, uintptr(n), uintptr(unsafe.Pointer(&mons[0]))); r == 0 {
			lastErr = fmt.Errorf("GetPhysicalMonitors: %v", err)
			continue
		}
		for _, m := range mons {
			fn(m)
		}
		procDestroyPhysicalMonitors.Call(uintptr(n), uintptr(unsafe.Pointer(&mons[0])))
	}
	return lastErr
}

func switchInput(in Input) error {
	// Caminho preferido: I2C cru via NvAPI, com origem 0x50 (o que o monitor
	// LG realmente obedece). Se falhar, cai no dxva2.
	nvErr := nvapiSwitch(in.F4)
	if nvErr == nil {
		return nil
	}
	if err := switchInputDXVA2(in); err != nil {
		return fmt.Errorf("NvAPI: %v; dxva2: %v", nvErr, err)
	}
	return nil
}

func switchInputDXVA2(in Input) error {
	sent := false
	var setErr error
	enumErr := forEachMonitor(func(m physicalMonitor) {
		r1, _, _ := procSetVCPFeature.Call(uintptr(m.Handle), 0xF4, uintptr(in.F4))
		r2, _, err := procSetVCPFeature.Call(uintptr(m.Handle), 0x60, uintptr(in.VCP60))
		if r1 != 0 || r2 != 0 {
			sent = true
		} else {
			setErr = fmt.Errorf("SetVCPFeature: %v", err)
		}
	})
	if sent {
		return nil
	}
	if setErr != nil {
		return setErr
	}
	if enumErr != nil {
		return enumErr
	}
	return fmt.Errorf("nenhum monitor com DDC/CI encontrado")
}
