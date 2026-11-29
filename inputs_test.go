package main

import (
	"bytes"
	"testing"
)

// Pacotes validados à mão no monitor com i2ctransfer.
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
