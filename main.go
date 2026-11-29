// LG Monitor Switch: ícone na bandeja que troca a entrada de vídeo de um monitor
// LG via DDC/CI, para alternar a tela entre duas máquinas sem usar o botão.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"fyne.io/systray"
)

// runCLI trata os modos de linha de comando, úteis para atalhos de teclado e
// diagnóstico. Retorna false se os argumentos não são de CLI.
//
//	lg-monitor-switch --switch hdmi1|hdmi2
//	lg-monitor-switch --detect
//	lg-monitor-switch --version
func runCLI(args []string) bool {
	switch args[0] {
	case "--version":
		fmt.Println(version)
	case "--detect":
		bus, err := detect()
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println(bus)
	case "--switch":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: lg-monitor-switch --switch hdmi1|hdmi2")
			os.Exit(2)
		}
		for _, in := range inputs {
			if strings.EqualFold(strings.ReplaceAll(in.Name, "-", ""), strings.ReplaceAll(args[1], "-", "")) {
				if err := switchInput(in); err != nil {
					fmt.Fprintln(os.Stderr, "erro:", err)
					os.Exit(1)
				}
				return true
			}
		}
		fmt.Fprintln(os.Stderr, "entrada desconhecida:", args[1])
		os.Exit(2)
	default:
		return false
	}
	return true
}

// version é preenchida no build via -ldflags "-X main.version=...".
var version = "dev"

const appName = "LG Monitor Switch"

func main() {
	if len(os.Args) > 1 && runCLI(os.Args[1:]) {
		return
	}

	// No Windows, copia o executável para %LOCALAPPDATA% e reinicia de lá.
	platformInit()

	release, ok := acquireSingleInstance()
	if !ok {
		log.Println("já existe uma instância rodando")
		return
	}
	defer release()

	systray.Run(onReady, func() {})
}

func onReady() {
	systray.SetIcon(trayIcon)
	systray.SetTitle("")
	systray.SetTooltip(appName)

	var mu sync.Mutex
	cfg := loadConfig()

	items := make([]*systray.MenuItem, len(inputs))
	var reset *systray.MenuItem
	refresh := func() {
		for i, in := range inputs {
			if in.Name == cfg.OwnInput {
				items[i].Hide()
			} else {
				items[i].Show()
			}
		}
		if cfg.OwnInput == "" {
			reset.Hide()
		} else {
			reset.Show()
		}
	}
	for i, in := range inputs {
		item := systray.AddMenuItem("Trocar para "+in.Name, "Muda a entrada do monitor para "+in.Name)
		items[i] = item
		go func(in Input) {
			for range item.ClickedCh {
				if err := switchInput(in); err != nil {
					log.Printf("falha ao trocar para %s: %v", in.Name, err)
					systray.SetTooltip(appName + " - erro: " + err.Error())
					continue
				}
				systray.SetTooltip(appName)
				// Quem pediu para ir para "in" está na outra entrada.
				if own, ok := otherInput(in); ok {
					mu.Lock()
					if cfg.OwnInput != own.Name {
						cfg.OwnInput = own.Name
						if err := saveConfig(cfg); err != nil {
							log.Printf("falha ao salvar configuração: %v", err)
						}
						refresh()
					}
					mu.Unlock()
				}
			}
		}(in)
	}
	reset = systray.AddMenuItem("Redefinir entrada desta máquina", "Volta a mostrar todas as entradas")
	go func() {
		for range reset.ClickedCh {
			mu.Lock()
			cfg.OwnInput = ""
			if err := saveConfig(cfg); err != nil {
				log.Printf("falha ao salvar configuração: %v", err)
			}
			refresh()
			mu.Unlock()
		}
	}()
	refresh()

	systray.AddSeparator()
	auto := systray.AddMenuItemCheckbox("Iniciar com o sistema", "", autostartEnabled())
	systray.AddSeparator()
	ver := systray.AddMenuItem(fmt.Sprintf("Versão %s", version), "")
	ver.Disable()
	quit := systray.AddMenuItem("Sair", "Fecha o "+appName)

	go func() {
		for {
			select {
			case <-auto.ClickedCh:
				want := !auto.Checked()
				if err := setAutostart(want); err != nil {
					log.Printf("falha ao alterar inicialização: %v", err)
					systray.SetTooltip(appName + " - erro: " + err.Error())
					continue
				}
				if want {
					auto.Check()
				} else {
					auto.Uncheck()
				}
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}
