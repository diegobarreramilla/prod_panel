# Arquitectura

```
 archivos, .git (inotify) ─┐
 estado de VS Code (30 s) ─┼─► prodpanel daemon ──socket Unix──► prodpanel-ui
 GitHub GraphQL (2 min) ───┘     (Go, SQLite)       (JSON)      (Qt Quick)
```

| Paquete | Responsabilidad |
|---|---|
| `internal/tracker` | Convierte actividad en sesiones de trabajo |
| `internal/gitlocal` | Encuentra repos y cuenta commits leyendo el reflog |
| `internal/github` | Consulta GraphQL y token |
| `internal/store` | SQLite: sesiones y caché |
| `internal/ipc` | Socket |
| `internal/app` | Une todo; un único bucle es dueño del estado |
| `ui/` | Ventana, conexión y QML |

## Protocolo

Socket `$XDG_RUNTIME_DIR/prodpanel.sock`, con permisos 0600. Al conectar, y con
cada cambio, el daemon envía **el estado completo** en una línea JSON
(`internal/app/snapshot.go`). No hay deltas: son pocos KB y así un cliente nunca
se desincroniza. El cliente puede enviar `refresh`.

## Decisiones

- **Una sola línea de tiempo.** En cada instante hay como mucho un proyecto
  activo, así que los totales no cuentan un minuto dos veces.
- **Capa `bottom`, no `background`.** En la segunda dibuja Plasma el fondo.
- **Renderizado por software.** El panel es casi estático; evitar el driver de GPU
  bajó la memoria (PSS) de 68 a 27 MB. Para probar con GPU: `QT_QUICK_BACKEND= prodpanel-ui`.
- **La interfaz no lee la configuración.** Le llega en el estado, ya validada.
- **Fallos de GitHub.** Se muestran los últimos datos y se espacian los reintentos
  hasta 15 minutos.

## Límites conocidos

- No se lee `.gitignore`, solo una lista fija (`node_modules`, `target`…).
- Máximo de 20 000 carpetas vigiladas.
- Los commits hechos en *worktrees* enlazados no se cuentan.
- El calendario de GitHub usa sus propias reglas (p. ej. solo la rama principal),
  por eso «Commits hoy» se calcula en local.
