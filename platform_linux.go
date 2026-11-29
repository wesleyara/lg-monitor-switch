package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

//go:embed assets/icon.png
var trayIcon []byte

const (
	desktopFile       = "lg-monitor-switch.desktop"
	systemAutostartFn = "/etc/xdg/autostart/" + desktopFile
)

func platformInit() {}

func acquireSingleInstance() (func(), bool) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	f, err := os.OpenFile(filepath.Join(dir, "lg-monitor-switch.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}, true
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, false
	}
	return func() { f.Close() }, true
}

// Inicialização automática segue o padrão XDG: o .deb instala a entrada em
// /etc/xdg/autostart, e o usuário a desliga com uma cópia em
// ~/.config/autostart contendo Hidden=true.

func userAutostartPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "autostart", desktopFile)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func autostartEnabled() bool {
	if b, err := os.ReadFile(userAutostartPath()); err == nil {
		return !strings.Contains(string(b), "Hidden=true")
	}
	return fileExists(systemAutostartFn)
}

func desktopEntry(hidden bool) string {
	exe, err := os.Executable()
	if err != nil {
		exe = "lg-monitor-switch"
	}
	s := "[Desktop Entry]\nType=Application\nName=LG Monitor Switch\n" +
		"Comment=Troca a entrada do monitor LG pela bandeja\n" +
		"Exec=" + exe + "\nIcon=lg-monitor-switch\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
	if hidden {
		s += "Hidden=true\n"
	}
	return s
}

func setAutostart(on bool) error {
	user := userAutostartPath()
	system := fileExists(systemAutostartFn)
	switch {
	case on && system:
		// Remove a nossa sobreposição e volta a valer a entrada do sistema.
		if err := os.Remove(user); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	case !on && !system:
		if err := os.Remove(user); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(user), 0o755); err != nil {
		return err
	}
	return os.WriteFile(user, []byte(desktopEntry(!on)), 0o644)
}
