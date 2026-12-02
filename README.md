# LG Monitor Switch

Ícone na bandeja do sistema (Linux e Windows) que troca a entrada de vídeo de
um monitor LG entre HDMI-1 e HDMI-2 via DDC/CI. Serve para alternar a tela entre
duas máquinas sem apertar o botão do monitor.

O menu mostra só a troca para a outra entrada. O monitor não informa qual
entrada está ativa, então o app aprende: na primeira troca feita numa máquina,
ele guarda que ela está na outra entrada e passa a esconder a dela. Se errar,
use **Redefinir entrada desta máquina**. A escolha fica em
`~/.config/lg-monitor-switch/config.json` (Linux) ou
`%APPDATA%\lg-monitor-switch\config.json` (Windows).

## Monitor testado

**LG HDR WFHD** (29WN/29WP, 2560x1080):

| Entrada | Código LG `0xF4` | MCCS `0x60` |
|---------|------------------|-------------|
| HDMI-1  | `0x90`           | `0x11`      |
| HDMI-2  | `0x91`           | `0x12`      |

Esse monitor **ignora** o código padrão `0x60` (a tela pisca e volta) e não
informa a entrada ativa em nenhum código. Ele só obedece ao código proprietário
`0xF4` enviado com endereço de origem `0x50`, equivalente a:

```bash
i2ctransfer -y 0 w7@0x37 0x50 0x84 0x03 0xf4 0x00 0x90 0xdd   # HDMI-1
```

Os valores ficam em [inputs.go](inputs.go).

## Instalação

Baixe o `.deb` ou o `.exe` da [última release](https://github.com/wesleyara/lg-monitor-switch/releases/latest).

**Linux (Debian/Ubuntu/Zorin):**

```bash
sudo apt install ./lg-monitor-switch_<versão>_amd64.deb
```

O pacote instala a regra udev que libera o i2c da placa de vídeo para o
usuário logado, carrega o `i2c-dev` e coloca o app na inicialização da sessão.
No GNOME, o ícone precisa de uma extensão AppIndicator (já vem ativa no Zorin e
no Ubuntu). Para abrir na hora, procure "LG Monitor Switch" nos aplicativos.

**Windows:** rode `lg-monitor-switch-<versão>-setup.exe`. Ele se copia para
`%LOCALAPPDATA%\LGMonitorSwitch`, se registra para iniciar com o Windows e abre
na bandeja. Para atualizar, feche pelo menu (Sair) e rode o novo `.exe`. Use
`--portable` para rodar sem instalar.

> No Windows a API de monitores (dxva2) sempre usa o endereço de origem padrão
> `0x51`, então o truque da LG pode não funcionar. O app tenta `0xF4` e depois
> `0x60` para a mesma entrada.

## Uso

Menu da bandeja: **Trocar para HDMI-X**, **Redefinir entrada desta máquina**,
**Atalho de teclado**, **Iniciar com o sistema** e **Sair**.

### Notebook com a LG como segunda tela (GNOME)

Trocar a entrada não desconecta o monitor, então o notebook continuaria com
janelas na LG sem ninguém ver. Por isso, no GNOME, ao trocar para a outra
entrada o app desliga a LG no notebook (se houver outra tela ativa) e as janelas
voltam para a tela dele.

Para voltar, use **no notebook** o atalho de teclado ou **Trazer o monitor de
volta**: a LG é religada no arranjo anterior e a entrada volta para o notebook.
Se a troca de volta for feita pela outra máquina, o monitor fica sem sinal até
você fazer isso (a menos que as máquinas estejam pareadas, abaixo). Numa máquina
que só tem a LG nada muda.

### Parear as duas máquinas (opcional)

Se as duas máquinas usam a LG junto com outra tela, cada uma só consegue
desligar e religar a própria saída. Pareadas, quem troca avisa a outra pela rede
local: a máquina de destino religa a LG, a de origem desliga, e um toque basta
em qualquer sentido. Sem parear, o app não abre porta nem envia nada.

Numa máquina:

```bash
lg-monitor-switch --pair
```

Na outra, rode o comando que a primeira mostrar (`--pair <código>`). O app aberto
aplica o pareamento em alguns segundos.

Para desfazer, use **Desfazer pareamento** no menu ou:

```bash
lg-monitor-switch --unpair
```

A chave é apagada e o app fecha a porta em alguns segundos. Faça isso nas duas
máquinas.

As duas precisam estar ligadas, na mesma rede, com o app aberto e já saber a
própria entrada (uma troca feita pelo menu em cada uma). Usa broadcast UDP na
porta 47809, com mensagens assinadas pelo código; libere a porta se houver
firewall. Se a outra máquina não responder em 3 s, a troca acontece mesmo assim.

### Atalho de teclado

O atalho troca para a outra entrada (a que não é desta máquina), então só
funciona depois da primeira troca pelo menu. O padrão é **Ctrl+Alt+M**; o
submenu **Atalho de teclado** permite escolher outro ou desativar:
Ctrl+Alt+M, Ctrl+Alt+S, Super+Shift+M, Super+F12 ou Ctrl+Alt+F12.

- **Linux:** vira um atalho personalizado do GNOME (aparece em Configurações →
  Teclado → Atalhos personalizados) que roda `lg-monitor-switch --toggle`.
  Funciona em X11 e Wayland. Em outros ambientes o item fica desativado; use
  `lg-monitor-switch --toggle` no gerenciador de atalhos do seu ambiente. Ao
  desinstalar o pacote, escolha **Desativado** antes ou apague o atalho nas
  configurações do GNOME.
- **Windows:** o app registra o atalho global enquanto está aberto. Se outro
  programa já usar a combinação, o app mantém o atalho anterior e mostra o erro
  na dica do ícone.

Linha de comando (para atalhos de teclado):

```bash
lg-monitor-switch --toggle      # vai para a outra entrada
lg-monitor-switch --switch hdmi1
lg-monitor-switch --detect      # mostra o barramento/monitor encontrado
lg-monitor-switch --version
```

No Linux, `MONITOR_BUS=N` força o `/dev/i2c-N`.

## Desenvolvimento

Requer Go (versão no [go.mod](go.mod)) e, para o `.deb`, `dpkg-deb`.

```bash
make test      # vet (Linux e Windows) e testes
make deb       # dist/lg-monitor-switch_<versão>_amd64.deb
make windows   # dist/lg-monitor-switch-<versão>-setup.exe
make icons     # regenera assets/ (requer Pillow)
```

## Versionamento e releases

- O trabalho acontece na branch `develop`. Cada push e PR roda o
  [CI](.github/workflows/ci.yml): testes e build do `.deb` e do `.exe`, que
  ficam como artefatos do workflow.
- A versão fica no arquivo [VERSION](VERSION) ([SemVer](https://semver.org/lang/pt-BR/)).
- Para lançar: aumente o `VERSION` na `develop` e abra um PR para a `main`. O CI
  recusa o PR se a versão não for maior que a da `main`.
- Ao fazer merge na `main`, o [workflow de release](.github/workflows/release.yml)
  cria a tag `vX.Y.Z` e publica a release com o `.deb` e o `.exe`.

## Licença

[MIT](LICENSE)
