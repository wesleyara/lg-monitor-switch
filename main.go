// Monitor Switch: ícone na bandeja que troca a entrada de vídeo de um monitor
// LG via DDC/CI, para alternar a tela entre duas máquinas sem usar o botão.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"fyne.io/systray"
)

// runCLI trata os modos de linha de comando, úteis para atalhos de teclado e
// diagnóstico. Retorna false se os argumentos não são de CLI.
//
//	monitor-switch --switch hdmi1|hdmi2
//	monitor-switch --detect
//	monitor-switch --version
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
			fmt.Fprintln(os.Stderr, "uso: monitor-switch --switch hdmi1|hdmi2")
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

const appName = "Monitor Switch"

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

	status := systray.AddMenuItem("Pronto", "")
	status.Disable()
	systray.AddSeparator()

	for _, in := range inputs {
		item := systray.AddMenuItem("Ir para "+in.Label(), "Muda a entrada do monitor para "+in.Name)
		go func(in Input, item *systray.MenuItem) {
			for range item.ClickedCh {
				if err := switchInput(in); err != nil {
					log.Printf("falha ao trocar para %s: %v", in.Name, err)
					status.SetTitle("Erro: " + err.Error())
					systray.SetTooltip(appName + " - erro: " + err.Error())
					continue
				}
				status.SetTitle("Último comando: " + in.Name)
				systray.SetTooltip(appName)
			}
		}(in, item)
	}

	systray.AddSeparator()
	auto := systray.AddMenuItemCheckbox("Iniciar com o sistema", "", autostartEnabled())
	systray.AddSeparator()
	ver := systray.AddMenuItem(fmt.Sprintf("Versão %s", version), "")
	ver.Disable()
	quit := systray.AddMenuItem("Sair", "Fecha o Monitor Switch")

	go func() {
		for {
			select {
			case <-auto.ClickedCh:
				want := !auto.Checked()
				if err := setAutostart(want); err != nil {
					log.Printf("falha ao alterar inicialização: %v", err)
					status.SetTitle("Erro: " + err.Error())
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
