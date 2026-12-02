package main

import "fmt"

// Hotkey é um atalho de teclado pré-definido que alterna o monitor para a
// outra entrada (a que não é desta máquina).
type Hotkey struct {
	ID    string // salvo na configuração
	Label string // texto do menu
	GNOME string // formato do gsettings
	Mods  uint32 // modificadores do RegisterHotKey (Windows)
	VK    uint32 // virtual-key code (Windows)
}

const (
	modAlt     = 0x1
	modControl = 0x2
	modShift   = 0x4
	modWin     = 0x8
)

const (
	hotkeyNone    = "none"
	defaultHotkey = "ctrl+alt+m"
)

var hotkeys = []Hotkey{
	{ID: "ctrl+alt+m", Label: "Ctrl+Alt+M", GNOME: "<Control><Alt>m", Mods: modControl | modAlt, VK: 'M'},
	{ID: "ctrl+alt+s", Label: "Ctrl+Alt+S", GNOME: "<Control><Alt>s", Mods: modControl | modAlt, VK: 'S'},
	{ID: "super+shift+m", Label: "Super+Shift+M", GNOME: "<Super><Shift>m", Mods: modWin | modShift, VK: 'M'},
	{ID: "super+f12", Label: "Super+F12", GNOME: "<Super>F12", Mods: modWin, VK: 0x7B},
	{ID: "ctrl+alt+f12", Label: "Ctrl+Alt+F12", GNOME: "<Control><Alt>F12", Mods: modControl | modAlt, VK: 0x7B},
}

func hotkeyByID(id string) (Hotkey, bool) {
	for _, h := range hotkeys {
		if h.ID == id {
			return h, true
		}
	}
	return Hotkey{}, false
}

// toggle troca para a entrada que não é desta máquina ou, se a LG foi
// desligada aqui por uma troca anterior, traz o monitor de volta.
func toggle() error {
	cfg := loadConfig()
	own, ok := inputByName(cfg.OwnInput)
	if !ok {
		return fmt.Errorf("entrada desta máquina desconhecida: troque uma vez pelo menu para o app aprender")
	}
	if displayReleased() {
		return switchTo(own, own.Name)
	}
	target, ok := otherInput(own)
	if !ok {
		return fmt.Errorf("não há outra entrada")
	}
	return switchTo(target, own.Name)
}
