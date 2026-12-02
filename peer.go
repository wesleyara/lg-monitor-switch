package main

// Comunicação opcional entre as duas máquinas pela rede local. Cada uma só
// consegue desligar e religar a própria saída para a LG; pareadas, quem troca
// avisa a outra para fazer a parte dela.
//
// Sem a chave de pareamento nada é aberto nem enviado. As mensagens vão por
// broadcast UDP, assinadas com HMAC-SHA256.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	peerPort    = 47809
	peerTimeout = 3 * time.Second
	peerResend  = 500 * time.Millisecond
	// Intervalo para notar um --pair ou --unpair com o app aberto.
	peerPoll = 2 * time.Second
	// Mensagens mais antigas (ou adiantadas) que isso são descartadas.
	peerMaxSkew = 2 * time.Minute

	peerShow = "show" // religue a LG: o monitor vai para você
	peerHide = "hide" // desligue a LG: o monitor saiu de você
	peerDone = "done"
	peerFail = "fail"
)

type peerMsg struct {
	Cmd string `json:"cmd"`
	// To é a entrada da máquina destinatária.
	To    string `json:"to"`
	Nonce string `json:"nonce"`
	Time  int64  `json:"time"`
	Error string `json:"error,omitempty"`
	MAC   string `json:"mac"`
}

func (m peerMsg) sign(key []byte) string {
	m.MAC = ""
	b, _ := json.Marshal(m)
	h := hmac.New(sha256.New, key)
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

func encodePeerMsg(key []byte, m peerMsg) []byte {
	m.MAC = m.sign(key)
	b, _ := json.Marshal(m)
	return b
}

func decodePeerMsg(key, b []byte, now time.Time) (peerMsg, bool) {
	var m peerMsg
	if json.Unmarshal(b, &m) != nil || !hmac.Equal([]byte(m.MAC), []byte(m.sign(key))) {
		return m, false
	}
	age := now.Sub(time.Unix(m.Time, 0))
	return m, age < peerMaxSkew && age > -peerMaxSkew
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// A chave fica fora do config.json para a bandeja, ao salvar, não apagar um
// pareamento feito pela linha de comando.
func peerKeyPath() string {
	return filepath.Join(filepath.Dir(configPath()), "peer.key")
}

// loadPeerKey devolve nil se a máquina não está pareada.
func loadPeerKey() []byte {
	b, err := os.ReadFile(peerKeyPath())
	if err != nil {
		return nil
	}
	key, err := parsePeerCode(string(b))
	if err != nil {
		return nil
	}
	return key
}

func parsePeerCode(code string) ([]byte, error) {
	key, err := hex.DecodeString(strings.TrimSpace(code))
	if err != nil || len(key) != 16 {
		return nil, errors.New("código de pareamento inválido (32 caracteres hexadecimais)")
	}
	return key, nil
}

// pair grava o código de pareamento; vazio gera um novo.
func pair(code string) (string, error) {
	if code == "" {
		c, err := randomHex(16)
		if err != nil {
			return "", err
		}
		code = c
	}
	key, err := parsePeerCode(code)
	if err != nil {
		return "", err
	}
	code = hex.EncodeToString(key)
	if err := os.MkdirAll(filepath.Dir(peerKeyPath()), 0o755); err != nil {
		return "", err
	}
	if err := unpair(); err != nil { // recria com a permissão certa
		return "", err
	}
	return code, os.WriteFile(peerKeyPath(), []byte(code+"\n"), 0o600)
}

func unpair() error {
	if err := os.Remove(peerKeyPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// broadcastAddrs lista o endereço de broadcast de cada rede IPv4 ativa.
func broadcastAddrs() []*net.UDPAddr {
	var out []*net.UDPAddr
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, mask := n.IP.To4(), n.Mask
			if ip == nil || len(mask) != net.IPv4len {
				continue
			}
			b := make(net.IP, net.IPv4len)
			for k := range b {
				b[k] = ip[k] | ^mask[k]
			}
			out = append(out, &net.UDPAddr{IP: b, Port: peerPort})
		}
	}
	return out
}

// askPeer manda o comando para a máquina da entrada "to" e espera a resposta.
// Sem pareamento não faz nada.
func askPeer(cmd string, to Input) error {
	key := loadPeerKey()
	if key == nil {
		return nil
	}
	return sendPeer(key, cmd, to.Name, broadcastAddrs(), peerTimeout)
}

func sendPeer(key []byte, cmd, to string, targets []*net.UDPAddr, timeout time.Duration) error {
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	nonce, err := randomHex(12)
	if err != nil {
		return err
	}
	req := encodePeerMsg(key, peerMsg{Cmd: cmd, To: to, Nonce: nonce, Time: time.Now().Unix()})
	buf := make([]byte, 2048)
	for end := time.Now().Add(timeout); time.Now().Before(end); {
		for _, t := range targets {
			_, _ = conn.WriteToUDP(req, t)
		}
		_ = conn.SetReadDeadline(time.Now().Add(peerResend))
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				break // reenvia
			}
			m, ok := decodePeerMsg(key, buf[:n], time.Now())
			if !ok || m.Nonce != nonce {
				continue
			}
			switch m.Cmd {
			case peerDone:
				return nil
			case peerFail:
				return fmt.Errorf("a outra máquina falhou: %s", m.Error)
			}
		}
	}
	return errors.New("a outra máquina não respondeu")
}

