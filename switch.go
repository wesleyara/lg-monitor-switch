package main

import (
	"fmt"
	"log"
	"time"
)

// Tempo para o monitor e o sistema se ajustarem entre o comando DDC e a
// mudança no arranjo de telas.
const displaySettle = 1500 * time.Millisecond

// switchTo muda a entrada do monitor e ajusta as telas: indo para a outra
// entrada, a LG é desligada aqui; voltando para a desta máquina (own), ela é
// religada antes. Se as máquinas estiverem pareadas, a outra faz o inverso;
// falhas dela não impedem a troca.
func switchTo(target Input, own string) error {
	if target.Name == own {
		if displayReleased() {
			if err := reclaimDisplay(); err != nil {
				return fmt.Errorf("religar a LG: %w", err)
			}
			time.Sleep(displaySettle)
		}
		if err := switchInput(target); err != nil {
			return err
		}
		if other, ok := otherInput(target); ok {
			tellPeer(peerHide, other)
		}
		return nil
	}

	// A outra máquina precisa estar com sinal antes de o monitor ir para ela.
	if tellPeer(peerShow, target) {
		time.Sleep(displaySettle)
	}
	if err := switchInput(target); err != nil {
		return err
	}
	time.Sleep(displaySettle)
	if err := releaseDisplay(); err != nil {
		return fmt.Errorf("desligar a LG nesta máquina: %w", err)
	}
	return nil
}

// tellPeer diz se a outra máquina, pareada, confirmou o pedido.
func tellPeer(cmd string, to Input) bool {
	if loadPeerKey() == nil {
		return false
	}
	if err := askPeer(cmd, to); err != nil {
		log.Printf("outra máquina (%s): %v", to.Name, err)
		return false
	}
	return true
}
