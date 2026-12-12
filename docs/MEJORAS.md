# Mejoras e ideas nuevas

Propuesta de diciembre de 2026, a partir de leer el código y los planes del
repositorio y de comparar con herramientas parecidas (WakaTime, Rize,
ActivityWatch). Complementa [INTEGRACIONES.md](INTEGRACIONES.md), que ya
recoge ideas sueltas: aquí se ordenan, se añaden las que faltan y se marca qué
es nuevo (**nuevo**) frente a lo ya apuntado (*ya en el plan*).

Mismo criterio que el resto del proyecto: se entiende de un vistazo, no pide
atención, sirve a quien programa y nada sale del equipo de la persona.
Esfuerzo: **S** = una tarde, **M** = unos días, **L** = más de una semana.

## Resumen: lo primero que haría

| # | Idea | Tipo | Por qué ahora | Esfuerzo |
|---|---|---|---|---|
| 1 | ~~Pruebas de Linux en la CI~~ **hecho** | Técnica | Hoy solo Windows ejecuta `go test`; un PR puede romper Linux sin aviso | S |
| 2 | ~~El teléfono sigue al PC aunque cambie de IP~~ **hecho** | Técnica | Si el router da otra IP al PC, la sincronía se rompe hasta volver a vincular | M |
| 3 | «Dónde lo dejaste» | Mecánica nueva | Lo que más cuesta tras una interrupción es retomar; nadie lo resuelve bien | M |
| 4 | Respetar `.gitignore` y separar al agente de IA | Técnica | Las horas son el dato central; hoy cuentan archivos generados y el trabajo de agentes | M |
| 5 | Avisos en Android y completar desde el widget | Feature | Es lo que falta para que la app sustituya a una de recordatorios | M |
| 6 | Bloque de concentración en PC y teléfono a la vez | Mecánica nueva | Une tres piezas que ya existen: anillo, avisos y teléfono | M |
| 7 | Cierre del día | Mecánica nueva | Aprovecha el aviso de la tarde, que hoy solo informa | S |
| 8 | Escritura rápida en las tareas | Feature | «mañana 10:00 !!» ahorra el editor en el teléfono | S |
| 9 | Compartir con ProdPanel desde cualquier app | Feature | Capturar un enlace o un texto como tarea en dos toques | S |
| 10 | APK de 55 a menos de 35 MB | Técnica | Play y los usuarios castigan las apps pesadas | M |

## Estado

Lo que está hecho, en curso y pendiente de este documento. Cada punto es una
rama (`docs/CONTRIBUIR.md`); hasta que se fusiona en `main` no llega a nadie.

