package main

import (
	"net"
	"testing"
	"time"
)

func TestPeerRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		servePeer(conn, func() []byte { return key }, func() string { return "HDMI-1" },
			func(cmd string) error {
				got <- cmd
				time.Sleep(peerResend + 100*time.Millisecond) // força um reenvio
				return nil
			})
	}()
	defer func() { conn.Close(); <-done }()
	to := []*net.UDPAddr{conn.LocalAddr().(*net.UDPAddr)}

	if err := sendPeer(key, peerShow, "HDMI-1", to, 2*time.Second); err != nil {
		t.Fatal(err)
	}
	if sendPeer(key, peerHide, "HDMI-2", to, time.Second) == nil {
		t.Fatal("pedido para outra entrada deveria ser ignorado")
	}
	if sendPeer([]byte("outra-chave-1234"), peerHide, "HDMI-1", to, time.Second) == nil {
		t.Fatal("chave errada deveria ser ignorada")
	}
	if len(got) != 1 || <-got != peerShow {
		t.Fatal("a ação deveria rodar uma única vez")
	}
}

func TestPeerMsgExpires(t *testing.T) {
	key := []byte("0123456789abcdef")
	b := encodePeerMsg(key, peerMsg{Cmd: peerShow, Time: time.Now().Add(-time.Hour).Unix()})
	if _, ok := decodePeerMsg(key, b, time.Now()); ok {
		t.Fatal("mensagem antiga aceita")
	}
}

func TestPairing(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if loadPeerKey() != nil {
		t.Fatal("não deveria estar pareada")
	}
	code, err := pair("")
	if err != nil || len(code) != 32 || loadPeerKey() == nil {
		t.Fatal(code, err)
	}
	if _, err := pair("xyz"); err == nil || loadPeerKey() == nil {
		t.Fatal("código inválido não pode apagar o pareamento")
	}
	if err := unpair(); err != nil || loadPeerKey() != nil {
		t.Fatal("unpair", err)
	}
}
