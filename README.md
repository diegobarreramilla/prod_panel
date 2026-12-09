# ProdPanel

Tu actividad como desarrollador, en el fondo de pantalla. Un panel discreto para
Linux con tus horas de trabajo, commits, pull requests y repositorios recientes.

<p>
  <img src="docs/img/light.png" width="300" alt="Panel con tema claro y datos de ejemplo">
  <img src="docs/img/dark.png" width="300" alt="Panel con tema oscuro y datos de ejemplo">
</p>

- **Ligero:** unos 45 MB entre los dos procesos y CPU casi nula en reposo.
- **Al día:** lo local se refleja al momento; GitHub, cada 2 minutos.
- **Privado:** las horas se quedan en tu equipo y el token, en el llavero del sistema.
- **Tuyo:** seis temas, acento, tamaño, posición y secciones configurables.

## Instalación (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # conecta GitHub
```

Para verlo antes con datos inventados: `make demo`. Para quitarlo: `make uninstall`.

### Conectar GitHub

`prodpanel login` pide un [token classic](https://github.com/settings/tokens/new).
Con `read:user` basta para la actividad pública. Para los repos privados GitHub
solo ofrece `repo`, que **también permite escribir**; ProdPanel nunca escribe.
Si usas `gh` y ya iniciaste sesión, no hace falta token.

## Escritorios

| | Estado |
|---|---|
| KDE Plasma 6 (Wayland) | Probado |
| Hyprland, Sway, Niri, X11 | Debería funcionar; sin probar |
| GNOME (Wayland) | Ventana normal: no admite anclarla al fondo |

## Cómo se miden las horas

Es una estimación. Cuenta guardar archivos en tus repos, usar git y la actividad
de VS Code. Las señales separadas por menos de 10 minutos forman un mismo rato;
una pausa mayor no suma, y trabajar en dos proyectos a la vez no cuenta doble.
Leer código sin tocar nada puede no registrarse, y los programas que escriben en
tus repos pueden sumar.

## Más

[Configuración](docs/CONFIGURACION.md) · [Arquitectura](docs/ARQUITECTURA.md) · [Plan y etapas](docs/PLAN.md) · Licencia MIT
