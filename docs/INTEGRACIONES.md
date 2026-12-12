# Ideas de integración

Criterio: se entiende de un vistazo, no pide atención y sirve a alguien que
programa. Esfuerzo: **S** = una tarde, **M** = unos días, **L** = más de una semana.

## Recomendadas, en este orden

| | Integración | Qué muestra | Cómo | Esfuerzo |
|---|---|---|---|---|
| ✓ | **CI de tus PR** | Un punto por PR: pasa, falla o en curso | Hecho | S |
| ✓ | **PR que te esperan** | Lista de reviews pendientes, la más antigua primero | Hecho | S |
| ✓ | **Estado local de git** | «3 repos con cambios sin subir» al acabar el día | Hecho | S |
| 4 | **Waybar y Polybar** | Horas y CI en la barra | Ya posible con `prodpanel status --json`; falta publicar el módulo | S |
| 5 | **Detector de foco** | Horas más fieles, también al leer código | Script de KWin, IPC de Hyprland y Sway | M |
| 6 | **GitLab y Forgejo/Codeberg** | Lo mismo que GitHub | Separar una interfaz «proveedor» en el daemon | M |

Las marcadas con ✓ ya están en el panel.

## Más adelante

| Integración | Qué aporta | Esfuerzo |
|---|---|---|
| WakaTime / ActivityWatch | Quien ya los usa no empieza de cero | M |
| Extensión de VS Code | Horas exactas por proyecto y lenguaje | M |
| Issues (GitHub, Linear, Jira) | Solo «lo que tengo asignado», sin gestionarlo | M |
| Próxima reunión (CalDAV) | Cuánto queda de tiempo sin interrupciones | M |
| No molestar | Silenciar avisos de KDE en un bloque de concentración | M |
| Resumen semanal | Notificación los viernes o archivo Markdown para Obsidian | S |
| Uso de asistentes de IA | Separar lo que escribe un agente de lo que escribes tú | L |

La última importa más de lo que parece: hoy, si un agente edita tus repos, ese
tiempo cuenta como tuyo.

## Tareas

El mosaico ya ordena por prioridad y fecha, filtra hoy, semana o mes y se usa
desde la terminal. Lo siguiente, en este orden:

| Idea | Qué aporta | Esfuerzo |
|---|---|---|
| Avisos y teléfono | Ver [el plan](PLAN_MOVIL.md) | L |
| Escritura rápida | «mañana 10:00 !!» en el texto rellena fecha y prioridad | S |
| Tareas que se repiten | Cada día, cada lunes, el día 1 de cada mes | M |
| Tarea ↔ proyecto | Asociarla a un repo y ver cuánto tiempo le dedicaste | M |
| Cerrar con un commit | `closes #t12` en el mensaje la completa | S |
| Issues asignados | Tus issues de GitHub aparecen como tareas, en solo lectura | M |

## Nuevos mosaicos

| Idea | Qué muestra | Esfuerzo |
|---|---|---|
| Pomodoro / bloque de concentración | Una cuenta atrás que suma al anillo de tiempo y activa «No molestar» | M |
| Calendario | Las próximas reuniones (ICS o CalDAV) y cuánto queda sin interrupciones | M |
| Resumen semanal | Horas, commits y tareas hechas frente a la semana anterior | S |
| CI de tus repos | El último workflow de los repos que elijas, no solo el de tus PR | S |

Y para el panel en sí: un **atajo global** que lo traiga por encima de las
ventanas un momento (en Wayland queda tapado por las ventanas maximizadas).

## Complementos de terceros

Para no integrar todo a mano, el daemon podría ejecutar programas de
`~/.config/prodpanel/plugins/` cada cierto tiempo y mostrar el JSON que impriman
(`{"label": "Guardia", "value": "Ana"}`). Cualquier lenguaje, sin compilar.
Conviene esperar a tener usuarios: un formato publicado ya no se cambia.

## No

Chat, correo, gestión de proyectos (tableros, asignar tareas a otros), rankings
o comparaciones entre personas, y cualquier cosa que suba tus datos a un servidor
ajeno. El teléfono se sincroniza directamente con tu PC, sin cuentas.
