# Plan del proyecto

ProdPanel: un panel informativo, sobre el fondo de pantalla, con la actividad de
un desarrollador. **Principio rector: se entiende en 3 segundos y no pide nada.**

## Viabilidad

**Alta para uso personal; razonable para publicarlo.**

| Parte | Viabilidad | Motivo |
|---|---|---|
| Datos de GitHub | Alta | Una consulta GraphQL trae calendario, PR y repos |
| Panel sobre el fondo | Alta en KDE, Hyprland, Sway, Niri | Protocolo `layer-shell` |
| Panel en GNOME | Media | Mutter no implementa `layer-shell`; pediría una extensión |
| Horas de trabajo | Media | Siempre es una *estimación* (ver abajo) |
| macOS / Windows | Media | Daemon y QML son portables; falta anclar la ventana y los detectores |

Riesgos:

1. **Medir horas.** Wayland impide, a propósito, ver qué ventana tiene el foco.
   Se deducen de señales: guardar archivos, usar git y estado de VS Code. Leer
   código sin tocar nada se infravalora; un proceso que escribe en el repo
   (generador, agente de IA) puede sumar.
2. **"Tiempo real" de GitHub.** No hay push hacia un escritorio. Lo local es
   casi inmediato; GitHub se consulta cada 2 minutos (configurable).
3. **Competencia.** WakaTime y ActivityWatch ya miden tiempo. La diferencia:
   datos locales, GitHub integrado y vivir en el escritorio, no en una web.
4. **Métricas contraproducentes.** Contar commits invita a inflarlos. Por eso no
   hay "puntuación" ni comparaciones con otras personas.

## Herramientas

| Pieza | Elección | Descartado |
|---|---|---|
| Daemon | Go: un binario, poca memoria, portable | Rust (más lento de iterar), Python (memoria, empaquetado) |
| Interfaz | Qt 6 / QML + LayerShellQt | Electron y Tauri (motor web siempre vivo); GTK4 (peor fuera de Linux) |
| Datos | SQLite sin CGO | Servidor externo: los datos no salen del equipo |
| Secretos | Secret Service (KWallet / GNOME Keyring) | Token en texto plano |
| Arranque | systemd de usuario | Scripts de autostart |

Dos procesos, para que el registro de horas no dependa de la ventana y se puedan
añadir otras interfaces (Waybar, extensión de GNOME) sin tocar la recolección.

## Etapas

### 1. MVP — hecho
- [x] Daemon: GitHub, horas, commits locales, caché sin conexión
- [x] Panel de mosaicos, horizontal o vertical, con temas
- [x] Ventana de ajustes y diez idiomas
- [x] systemd y PKGBUILD (compilado y comprobado)

### 2. Uso diario — ahora
- [ ] Calibrar las horas contra la realidad: inactividad y falsos positivos
- [x] Enlaces a GitHub, CI de los PR, reviews pendientes y trabajo sin subir
- [ ] Respetar `.gitignore`
- [ ] Detector de foco opcional

### 3. Publicación en Linux
- [x] Inicio de sesión con el navegador (OAuth Device Flow)
- [ ] Código en `main`, CI y `v0.1.0`
- [ ] Inglés en README y línea de órdenes; revisión nativa de las traducciones
- [ ] AUR, después AppImage
- [ ] Pruebas en Hyprland, Sway y varios monitores

### 4. Otras plataformas
- [ ] macOS
- [ ] Windows
- [ ] GNOME (extensión) e idiomas de derecha a izquierda

### 5. Tareas, avisos y teléfono
- [x] Mosaico de tareas, editor y `prodpanel task`
- [x] Avisos en el escritorio
- [x] Vincular el teléfono (sincronía directa o por Tailscale)
- [ ] App de Android con avisos; iPhone después

Detalle: [instalación](PLAN_INSTALACION.md), [distribución](DISTRIBUCION.md),
[integraciones e ideas](INTEGRACIONES.md), [avisos y teléfono](PLAN_MOVIL.md) y [mejoras propuestas](MEJORAS.md).

Fuera de alcance: chat, rankings y cuentas en la nube.
