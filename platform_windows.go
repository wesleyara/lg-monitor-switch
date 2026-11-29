package main

import (
	_ "embed"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed assets/icon.ico
var trayIcon []byte

const (
	runKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue = "LGMonitorSwitch"
)

var procMessageBox = user32.NewProc("MessageBoxW")

func messageBox(text string) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(appName)
	procMessageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
}

func installedPath() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "LGMonitorSwitch", "lg-monitor-switch.exe")
}

// platformInit faz a "instalação": na primeira execução, fora da pasta de
// instalação, copia o .exe para %LOCALAPPDATA%\LGMonitorSwitch, liga a
// inicialização com o Windows e reinicia a partir da cópia.
// --portable pula esse passo.
func platformInit() {
	for _, a := range os.Args[1:] {
		if a == "--portable" {
			return
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	target := installedPath()
	if strings.EqualFold(filepath.Clean(exe), filepath.Clean(target)) {
		return
	}
	if err := copyFile(exe, target); err != nil {
		messageBox("Não foi possível instalar em " + target + ".\n\n" +
			"Se o LG Monitor Switch já estiver aberto, feche-o pelo ícone da bandeja (Sair) e rode o instalador de novo.\n\n" + err.Error())
		os.Exit(1)
	}
	_ = registerRun(target)
	if err := exec.Command(target).Start(); err != nil {
		messageBox("Instalado, mas não foi possível iniciar: " + err.Error())
		os.Exit(1)
	}
	messageBox("LG Monitor Switch instalado.\n\nO ícone fica na bandeja (perto do relógio) e o app inicia junto com o Windows.")
	os.Exit(0)
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func acquireSingleInstance() (func(), bool) {
	name, _ := windows.UTF16PtrFromString(`Local\LGMonitorSwitch`)
	h, err := windows.CreateMutex(nil, false, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(h)
		return nil, false
	}
	if err != nil {
		return func() {}, true
	}
	return func() { windows.CloseHandle(h) }, true
}

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func setAutostart(on bool) error {
	if on {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		return registerRun(exe)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	if err := k.DeleteValue(runValue); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

func registerRun(exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(runValue, `"`+exe+`"`)
}
