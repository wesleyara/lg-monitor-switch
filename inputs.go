package main

// Input descreve uma entrada de vídeo do monitor.
//
// O LG HDR WFHD (29WN/29WP) ignora o código padrão de MCCS 0x60 (Input Source):
// a tela pisca e volta. Também não informa a entrada ativa em nenhum código.
// Ele obedece ao código proprietário 0xF4, enviado com o endereço de origem
// 0x50 em vez do 0x51 padrão.
type Input struct {
	Name  string
	F4    byte // valor do código proprietário LG 0xF4 (escrita)
	VCP60 byte // valor MCCS padrão (0x60), usado como alternativa no Windows
}

var inputs = []Input{
	{Name: "HDMI-1", F4: 0x90, VCP60: 0x11},
	{Name: "HDMI-2", F4: 0x91, VCP60: 0x12},
}

// lgSwitchPacket monta o pacote DDC/CI de escrita do código 0xF4 com origem
// 0x50. O checksum é o XOR do endereço de destino (0x6E = 0x37<<1) com todos os
// bytes do pacote.
func lgSwitchPacket(value byte) []byte {
	pkt := []byte{0x50, 0x84, 0x03, 0xF4, 0x00, value}
	return append(pkt, xorSum(0x6E, pkt))
}

func xorSum(seed byte, b []byte) byte {
	for _, x := range b {
		seed ^= x
	}
	return seed
}