| Punto | Rama | Estado |
|---|---|---|
| Pruebas de Linux en la CI (1.1) | `ci/linux-tests` | Hecho. Trabajo `test` en `linux.yml`, en Ubuntu 26.04: `make test`, `go test -race` y `go vet` del núcleo para Android. Comprobado en local con el mismo contenedor. Arregló de paso `TaskTime.qml`, que no cargaba con Qt 6.10 (`short` y `long` son palabras reservadas) |
| Seguir al PC aunque cambie de IP (1.3) | `fix/phone-pc-address` | Hecho: protocolo 2 con `hosts` en `welcome`, volver a escanear conserva los datos, anuncio mDNS del PC y búsqueda con `NsdManager` en el teléfono ([PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md#cuando-el-pc-cambia-de-dirección)) |
| Mismo tema y colores en el PC y el teléfono (1.3) | `feat/look-sync` | Hecho: protocolo 3, gana el último cambio de cada opción, se puede desactivar en el teléfono ([PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md#el-aspecto-tema-y-colores)) |

Pendiente de esas ramas:

- Probar la búsqueda mDNS con el teléfono y el PC reales en la misma Wi-Fi (las
  pruebas automáticas cubren el núcleo y el anuncio por Avahi, no `NsdManager`).
- Probar el anuncio en Windows real: `DnsServiceRegister` solo se ha compilado.
- Redes que bloquean el multicast entre equipos (algunas Wi-Fi de invitados o
  de empresa): ahí solo sirven `hosts` y volver a escanear el código.
- Aspecto: el teléfono solo cambia el tema y el acento. El fondo, el texto, las
  esquinas y el borde llegan del PC, pero no se eligen en el teléfono.
- Aspecto: con la app cerrada no hay rondas, así que un cambio en el PC llega al
  abrir la app (o al tirar hacia abajo). La sincronía en segundo plano (fase 4)
  lo resolvería.
- Probar las tres ramas en el teléfono real, con el daemon nuevo instalado.
- Fusionar: `fix/phone-firewall` y estas ramas tocan los mismos archivos
  (`internal/app/phone.go`, `internal/mobile/core.go`); habrá conflictos
  pequeños al fusionar la segunda.

---

## 1. Mejoras técnicas

### 1.1 Calidad y CI

- **Pruebas de Linux en la CI** (**hecho**, S). `linux.yml` solo construía
  paquetes y `android.yml` el APK; solo `windows.yml` ejecutaba `go vet` y
  `go test`. Ahora un trabajo ejecuta `make test` (Go, ctest y la prueba de
  idiomas) en cada PR, en Ubuntu, y `GOOS=android go vet ./internal/mobile/...`.
- **Capturas de referencia** (**nuevo**, M). El modo `--snapshot … --screenshot`
  ya permite renderizar sin pantalla. Guardar unas pocas capturas (panel
  horizontal, vertical, ajustes, cada tema) y compararlas en la CI detectaría
  cambios de diseño no buscados, como el que se comprobó a mano en
  `feat/mobile-layout`. Con una tolerancia, porque las fuentes cambian entre
  sistemas.
- **Probar Windows de verdad** (**nuevo**, S). El código del cortafuegos
  (`internal/firewall`) solo se ha compilado. Un paso en `windows.yml` que
  ejecute el script de comprobación de `winCheckScript` en el runner (que tiene
  PowerShell y Defender) validaría que los cmdlets responden como se espera.
- **Más pruebas de QML** (**nuevo**, M). `ui/tests/tst_qml` ya prueba
  `TaskTime` (`tst_tasktime.qml`), pero el resto de la lógica que vive en QML
  (`flow()` de `PanelView`, el orden del buzón) no tiene pruebas. Se añaden
  igual, con el renderizador por software, y ya corren en la CI.

### 1.2 Fiabilidad del registro de horas

Las horas son el dato que da sentido al panel; cualquier error aquí resta
confianza a todo lo demás.

- **Respetar `.gitignore`** (*ya en el plan*, M). Hoy hay una lista fija
  (`node_modules`, `target`…). Un `npm run build` o un `cargo build` en una
  carpeta no listada cuenta como trabajo. Basta con leer `.gitignore` y
  `.git/info/exclude` de cada repo al vigilarlo (hay bibliotecas en Go sin
  dependencias nativas) y descartar esos eventos.
- **Separar el trabajo de los agentes de IA** (*ya en el plan*, ampliado, L).
  Con Claude Code, Codex o Cursor editando repos, el panel cuenta como tuyo un
  tiempo que no lo es. WakaTime ya presume de medir «cuánto se usa la IA». Tres
  señales, de más barata a más cara:
  1. El proceso que escribe: en Linux, `fanotify` da el PID del autor de cada
     cambio (requiere permisos); sin eso, si un proceso conocido de agente está
     activo y el editor no tiene el foco, el tiempo va a «agente».
  2. Los trailers de los commits (`Co-Authored-By: Claude…`), que ya son
     habituales: atribuyen los commits, no el tiempo.
  3. La extensión de VS Code (*ya en el plan*): sabe si la edición vino del
     teclado.

  En el panel bastaría con una segunda franja, más tenue, en el anillo y en la
  semana: «4 h 10 min tuyas · 1 h 30 min de agente».
- **Detector de foco** (*ya en el plan*, M). ActivityWatch documenta que el
  título de ventana en Wayland está limitado y recomienda `awatcher`. Para KDE,
  un script de KWin que publique la ventana activa por D-Bus es pequeño y sin
  permisos especiales.
- **Commits en worktrees enlazados** (*límite conocido*, S). Se leen con
  `git worktree list --porcelain` desde el repo principal.

### 1.3 Sincronía con el teléfono

- **Seguir al PC aunque cambie de dirección** (**hecho**, M; ver
  [Estado](#estado)). El teléfono guardaba las direcciones del QR (`PC.Hosts`
  en `internal/remote/client.go`) y no las actualizaba nunca. Si el router reparte otra IP al PC (algo normal con
  DHCP), el teléfono deja de sincronizar y hay que volver a vincular. Dos
  arreglos que se complementan:
  1. En cada sincronía, el PC envía sus direcciones actuales y el teléfono las
     guarda. Es seguro porque el certificado está fijado: una IP falsa no pasa
     el saludo TLS.
  2. Descubrimiento local por mDNS (`_prodpanel._tcp`): el PC lo anuncia
     mientras escucha y el teléfono lo busca cuando fallan las direcciones
     guardadas. Android lo trae (`NsdManager`); en el PC se anuncia por Avahi
     (Linux) y por la API de DNS-SD de Windows, sin bibliotecas nuevas.
  3. Volver a escanear el código del mismo PC conserva los datos.
- **Mismo tema y colores en los dos** (**hecho**, M). Cambiar el tema o el
  color de acento en el PC o en el teléfono lo cambia en el otro al
  sincronizar. Gana el último cambio, campo a campo. Se puede desactivar en el
  teléfono para tener un tema propio.
- **Sincronía en segundo plano** (*ya en el plan, fase 4*, M). Hoy solo se
  sincroniza con la app abierta o al tirar hacia abajo.
- **Diagnóstico de la conexión** (**nuevo**, S). Un botón «Probar conexión» en
  los ajustes del teléfono que diga en qué paso falla: «no encuentro el PC»,
  «el PC no responde» (cortafuegos), «el PC ya no conoce este teléfono». Reutiliza
  los códigos de error que ya existen.

### 1.4 App de Android

- **Tamaño del APK** (*ya en el plan*, M). 55 MB sin comprimir frente al objetivo
  de 35. El núcleo Go ya se compila con `-s -w` y `-trimpath`, y Quick Controls
  ya no entra. Lo siguiente: medir qué biblioteca pesa más (ampliar
  `android-check.py` para que lo liste), compilar un Qt propio solo con los
  módulos usados y quitar las traducciones de Qt que la app no carga.
- **Token de GitHub cifrado** (**nuevo**, S). El teléfono lo guarda en
  `github.token` dentro del almacenamiento privado de la app. Es razonable,
  pero cifrarlo con una clave de Android Keystore protege también frente a
  copias de seguridad y teléfonos con root.
- **Completar desde el widget** (*ya en el plan*, M). La documentación de
  Android confirma que desde Android 12 las casillas de un widget se manejan con
  un `PendingIntent` mutable; basta un `BroadcastReceiver` que cargue solo la
  biblioteca Go, sin Qt.
- **Detalle al mantener pulsado** (**nuevo**, S). En el escritorio, señalar un
  elemento muestra su detalle (commits, fecha, CI). En el teléfono se pierde: una
  pulsación larga podría mostrar ese mismo texto en la cabecera del mosaico.

### 1.5 Datos

- **Exportar y hacer copia** (**nuevo**, S). `prodpanel export --format csv|json`
  con sesiones, tareas y commits del día. Facilita llevar los datos a una hoja de
  cálculo o a Obsidian, y da confianza: los datos son de la persona.
- **Versiones del esquema de SQLite** (**nuevo**, S). Una tabla `schema_version`
  y migraciones numeradas, antes de que haya usuarios con bases antiguas en
  teléfonos que no se pueden tocar a mano.
- **`prodpanel doctor`** (**nuevo**, S). Una orden que compruebe en un momento
  el token, el keyring, los repos vigilados, el límite de inotify, el cortafuegos
  y el teléfono vinculado, y diga qué falla. Ahorra soporte cuando haya usuarios.

### 1.6 Plataformas

- **GNOME** (*ya en el plan*, L). Hay extensiones de escritorio (como una
  variante de Desktop Icons NG) que ya dibujan widgets debajo de las ventanas en
  GNOME con Wayland. Conviene mirar cómo lo resuelven antes de escribir una
  extensión desde cero.
- **Línea de órdenes en inglés** (*ya en el plan*, S): necesaria para publicar
  fuera del mundo hispanohablante.

---

## 2. Mejoras de lo que ya existe

| Dónde | Mejora | Esfuerzo |
|---|---|---|
| Tareas | **Escritura rápida** (*ya en el plan*): «revisar PR mañana 10:00 !!» rellena fecha y prioridad; se ve mientras se escribe | S |
| Tareas | **Repetición** (*ya en el plan*): cada día, cada lunes, el día 1 | M |
| Tareas | **Cerrar con un commit** (*ya en el plan*): `closes #t12` en el mensaje | S |
| Tareas | **Posponer con un gesto** (**nuevo**): deslizar una tarea en el teléfono la pasa a mañana | S |
| Tiempo | **Meta por día de la semana** (**nuevo**): 0 h el sábado no rompe la racha ni pinta el anillo de rojo | S |
| Tiempo | **Comparar con la semana pasada** (**nuevo**): una marca fina en cada barra del mosaico de semana | S |
| GitHub | **Antigüedad de las reviews** (**nuevo**): la que lleva más de un día esperando cambia de color; el resto, igual | S |
| GitHub | **Repos privados más visibles** (**nuevo**): si el PC ve repos que el teléfono no, el teléfono lo dice una vez y ofrece ampliar el permiso | S |
| Avisos | **Resumen semanal** (*ya en el plan*): el viernes, horas, commits y tareas frente a la semana anterior | S |
| Teléfono | **Pantalla más densa en tablets** (**nuevo**): con `flow()` ya hecho, en horizontal caben tres o cuatro columnas sin huecos | S |

---

## 3. Mecánicas y funcionalidades nuevas

### 3.1 «Dónde lo dejaste» (**nuevo**, M)

**El problema.** Un estudio con 17 desarrolladores profesionales (4 910 registros
de tareas) encontró que cambian de tarea en el 59 % de las del día y que
**nunca retoman el 29 % de las interrumpidas**. Otro trabajo, citado a menudo,
calcula de 10 a 15 minutos para volver a editar código tras una interrupción.

**La mecánica.** Cuando una sesión termina (por inactividad o al apagar), el
daemon guarda una «miga»: proyecto, rama, los tres últimos archivos tocados y
si quedaron cambios sin commit. Al volver (al día siguiente o tras una
reunión), el primer mosaico muestra durante la primera media hora:

> **prod_panel** · `feat/mobile-layout` · PanelView.qml, Registry.qml · 2 archivos sin commit

Tocarlo abre el repo en el editor (`code <ruta>`, o el que esté configurado).
Opcional: al terminar el día, el aviso de la tarde pregunta «¿qué toca
mañana?» y esa línea se añade a la miga.

**Por qué encaja.** Todos los datos ya están (el tracker sabe qué archivos
cambian y `gitlocal` el estado). No pide atención: aparece solo cuando sirve y
desaparece sola.

### 3.2 Bloque de concentración sincronizado (*ya en el plan* como Pomodoro, ampliado, M)

Un toque en el anillo inicia un bloque de 25, 50 o 90 minutos:

- El anillo pasa a ser una cuenta atrás.
- En el PC se activa «No molestar» (KDE y GNOME lo exponen por D-Bus; Windows
  no tiene una API pública para eso, así que allí se omitiría).
- **El teléfono se entera por la sincronía** y activa su propio «No molestar»
  (Android lo permite con el permiso de acceso a la política de notificaciones).
  Es la parte nueva: nadie más une el escritorio y el teléfono sin una cuenta en
  la nube.
- Al acabar, un aviso discreto y el bloque suma al día.

Rize ofrece bloques y pausas sugeridas, pero solo en el escritorio y de pago;
aquí sale casi gratis porque las piezas ya existen.

### 3.3 Cierre del día (**nuevo**, S)

El aviso de la tarde hoy informa. Podría convertirse en un ritual de 30
segundos que se abre en el teléfono o en el PC:

1. «Hoy: 5 h 20 min, 6 commits, 3 tareas hechas.»
2. «Sin subir: prod_panel (3 commits).» Con un botón para abrir la terminal en ese repo.
3. «¿Qué toca mañana?» Una línea que se guarda como tarea de mañana y como miga
   de «dónde lo dejaste».

Cierra el día mental y prepara el siguiente. No hay puntuación ni juicio.

### 3.4 «Lo siguiente» (**nuevo**, S)

Una sola línea en la cabecera del teléfono (y, si se quiere, un mosaico de una
fila en el escritorio) con **la próxima acción**, elegida por reglas fijas y
visibles:

1. Un PR tuyo con la CI fallando.
2. Una review que lleva más de un día esperando.
3. Una tarea vencida o de hoy con prioridad alta.
4. Trabajo sin subir de ayer.

Una idea por mosaico, como pide el diseño: reduce las cinco listas a una
decisión.

### 3.5 Fragmentación del día (**nuevo**, M)

Además de cuánto tiempo, **en cuántos trozos**. La línea de tiempo ya sabe cuándo
se cambia de proyecto. El mosaico de semana podría mostrar, al señalar un día,
«4 h 10 min en 3 bloques» frente a «4 h 10 min en 14 bloques». Es la métrica de
calidad que vende Rize, calculada en local con datos que ya existen. La
investigación sobre trabajo fragmentado (sesiones de 15 a 30 minutos) respalda
que es lo que más pesa.

### 3.6 Tu ritmo (**nuevo**, S)

Un mapa de las horas del día en que más programas, de las últimas cuatro
semanas: una fila de 24 celdas con la misma escala de color que el calendario
de GitHub. Sirve para proteger esas horas (y para el bloque de concentración:
«sueles concentrarte de 10 a 12»). Se calcula con las sesiones guardadas, sin
datos nuevos.

### 3.7 Captura desde cualquier app del teléfono (**nuevo**, S)

- **Compartir con ProdPanel:** desde el navegador, GitHub o un chat, «Compartir →
  ProdPanel» crea una tarea con el texto y el enlace. Es un `intent-filter` de
  `ACTION_SEND` en el manifiesto y una línea `task add` al núcleo.
- **Botón en los ajustes rápidos** de Android (*Quick Settings tile*): «Nueva
  tarea» sin abrir la app.
- **Atajo largo del icono:** «Nueva tarea» y «Sincronizar».

### 3.8 Tarea ↔ rama (*ya en el plan* como tarea ↔ proyecto, ampliado, M)

`prodpanel task start 12` marca la tarea en curso; el tiempo que el tracker
registra en ese repo se suma a la tarea, y un `git switch -c` con el nombre de
la tarea es opcional. Al cerrarla: «Hecha · 2 h 15 min». Responde a «¿cuánto
me llevó esto?» sin cronómetros manuales.

### 3.9 Racha amable (**nuevo**, S)

La racha actual es la de GitHub, que se pierde por un día sin commits. Una racha
propia de «días con meta cumplida» que **respeta los días libres** (los de meta
0 h de la mejora de metas por día) y permite dos comodines al mes. Motiva sin
castigar y sin comparar con nadie, de acuerdo con la lista del «No».

### 3.10 Modo presentación automático (**nuevo**, S)

El ajuste «privado» oculta nombres de repos y tareas. Podría activarse solo
mientras se comparte pantalla, donde el escritorio permita saberlo (hay que
investigar qué expone cada uno sobre las capturas activas), o con un atajo
global. Evita enseñar sin querer el nombre de un repo de un cliente.

### 3.11 Complementos (*ya en el plan*, M)

Programas en `~/.config/prodpanel/plugins/` que imprimen JSON
(`{"label": "Guardia", "value": "Ana"}`). Sigue siendo buena idea; la
recomendación de esperar a tener usuarios antes de fijar el formato sigue en
pie.

---

## 4. Lo que no haría

Coherente con [INTEGRACIONES.md](INTEGRACIONES.md#no):

- **Clasificaciones o comparaciones entre personas.** WakaTime las tiene; aquí
  irían contra la idea de un panel personal y tranquilo.
- **Un «coach» de IA que comente tu día.** Fast Company describió el de Rize
  como molesto; además obligaría a enviar los datos a un servidor.
- **Bloquear webs o apps.** Pide permisos invasivos y convierte el panel en un
  vigilante.
- **Cuenta en la nube para sincronizar.** El vínculo directo PC ↔ teléfono es una
  ventaja, no una carencia; mDNS y las direcciones actualizadas (1.3) cubren
  casi todo lo que daría una nube.

---

## 5. Orden sugerido

Una rama por punto, como siempre (`docs/CONTRIBUIR.md`):

1. **Base sólida (1–2 semanas):** ~~pruebas de Linux en la CI, direcciones del
   PC actualizadas~~ (hechas), `.gitignore`, versiones del esquema.
2. **Teléfono completo (2–3 semanas):** avisos de Android (fase 4), completar
   desde el widget, compartir con ProdPanel, diagnóstico de conexión, tamaño
   del APK.
3. **Mecánicas propias (2–3 semanas):** «dónde lo dejaste», cierre del día, «lo
   siguiente», escritura rápida.
4. **Profundidad (después):** bloque de concentración sincronizado,
   fragmentación, separar al agente de IA, tarea ↔ rama.

Las fases 1 y 2 hacen falta antes de la prueba cerrada de 14 días que pide
Google Play ([PUBLICAR_ANDROID.md](PUBLICAR_ANDROID.md)); la 3 es lo que
distinguiría a ProdPanel de un tracker más.

## Fuentes

- WakaTime: [funciones](https://wakatime.com/features), [por qué
  WakaTime](https://wakatime.com/why-wakatime), [precios](https://wakatime.com/pricing/solo)
- Rize: [funciones de productividad](https://rize.io/features/productivity),
  [entrevista con su fundador](https://nesslabs.com/rize-featured-tool),
  [crítica del coach de IA](https://www.fastcompany.com/91035753/ai-productivity-coach-annoying)
- ActivityWatch: [watchers](https://docs.activitywatch.net/en/latest/watchers.html),
  [preguntas frecuentes](https://docs.activitywatch.net/en/latest/faq.html)
- Interrupciones: [Abad et al., *Task Interruption in Software Development
  Projects*](https://arxiv.org/pdf/1805.05508), [*Two Sides of the Same
  Coin*](https://arxiv.org/pdf/1805.05504), [Stack Overflow: flow
  state](https://stackoverflow.blog/2018/09/10/developer-flow-state-and-its-impact-on-productivity/)
- Android: [interacción en widgets con
  Glance](https://developer.android.com/develop/ui/compose/glance/user-interaction),
  [CheckBox de Glance](https://developer.android.com/reference/kotlin/androidx/glance/appwidget/CheckBox.composable)
