package main

import (
	"bytes"
	"testing"
)

// Pacotes validados no monitor com i2ctransfer.
func TestLGSwitchPacket(t *testing.T) {
	cases := map[byte][]byte{
		0x90: {0x50, 0x84, 0x03, 0xF4, 0x00, 0x90, 0xDD},
		0x91: {0x50, 0x84, 0x03, 0xF4, 0x00, 0x91, 0xDC},
	}
	for v, want := range cases {
		if got := lgSwitchPacket(v); !bytes.Equal(got, want) {
			t.Errorf("lgSwitchPacket(%#x) = % x, quer % x", v, got, want)
		}
	}
}

func TestOtherInput(t *testing.T) {
	for _, c := range [][2]string{{"HDMI-1", "HDMI-2"}, {"HDMI-2", "HDMI-1"}} {
		in, _ := inputByName(c[0])
		if got, ok := otherInput(in); !ok || got.Name != c[1] {
			t.Errorf("otherInput(%s) = %s, %v; quer %s", c[0], got.Name, ok, c[1])
		}
	}
}
