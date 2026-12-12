# ProdPanel

**Español** · [English](docs/readme/README.en.md) · [Português](docs/readme/README.pt.md) · [中文](docs/readme/README.zh.md) · [हिन्दी](docs/readme/README.hi.md) · [Français](docs/readme/README.fr.md) · [Deutsch](docs/readme/README.de.md) · [Русский](docs/readme/README.ru.md) · [日本語](docs/readme/README.ja.md) · [한국어](docs/readme/README.ko.md)

Tu actividad como desarrollador, en el fondo de pantalla. Un panel discreto para
Linux y Windows con tus horas de trabajo, commits, pull requests y repositorios recientes.

<p>
  <img src="docs/img/dark.png" width="760" alt="Panel de mosaicos con tema oscuro y datos de ejemplo">
</p>
<p>
  <img src="docs/img/settings.png" width="760" alt="Ventana de ajustes con vista previa">
</p>

- **Ligero:** unos 45 MB entre los dos procesos y CPU casi nula en reposo.
- **Al día:** lo local se refleja al momento; GitHub, cada 2 minutos.
- **Privado:** las horas se quedan en tu equipo y el token, en el llavero del sistema.
  Una vez al día pregunta a GitHub si hay versión nueva, sin tu token (se desactiva
  en Ajustes → Avisos).
- **Tuyo:** forma, temas, colores, tamaño y secciones, con vista previa al instante.
- **En tu idioma:** español, inglés, portugués, chino, hindi, francés, alemán, ruso, japonés y coreano.

## Instalación

| Sistema | Paquete |
|---|---|
| Debian 13, Ubuntu 26.04 y derivadas | `.deb` |
| Fedora | `.rpm` |
| Cualquier otro Linux | AppImage: dale permiso de ejecución y ábrelo |
| Windows 10 y 11 | `ProdPanel-Setup.exe` |
| Arch y derivadas | Desde el código, abajo |

Hasta publicar versiones, los paquetes se descargan de la pestaña Actions de
GitHub, en «Artifacts», o se generan con `make deb`, `make rpm` o `make appimage`
(requieren Docker). Con los paquetes, el panel se abre solo al iniciar sesión; se
desactiva en Ajustes → Sistema.

### Desde el código (Arch, CachyOS, EndeavourOS…)

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # conecta GitHub
```

Para actualizar: `make install && systemctl --user restart prodpanel prodpanel-ui`.

Para verlo antes con datos inventados: `make demo`. Para quitarlo: `make uninstall`.

### Conectar GitHub

Haz clic en el aviso del panel, en Ajustes → Seguimiento → Cuenta de GitHub, o
ejecuta `prodpanel login`: te muestra un código, lo escribes en
github.com/login/device y listo, sin crear tokens. Por defecto solo pide
`read:user`, la actividad pública. Para los repos privados (Ajustes →
Seguimiento, o `prodpanel login --private`) GitHub solo ofrece `repo`, que
**también permite escribir**; ProdPanel nunca escribe. Si el token que tienes no
lo incluye, el panel te pide conectar de nuevo. Si usas `gh` y ya iniciaste
sesión, no hace falta nada; `prodpanel login --token` acepta un token creado a
mano.

Los repositorios recientes son aquellos en los que trabajaste en los últimos 30
días, tuyos o de otras personas: con commits (GitHub solo cuenta los de la rama
principal), pull requests abiertos o revisiones.

### Cómo se lee

Cada mosaico cuenta una sola cosa, y los detalles aparecen al señalar:

- **Tiempo:** el anillo es tu meta diaria.
- **Cifras:** hasta cuatro, a elegir.
- **Contribuciones:** tu calendario de GitHub.
- **Pendiente:** lo que te necesita, por urgencia: tus PR con la CI rota, reviews
  que te esperan, trabajo sin subir y el resto de tus PR.
- **Repositorios:** los más recientes.
- **Tareas:** tus pendientes, por prioridad y fecha límite. El círculo la tacha,
  doble clic la edita, la rueda muestra el resto y el título filtra hoy, semana o mes.
  También desde la terminal: `prodpanel task add "Llamar al banco" -p alta -d mañana`.

Casi todo se abre en el navegador con un clic.

### Ajustes

Haz clic derecho sobre el panel, pulsa el icono que aparece al señalarlo o busca
«ProdPanel» en el menú de aplicaciones.

## Escritorios

| | Estado |
|---|---|
| KDE Plasma 6 (Wayland) | Probado |
| Hyprland, Sway, Niri, X11 | Debería funcionar; sin probar |
| GNOME (Wayland) | Ventana normal: no admite anclarla al fondo |
| macOS, Windows | Planificado: [qué falta](docs/DISTRIBUCION.md#windows-y-macos) |

## Cómo se miden las horas

Es una estimación. Cuenta guardar archivos en tus repos, usar git y la actividad
de VS Code. Las señales separadas por menos de 10 minutos forman un mismo rato;
una pausa mayor no suma, y trabajar en dos proyectos a la vez no cuenta doble.
Leer código sin tocar nada puede no registrarse, y los programas que escriben en
tus repos pueden sumar.

## Más

[Configuración](docs/CONFIGURACION.md) · [Arquitectura](docs/ARQUITECTURA.md) · [Añadir idiomas y secciones](docs/EXTENDER.md) · [Plan y etapas](docs/PLAN.md) · [Distribución](docs/DISTRIBUCION.md) · [Plan de instalación](docs/PLAN_INSTALACION.md) · [Integraciones](docs/INTEGRACIONES.md) · [Ramas y PR](docs/CONTRIBUIR.md) · Licencia MIT
