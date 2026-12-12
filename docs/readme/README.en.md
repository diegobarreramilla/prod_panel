# ProdPanel

[Español](../../README.md) · **English** · [Português](README.pt.md) · [中文](README.zh.md) · [हिन्दी](README.hi.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md)

Your developer activity, on your wallpaper. A quiet panel for Linux and Windows
with your working hours, commits, pull requests and recent repositories.

<p>
  <img src="../img/dark.png" width="760" alt="Tile panel with a dark theme and sample data">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="Settings window with a live preview">
</p>

- **Light:** about 45 MB across both processes and almost no CPU at rest.
- **Up to date:** local work shows up at once; GitHub, every 2 minutes.
- **Private:** your hours stay on your computer and the token in the system keyring.
- **Yours:** shape, themes, colors, size and sections, with an instant preview.
- **In your language:** Spanish, English, Portuguese, Chinese, Hindi, French, German, Russian, Japanese and Korean.

## Installation

| System | Package |
|---|---|
| Debian 13, Ubuntu 26.04 and derivatives | `.deb` |
| Fedora | `.rpm` |
| Any other Linux | AppImage: make it executable and open it |
| Windows 10 and 11 | `ProdPanel-Setup.exe` |
| Arch and derivatives | From source, below |

Until releases are published, the packages are downloaded from the Actions tab on
GitHub, under “Artifacts”, or built with `make deb`, `make rpm` or `make appimage`
(they need Docker). With the packages, the panel opens by itself when you log in;
turn that off in Settings → System.

### From source (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # connects GitHub
```

To update: `make install && systemctl --user restart prodpanel prodpanel-ui`.

To try it first with made-up data: `make demo`. To remove it: `make uninstall`.

### Connecting GitHub

Click the notice on the panel or run `prodpanel login`: it shows a code, you
enter it at github.com/login/device and that's it, no tokens to create. By default
it only asks for `read:user`, public activity. For private repositories (Settings →
Tracking, or `prodpanel login --private`) GitHub only offers `repo`, which **also
allows writing**; ProdPanel never writes. If you use `gh` and are already signed
in, nothing is needed; `prodpanel login --token` takes a token made by hand.

### Reading it

Each tile tells one thing, and the details appear when you point at it:

- **Time:** the ring is your daily goal.
- **Figures:** up to four, your choice.
- **Contributions:** your GitHub calendar.
- **Pending:** what needs you, most urgent first: your PRs with broken CI, reviews
  waiting for you, work not pushed yet and the rest of your PRs.
- **Repositories:** the most recent ones.
- **Tasks:** your to-dos, by priority and due date. The circle crosses one out,
  a double click edits it, the wheel shows the rest and the title filters today, week or month.
  Also from a terminal: `prodpanel task add "Call the bank" -p high -d tomorrow`.

Almost everything opens in the browser with one click.

### Settings

Right-click the panel, press the icon that appears when you point at it, or look
for “ProdPanel” in the application menu.

## Desktops

| | Status |
|---|---|
| KDE Plasma 6 (Wayland) | Tested |
| Hyprland, Sway, Niri, X11 | Should work; untested |
| GNOME (Wayland) | Normal window: it cannot be pinned to the background |
| macOS, Windows | Planned: [what is missing](../DISTRIBUCION.md#windows-y-macos) |

## How hours are measured

It is an estimate. It counts saving files in your repositories, using git and
activity in VS Code. Signals less than 10 minutes apart make up one stretch; a
longer pause does not count, and working on two projects at once does not count
twice. Reading code without touching anything may not be recorded, and programs
that write to your repositories may add time.

## More

The rest of the documentation is in Spanish.

[Configuration](../CONFIGURACION.md) · [Architecture](../ARQUITECTURA.md) · [Adding languages and tiles](../EXTENDER.md) · [Plan and stages](../PLAN.md) · [Distribution](../DISTRIBUCION.md) · [Installation plan](../PLAN_INSTALACION.md) · [Integrations](../INTEGRACIONES.md) · [Branches and PRs](../CONTRIBUIR.md) · MIT License
