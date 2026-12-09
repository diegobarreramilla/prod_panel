# Ideas de integración

Criterio: se entiende de un vistazo, no pide atención y sirve a alguien que
programa. Esfuerzo: **S** = una tarde, **M** = unos días, **L** = más de una semana.

## Recomendadas, en este orden

| | Integración | Qué muestra | Cómo | Esfuerzo |
|---|---|---|---|---|
| 1 | **CI de tus PR** | Un punto por PR: pasa, falla o en curso | Ampliar la consulta GraphQL actual (`statusCheckRollup`) | S |
| 2 | **PR que te esperan** | Lista de reviews pendientes, la más antigua primero | Misma consulta; hoy solo se ve el número | S |
| 3 | **Estado local de git** | «3 repos con cambios sin subir» al acabar el día | Leer los repos ya vigilados | S |
| 4 | **Waybar y Polybar** | Horas y CI en la barra | Ya posible con `prodpanel status --json`; falta publicar el módulo | S |
| 5 | **Detector de foco** | Horas más fieles, también al leer código | Script de KWin, IPC de Hyprland y Sway | M |
| 6 | **GitLab y Forgejo/Codeberg** | Lo mismo que GitHub | Separar una interfaz «proveedor» en el daemon | M |

Empezaría por 1, 2 y 3: no piden permisos nuevos ni otra cuenta.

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

## Complementos de terceros

Para no integrar todo a mano, el daemon podría ejecutar programas de
`~/.config/prodpanel/plugins/` cada cierto tiempo y mostrar el JSON que impriman
(`{"label": "Guardia", "value": "Ana"}`). Cualquier lenguaje, sin compilar.
Conviene esperar a tener usuarios: un formato publicado ya no se cambia.

## No

Chat, correo, gestión de tareas, rankings o comparaciones entre personas, y
cualquier cosa que suba tus horas a un servidor.
