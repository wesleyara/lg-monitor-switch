package main

// Input descreve uma entrada de vídeo do monitor.
//
// O LG HDR WFHD (29WN/29WP) ignora o código padrão de MCCS 0x60 (Input Source):
// a tela pisca e volta. Ele obedece ao código proprietário 0xF4, enviado com o
// endereço de origem 0x50 em vez do 0x51 padrão.
type Input struct {
	Name    string
	Machine string // a máquina ligada nessa entrada, só para o texto do menu
	F4      byte   // valor do código proprietário LG 0xF4
	VCP60   byte   // valor MCCS padrão (0x60), usado como alternativa no Windows
}

func (i Input) Label() string {
	if i.Machine == "" {
		return i.Name
	}
	return i.Name + " (" + i.Machine + ")"
}

var inputs = []Input{
	{Name: "HDMI-1", Machine: "notebook", F4: 0x90, VCP60: 0x11},
	{Name: "HDMI-2", Machine: "PC", F4: 0x91, VCP60: 0x12},
}

// lgSwitchPacket monta o pacote DDC/CI de escrita do código 0xF4 com origem
// 0x50. O checksum é o XOR do endereço de destino (0x6E = 0x37<<1) com todos os
// bytes do pacote.
func lgSwitchPacket(value byte) []byte {
	pkt := []byte{0x50, 0x84, 0x03, 0xF4, 0x00, value}
	sum := byte(0x6E)
	for _, b := range pkt {
		sum ^= b
	}
	return append(pkt, sum)
}
