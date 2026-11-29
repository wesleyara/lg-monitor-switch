package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"

	"golang.org/x/sys/unix"
)

const (
	i2cSlave = 0x0703 // ioctl I2C_SLAVE
	edidAddr = 0x50
	ddcAddr  = 0x37
)

var (
	busMu     sync.Mutex
	cachedBus string
)

// switchInput manda o código proprietário LG direto no barramento i2c do
// monitor, o mesmo que `i2ctransfer -y N w7@0x37 0x50 0x84 0x03 0xf4 0x00 V C`.
func switchInput(in Input) error {
	bus, err := lgBus()
	if err != nil {
		return err
	}
	if err := i2cWrite(bus, ddcAddr, lgSwitchPacket(in.F4)); err != nil {
		// O barramento pode ter mudado (outra porta, reinício do driver).
		busMu.Lock()
		cachedBus = ""
		busMu.Unlock()
		return fmt.Errorf("%s: %w", bus, err)
	}
	return nil
}

func detect() (string, error) { return lgBus() }

// lgBus acha o /dev/i2c-N cujo EDID é de um monitor LG (fabricante "GSM").
// MONITOR_BUS=N força um barramento.
func lgBus() (string, error) {
	if n := os.Getenv("MONITOR_BUS"); n != "" {
		return "/dev/i2c-" + n, nil
	}
	busMu.Lock()
	defer busMu.Unlock()
	if cachedBus != "" {
		return cachedBus, nil
	}

	paths, _ := filepath.Glob("/dev/i2c-*")
	sort.Slice(paths, func(a, b int) bool { return busNum(paths[a]) < busNum(paths[b]) })
	if len(paths) == 0 {
		return "", fmt.Errorf("nenhum /dev/i2c-* (módulo i2c-dev carregado?)")
	}
	denied := false
	for _, p := range paths {
		edid, err := readEDID(p)
		if os.IsPermission(err) {
			denied = true
			continue
		}
		if err == nil && edidManufacturer(edid) == "GSM" {
			cachedBus = p
			return p, nil
		}
	}
	if denied {
		return "", fmt.Errorf("sem permissão nos /dev/i2c-* (reinstale o pacote ou faça logout/login)")
	}
	return "", fmt.Errorf("monitor LG não encontrado")
}

func busNum(p string) int {
	n, _ := strconv.Atoi(filepath.Base(p)[len("i2c-"):])
	return n
}

func readEDID(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := unix.IoctlSetInt(int(f.Fd()), i2cSlave, edidAddr); err != nil {
		return nil, err
	}
	if _, err := f.Write([]byte{0x00}); err != nil {
		return nil, err
	}
	buf := make([]byte, 128)
	if _, err := f.Read(buf); err != nil {
		return nil, err
	}
	if !bytes.Equal(buf[:8], []byte{0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00}) {
		return nil, fmt.Errorf("EDID inválido")
	}
	return buf, nil
}

// edidManufacturer decodifica o ID de 3 letras (bytes 8-9 do EDID).
func edidManufacturer(e []byte) string {
	v := uint16(e[8])<<8 | uint16(e[9])
	return string([]byte{
		byte((v>>10)&0x1F) + '@',
		byte((v>>5)&0x1F) + '@',
		byte(v&0x1F) + '@',
	})
}

func i2cWrite(path string, addr int, data []byte) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := unix.IoctlSetInt(int(f.Fd()), i2cSlave, addr); err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}
