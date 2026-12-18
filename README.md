# yogurt

TUI leve para pacotes e manutenção no **Arch Linux**, **BigLinux**, **Manjaro**,
**EndeavourOS** e **Kiro Linux** (e outras distros da família Arch). Lista
pacotes do pacman, mostra metadados e arquivos, remove pacotes, limpa órfãos,
atualiza bancos de dados e checa atualizações do repositório e da AUR.

Site: https://floatingskies.github.io/yogurt/

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- Detecta a distro em `/etc/os-release` e mostra o nome no cabeçalho.
- Modos: todos, explícitos (`-Qe`), órfãos (`-Qdt`) e estrangeiros/AUR (`-Qm`).
- Detecta `yay` ou `paru` para checar atualizações da AUR (opcional).
- Nomes de pacote são validados antes de qualquer comando privilegiado.
- Remover, limpar e atualizar bancos usam `pkexec`, `sudo`, `doas` ou `run0`. O terminal é liberado para a senha e volta em seguida.

## Instalação em uma linha

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/floatingskies/yogurt/main/install.sh | sh
```

O script baixa o código, compila e instala o binário em `~/.local/bin`.
Ele avisa se essa pasta não estiver no `PATH`.

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/yogurt
make install               # instala em /usr/local/bin (pede sudo)
make install PREFIX=$HOME/.local   # instala em ~/.local/bin
make run
make test
make doctor                # mostra distro, pacman, AUR helper e ferramentas
```

Dependências de sistema: `pacman`. Opcionais: `checkupdates` e `paccache`
(pacman-contrib), `yay` ou `paru` (AUR), `pkexec`/`sudo`/`doas`/`run0`.

## Linha de comando

```sh
yogurt --doctor            # distro, pacman, AUR helper, elevação e ferramentas
yogurt --list              # lista pacotes e sai
yogurt --list --mode orphans
yogurt --updates           # checa atualizações e sai
yogurt --version
```

## Atalhos

| Tecla | Ação |
| --- | --- |
| `a` / `e` / `o` / `m` | todos / explícitos / órfãos / estrangeiros |
| `d` | remover o pacote selecionado |
| `c` | remover órfãos e limpar o cache com paccache |
| `u` | checar atualizações (repositório + AUR) |
| `f` | atualizar os bancos de dados (`pacman -Sy`) |
| `l` | alternar detalhes / arquivos do pacote |
| `j`/`k`, setas | navegar |
| `g`/`G` | topo / fim |
| `/` | filtrar por nome |
| `J`/`K` | rolar os detalhes |
| `R` | recarregar a lista e limpar o cache |
| `Esc` | limpar filtro, fechar diálogo |
| `y`/`n` | confirmar / cancelar |
| `q`, `Ctrl+C` | sair |

## Hyprland

```ini
windowrulev2 = float, class:^(yogurt)$
windowrulev2 = size 1000 650, class:^(yogurt)$
windowrulev2 = center, class:^(yogurt)$
windowrulev2 = suppressevent maximize, class:^(yogurt)$

bind = SUPER SHIFT, P, exec, foot -a yogurt -e yogurt
```

Para Alacritty, use `alacritty --class yogurt -e yogurt`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/yogurt": {
    "format": "󰏖",
    "tooltip": true,
    "tooltip-format": "yogurt",
    "on-click": "foot -a yogurt -e yogurt"
}
```

Inclua `"custom/yogurt"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-yogurt {
    padding: 0 10px;
    color: @foreground;
}

#custom-yogurt:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
