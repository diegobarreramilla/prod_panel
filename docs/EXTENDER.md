# Ampliar ProdPanel

## Un idioma nuevo

1. Copia `ui/locales/en.json` como `ui/locales/<código>.json` (por ejemplo, `it.json`).
2. Traduce los valores. No cambies las claves ni lo que va entre `{llaves}`.
3. Ajusta `_meta`:
   - `name`: cómo se llama el idioma en ese idioma.
   - `locale`: región para fechas y números (`it_IT`).
   - `plural`: regla de plurales.
4. Ejecuta `make test`: avisa si falta o sobra algo. Al compilar, aparece en los ajustes.
5. Opcional: traduce `README.md` como `docs/readme/README.<código>.md` y añade el
   idioma a la barra de idiomas de todos los README.

| `plural` | Formas | Idiomas |
|---|---|---|
| `one_other` | `one`, `other` | español, inglés, alemán, italiano |
| `zero_one` | `one`, `other` (0 es singular) | francés, portugués, hindi |
| `slavic` | `one`, `few`, `many` | ruso, ucraniano |
| `none` | `other` | chino, japonés, coreano |

Otra regla se añade en `ui/qml/I18n.qml` y en `ui/locales/locales_test.go`.

## Un mosaico nuevo

1. Crea `ui/qml/widgets/MiWidget.qml`. Recibe `ctx`, con los datos (`ctx.snap`),
   los colores (`ctx.theme`), los textos (`ctx.tr`) y las opciones (`ctx.panel`).
2. Añade una línea en `ui/qml/Registry.qml`, con su tamaño: `span` 1 (cuadrado) o 2
   columnas y, si necesita más alto, `rows: 2` (como `tasks`).
3. Añade el texto `widget.<id>` a cada idioma.

Los ajustes ya lo ofrecen para activarlo y ordenarlo. Para que salga de serie,
añádelo a `widgets` en `default.toml`.

Una **cifra** nueva: una línea en `stats`, del mismo archivo, y los textos
`stats.<id>` (ajustes) y `short.<id>` (panel, una palabra).

### Criterio de diseño

- Una idea por mosaico. Si necesita dos, son dos mosaicos o sobra una.
- Visible: lo que se lee de un vistazo. Al señalar (`TileTitle.detail`): el resto.
- Sin líneas divisorias: separa el espacio.
- Tres tamaños de texto: 26 para números, 13 para contenido, 11–12 para apoyo.
- El acento se reserva para datos y para lo que se está señalando.

## Una opción nueva

1. `internal/config/default.toml` y el campo en `config.go`.
2. Una línea en la página de `ui/qml/settings/`, y su clave en `keys`.
3. El texto `set.<id>` en cada idioma.

## Un tema nuevo

Tres colores en `presets`, en `ui/qml/Theme.qml` (`surface`, `ink`, `accent`), más
`high`, `medium` y `low` de su misma paleta para las prioridades de las tareas, y su
nombre en `Registry.qml`.
