# Configuración

Lo más cómodo es la ventana de ajustes: icono del panel, clic derecho sobre él o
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
