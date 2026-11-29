package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Acesso I2C cru via NvAPI (placas NVIDIA). Permite enviar o pacote DDC/CI com
// endereço de origem 0x50, exigido pelo código proprietário 0xF4 do monitor LG,
// o que o dxva2 não consegue (ele fixa a origem em 0x51).

var (
	nvapiDLL   = windows.NewLazySystemDLL("nvapi64.dll")
	nvapiQuery = nvapiDLL.NewProc("nvapi_QueryInterface")
)

const (
	nvInitialize        = 0x0150E828
	nvEnumDisplayHandle = 0x9ABDD40D
	nvGPUsFromDisplay   = 0x34EF9506
	nvDisplayOutputID   = 0xD995937E
	nvI2CWrite          = 0xE812EB07
)

// nvI2CInfo é o NV_I2C_INFO_V3 (layout x64).
type nvI2CInfo struct {
	Version     uint32
	DisplayMask uint32
	IsDDCPort   uint8
	DevAddress  uint8
	_           [6]byte
	RegAddr     *byte
	RegAddrSize uint32
	_           uint32
	Data        *byte
	Size        uint32
	I2CSpeed    uint32
	SpeedKhz    uint32
	PortID      uint8
	_           [3]byte
	IsPortIDSet uint32
	_           uint32
}

func nvFn(id uintptr) uintptr {
	p, _, _ := nvapiQuery.Call(id)
	return p
}

// nvapiSwitch envia o pacote LG (origem 0x50) a todos os displays NVIDIA.
func nvapiSwitch(value byte) error {
	if err := nvapiDLL.Load(); err != nil {
		return err
	}
	if nvapiQuery.Find() != nil {
		return fmt.Errorf("nvapi_QueryInterface ausente")
	}
	initFn, enumFn, gpuFn, outFn, i2cFn := nvFn(nvInitialize), nvFn(nvEnumDisplayHandle), nvFn(nvGPUsFromDisplay), nvFn(nvDisplayOutputID), nvFn(nvI2CWrite)
	if initFn == 0 || enumFn == 0 || gpuFn == 0 || outFn == 0 || i2cFn == 0 {
		return fmt.Errorf("NvAPI incompleta")
	}
	if st := call(initFn); st != 0 {
		return fmt.Errorf("NvAPI_Initialize: %d", int32(st))
	}

	pkt := lgSwitchPacket(value) // 0x50 | 84 03 F4 00 val chk
	reg := pkt[0]
	data := pkt[1:]
	var lastErr error
	sent := false
	for i := uintptr(0); ; i++ {
		var disp uintptr
		if st := call(enumFn, i, uintptr(unsafe.Pointer(&disp))); st != 0 {
			break
		}
		var gpus [64]uintptr
		var n uint32
		if st := call(gpuFn, disp, uintptr(unsafe.Pointer(&gpus[0])), uintptr(unsafe.Pointer(&n))); st != 0 || n == 0 {
			lastErr = fmt.Errorf("GetPhysicalGPUsFromDisplay: %d", int32(st))
			continue
		}
		var mask uint32
		if st := call(outFn, disp, uintptr(unsafe.Pointer(&mask))); st != 0 {
			lastErr = fmt.Errorf("GetAssociatedDisplayOutputId: %d", int32(st))
			continue
		}
		info := nvI2CInfo{
			Version:     uint32(unsafe.Sizeof(nvI2CInfo{})) | 3<<16,
			DisplayMask: mask,
			IsDDCPort:   1,
			DevAddress:  0x6E,
			RegAddr:     &reg,
			RegAddrSize: 1,
			Data:        &data[0],
			Size:        uint32(len(data)),
			I2CSpeed:    0xFFFF,
		}
		if st := call(i2cFn, gpus[0], uintptr(unsafe.Pointer(&info))); st != 0 {
			lastErr = fmt.Errorf("NvAPI_I2CWrite: %d", int32(st))
			continue
		}
		sent = true
	}
	if sent {
		return nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("nenhum display NVIDIA encontrado")
	}
	return lastErr
}

func call(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(fn, args...)
	return r
}
