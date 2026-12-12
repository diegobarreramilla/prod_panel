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
| Registros | `journalctl --user -u prodpanel -u prodpanel-ui` |
