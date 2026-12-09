# Ampliar ProdPanel

## Un idioma nuevo

1. Copia `ui/locales/en.json` como `ui/locales/<código>.json` (por ejemplo, `it.json`).
2. Traduce los valores. No cambies las claves ni lo que va entre `{llaves}`.
3. Ajusta `_meta`:
   - `name`: cómo se llama el idioma en ese idioma.
   - `locale`: región para fechas y números (`it_IT`).
   - `plural`: regla de plurales.
4. Ejecuta `make test`: avisa si falta o sobra algo. Al compilar, aparece en los ajustes.

| `plural` | Formas | Idiomas |
|---|---|---|
| `one_other` | `one`, `other` | español, inglés, alemán, italiano |
| `zero_one` | `one`, `other` (0 es singular) | francés, portugués, hindi |
| `slavic` | `one`, `few`, `many` | ruso, ucraniano |
| `none` | `other` | chino, japonés, coreano |

Otra regla se añade en `ui/qml/I18n.qml` y en `ui/locales/locales_test.go`.

## Una sección nueva

1. Crea `ui/qml/widgets/MiWidget.qml`. Recibe `ctx`, con los datos (`ctx.snap`),
   los colores (`ctx.theme`), los textos (`ctx.tr`) y las opciones (`ctx.panel`).
2. Añade una línea en `ui/qml/Registry.qml`.
3. Añade el texto `widget.<id>` a cada idioma.

Para que salga de serie, añádela a `widgets` en `default.toml`, sube `version` y
repite la lista al final de `widgetsByVersion` (`internal/config/edit.go`): así la
recibe quien no haya cambiado la suya.

Los ajustes ya la ofrecen para activarla y ordenarla. Una **cifra** nueva es aún
más corta: una línea en `stats`, del mismo archivo, y el texto `stats.<id>`.

## Una opción nueva

1. `internal/config/default.toml` y el campo en `config.go`.
2. Una línea en la página de `ui/qml/settings/`, y su clave en `keys`.
3. El texto `set.<id>` en cada idioma.

## Un tema nuevo

Tres colores en `presets`, en `ui/qml/Theme.qml`, y su nombre en `Registry.qml`.
