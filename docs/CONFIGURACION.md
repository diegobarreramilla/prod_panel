# Configuración

Archivo: `~/.config/prodpanel/config.toml`. Se crea con comentarios al arrancar y
se aplica al guardar (salvo `screen`, que pide reiniciar `prodpanel-ui`). Si
tiene un error, el panel lo avisa y conserva la configuración anterior.

Todas las opciones y sus valores por defecto:
[`default.toml`](../internal/config/default.toml).

## Ejemplos

Minimalista, abajo a la izquierda:

```toml
[panel]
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
