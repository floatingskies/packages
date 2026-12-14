# packages

TUI leve para pacotes e manutenção no Arch Linux + Hyprland. Lista pacotes do
pacman, mostra os metadados completos e permite remover, limpar órfãos e
checar atualizações.

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- Modos: todos, explícitos (`-Qe`), órfãos (`-Qdt`) e estrangeiros/AUR (`-Qm`).
- Remover e limpar usam `pkexec` ou `sudo`. O terminal é liberado para a senha e volta em seguida.

## Instalação em uma linha

Com o GitHub CLI autenticado (`gh auth login`):

```sh
gh api repos/floatingskies/packages/contents/install.sh -H "Accept: application/vnd.github.raw" | sh
```

O script baixa o código, compila e instala o binário em `~/.local/bin`.
Ele avisa se essa pasta não estiver no `PATH`. O repositório é privado, por
isso o comando usa `gh`; quando ele for público, também funciona:

```sh
curl -fsSL https://raw.githubusercontent.com/floatingskies/packages/main/install.sh | sh
```

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/packages
make install               # instala em /usr/local/bin (pede sudo)
make install PREFIX=$HOME/.local   # instala em ~/.local/bin
make run
```

Dependências de sistema: `pacman`. Opcionais: `checkupdates` e `paccache`
(pacman-contrib).

## Atalhos

| Tecla | Ação |
| --- | --- |
| `a` / `e` / `o` / `m` | todos / explícitos / órfãos / estrangeiros |
| `d` | remover o pacote selecionado |
| `c` | remover órfãos e limpar o cache com paccache |
| `u` | checar atualizações |
| `j`/`k`, setas | navegar |
| `g`/`G` | topo / fim |
| `/` | filtrar por nome |
| `J`/`K` | rolar os detalhes |
| `R` | recarregar a lista |
| `Esc` | limpar filtro, fechar diálogo |
| `y`/`n` | confirmar / cancelar |
| `q`, `Ctrl+C` | sair |

## Hyprland

```ini
windowrulev2 = float, class:^(packages)$
windowrulev2 = size 1000 650, class:^(packages)$
windowrulev2 = center, class:^(packages)$
windowrulev2 = suppressevent maximize, class:^(packages)$

bind = SUPER SHIFT, P, exec, foot -a packages -e packages
```

Para Alacritty, use `alacritty --class packages -e packages`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/packages": {
    "format": "󰏖",
    "tooltip": true,
    "tooltip-format": "packages",
    "on-click": "foot -a packages -e packages"
}
```

Inclua `"custom/packages"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-packages {
    padding: 0 10px;
    color: @foreground;
}

#custom-packages:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
