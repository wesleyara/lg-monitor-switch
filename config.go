package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// O monitor não informa por DDC qual entrada está ativa (0x60, 0xF4 e 0xF5
// devolvem sempre o mesmo valor). Por isso o app aprende a entrada desta
// máquina: quem pede para trocar para uma entrada está, necessariamente, na
// outra.

type config struct {
	OwnInput string `json:"own_input,omitempty"`
	// Hotkey é o ID do atalho (ver hotkeys) ou "none"; vazio = padrão.
	Hotkey string `json:"hotkey,omitempty"`
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "lg-monitor-switch", "config.json")
}

func loadConfig() config {
	var c config
	if b, err := os.ReadFile(configPath()); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if _, ok := inputByName(c.OwnInput); !ok {
		c.OwnInput = ""
	}
	if _, ok := hotkeyByID(c.Hotkey); !ok && c.Hotkey != hotkeyNone {
		c.Hotkey = defaultHotkey
	}
	return c
}

func saveConfig(c config) error {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}

func inputByName(name string) (Input, bool) {
	for _, in := range inputs {
		if in.Name == name {
			return in, true
		}
	}
	return Input{}, false
}

// otherInput devolve a entrada que não é a do alvo (o monitor tem duas).
func otherInput(target Input) (Input, bool) {
	if len(inputs) != 2 {
		return Input{}, false
	}
	for _, in := range inputs {
		if in.Name != target.Name {
			return in, true
		}
	}
	return Input{}, false
}
