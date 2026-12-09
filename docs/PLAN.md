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

### 1. MVP
- [x] Daemon: GitHub, horas, commits locales, caché sin conexión
- [x] Panel: horas, métricas, calendario y repos recientes
- [x] Temas y configuración con recarga en caliente
- [x] systemd y PKGBUILD

### 2. Uso diario (1–2 semanas usándolo)
- [ ] Calibrar las horas contra la realidad: inactividad y falsos positivos
- [ ] Detector de foco opcional (script de KWin, IPC de Hyprland)
- [ ] Respetar `.gitignore`
- [x] Ventana de ajustes gráfica

### 3. Publicación
- [ ] Inicio de sesión con el navegador (OAuth Device Flow; requiere registrar una OAuth App)
- [x] Diez idiomas en el panel y los ajustes
- [ ] Idiomas que se escriben de derecha a izquierda (árabe)
- [ ] CI y paquete en AUR
- [ ] Pruebas en Hyprland, Sway y varios monitores

### 4. Otras plataformas
- [ ] GNOME, macOS, Windows

## Ideas que encajan con el panel

Por relación valor/esfuerzo:

1. **CI de tus PR**: un punto verde o rojo. Es lo que más se mira en GitHub.
2. **Cola de revisión**: cuántas personas esperan tu review (contador ya en el MVP).
3. **Modo privado**: ocultar nombres de repos al compartir pantalla (hecho).
4. **Resumen semanal**: una notificación el viernes.
5. **Ritmo sano**: aviso discreto tras 90 minutos seguidos. Sin gamificación.
6. **Módulo Waybar/Polybar**: ya posible con `prodpanel status --json`.
7. **GitLab / Forgejo** como proveedores adicionales.

Fuera de alcance: tareas, chat, calendario, rankings y cuentas en la nube.
