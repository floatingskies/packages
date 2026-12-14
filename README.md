# arch-ops-packages

TUI leve para pacotes e manutenção no Arch Linux + Hyprland. Lista pacotes do
pacman, mostra os metadados completos e permite remover, limpar órfãos e
checar atualizações.

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- Modos: todos, explícitos (`-Qe`), órfãos (`-Qdt`) e estrangeiros/AUR (`-Qm`).
- Remover e limpar usam `pkexec` ou `sudo`. O terminal é liberado para a senha e volta em seguida.

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/arch-ops-packages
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
windowrulev2 = float, class:^(arch-ops-packages)$
windowrulev2 = size 1000 650, class:^(arch-ops-packages)$
windowrulev2 = center, class:^(arch-ops-packages)$
windowrulev2 = suppressevent maximize, class:^(arch-ops-packages)$

bind = SUPER SHIFT, P, exec, foot -a arch-ops-packages -e arch-ops-packages
```

Para Alacritty, use `alacritty --class arch-ops-packages -e arch-ops-packages`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/arch-ops-packages": {
    "format": "󰏖",
    "tooltip": true,
    "tooltip-format": "arch-ops packages",
    "on-click": "foot -a arch-ops-packages -e arch-ops-packages"
}
```

Inclua `"custom/arch-ops-packages"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-arch-ops-packages {
    padding: 0 10px;
    color: @foreground;
}

#custom-arch-ops-packages:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
