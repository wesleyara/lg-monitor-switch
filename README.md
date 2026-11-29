# Monitor Switch

Ícone na bandeja do sistema (Linux e Windows) que troca a entrada de vídeo de
um monitor LG entre HDMI-1 e HDMI-2 via DDC/CI. Serve para alternar a tela entre
duas máquinas sem apertar o botão do monitor.

Testado com o **LG HDR WFHD** (29WN/29WP, 2560x1080):

| Entrada | Máquina  | Código LG `0xF4` | MCCS `0x60` |
|---------|----------|------------------|-------------|
| HDMI-1  | notebook | `0x90`           | `0x11`      |
| HDMI-2  | PC       | `0x91`           | `0x12`      |

Esse monitor **ignora** o código padrão `0x60` (a tela pisca e volta). Ele só
obedece ao código proprietário `0xF4` enviado com endereço de origem `0x50`,
equivalente a:

```bash
i2ctransfer -y 0 w7@0x37 0x50 0x84 0x03 0xf4 0x00 0x90 0xdd   # HDMI-1
```

Os nomes das máquinas e os valores ficam em [inputs.go](inputs.go).

## Instalação

**Linux (Debian/Ubuntu/Zorin):**

```bash
sudo apt install ./monitor-switch_0.1.0_amd64.deb
```

O pacote instala a regra udev que libera o i2c da placa de vídeo para o
usuário logado, carrega o `i2c-dev` e coloca o app na inicialização da sessão.
No GNOME, o ícone precisa da extensão AppIndicator (já vem ativa no Zorin e no
Ubuntu). Para abrir na hora, procure "Monitor Switch" nos aplicativos.

**Windows:** rode `monitor-switch-0.1.0-setup.exe`. Ele se copia para
`%LOCALAPPDATA%\MonitorSwitch`, se registra para iniciar com o Windows e abre na
bandeja. Para atualizar, feche pelo menu (Sair) e rode o novo `.exe`. Use
`--portable` para rodar sem instalar.

> No Windows a API de monitores (dxva2) sempre usa o endereço de origem padrão
> `0x51`, então o truque da LG pode não funcionar. O app tenta `0xF4` e depois
> `0x60` para a mesma entrada.

## Uso

Menu da bandeja: **Ir para HDMI-1 (notebook)**, **Ir para HDMI-2 (PC)**,
**Iniciar com o sistema** e **Sair**.

Linha de comando (para atalhos de teclado):

```bash
monitor-switch --switch hdmi1
monitor-switch --detect      # mostra o barramento/monitor encontrado
monitor-switch --version
```

No Linux, `MONITOR_BUS=N` força o `/dev/i2c-N`.

## Build

Requer Go 1.22+ e, para o `.deb`, `dpkg-deb`.

```bash
make test      # vet (Linux e Windows) e testes
make deb       # dist/monitor-switch_<versão>_amd64.deb
make windows   # dist/monitor-switch-<versão>-setup.exe
make icons     # regenera assets/ (requer Pillow)
```

A versão vem do arquivo [VERSION](VERSION).
