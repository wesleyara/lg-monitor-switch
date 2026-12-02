package main

// Quando o monitor LG é uma segunda tela (notebook), trocar a entrada não
// desconecta nada: o sistema continua desenhando janelas numa tela que ninguém
// vê. Por isso, ao sair, desligamos a saída da LG pelo Mutter (GNOME, X11 e
// Wayland), o que devolve as janelas para a tela do notebook; na volta,
// restauramos o arranjo anterior. Numa máquina só com a LG nada muda.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/godbus/dbus/v5"
)

const (
	mutterName = "org.gnome.Mutter.DisplayConfig"
	mutterPath = dbus.ObjectPath("/org/gnome/Mutter/DisplayConfig")

	// Temporário: não grava no monitors.xml nem pede confirmação.
	methodTemporary = uint32(1)

	// layout-mode 1: posições em pixels lógicos (divididos pela escala).
	layoutLogical = uint32(1)
)

// Estruturas de org.gnome.Mutter.DisplayConfig.GetCurrentState.
type monitorID struct{ Connector, Vendor, Product, Serial string }

type monitorMode struct {
	ID             string
	Width, Height  int32
	Refresh        float64
	PreferredScale float64
	Scales         []float64
	Props          map[string]dbus.Variant
}

type monitor struct {
	ID    monitorID
	Modes []monitorMode
	Props map[string]dbus.Variant
}

type logicalMonitor struct {
	X, Y      int32
	Scale     float64
	Transform uint32
	Primary   bool
	Monitors  []monitorID
	Props     map[string]dbus.Variant
}

type displayState struct {
	Serial   uint32
	Monitors []monitor
	Logical  []logicalMonitor
	Props    map[string]dbus.Variant
}

// layoutEntry é uma tela lógica do arranjo, no formato que salvamos em disco.
type layoutEntry struct {
	X         int32          `json:"x"`
	Y         int32          `json:"y"`
	Scale     float64        `json:"scale"`
	Transform uint32         `json:"transform"`
	Primary   bool           `json:"primary"`
	Outputs   []layoutOutput `json:"outputs"`
}

type layoutOutput struct {
	Connector string `json:"connector"`
	Mode      string `json:"mode"`
}

// Argumentos de ApplyMonitorsConfig.
type applyMonitor struct {
	Connector, Mode string
	Props           map[string]dbus.Variant
}

type applyLogical struct {
	X, Y      int32
	Scale     float64
	Transform uint32
	Primary   bool
	Monitors  []applyMonitor
}

func (s displayState) monitor(connector string) (monitor, bool) {
	for _, m := range s.Monitors {
		if m.ID.Connector == connector {
			return m, true
		}
	}
	return monitor{}, false
}

func boolProp(p map[string]dbus.Variant, key string) bool {
	v, _ := p[key].Value().(bool)
	return v
}

func (m monitor) mode(flag string) (monitorMode, bool) {
	for _, md := range m.Modes {
		if boolProp(md.Props, flag) {
			return md, true
		}
	}
	return monitorMode{}, false
}

func (s displayState) isLG(connector string) bool {
	m, ok := s.monitor(connector)
	return ok && m.ID.Vendor == "GSM"
}

// layout devolve o arranjo atual.
func (s displayState) layout() []layoutEntry {
	var out []layoutEntry
	for _, l := range s.Logical {
		e := layoutEntry{X: l.X, Y: l.Y, Scale: l.Scale, Transform: l.Transform, Primary: l.Primary}
		for _, id := range l.Monitors {
			m, ok := s.monitor(id.Connector)
			if !ok {
				continue
			}
			if md, ok := m.mode("is-current"); ok {
				e.Outputs = append(e.Outputs, layoutOutput{id.Connector, md.ID})
			}
		}
		out = append(out, e)
	}
	return out
}

func (s displayState) lgActive() bool {
	for _, e := range s.layout() {
		for _, o := range e.Outputs {
			if s.isLG(o.Connector) {
				return true
			}
		}
	}
	return false
}

// released diz se a LG está conectada mas desligada.
func (s displayState) released() bool {
	return !s.lgActive() && slices.ContainsFunc(s.Monitors, func(m monitor) bool { return m.ID.Vendor == "GSM" })
}

// width é a largura que a tela ocupa no arranjo.
func (s displayState) width(e layoutEntry) int32 {
	if len(e.Outputs) == 0 {
		return 0
	}
	m, _ := s.monitor(e.Outputs[0].Connector)
	for _, md := range m.Modes {
		if md.ID != e.Outputs[0].Mode {
			continue
		}
		w := md.Width
		if e.Transform%2 == 1 { // girada em 90° ou 270°
			w = md.Height
		}
		if mode, _ := s.Props["layout-mode"].Value().(uint32); mode == layoutLogical && e.Scale > 0 {
			w = int32(float64(w)/e.Scale + 0.5)
		}
		return w
	}
	return 0
}

