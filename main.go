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
//	lg-monitor-switch --toggle   (vai para a entrada que não é desta máquina)
//	lg-monitor-switch --switch hdmi1|hdmi2
//	lg-monitor-switch --detect
//	lg-monitor-switch --pair [código]  (pareia com a outra máquina)
//	lg-monitor-switch --unpair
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
	case "--pair":
		code := ""
		if len(args) > 1 {
			code = args[1]
		}
		c, err := pair(code)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if code == "" {
			fmt.Printf("Pareamento criado. Na outra máquina, rode:\n\n  lg-monitor-switch --pair %s\n\n", c)
		}
		fmt.Println("O app aberto aplica o pareamento em alguns segundos.")
	case "--unpair":
		if err := unpair(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("Pareamento removido. O app aberto para de ouvir a rede em alguns segundos.")
	case "--toggle":
		if err := toggle(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "--switch":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: lg-monitor-switch --switch hdmi1|hdmi2")
			os.Exit(2)
		}
		for _, in := range inputs {
			if strings.EqualFold(strings.ReplaceAll(in.Name, "-", ""), strings.ReplaceAll(args[1], "-", "")) {
				if err := switchTo(in, loadConfig().OwnInput); err != nil {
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
	var reset, back *systray.MenuItem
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
		if cfg.OwnInput != "" && displayReleased() {
			back.Show()
		} else {
			back.Hide()
		}
	}
	for i, in := range inputs {
		item := systray.AddMenuItem("Trocar para "+in.Name, "Muda a entrada do monitor para "+in.Name)
		items[i] = item
		go func(in Input) {
			for range item.ClickedCh {
				// Quem pede para ir para "in" está na outra entrada.
				own, hasOwn := otherInput(in)
				if err := switchTo(in, own.Name); err != nil {
					log.Printf("falha ao trocar para %s: %v", in.Name, err)
					systray.SetTooltip(appName + " - erro: " + err.Error())
					continue
				}
				systray.SetTooltip(appName)
				if hasOwn {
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
	back = systray.AddMenuItem("Trazer o monitor de volta", "Religa a LG nesta máquina e troca para a entrada dela")
	go func() {
		for range back.ClickedCh {
			mu.Lock()
			name := cfg.OwnInput
			mu.Unlock()
			own, ok := inputByName(name)
			if !ok {
				continue
			}
			if err := switchTo(own, name); err != nil {
				log.Printf("falha ao trazer o monitor de volta: %v", err)
				systray.SetTooltip(appName + " - erro: " + err.Error())
				continue
			}
			systray.SetTooltip(appName)
		}
	}()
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
	// A troca pelo atalho roda em outro processo: acompanha as telas.
	watchDisplays(func() {
		mu.Lock()
		defer mu.Unlock()
		refresh()
	})

	unpairItem := systray.AddMenuItem("Desfazer pareamento", "Para de ouvir a outra máquina na rede")
	unpairItem.Hide()
	listenPeer(func(paired bool, err error) {
		if paired {
			unpairItem.Show()
		} else {
			unpairItem.Hide()
		}
		if err != nil {
			log.Printf("rede: %v", err)
			systray.SetTooltip(appName + " - erro na rede: " + err.Error())
		}
	})
	go func() {
		for range unpairItem.ClickedCh {
			if err := unpair(); err != nil {
				log.Printf("falha ao desfazer o pareamento: %v", err)
				systray.SetTooltip(appName + " - erro: " + err.Error())
				continue
			}
			unpairItem.Hide()
		}
	}()

	systray.AddSeparator()
	addHotkeyMenu(&mu, &cfg)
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

// addHotkeyMenu cria o submenu "Atalho de teclado" e aplica o atalho salvo.
func addHotkeyMenu(mu *sync.Mutex, cfg *config) {
	menu := systray.AddMenuItem("Atalho de teclado", "Atalho que troca para a outra entrada")
	if !hotkeySupported() {
		menu.SetTitle("Atalho de teclado (só no GNOME)")
		menu.Disable()
		return
	}

	ids := append([]string{}, hotkeyNone)
	labels := append([]string{}, "Desativado")
	for _, h := range hotkeys {
		ids = append(ids, h.ID)
		labels = append(labels, h.Label)
	}
	items := make([]*systray.MenuItem, len(ids))
	check := func(sel string) {
		for i, id := range ids {
			if id == sel {
				items[i].Check()
			} else {
				items[i].Uncheck()
			}
		}
	}
	for i := range ids {
		items[i] = menu.AddSubMenuItemCheckbox(labels[i], "", false)
	}

	mu.Lock()
	if err := applyHotkey(cfg.Hotkey); err != nil {
		log.Printf("atalho %s: %v", cfg.Hotkey, err)
		systray.SetTooltip(appName + " - erro no atalho: " + err.Error())
	}
	_ = saveConfig(*cfg)
	check(cfg.Hotkey)
	mu.Unlock()

	for i, id := range ids {
		go func(item *systray.MenuItem, id string) {
			for range item.ClickedCh {
				mu.Lock()
				if err := applyHotkey(id); err != nil {
					log.Printf("atalho %s: %v", id, err)
					systray.SetTooltip(appName + " - erro no atalho: " + err.Error())
					// Volta para o atalho anterior.
					_ = applyHotkey(cfg.Hotkey)
				} else {
					cfg.Hotkey = id
					if err := saveConfig(*cfg); err != nil {
						log.Printf("falha ao salvar configuração: %v", err)
					}
					systray.SetTooltip(appName)
				}
				check(cfg.Hotkey)
				mu.Unlock()
			}
		}(items[i], id)
	}
}