// servePeer atende os pedidos endereçados à entrada desta máquina até conn ser
// fechada. A chave e a entrada são relidas a cada mensagem.
func servePeer(conn *net.UDPConn, key func() []byte, own func() string, handle func(cmd string) error) {
	replies := map[string][]byte{} // por nonce: reenvios não repetem a ação
	buf := make([]byte, 2048)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			time.Sleep(peerResend)
			continue
		}
		k := key()
		if k == nil {
			continue
		}
		m, ok := decodePeerMsg(k, buf[:n], time.Now())
		// O broadcast também chega a quem enviou: só vale o que é para nós.
		if !ok || m.To == "" || m.To != own() || (m.Cmd != peerShow && m.Cmd != peerHide) {
			continue
		}
		reply, seen := replies[m.Nonce]
		if !seen {
			r := peerMsg{Cmd: peerDone, To: m.To, Nonce: m.Nonce}
			if err := handle(m.Cmd); err != nil {
				r.Cmd, r.Error = peerFail, err.Error()
			}
			r.Time = time.Now().Unix()
			reply = encodePeerMsg(k, r)
			if len(replies) >= 100 {
				clear(replies)
			}
			replies[m.Nonce] = reply
		}
		_, _ = conn.WriteToUDP(reply, from)
	}
}

// peerListener mantém a porta aberta só enquanto a máquina estiver pareada.
type peerListener struct {
	addr   *net.UDPAddr
	conn   *net.UDPConn
	handle func(cmd string) error
}

// sync abre ou fecha a porta conforme o pareamento atual e diz se há chave.
func (l *peerListener) sync() (paired bool, err error) {
	paired = loadPeerKey() != nil
	switch {
	case paired && l.conn == nil:
		conn, err := net.ListenUDP("udp4", l.addr)
		if err != nil {
			return paired, err
		}
		l.conn = conn
		go servePeer(conn, loadPeerKey, func() string { return loadConfig().OwnInput }, l.handle)
	case !paired && l.conn != nil:
		err = l.conn.Close()
		l.conn = nil
	}
	return paired, err
}

// listenPeer atende a outra máquina enquanto esta estiver pareada,
// acompanhando --pair e --unpair feitos com o app aberto. changed é chamada no
// início e quando o estado muda.
func listenPeer(changed func(paired bool, err error)) {
	l := &peerListener{
		addr: &net.UDPAddr{Port: peerPort},
		handle: func(cmd string) error {
			if cmd == peerShow {
				return reclaimDisplay()
			}
			return releaseDisplay()
		},
	}
	last := ""
	check := func() {
		paired, err := l.sync()
		if state := fmt.Sprint(paired, err); state != last {
			last = state
			changed(paired, err)
		}
	}
	check()
	go func() {
		for range time.Tick(peerPoll) {
			check()
		}
	}()
}
