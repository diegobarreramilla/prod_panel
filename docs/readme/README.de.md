# ProdPanel

[Español](../../README.md) · [English](README.en.md) · [Português](README.pt.md) · [中文](README.zh.md) · [हिन्दी](README.hi.md) · [Français](README.fr.md) · **Deutsch** · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md)

Deine Aktivität als Entwickler, auf dem Hintergrundbild. Ein unauffälliges Panel
für Linux und Windows mit deinen Arbeitsstunden, Commits, Pull Requests und
zuletzt genutzten Repositories.

<p>
  <img src="../img/dark.png" width="760" alt="Kachel-Panel mit dunklem Design und Beispieldaten">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="Einstellungsfenster mit Vorschau">
</p>

- **Leicht:** etwa 45 MB für beide Prozesse zusammen und kaum CPU im Leerlauf.
- **Aktuell:** Lokales erscheint sofort; GitHub alle 2 Minuten.
- **Privat:** Die Stunden bleiben auf deinem Rechner, das Token im Schlüsselbund des Systems.
- **Deins:** Form, Designs, Farben, Größe und Bereiche, mit sofortiger Vorschau.
- **In deiner Sprache:** Spanisch, Englisch, Portugiesisch, Chinesisch, Hindi, Französisch, Deutsch, Russisch, Japanisch und Koreanisch.

## Installation

| System | Paket |
|---|---|
| Debian 13, Ubuntu 26.04 und Ableger | `.deb` |
| Fedora | `.rpm` |
| Jedes andere Linux | AppImage: ausführbar machen und öffnen |
| Windows 10 und 11 | `ProdPanel-Setup.exe` |
| Arch und Ableger | Aus dem Quellcode, siehe unten |

Bis Versionen veröffentlicht sind, lädt man die Pakete im Actions-Tab auf GitHub
unter „Artifacts“ herunter oder erzeugt sie mit `make deb`, `make rpm` oder
`make appimage` (benötigt Docker). Mit den Paketen öffnet sich das Panel bei der
Anmeldung von selbst; das lässt sich unter Einstellungen → System abschalten.

### Aus dem Quellcode (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # verbindet GitHub
```

Aktualisieren: `make install && systemctl --user restart prodpanel prodpanel-ui`.

Vorher mit erfundenen Daten ansehen: `make demo`. Entfernen: `make uninstall`.

### GitHub verbinden

Klicke auf den Hinweis im Panel oder führe `prodpanel login` aus: Es zeigt einen
Code, den du auf github.com/login/device eingibst – fertig, ohne Token anzulegen.
Standardmäßig fragt es nur `read:user` an, öffentliche Aktivität. Für private
Repositories (Einstellungen → Erfassung oder `prodpanel login --private`) bietet
GitHub nur `repo` an, das **auch Schreiben erlaubt**; ProdPanel schreibt nie. Wenn
du `gh` nutzt und angemeldet bist, ist nichts nötig; `prodpanel login --token`
nimmt ein selbst erstelltes Token.

### So liest man es

Jede Kachel erzählt genau eine Sache, die Details erscheinen beim Darüberfahren:

- **Zeit:** Der Ring ist dein Tagesziel.
- **Kennzahlen:** bis zu vier, frei wählbar.
- **Beiträge:** dein GitHub-Kalender.
- **Offen:** was dich braucht, nach Dringlichkeit: deine PRs mit kaputter CI,
  Reviews, die auf dich warten, nicht gepushte Arbeit und deine übrigen PRs.
- **Repositories:** die zuletzt genutzten.
- **Aufgaben:** deine To-dos nach Priorität und Fälligkeit. Der Kreis streicht eine durch,
  ein Doppelklick bearbeitet sie, das Mausrad zeigt den Rest, der Titel filtert Heute, Woche oder Monat.
  Auch im Terminal: `prodpanel task add "Bank anrufen" -p high -d tomorrow`.

Fast alles öffnet sich mit einem Klick im Browser.

### Einstellungen

Rechtsklick auf das Panel, das Symbol anklicken, das beim Darüberfahren erscheint,
oder im Anwendungsmenü nach „ProdPanel“ suchen.

## Desktops

| | Status |
|---|---|
| KDE Plasma 6 (Wayland) | Getestet |
| Hyprland, Sway, Niri, X11 | Sollte funktionieren; ungetestet |
| GNOME (Wayland) | Normales Fenster: kann nicht am Hintergrund verankert werden |
| macOS, Windows | Geplant: [was fehlt](../DISTRIBUCION.md#windows-y-macos) |

## Wie die Stunden gemessen werden

Es ist eine Schätzung. Gezählt werden das Speichern von Dateien in deinen
Repositories, die Nutzung von git und die Aktivität in VS Code. Signale, die
weniger als 10 Minuten auseinanderliegen, bilden einen Abschnitt; eine längere
Pause zählt nicht, und gleichzeitiges Arbeiten an zwei Projekten zählt nicht
doppelt. Code nur zu lesen, ohne etwas anzufassen, wird womöglich nicht erfasst,
und Programme, die in deine Repositories schreiben, können Zeit hinzufügen.

## Mehr

Die übrige Dokumentation ist auf Spanisch.

[Konfiguration](../CONFIGURACION.md) · [Architektur](../ARQUITECTURA.md) · [Sprachen und Kacheln hinzufügen](../EXTENDER.md) · [Plan und Etappen](../PLAN.md) · [Verteilung](../DISTRIBUCION.md) · [Installationsplan](../PLAN_INSTALACION.md) · [Integrationen](../INTEGRACIONES.md) · [Branches und PRs](../CONTRIBUIR.md) · MIT-Lizenz
