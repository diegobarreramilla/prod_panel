# Arquitectura

```
 archivos, .git (inotify) ─┐
 estado de VS Code (30 s) ─┼─► prodpanel daemon ──socket Unix──► prodpanel-ui
 GitHub GraphQL (2 min) ───┘     (Go, SQLite)       (JSON)      (Qt Quick)
                                      │
                                      └──TLS, puerto 7381──► teléfonos vinculados
```

| Paquete | Responsabilidad |
|---|---|
| `internal/tracker` | Convierte actividad en sesiones de trabajo |
| `internal/gitlocal` | Encuentra repos, cuenta commits (reflog) y busca trabajo sin subir (`git status`) |
| `internal/github` | Consulta GraphQL y token |
| `internal/store` | SQLite: sesiones, tareas y caché |
| `internal/hlc` | Reloj lógico híbrido: ordena los cambios entre dispositivos |
| `internal/notify` | Avisos: D-Bus en Linux, *toasts* en Windows |
| `internal/i18n` | Los textos de `ui/locales` para lo que dice el daemon |
| `internal/remote` | Teléfonos: vinculación por QR, TLS fijado y sincronía ([PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md)) |
| `internal/ipc` | Socket |
| `internal/app` | Une todo; un único bucle es dueño del estado |
| `ui/` | Ventana, conexión y QML |

## Protocolo

Socket `$XDG_RUNTIME_DIR/prodpanel.sock`, con permisos 0600. Al conectar, y con
cada cambio, el daemon envía **el estado completo** en una línea JSON
(`internal/app/snapshot.go`). No hay deltas: son pocos KB y así un cliente nunca
se desincroniza. El cliente puede enviar:

| Orden | Efecto |
|---|---|
| `refresh` | Consulta GitHub ahora |
| `set panel.theme "nord"` | Cambia una opción (valor en JSON) |
| `reset panel.theme panel.accent` | Restaura opciones |
| `task add {"text":"…","priority":3,"due":"2026-12-24T17:00"}` | Añade una tarea (`priority` 0–3; `due` vacío, fecha o fecha y hora locales) |
| `task edit {"id":4,…}` | Cambia texto, prioridad y fecha |
| `task done 4`, `task undo 4`, `task delete 4` | La completa, la reabre o la borra |
| `notice done task:<uid>`, `notice snooze task:<uid>` | Lo que llega de los botones de un aviso |
| `login`, `login cancel` | Conecta GitHub: el código a escribir en github.com llega en `github.login` |
| `pair start`, `pair cancel` | Abre o cierra una vinculación; el QR llega en `phone.pairing` |
| `unpair <id>` | Olvida un teléfono y corta su conexión |

El estado lleva `protocol` (hoy 1), que sube cuando un cliente antiguo ya no
lo entendería; así el teléfono y el PC pueden pedir que se actualice el otro.

Cada tarea tiene un `id` local y un `uid` común a todos los dispositivos, y
`updated`, la marca del reloj híbrido de su último cambio. Al sincronizar gana el
último cambio de cada tarea (`store.Merge`). Borrar deja una lápida sin texto
durante 30 días, para que el borrado llegue a los demás dispositivos.

Las tareas llegan en `tasks`, ya ordenadas: pendientes por prioridad, fecha límite
y antigüedad; después las hechas, que se borran solas a las `tasks.keep_hours`.
El panel no recibe teclado (está debajo de las ventanas), así que se escriben en
una ventana aparte, `TaskEditor.qml`, que también abre `prodpanel-ui --new-task`:
útil como atajo de teclado del escritorio.

## Decisiones

- **Una sola línea de tiempo.** En cada instante hay como mucho un proyecto
  activo, así que los totales no cuentan un minuto dos veces.
- **Capa `bottom`, no `background`.** En la segunda dibuja Plasma el fondo.
- **Renderizado por software.** El panel es casi estático; evitar el driver de GPU
  bajó la memoria (PSS) de 68 a 27 MB. Para probar con GPU: `QT_QUICK_BACKEND= prodpanel-ui`.
  A cambio, sin píxeles nuevos no hay *commit* de Wayland: tras mover la ventana
  hay que pedir `update()`, o la posición no se aplica.
- **La interfaz no lee la configuración.** Le llega en el estado, ya validada.
- **Fallos de GitHub.** Se muestran los últimos datos y se espacian los reintentos
  hasta 15 minutos.

- **Ajustes en otro proceso.** Qt Controls solo ocupa memoria mientras la ventana
  está abierta.
- **Configuración editada línea a línea.** Reescribir el TOML perdería los
  comentarios. Si el resultado no se lee igual que lo pedido, no se guarda.
- **Errores con código.** El daemon envía `unauthorized` u `offline`; traducir es
  cosa de la interfaz.

- **Git sin estorbar.** Se llama con `--no-optional-locks`, para no bloquear tu
  propio git, y solo en los repos con actividad; todos, cada 10 minutos.

## Límites conocidos

- No se lee `.gitignore`, solo una lista fija (`node_modules`, `target`…).
- La línea de órdenes solo está en español.
- Máximo de 20 000 carpetas vigiladas.
- Los commits hechos en *worktrees* enlazados no se cuentan.
- El calendario de GitHub usa sus propias reglas (p. ej. solo la rama principal),
  por eso «Commits hoy» se calcula en local.

## Windows

Mismo código, con cuatro piezas propias:

- `internal/ipc/ipc_windows.go`: tubería con nombre, solo para tu usuario.
- `internal/tracker/watch_windows.go`: una vigilancia recursiva por carpeta raíz.
  Una por carpeta impediría renombrarlas.
- `ui/panelwindow_windows.cpp`: ventana siempre al fondo; sube con Win+D.
- `ui/standalone_windows.cpp`: lo que en Linux hace systemd. El panel lanza el
  servicio, que termina con él, y abrirlo otra vez muestra los ajustes.
