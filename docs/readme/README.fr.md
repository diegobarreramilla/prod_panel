# ProdPanel

[Español](../../README.md) · [English](README.en.md) · [Português](README.pt.md) · [中文](README.zh.md) · [हिन्दी](README.hi.md) · **Français** · [Deutsch](README.de.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md)

Votre activité de développeur, sur votre fond d’écran. Un panneau discret pour
Linux et Windows avec vos heures de travail, commits, pull requests et dépôts récents.

<p>
  <img src="../img/dark.png" width="760" alt="Panneau de tuiles avec thème sombre et données d’exemple">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="Fenêtre de réglages avec aperçu">
</p>

- **Léger :** environ 45 Mo pour les deux processus et un CPU presque nul au repos.
- **À jour :** le local s’affiche aussitôt ; GitHub, toutes les 2 minutes.
- **Privé :** vos heures restent sur votre ordinateur et le jeton dans le trousseau du système.
- **À votre goût :** forme, thèmes, couleurs, taille et sections, avec aperçu instantané.
- **Dans votre langue :** espagnol, anglais, portugais, chinois, hindi, français, allemand, russe, japonais et coréen.

## Installation

| Système | Paquet |
|---|---|
| Debian 13, Ubuntu 26.04 et dérivées | `.deb` |
| Fedora | `.rpm` |
| Tout autre Linux | AppImage : rendez-le exécutable et ouvrez-le |
| Windows 10 et 11 | `ProdPanel-Setup.exe` |
| Arch et dérivées | Depuis les sources, ci-dessous |

En attendant les versions publiées, les paquets se téléchargent dans l’onglet
Actions de GitHub, sous « Artifacts », ou se génèrent avec `make deb`, `make rpm`
ou `make appimage` (Docker requis). Avec les paquets, le panneau s’ouvre tout seul
à l’ouverture de session ; cela se désactive dans Réglages → Système.

### Depuis les sources (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # connecte GitHub
```

Pour mettre à jour : `make install && systemctl --user restart prodpanel prodpanel-ui`.

Pour l’essayer d’abord avec des données inventées : `make demo`. Pour le retirer : `make uninstall`.

### Connecter GitHub

Cliquez sur l’avis du panneau ou lancez `prodpanel login` : il affiche un code à
saisir sur github.com/login/device, et c’est tout, sans créer de jeton. Par défaut
il ne demande que `read:user`, l’activité publique. Pour les dépôts privés
(Réglages → Suivi, ou `prodpanel login --private`), GitHub ne propose que `repo`,
qui **permet aussi d’écrire** ; ProdPanel n’écrit jamais. Si vous utilisez `gh` et
êtes connecté, rien à faire ; `prodpanel login --token` accepte un jeton créé à la main.

### Comment le lire

Chaque tuile raconte une seule chose, et les détails apparaissent au survol :

- **Temps :** l’anneau est votre objectif du jour.
- **Chiffres :** jusqu’à quatre, au choix.
- **Contributions :** votre calendrier GitHub.
- **À traiter :** ce qui vous attend, par urgence : vos PR à la CI cassée, les
  reviews qui vous attendent, le travail non poussé et le reste de vos PR.
- **Dépôts :** les plus récents.
- **Tâches :** vos choses à faire, par priorité et échéance. Le cercle en barre une,
  un double clic la modifie, la molette montre le reste et le titre filtre jour, semaine ou mois.
  Aussi depuis un terminal : `prodpanel task add "Appeler la banque" -p high -d tomorrow`.

Presque tout s’ouvre dans le navigateur d’un clic.

### Réglages

Faites un clic droit sur le panneau, cliquez sur l’icône qui apparaît au survol ou
cherchez « ProdPanel » dans le menu des applications.

## Bureaux

| | État |
|---|---|
| KDE Plasma 6 (Wayland) | Testé |
| Hyprland, Sway, Niri, X11 | Devrait fonctionner ; non testé |
| GNOME (Wayland) | Fenêtre normale : impossible de l’ancrer à l’arrière-plan |
| macOS, Windows | Prévu : [ce qui manque](../DISTRIBUCION.md#windows-y-macos) |

## Comment les heures sont mesurées

C’est une estimation. Elle compte l’enregistrement de fichiers dans vos dépôts,
l’utilisation de git et l’activité dans VS Code. Les signaux espacés de moins de
10 minutes forment une même période ; une pause plus longue ne compte pas, et
travailler sur deux projets à la fois ne compte pas double. Lire du code sans rien
toucher peut ne pas être enregistré, et les programmes qui écrivent dans vos dépôts
peuvent ajouter du temps.

## Plus

Le reste de la documentation est en espagnol.

[Configuration](../CONFIGURACION.md) · [Architecture](../ARQUITECTURA.md) · [Ajouter des langues et des tuiles](../EXTENDER.md) · [Plan et étapes](../PLAN.md) · [Distribution](../DISTRIBUCION.md) · [Plan d’installation](../PLAN_INSTALACION.md) · [Intégrations](../INTEGRACIONES.md) · [Branches et PR](../CONTRIBUIR.md) · Licence MIT
