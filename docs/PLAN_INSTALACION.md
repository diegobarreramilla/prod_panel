# Plan: instalar ProdPanel en cualquier equipo

**Estado:** paquetes de Linux y Windows, versiones publicadas con su Release, aviso de versión nueva, bienvenida y página de descarga hechos; GNOME, AUR, COPR, winget y la firma, pendientes. Cubre cómo se instala, en qué escritorios
funciona y cómo arranca solo. Firma, tamaños y costes: [distribución](DISTRIBUCION.md).

## Objetivo

Alguien que nunca ha abierto una terminal lo tiene funcionando en **dos minutos**:

1. Descarga un archivo y lo abre.
2. Elige idioma y pulsa «Conectar con GitHub».
3. El panel aparece, y vuelve a aparecer cada vez que enciende el equipo.

## Las tres decisiones

### 1. Un solo punto de arranque

Hoy hay dos servicios de systemd, y eso no sirve en Windows ni en todos los Linux.
**Propuesta:** que `prodpanel-ui` arranque el daemon si no responde. Así cada
sistema solo necesita lanzar *un* programa, y systemd pasa a ser opcional.

### 2. AppImage como base en Linux; paquetes nativos donde merezca la pena

ProdPanel necesita Qt 6.6 o posterior y hay distribuciones en uso con uno más
antiguo. Ubuntu 26.04 [ya trae 6.10](https://packages.ubuntu.com/resolute/qt6-qpa-plugins);
24.04 se quedó, previsiblemente, en 6.4. Un AppImage lleva su propio Qt y sirve
para todas. Debe compilarse en la distribución más antigua que se quiera soportar.

### 3. Detectar el escritorio, no preguntar

El programa elige al arrancar cómo anclarse. Nadie debería saber qué es «Wayland».

## Escritorios Linux

| Grupo | Escritorios | Cómo se ancla | Estado | Trabajo |
|---|---|---|---|---|
| **A** | KDE Plasma 6 (Wayland) | layer-shell | **Funciona** | – |
| **B** | Hyprland, Sway, Niri, COSMIC, labwc, Wayfire | layer-shell | Debería funcionar | 2–3 días de pruebas; desenfoque y arranque propios |
| **C** | XFCE, Cinnamon, MATE, LXQt, i3 y otros X11 | Ventana de tipo «escritorio» (EWMH) | A medias | 2–3 días: tipo de ventana, todos los escritorios virtuales, no salir en la barra |
| **D** | GNOME (Ubuntu, Fedora) | Sin vía directa | **No funciona bien** | 1–2 semanas |

Con A, B y C se cubre casi todo menos GNOME, que es justo **el escritorio por
defecto de Ubuntu y Fedora**: no se puede dejar para el final sin más.

### GNOME, en dos pasos

Wayland no deja que una ventana elija quedar debajo de las demás, y GNOME
[no implementa layer-shell](https://en.wikipedia.org/wiki/Mutter_(software)).

1. **Prototipo de un día:** ejecutar el panel sobre XWayland como ventana de tipo
   escritorio. Si GNOME lo respeta, es casi gratis. *No hay confirmación de que
   funcione*; por eso se prueba antes de planificar nada más.
2. **Si falla: extensión de GNOME Shell.** Hay
   [un widget que se mantiene bajo las ventanas](https://discourse.gnome.org/t/rendering-a-shell-extension-widget-on-secondary-monitors-in-wayland-undocumented-fix/35924)
   en GNOME 46–50, con una técnica no documentada. Dibujaría el panel en JavaScript
   con los datos del daemon, que no cambia. Coste real: revisarla con cada versión
   de GNOME, dos al año.

### Estado de Linux

| Paquete | Para | Probado en un sistema limpio |
|---|---|---|
| `.deb` | Debian 13, Ubuntu 26.04 y derivadas | Sí, ambos |
| `.rpm` | Fedora 43 (y COPR) | Sí |
| AppImage | El resto, con Qt antiguo incluido: Ubuntu 24.04, Mint 22... | Ubuntu 24.04, Debian 13 y Fedora 43 |
| Arch | `packaging/PKGBUILD` | Ya existía |

Cada uno se genera en un contenedor de su distribución: `make deb`, `make rpm`,
`make appimage`. GitHub los genera en cada cambio (`.github/workflows/linux.yml`).

- **Arranque:** los paquetes instalan `/etc/xdg/autostart/prodpanel.desktop`, que
  respetan casi todos los escritorios. El panel lanza su servicio, salvo que ya lo
  haga systemd (`make install`). En el AppImage se activa en Ajustes → Sistema.
- **X11** (XFCE, Cinnamon, MATE, i3...): debajo de las ventanas, en todos los
  escritorios virtuales y fuera de la barra. Comprobado con Openbox.
- **GNOME:** usa XWayland para aplicar lo mismo. **Sin probar**: Mutter puede no
  respetarlo.
- **AppImage:** sin desenfoque, y necesita `libOpenGL` y `libgpg-error`, presentes
  en cualquier escritorio aunque no en imágenes mínimas.

Falta: probar en escritorios reales (sobre todo GNOME, XFCE y Cinnamon), Wayland
fuera de KDE con el AppImage, y publicar (COPR, PPA o repositorio propio).

## Arranque automático

Significa **al iniciar sesión**: antes no hay escritorio donde dibujar.

| Sistema | Mecanismo |
|---|---|
| KDE, GNOME y sesiones con systemd | Los servicios actuales |
| XFCE, Cinnamon, MATE, LXQt | Archivo en `~/.config/autostart/` |
| Hyprland, Sway, Niri, i3 | Según la sesión (ver abajo) |
| Windows | Clave `Run` del usuario en el registro; no requiere administrador |
| macOS | LaunchAgent |

El caso delicado son los compositores sueltos: muchos
[no activan por sí mismos](https://wiki.nixos.org/wiki/UWSM) el objetivo gráfico de
systemd ni el autostart, salvo que se usen con UWSM. Las versiones recientes de
Hyprland [ya integran uno](https://wiki.hypr.land/0.57.0/configuring/extra/systemd/).
Donde no haya nada, los ajustes mostrarán la línea exacta que añadir
(`exec-once = prodpanel-ui`), sin tocar el archivo de nadie.

En los ajustes, un interruptor: **«Abrir al iniciar sesión»**, activado de serie.
Si se usan dos mecanismos a la vez, la segunda instancia debe cerrarse sola; hoy el
daemon lo hace, pero la ventana no.

## Instalación, por tipo de usuario

| Quién | Qué hace |
|---|---|
| Arch, CachyOS, Manjaro | `yay -S prodpanel-bin` |
| Fedora | `dnf copr enable …` y `dnf install prodpanel` |
| Ubuntu 26.04+, Debian 13+ | Doble clic en el `.deb` |
| Cualquier otro Linux | Doble clic en el AppImage; al abrirse ofrece «Instalar» |
| Quien prefiera terminal | `curl -fsSL …/install.sh \| sh` |
| Windows 10 y 11 | Doble clic en `ProdPanel-Setup.exe`, o `winget install ProdPanel` |

El script de terminal detecta la distribución, elige el paquete, **comprueba la suma
SHA-256**, muestra lo que hará y pide confirmación. Nunca usa `sudo` sin avisar.

«Instalar» en el AppImage: se copia a `~/.local/bin`, crea el acceso del menú y el
autostart. «Desinstalar» en los ajustes lo deshace y pregunta si borrar los datos.

## Primer arranque

**Hecho:** al primer arranque se abre la bienvenida (`prodpanel-ui --settings --welcome`)
con idioma, GitHub, carpetas y «Abrir al iniciar sesión». Se ve una vez: «Empezar» o
cerrarla guarda `general.welcomed = true`; quien venía de una versión anterior ya
la tiene vista.

Una ventana, tres pasos, todos con un valor ya elegido:

1. **Idioma**, el del sistema.
2. **GitHub:** botón «Conectar», que muestra un código y abre github.com. Se puede
   omitir. Sustituye a crear un token a mano, hoy **la mayor barrera de todas**.
3. **Carpetas de proyectos**, ya detectadas, y «Abrir al iniciar sesión».

## Windows

| Pieza | Cambio | Esfuerzo |
|---|---|---|
| Comunicación | Tubería con nombre en lugar de socket Unix | 1 día |
| Ventana | Al fondo de la pila, sin foco ni barra de tareas; sobrevivir a «Mostrar escritorio» | 3–4 días |
| Desenfoque | Acrylic o Mica | 1 día |
| Daemon | Sin consola negra; rutas `C:\`; carpetas de proyectos habituales | 2 días |
| Arranque | Clave `Run` e interruptor | ½ día |
| Instalador | Inno Setup, por usuario, sin administrador; desinstalador | 1–2 días |
| Pruebas | Windows 10 y 11, pantallas al 125 % y 150 %, dos monitores | 3 días |

### Estado

Hecho: todo lo anterior salvo el desenfoque, la firma y las pruebas en equipos
reales. Cada mosaico es una pieza y Acrylic solo cubre ventanas enteras, así que en
Windows el fondo es translúcido sin desenfocar.

Comprobado con Wine: arranque, servicio, ajustes, cambios en vivo, quedar detrás
de otras ventanas y cierre. **Wine no permite comprobar**, y hay que mirar en un
Windows de verdad:

- [ ] Win+D: el panel debe seguir a la vista
- [ ] Transparencia y bordes
- [ ] Escalas del 125 % y 150 %, y dos monitores
- [ ] Vigilar los proyectos (lo prueba la CI)
- [ ] Instalar, actualizar y desinstalar

La CI (`.github/workflows/windows.yml`) deja el instalador en cada ejecución, en
«Artifacts». Sin firma, Windows avisará al abrirlo.

## Orden de trabajo

| Fase | Contenido | Esfuerzo | Depende de |
|---|---|---|---|
| **0. Riesgos** | Prototipos: GNOME sobre XWayland y Win+D | 2 días | Máquinas virtuales |
| **1. Base común** | Un solo arranque, instancia única, interruptor de inicio, CI | 1 semana | Código en `main` |
| **2. Bienvenida** | Primer arranque y conexión con GitHub | 1 semana | Registrar la OAuth App |
| **3. Linux A, B y C** | AUR, AppImage, pruebas en 6 escritorios | 1–2 semanas | 1 |
| **4. GNOME** | Según la fase 0; `.deb` y COPR | ½–2 semanas | 0, 3 |
| **5. Windows** | Port, instalador y firma | 2–3 semanas | 0, 1, 2 |

Total: **7–10 semanas** a ratos libres (estimación). La fase 0 va antes porque
decide el tamaño de la 4 y la 5. Las 1 y 2 sirven para todos los sistemas.

## Cómo sabremos que funciona

- [ ] Máquina virtual limpia → panel visible en menos de 2 minutos, sin terminal
- [ ] Tras reiniciar, aparece solo
- [ ] KDE, GNOME, XFCE, Cinnamon, Hyprland y Sway
- [ ] Ubuntu 24.04 y 26.04, Fedora, Debian 13, Mint y Arch
- [ ] Windows 10 y 11
- [ ] Dos monitores, escala fraccional, suspender y reanudar
- [ ] Desinstalar no deja nada, salvo los datos si se quieren conservar

## Lo que depende de ti

1. Subir las ramas a GitHub y fusionarlas en `main`.
2. Registrar la OAuth App en GitHub (gratis, 5 minutos).
3. Confirmar el nombre «ProdPanel» antes de publicarlo.
4. Conseguir una máquina virtual de Windows para probar.
