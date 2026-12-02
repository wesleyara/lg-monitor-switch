package main

import (
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
)

// notebook simula uma tela interna 1920x1080 à esquerda e a LG, principal, à
// direita.
func notebook() displayState {
	yes := dbus.MakeVariant(true)
	mode := func(id string, w, h int32) []monitorMode {
		return []monitorMode{{ID: id, Width: w, Height: h, PreferredScale: 1, Scales: []float64{1},
			Props: map[string]dbus.Variant{"is-current": yes, "is-preferred": yes}}}
	}
	in := monitorID{Connector: "eDP-1", Vendor: "AUO"}
	lg := monitorID{Connector: "HDMI-1", Vendor: "GSM"}
	return displayState{
		Monitors: []monitor{
			{ID: in, Modes: mode("fhd", 1920, 1080), Props: map[string]dbus.Variant{"is-builtin": yes}},
			{ID: lg, Modes: mode("uw", 2560, 1080)},
		},
		Logical: []logicalMonitor{
			{X: 0, Scale: 1, Monitors: []monitorID{in}},
			{X: 1920, Scale: 1, Primary: true, Monitors: []monitorID{lg}},
		},
	}
}

func TestReleaseAndReclaim(t *testing.T) {
	s := notebook()
	before := s.layout()
	rest, ok := s.withoutLG()
	if !ok || len(rest) != 1 || rest[0].Outputs[0].Connector != "eDP-1" || !rest[0].Primary || rest[0].X != 0 {
		t.Fatalf("sem a LG: %+v %v", rest, ok)
	}

	s.Logical = s.Logical[:1]
	s.Logical[0].Primary = true
	if !s.released() {
		t.Fatal("LG deveria estar desligada")
	}
	got, err := s.withLG(before)
	if err != nil || !reflect.DeepEqual(got, before) {
		t.Fatalf("restaurar: %+v %v", got, err)
	}
	got, err = s.withLG(nil)
	if err != nil || len(got) != 2 || got[1].X != 1920 || got[1].Outputs[0].Mode != "uw" || got[1].Primary {
		t.Fatalf("sem arranjo salvo: %+v %v", got, err)
	}
}

func TestOnlyLGIsKept(t *testing.T) {
	s := notebook()
	s.Monitors, s.Logical = s.Monitors[1:], s.Logical[1:]
	if rest, ok := s.withoutLG(); ok {
		t.Fatalf("não pode desligar a única tela: %+v", rest)
	}
	if s.released() {
		t.Fatal("LG está ligada")
	}
}