// withoutLG devolve o arranjo sem a LG, com a tela interna como principal.
// ok é false se não há o que desligar ou se não sobraria nenhuma tela.
func (s displayState) withoutLG() (rest []layoutEntry, ok bool) {
	if !s.lgActive() {
		return nil, false
	}
	for _, e := range s.layout() {
		e.Outputs = slices.DeleteFunc(e.Outputs, func(o layoutOutput) bool { return s.isLG(o.Connector) })
		if len(e.Outputs) > 0 {
			rest = append(rest, e)
		}
	}
	if len(rest) == 0 {
		return nil, false
	}

	// O Mutter exige telas encostadas a partir de (0,0).
	sort.SliceStable(rest, func(a, b int) bool { return rest[a].X < rest[b].X })
	var x int32
	for i := range rest {
		rest[i].X, rest[i].Y = x, 0
		x += s.width(rest[i])
	}

	main := slices.IndexFunc(rest, func(e layoutEntry) bool {
		return slices.ContainsFunc(e.Outputs, func(o layoutOutput) bool {
			m, _ := s.monitor(o.Connector)
			return boolProp(m.Props, "is-builtin")
		})
	})
	if main < 0 {
		main = max(0, slices.IndexFunc(rest, func(e layoutEntry) bool { return e.Primary }))
	}
	for i := range rest {
		rest[i].Primary = i == main
	}
	return rest, true
}

// fits diz se um arranjo salvo ainda vale para as telas conectadas.
func (s displayState) fits(layout []layoutEntry) bool {
	lg := false
	for _, e := range layout {
		for _, o := range e.Outputs {
			m, ok := s.monitor(o.Connector)
			if !ok || !slices.ContainsFunc(m.Modes, func(md monitorMode) bool { return md.ID == o.Mode }) {
				return false
			}
			lg = lg || s.isLG(o.Connector)
		}
	}
	return lg
}

// withLG religa a LG: no arranjo salvo, se ainda servir, ou à direita das
// telas atuais.
func (s displayState) withLG(saved []layoutEntry) ([]layoutEntry, error) {
	if s.fits(saved) {
		return saved, nil
	}
	out := s.layout()
	var right int32
	scale := 1.0
	for _, e := range out {
		right = max(right, e.X+s.width(e))
		if e.Primary {
			scale = e.Scale
		}
	}
	for _, m := range s.Monitors {
		if m.ID.Vendor != "GSM" {
			continue
		}
		md, ok := m.mode("is-preferred")
		if !ok {
			if len(m.Modes) == 0 {
				continue
			}
			md = m.Modes[0]
		}
		if !slices.Contains(md.Scales, scale) {
			scale = md.PreferredScale
		}
		return append(out, layoutEntry{
			X: right, Scale: scale, Primary: len(out) == 0,
			Outputs: []layoutOutput{{m.ID.Connector, md.ID}},
		}), nil
	}
	return nil, fmt.Errorf("monitor LG não encontrado nas telas conectadas")
}

func applyArgs(layout []layoutEntry) []applyLogical {
	var out []applyLogical
	for _, e := range layout {
		a := applyLogical{X: e.X, Y: e.Y, Scale: e.Scale, Transform: e.Transform, Primary: e.Primary}
		for _, o := range e.Outputs {
			a.Monitors = append(a.Monitors, applyMonitor{o.Connector, o.Mode, map[string]dbus.Variant{}})
		}
		out = append(out, a)
	}
	return out
}

func readDisplays() (dbus.BusObject, displayState, error) {
	var s displayState
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, s, err
	}
	obj := conn.Object(mutterName, mutterPath)
	err = obj.Call(mutterName+".GetCurrentState", 0).Store(&s.Serial, &s.Monitors, &s.Logical, &s.Props)
	return obj, s, err
}

func applyLayout(obj dbus.BusObject, serial, method uint32, layout []layoutEntry) error {
	return obj.Call(mutterName+".ApplyMonitorsConfig", 0,
		serial, method, applyArgs(layout), map[string]dbus.Variant{}).Err
}

func layoutPath() string {
	return filepath.Join(filepath.Dir(configPath()), "layout.json")
}

// displayReleased diz se a LG está desligada nesta máquina. Fora do GNOME é
// sempre false.
func displayReleased() bool {
	_, s, err := readDisplays()
	return err == nil && s.released()
}

// releaseDisplay desliga a LG se houver outra tela ativa. Fora do GNOME não
// faz nada.
func releaseDisplay() error {
	obj, s, err := readDisplays()
	if err != nil {
		return nil
	}
	rest, ok := s.withoutLG()
	if !ok {
		return nil
	}
	b, err := json.Marshal(s.layout())
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(layoutPath()), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(layoutPath(), b, 0o644); err != nil {
		return err
	}
	return applyLayout(obj, s.Serial, methodTemporary, rest)
}

// reclaimDisplay religa a LG desligada por releaseDisplay.
func reclaimDisplay() error {
	obj, s, err := readDisplays()
	if err != nil || !s.released() {
		return nil
	}
	var saved []layoutEntry
	if b, err := os.ReadFile(layoutPath()); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	layout, err := s.withLG(saved)
	if err != nil {
		return err
	}
	return applyLayout(obj, s.Serial, methodTemporary, layout)
}

// watchDisplays chama fn sempre que o arranjo de telas muda.
func watchDisplays(fn func()) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return
	}
	if err := conn.AddMatchSignal(dbus.WithMatchInterface(mutterName), dbus.WithMatchMember("MonitorsChanged")); err != nil {
		return
	}
	ch := make(chan *dbus.Signal, 16)
	conn.Signal(ch)
	go func() {
		for sig := range ch {
			if sig.Name == mutterName+".MonitorsChanged" {
				fn()
			}
		}
	}()
}
