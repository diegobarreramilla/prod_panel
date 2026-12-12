# Distribución

Cómo llevar ProdPanel a otras personas. Datos comprobados en diciembre de 2026;
lo marcado como *estimación* aún no se ha medido.

## Decisión

**Primero AUR, después AppImage, luego macOS y por último Windows.** En cada
sistema se usa el instalador propio de la plataforma, y todo sale de GitHub
Releases con compilación automática.

| Orden | Sistema | Formato | Tamaño | Coste | Falta |
|---|---|---|---|---|---|
| 1 | Arch y derivadas | AUR (`prodpanel-git`, luego `prodpanel-bin`) | **4,9 MB** (medido) | 0 | Subir el código y crear cuenta en AUR |
| 2 | Otras distros | AppImage | 60–90 MB (*estimación*: incluye Qt) | 0 | CI |
| 3 | macOS | `.dmg` notarizado + Homebrew Cask | 50–80 MB (*estimación*) | Apple Developer, de pago anual | Portar |
| 4 | Windows | Instalador (Inno Setup) + winget | 40–70 MB (*estimación*) | 0 con SignPath | Portar |

El paquete de Arch es tan pequeño porque usa el Qt del sistema. En los demás hay
que incluirlo; ahí se compacta con `linuxdeploy`, `macdeployqt` y `windeployqt`,
copiando solo los módulos usados (Core, Gui, Qml, Quick, Network, Controls Basic).

Descartados: **Flatpak y Snap**, porque su aislamiento choca con lo que hace el
programa (vigilar tus carpetas, leer el estado de VS Code, usar el llavero).
**Compilar Qt estático**, porque con la licencia LGPL complica las obligaciones.

## Antes de que lo use alguien más

Por orden. Los tres primeros bloquean la publicación.

1. **Inicio de sesión sin tokens.** Pedir que se cree un token a mano ahuyenta a
   casi todo el mundo. Con OAuth Device Flow la persona pulsa «Conectar», escribe
   un código en github.com y listo. Necesita registrar una OAuth App con Device
   Flow activado; el ID de cliente es público y
   [no hace falta secreto](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps).
   GitHub [lo desaconseja](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/best-practices-for-creating-an-oauth-app)
   donde haya alternativa, por riesgo de phishing: hay que mostrar bien el dominio.
2. **Código en `main` y versión `v0.1.0`.** El PKGBUILD descarga de GitHub, y hoy
   todo vive en la rama local `mvp`.
3. **CI** (GitHub Actions): tests en cada cambio; con una etiqueta `v*`, compilar,
   firmar y publicar con sumas SHA-256.
4. **Primer arranque**: elegir carpetas y conectar GitHub desde los ajustes.
5. **README y línea de órdenes en inglés.**
6. **Icono propio** y página de privacidad: qué se guarda y qué sale del equipo
   (solo las consultas a GitHub).

## Publicar una versión

```
git tag v0.1.0 → CI compila y prueba → firma → GitHub Release
                                                 ├─ AUR
                                                 ├─ Homebrew Cask
                                                 └─ winget
```

Las actualizaciones llegan por el gestor de paquetes. Un actualizador propio es
más código y más riesgo; como mucho, un aviso de «hay versión nueva».

### Cómo se publica hoy

Desde `main`, con todo fusionado y la CI en verde:

```sh
git tag v0.1.0 && git push origin v0.1.0
```

Los tres workflows compilan con esa versión (`prodpanel version` la muestra) y
suben al [Release](https://github.com/diegobarreramilla/prod_panel/releases)
cada archivo con su `.sha256`, siempre con el mismo nombre, para que
`…/releases/latest/download/<nombre>` lleve a la última:

| Archivo | Para |
|---|---|
| `ProdPanel-Setup.exe` | Windows 10 y 11 |
| `ProdPanel-x86_64.AppImage` | Cualquier Linux |
| `prodpanel_debian13_amd64.deb`, `prodpanel_ubuntu26.04_amd64.deb` | Debian, Ubuntu y derivadas |
| `prodpanel_fedora_x86_64.rpm` | Fedora |
| `ProdPanel.apk` | Android sin Play; solo si la clave de subida está en los secretos |

La página de descarga (`site/`, publicada por `pages.yml` en
https://diegobarreramilla.github.io/prod_panel/) ofrece el archivo del sistema de
quien la visita, con esos mismos nombres. Se activa una vez en el repositorio:
Settings → Pages → Source: GitHub Actions.

El paquete para Play queda en los artefactos del workflow de Android
([PUBLICAR_ANDROID.md](PUBLICAR_ANDROID.md)). Una compilación sin etiqueta dice
«dev» y nunca pide actualizar; el instalador de Windows de la CI dice 0.0.0.

Para probar hoy el paquete de Arch, una vez subido el código:
`cd packaging && makepkg -si`.

## Windows y macOS

El daemon **ya compila** para ambos (`GOOS=windows`, `GOOS=darwin`), aunque no se
ha ejecutado allí. El panel es Qt, portable. Lo que falta:

| Pieza | Linux (hoy) | macOS | Windows |
|---|---|---|---|
| Anclar al fondo | layer-shell | Nivel de ventana de escritorio (`NSWindow.level`) | Ventana al fondo de la pila (`HWND_BOTTOM`) que no toma el foco |
| Desenfoque | KWin | `NSVisualEffectView` | Acrylic/Mica (`DwmSetWindowAttribute`) |
| Comunicación | Socket Unix | Igual | Tubería con nombre: Qt no usa sockets Unix en Windows |
| Vigilar archivos | inotify | **FSEvents**: fsnotify usa kqueue, que abre un descriptor por archivo | Funciona con fsnotify |
| Arranque | systemd | LaunchAgent | Tarea al iniciar sesión |
| Llavero | Secret Service | Llavero (ya soportado) | Credential Manager (ya soportado) |
| Detalles | – | Permiso para leer Documentos y Escritorio | Rutas `C:\` al leer los proyectos de VS Code; `getuid` |

Esfuerzo (*estimación*): macOS, 1–2 semanas; Windows, 2–3. Hace falta un equipo o
máquina virtual de cada uno: la CI compila, pero no dice si el panel se ve bien.

**Windows: no meterse detrás de los iconos.** Es lo que hacen los fondos animados
y no tiene API oficial. Con Windows 11 24H2 dejaron de funcionar y Microsoft llegó
a [bloquear la actualización](https://www.theregister.com/2025/04/14/windows_11_24h2_hold/)
en equipos con esas aplicaciones. Una ventana al fondo da casi lo mismo sin riesgo.

### Firma

Sin firma, ambos sistemas muestran avisos alarmantes al instalar.

- **macOS: imprescindible.** Homebrew anunció que desde septiembre de 2026
  [desactiva los Casks sin firma ni notarización](https://brew.sh/2025/11/12/homebrew-5.0.0),
  y ahora [exige pasar Gatekeeper](https://docs.brew.sh/Acceptable-Casks).
- **Windows: [SignPath Foundation](https://signpath.org/terms)** firma gratis
  proyectos de código abierto. Exige compilación automática, doble factor y
  publicar una política de firma; como editor figura «SignPath Foundation». La
  alternativa de pago es
  [Azure Artifact Signing](https://azure.microsoft.com/en-us/pricing/details/artifact-signing/).

## Nombre

Antes de publicar, comprobar que «ProdPanel» está libre en AUR, Homebrew, winget y
como marca. Cambiarlo después obliga a migrar rutas, servicio y llavero.
