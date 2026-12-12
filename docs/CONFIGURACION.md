# Configuración

Lo más cómodo es la ventana de ajustes: clic derecho sobre el panel o
«ProdPanel» en el menú de aplicaciones.

Todo se guarda en `~/.config/prodpanel/config.toml`, que también puedes editar a
mano: se aplica al guardar y la ventana respeta tus comentarios. Si tiene un
error, el panel avisa y conserva la configuración anterior. Desde la terminal:

```sh
prodpanel set panel.theme nord
prodpanel set panel.widgets '["focus", "stats"]'
```

Todas las opciones y sus valores por defecto:
[`default.toml`](../internal/config/default.toml).

## Ejemplos

Minimalista y vertical, abajo a la izquierda:

```toml
[panel]
layout = "vertical"
position = "bottom-left"
theme = "nord"
widgets = ["focus", "stats"]
```

Opaco, con acento naranja y más grande:

```toml
[panel]
theme = "dark"
accent = "#ff9f0a"
opacity = 1.0
scale = 1.2
```

Una sola fila, a lo ancho:

```toml
[panel]
position = "bottom"
columns = 7
widgets = ["focus", "week", "activity", "stats", "inbox"]
```

## Tareas

Las tareas hechas se quedan tachadas `keep_hours` horas (0 = hasta borrarlas con
la ×). Pulsar el título del mosaico cambia `view` entre todas, hoy, esta semana y
este mes. Para añadirlas con un atajo de teclado, asígnale la orden
`prodpanel-ui --new-task` en los ajustes del escritorio.

```toml
[tasks]
keep_hours = 3
view = "all"
```

## Avisos

El servicio avisa aunque el panel esté cerrado: antes de que venza una tarea con
hora (con los botones **Hecha** y **En 15 min**), un resumen por la mañana con las
tareas del día y otro por la tarde con el trabajo sin subir, y de GitHub: una CI
que falla en tus PR, una review que te piden o un PR tuyo aceptado. Lo que venció
con el equipo apagado se avisa una vez al encenderlo; si son más de tres, en un
solo aviso. Se ajusta en **Ajustes → Avisos**; cualquier otra hora, aquí:

```toml
[notifications]
task_lead_minutes = 15
morning = "08:30"
evening = ""        # sin resumen de la tarde
```

En Linux usa las notificaciones del escritorio (respetan su «No molestar»); en
Windows, las del sistema, para las que el instalador registra ProdPanel.

## Teléfono

**Ajustes → Teléfono → Vincular** muestra un código QR que se escanea con la app
del teléfono. Mientras haya un teléfono vinculado, o uno vinculándose, ProdPanel
escucha en el puerto 7381 de la red local y de Tailscale; sin teléfonos, el
puerto está cerrado. Solo atiende a los teléfonos vinculados, con TLS y
certificados fijados ([PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md)). Otro puerto:

```toml
[phone]
port = 7381   # se aplica al reiniciar el servicio
```

Si el cortafuegos lo bloquea, ábrelo solo para la red local o Tailscale:

```sh
sudo firewall-cmd --permanent --add-port=7381/tcp && sudo firewall-cmd --reload              # firewalld
sudo ufw allow from 192.168.0.0/16 to any port 7381 proto tcp                                  # ufw, LAN
sudo ufw allow in on tailscale0 to any port 7381 proto tcp                                     # ufw, Tailscale
```

En Windows, la primera vez que ProdPanel abre el puerto el sistema pregunta si
lo permite: marca solo **Redes privadas**.

## Si los enlaces no abren el navegador

Con un navegador Flatpak, mira `journalctl --user -e` tras hacer clic. Si dice
`Can't find source path /run/user/…/doc`, el fallo es del portal de documentos:
`systemctl --user restart xdg-document-portal`.

## Waybar

```json
"custom/prodpanel": {
  "exec": "prodpanel status --json | jq -r '.focus.today / 3600 * 10 | floor / 10 | \"\\(.) h\"'",
  "interval": 60
}
```

## Archivos

| Qué | Dónde |
|---|---|
| Configuración | `~/.config/prodpanel/config.toml` |
| Horas y caché de GitHub | `~/.local/share/prodpanel/prodpanel.db` |
| Token | Llavero del sistema, servicio `prodpanel` |
| Certificado del PC y teléfonos vinculados | `~/.local/share/prodpanel/remote/` |
| Registros | `journalctl --user -u prodpanel -u prodpanel-ui` |
