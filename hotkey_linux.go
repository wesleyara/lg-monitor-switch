package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// No Linux o atalho é registrado como atalho personalizado do GNOME
// (Configurações → Teclado → Atalhos personalizados), que roda
// `lg-monitor-switch --toggle`. Funciona em X11 e Wayland, onde apps não podem
// capturar teclas globais.

const (
	mediaKeysSchema = "org.gnome.settings-daemon.plugins.media-keys"
	customSchema    = mediaKeysSchema + ".custom-keybinding"
	customPath      = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/lg-monitor-switch/"
)

func gsettings(args ...string) (string, error) {
	out, err := exec.Command("gsettings", args...).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		return s, fmt.Errorf("gsettings %s: %v: %s", strings.Join(args, " "), err, s)
	}
	return s, nil
}

// hotkeySupported diz se dá para registrar atalhos (GNOME e derivados).
func hotkeySupported() bool {
	out, err := gsettings("writable", mediaKeysSchema, "custom-keybindings")
	return err == nil && out == "true"
}

// parseStrv lê uma lista do gsettings: "@as []" ou "['/a/', '/b/']".
func parseStrv(s string) []string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "@as")
	s = strings.Trim(strings.TrimSpace(s), "[]")
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.Trim(strings.TrimSpace(p), "'\"")
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func formatStrv(v []string) string {
	q := make([]string, len(v))
	for i, s := range v {
		q[i] = "'" + s + "'"
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// applyHotkey registra o atalho (ou remove, com hotkeyNone).
func applyHotkey(id string) error {
	if !hotkeySupported() {
		return fmt.Errorf("atalhos só são suportados no GNOME")
	}
	cur, err := gsettings("get", mediaKeysSchema, "custom-keybindings")
	if err != nil {
		return err
	}
	paths := parseStrv(cur)
	idx := -1
	for i, p := range paths {
		if p == customPath {
			idx = i
		}
	}
	rel := customSchema + ":" + customPath

	h, ok := hotkeyByID(id)
	if !ok {
		if idx >= 0 {
			paths = append(paths[:idx], paths[idx+1:]...)
			if _, err := gsettings("set", mediaKeysSchema, "custom-keybindings", formatStrv(paths)); err != nil {
				return err
			}
		}
		for _, k := range []string{"name", "command", "binding"} {
			_, _ = gsettings("reset", rel, k)
		}
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		exe = "lg-monitor-switch"
	}
	for _, kv := range [][2]string{
		{"name", appName},
		{"command", exe + " --toggle"},
		{"binding", h.GNOME},
	} {
		if _, err := gsettings("set", rel, kv[0], kv[1]); err != nil {
			return err
		}
	}
	if idx < 0 {
		paths = append(paths, customPath)
		if _, err := gsettings("set", mediaKeysSchema, "custom-keybindings", formatStrv(paths)); err != nil {
			return err
		}
	}
	return nil
}
