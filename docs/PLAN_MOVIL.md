# Plan: avisos y ProdPanel en el teléfono

Objetivo: que las tareas y los avisos te acompañen fuera del escritorio sin
romper la promesa del proyecto: **tus datos no pasan por ningún servidor ajeno y
no hay cuentas.** El teléfono es otro panel, con los mismos temas, textos y
mosaicos.

## Dónde estamos (diciembre de 2026)

Hecho en el escritorio, cada fase en su rama, sin subir y sin fusionar todavía:

| Fase | Rama | Qué dejó |
|---|---|---|
| Tareas | `feat/tasks` | El mosaico, el editor y `prodpanel task` |
| Plan | `docs/mobile-plan` | Este documento |
| 0 | `feat/task-sync-model` | `uid`, reloj híbrido (`internal/hlc`), lápidas y `store.Merge` |
| 1 | `feat/notifications` | `internal/notify`, `internal/i18n`, `internal/app/notices.go` |
| 1b | `feat/device-login` | `internal/github/device.go`: GitHub con un código, sin token a mano |
| 2 | `feat/phone-pairing` | `internal/remote`: QR, TLS fijado, sincronía; Ajustes → Teléfono |
| 3 | `feat/android-app` | `internal/tasks`, `internal/mobile`, `cmd/prodcore`, `ui/mobile` y `ui/qml/mobile`: la app de Android con el panel |
| 3b | `feat/android-widget` | `android/`: el widget de tareas de la pantalla de inicio |
| 3 | `fix/task-time`, `feat/phone-github` | La hora de las tareas con un toque; la cuenta de GitHub propia del teléfono |
| 5 | `feat/android-release` | El paquete para Play, licencias, copias de seguridad, CI (`docs/PUBLICAR_ANDROID.md`) |

Están fusionadas en ese orden en la rama de bloque `feat/phone-app`, junto con
`fix/phone-firewall`, `feat/mobile-layout` y las ramas de `docs/MEJORAS.md`, que
llega a `main` en un solo PR (`docs/CONTRIBUIR.md`).

**Fase 3, prototipo de riesgo: superado.** El núcleo Go (`internal/mobile`)
se carga dentro de una app Qt para Android (`ui/mobile/`) y funciona: crea y
completa tareas en SQLite, las conserva al reiniciar, se vincula con un PC por
la URI del QR y sincroniza en los dos sentidos sobre TLS. Comprobado en un
emulador de Android 17 con la app para arm64.

- `make android` compila el núcleo con el NDK y la app con Qt 6 para Android
  (en `~/Qt`, con `aqtinstall`) y un JDK 21. El APK sale sin firmar: unos
  50 MB sin comprimir, que habrá que recortar hacia el objetivo de 35 MB.
- **Solo arm64-v8a.** En x86_64 el controlador de SQLite (`modernc.org/libc`)
  llama a `lstat`, que el filtro seccomp de Android prohíbe a las apps, y la
  app muere al abrir la base de datos. Ningún teléfono es x86_64, y el emulador
  x86_64 ejecuta apps arm64 traduciéndolas, así que basta con arm64.
- Ojo al probar: un programa lanzado con `adb shell` no lleva ese filtro; solo
  una app de verdad lo muestra.

La interfaz de la biblioteca (`cmd/prodcore`) es la del escritorio con otro
transporte: `pp_start(dir, nombre, callback, ctx)` entrega cada estado completo
en JSON al callback; `pp_send(línea)` acepta `task …` como el daemon, y además
`pair <uri>`, `sync`, `unpair` y `set <clave> <json>`; `pp_stop` lo cierra.

**Fase 3, la app: hecha** (salvo lo que queda abajo). Es el panel del PC en el
teléfono: los mismos mosaicos, temas, idiomas y editor de tareas, en una columna
que se adapta al ancho.

- El estado que recibe el QML tiene la forma del del escritorio
  (`internal/mobile/snapshot.go`), así que `PanelView.qml` y los mosaicos se usan
  tal cual. Los datos que solo tiene el PC (tiempo, racha, CI, revisiones) llegan
  en la sincronía y se guardan en `pc.json`.
- Ajustes propios del teléfono en `settings.json` (`internal/mobile/settings.go`):
  idioma, tema, acento, mosaicos, cifras, privado. Por defecto el aspecto (tema
  y colores) se **comparte con el PC en los dos sentidos**
  ([PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md#el-aspecto-tema-y-colores)).
- Vertical y horizontal: tantas columnas de mosaicos como quepan (2 en un móvil
  en vertical, 4 en horizontal, hasta 6 en una tableta) y la escala ajusta el
  ancho. De borde a borde, con los márgenes seguros de Android.
- Hojas inferiores para los ajustes y para el editor (`TaskForm.qml`, el
  formulario que también usa la ventana del escritorio), por encima del teclado
  (`adjustResize`).
- Atrás cierra la hoja abierta; tirar hacia abajo sincroniza; cada 5 minutos con
  la app abierta también.
- Vincular: el enlace `prodpanel://pair?…` del QR abre la app (la cámara del
  teléfono lo lee) o se pega en Ajustes.
- Se dibuja con el renderizador por software, como el escritorio: con la GPU del
  emulador los rectángulos redondeados salían rayados.
- **GitHub propio** (`internal/mobile/github.go`): el mismo inicio de sesión
  con código que el escritorio, desde el aviso del panel o Ajustes → GitHub. El
  token se guarda en el almacenamiento privado de la app (`github.token`, 0600;
  una biblioteca no tiene llavero en Android) y los datos en `github.json`, que
  se muestran al abrir. Consulta al abrir, al tirar hacia abajo y cada 15 min
  con la app abierta; sin red conserva lo que tiene sin avisar. Sin cuenta
  propia muestra lo que envía el PC.
- Elegir la hora de una tarea: horas habituales como fichas (9:00, 12:00…; en
  inglés "9 AM") y "Hora…" para escribir otra: entiende 23:20, 2320, 23.20,
  23,20 y 11pm, porque el teclado numérico de Android no tiene ":".
- Queda: los detalles que en el PC salen al señalar, el tamaño del APK y la
  firma.

### Si dejara de poder cargarse

No ha hecho falta, pero queda escrito por si una versión de Android, de Qt o
de Go rompe la convivencia en el mismo proceso (las señales: Go y ART usan las
dos `SIGSEGV`; los hilos; el orden de carga). Las alternativas, de menos a
más trabajo:

| Plan | Cómo | Coste |
|---|---|---|
| **B: el núcleo como proceso aparte** | El binario Go va en el APK como `libprodcored.so` (Android solo deja ejecutar desde `nativeLibraryDir`) y la app lo arranca como hijo y le habla por stdin/stdout con las mismas líneas JSON. Es lo que ya hace el escritorio con `daemon --with-parent` | S: el `Backend` cambia de transporte. Android puede matar el hijo aparte: la app lo vuelve a lanzar |
| C: `gomobile bind` | El núcleo como `.aar` con API Java; Qt lo llama por JNI (`QJniObject`) | M: código de unión en Java y C++ |
| D: núcleo en C++ | Reescribir almacén, mezcla, HLC y cliente TLS con Qt (`QSqlDatabase`, `QSslSocket`) | L: dos implementaciones de las reglas, con pruebas cruzadas contra la de Go |
| E: app nativa en Kotlin | Compose para la interfaz y el núcleo con `gomobile` | L: se pierde el QML compartido (temas, mosaicos, idiomas) |

El plan B conserva todo lo decidido y es el mismo modelo de dos procesos del
escritorio, así que es el primero que se prueba si falla la carga directa.

Para comprobar la fase 2 sin teléfono: `go test -race ./internal/remote` simula
PC y teléfono con almacenes reales. Con el daemon de verdad, en Ajustes →
Teléfono → Vincular; la URI del QR también está en `prodpanel status --json`
(`.phone.pairing.uri`).

## Decisiones

| Pregunta | Decisión | Por qué |
|---|---|---|
| Plataforma | **Android primero**; iPhone después | Un APK basta; iOS pide un Mac y 99 USD al año |
| Sincronía | **Directa con el PC**, emparejada con un QR; fuera de casa, por **Tailscale** | Sin servidor que mantener ni datos en terceros |
| App | **Funciona sola**: tareas, avisos y GitHub sin necesitar el PC; vincular el PC es un extra | No todo el mundo tiene el PC encendido o Tailscale |
| Contenido | **Panel completo**: tareas para leer y editar; GitHub consultado por el propio teléfono; tiempo y trabajo sin subir, del PC si está vinculado | Lo mismo que ves en el escritorio |
| GitHub en el teléfono | **Inicio de sesión propio** con el navegador (Device Flow); copiar el token del PC al vincular, opcional | Ningún secreto viaja entre dispositivos y cada token se revoca por separado |
| Pantalla de inicio | **Widget** de tareas (2×2) y de tareas con el anillo (4×2) | Es lo que en el PC es estar sobre el fondo |
| Avisos | Tareas por vencer, resumen del día y GitHub | La meta diaria y los descansos quedan como ideas |
| Tecnología móvil | **Qt 6 para Android** con el mismo QML y el **núcleo en Go** compilado como biblioteca | Se reutilizan los temas, los idiomas, los mosaicos y las reglas de las tareas |

Lo que esto implica: el teléfono es un ProdPanel completo por sí mismo. El PC
solo añade lo que únicamente él puede medir:

| | Sin PC | Con el PC vinculado |
|---|---|---|
| Tareas, editor y widget | Locales | Sincronizadas en los dos sentidos |
| Avisos de tareas | Locales | Sin duplicarse |
| GitHub: contribuciones, PR, CI, reviews | El teléfono consulta GitHub | Igual |
| Avisos de GitHub y resumen del día | Los calcula el teléfono | Igual |
| Tiempo programando, trabajo sin subir | No aparecen | Llegan del PC, en solo lectura |

## Arquitectura

```
                          GitHub (GraphQL)
                  ┌──────────────┴──────────────┐
                  ▼   su propio token            ▼   su propio token
                 PC                                         Teléfono (Android)
 ┌──────────────────────────────────┐            ┌─────────────────────────────────┐
 │ prodpanel daemon                 │            │ app Qt                          │
 │  tareas · sesiones · GitHub      │  TLS mutuo │  QML del panel (mismos temas)   │
 │  avisos (D-Bus / toast)          │◄──────────►│  núcleo Go: tareas, GitHub      │
 │  socket local ─► prodpanel-ui    │ Wi-Fi o    │  avisos locales (AlarmManager)  │
 │  puerto de sincronía (opcional)  │ Tailscale  │  widget de inicio (Java)        │
 └──────────────────────────────────┘ (opcional) └─────────────────────────────────┘
```

La pieza clave: **el teléfono habla el mismo protocolo que `prodpanel-ui`**, una
línea JSON por mensaje (estado completo + órdenes `task …`), pero sobre TLS en
lugar de un socket local. El `Backend` del móvil es casi el del escritorio.

## Fase 0 · Tareas preparadas para sincronizar (S) — hecha

Hoy una tarea tiene un `id` entero, que solo es único en un equipo.

- Columnas nuevas: `uid` (128 bits aleatorios, en texto), `updated` (reloj lógico
  híbrido, HLC) y `deleted` (lápida). El `id` entero se queda para la CLI y la UI.
- Conflictos: **gana la última escritura, por tarea**, según el HLC. Con una sola
  persona y dos dispositivos los conflictos reales son rarísimos; un CRDT sería
  complejidad sin beneficio.
- Borrar (la ×, la limpieza de las 3 h) deja una lápida, que se elimina a los 30
  días. Un dispositivo que lleve más tiempo sin sincronizar recibe una copia completa.
- Migración automática en `store.Open`; prueba con una base de datos de la versión
  actual.
- **Versión de protocolo** en el estado (`"protocol": 1`). El PC y el teléfono no
  siempre tendrán la misma versión instalada: el que vea una versión mayor que la
  suya pide actualizar, en lugar de fallar sin explicar por qué.

## Fase 1 · Avisos en el escritorio (M) — hecha

En el **daemon**, que siempre está en marcha (la UI puede no estarlo).

- `internal/notify`, con una implementación por plataforma:
  - **Linux:** `org.freedesktop.Notifications` por D-Bus (`godbus/dbus`, Go puro,
    sin CGO). Botones **Hecha** y **Posponer 15 min**, que llegan con
    `ActionInvoked`. El "No molestar" de KDE y GNOME se respeta solo.
  - **Windows:** notificación *toast*. Windows solo la atribuye a ProdPanel si el
    acceso directo del menú Inicio lleva un AppUserModelID: hay que añadirlo en
    `[Icons]` del instalador (`AppUserModelID: "ProdPanel"`). Los botones, en una
    segunda iteración.
  - **Textos:** el daemon lee los mismos `ui/locales/*.json` que la interfaz
    (incrustados en el binario), con las mismas reglas de plural.
- **Un solo temporizador** apunta al próximo aviso (fecha límite − antelación,
  fecha límite, resumen de la mañana, de la tarde) y se recalcula cuando cambian
  las tareas o la configuración. Espera como mucho un minuto: los temporizadores
  se detienen mientras el equipo duerme, y así ningún aviso llega más tarde que
  eso tras despertar.
- **Sin repetir:** lo ya avisado se guarda en `kv`. Al arrancar, lo que venció con
  el equipo apagado se avisa una sola vez, agrupado.
- **Agrupar:** si coinciden más de tres, un único aviso ("4 tareas vencen hoy").
- **GitHub:** se compara cada sincronización con la anterior: una CI que pasa a
  fallar en tus PR, una review nueva que te piden, un PR aceptado. La primera
  sincronización sin caché solo sirve de referencia. Un PR aceptado se detecta sin
  cambiar la consulta: deja de estar entre tus PR abiertos y sube el número de
  aceptados.
- Configuración y página **Avisos** en los ajustes:

```toml
[notifications]
enabled = true
# Minutos de antelación para las tareas con hora. 0 = solo al vencer.
task_lead_minutes = 15
# Resumen de la mañana (tareas de hoy) y de la tarde (trabajo sin subir). "" = no.
morning = "09:00"
evening = "18:30"
github_ci = true
github_reviews = true
github_merged = true
```

  `tasks_on` (escritorio, teléfono o ambos) llega con la fase 4, cuando exista
  el teléfono.

- Textos `notify.*` en los diez idiomas. Pruebas: el cálculo del próximo aviso, la
  deduplicación y las diferencias de GitHub, con reloj falso. El envío por D-Bus,
  con un servidor de notificaciones falso en un bus privado (nunca en el de la
  sesión real).

## Fase 1b · Iniciar sesión con el navegador (S) — hecha en el escritorio

Para escritorio y teléfono, con el *Device Flow* de OAuth de GitHub: la app
muestra un código, se abre `github.com/login/device`, lo escribes y autorizas.

- Sustituye a pegar un token clásico en `prodpanel login` y en el aviso del panel;
  el token clásico queda como alternativa.
- Ámbitos: `read:user`, y `repo` solo si se piden repos privados.
- El token se guarda donde hoy: llavero del sistema en el PC; **Android
  Keystore** en el teléfono.
- **Lo hace el autor una vez:** registrar una *OAuth App* en GitHub (Settings →
  Developer settings → OAuth Apps) con el Device Flow activado. Solo se usa su
  *client ID*, que es público y va en el código; no hay secreto que guardar.

## Fase 2 · El PC acepta al teléfono (M) — hecha

El detalle está en [PROTOCOLO_MOVIL.md](PROTOCOLO_MOVIL.md).

- **Cerrado por defecto.** Ajustes → Teléfono → **Vincular** abre el puerto
  (`[phone] port`, 7381) y muestra un **QR** con las direcciones (LAN, IP y nombre
  MagicDNS de Tailscale), el puerto, la huella del certificado del PC y un código
  de un solo uso que caduca a los 5 minutos. El puerto se vuelve a cerrar al
  desvincular el último teléfono.
- **TLS 1.3 mutuo con certificados fijados:** cada lado tiene su par Ed25519 y,
  desde la vinculación, solo acepta a su pareja. Sin autoridad ni contraseñas.
- El QR se genera en Go (`rsc.io/qr`) y llega en el estado como filas de `0` y
  `1`; `PhonePage.qml` lo dibuja con rectángulos.
- Lista de vinculados con la última conexión y **Desvincular**, que corta su
  conexión en el acto.
- **Protocolo propio** de líneas JSON sobre TLS (`pair`, `hello`, `push`,
  `changes`, `state`, `synced`, `ack`), en lugar de reutilizar el de `internal/ipc`:
  ese envía el estado completo del panel, y el teléfono necesita cambios
  incrementales con cursores.
- **El cliente del teléfono ya existe en Go** (`remote.Pair`, `remote.Connect`,
  `remote.Sync`) y está probado contra el servidor real; la fase 3 lo compila para
  Android en lugar de escribirlo de nuevo.
- **Cortafuegos (hecho):** al vincular, el daemon mira ufw, firewalld o el de
  Windows (`internal/firewall`); si bloquea el puerto, Ajustes → Teléfono ofrece
  **Permitir**, que lo abre para las redes locales y Tailscale tras pedir
  permiso (polkit o UAC). El teléfono, si nadie responde al vincular, lo
  explica (`no_answer`) en vez de decir «sin conexión».
- **Pendiente para más adelante:**
  - Copiar el token de GitHub del PC al vincular (era opcional): el teléfono
    inicia sesión por su cuenta (fase 1b), que es lo recomendado.

## Fase 3 · App de Android (L)

- **Reutilizado tal cual:** `Theme.qml` (los once temas y los colores de
  prioridad), `I18n.qml` y `ui/locales/`, `PText`, `TaskTime.qml` y los mosaicos.
- **Nuevo:** `MobileMain.qml`, una columna desplazable con los mosaicos en la
  disposición vertical (2 columnas de 168 dp caben en un móvil de 360 dp, a escala
  del ancho). El tema y el acento se comparten con el PC, o son propios del
  teléfono (claro/oscuro del sistema o uno elegido).
- **Adaptado a lo táctil** (no hay "señalar"):

| Escritorio | Teléfono |
|---|---|
| Detalle al señalar | Pendiente; tocar abre el enlace, como un clic |
| Círculo para completar | Igual, con la zona táctil a 44 dp |
| × al señalar una tarea hecha | × siempre visible en las hechas |
| Doble clic para editar | Tocar la tarea; el editor sale como hoja inferior |
| Rueda | Desplazamiento táctil |
| — | Tirar hacia abajo para sincronizar |

- **Núcleo en Go en el teléfono:** `store`, las reglas de las tareas (`CleanTask`,
  `sortTasks`), `github` (el teléfono consulta GitHub por sí mismo) y el cliente
  de sincronía, compilados con el NDK como biblioteca
  compartida (`-buildmode=c-shared`, que en el móvil sí necesita CGO). Expone el
  mismo protocolo de líneas, así que el `Backend` cambia el transporte y nada más.
  Una sola implementación de las reglas en todas las plataformas.
- **Funciona sola desde el primer arranque:** tareas y GitHub sin vincular nada.
  Los mosaicos de tiempo y de trabajo sin subir solo aparecen con un PC vinculado
  (el mismo `ready` del registro que ya usa el escritorio). Al vincular, puede
  tomar la caché de GitHub del PC para no empezar en blanco.
- Sin conexión, sus cambios se acumulan y se envían al volver a ver el PC.
- Muestra cuándo se sincronizó por última vez ("hace 12 min") en lugar de fingir
  que los datos son en vivo.

## Fase 3b · Widget de la pantalla de inicio (M)

Un recuadro en la pantalla de inicio, como el del reloj o el del tiempo: lo más
parecido en el teléfono a estar sobre el fondo de pantalla.

**Hecho** (`android/src/…/TasksWidget.java`), salvo completar desde el widget.

- **2×2:** las tareas pendientes, con el punto de su prioridad y su fecha (las
  vencidas en rojo) y un "● CI n" discreto si falla alguna. **Más ancho:** además,
  el anillo de tiempo de hoy, solo si se sincronizó hoy con el PC.
- **Sigue el tema de la app:** fondo, texto, acento, prioridades, esquinas,
  transparencia e idioma los decide el QML (`widget.style`) y los guarda el
  núcleo en `widget.json`; cambiar de tema en la app repinta el widget al
  momento.
- **Java con RemoteViews**, no Qt ni Jetpack Glance: Android dibuja el widget
  dentro del lanzador a partir de una plantilla, sin que la app esté en marcha.
  Cargar Qt cada vez sería lento y gastaría memoria, y Glance pediría Kotlin y
  Compose en la compilación de Qt, que solo trae Java.
- Lee `widget.json`, que el núcleo Go escribe en cada cambio (tareas,
  sincronía, GitHub) junto con los colores del tema. Android lo refresca además
  cada 30 minutos como mínimo.
- **Al tocarlo abre la app.** Pendiente: que el círculo complete la tarea
  (casillas nativas, Android 12 o posterior) con una tarea corta en segundo plano
  que cargue solo la biblioteca Go, sin Qt.
- Límites: sin animaciones (el tachado es instantáneo), fuentes del sistema y el
  anillo como imagen generada.

## Fase 4 · Avisos en Android (M)

- **Tareas:** avisos **locales**, programados con `AlarmManager` a partir de la
  copia del teléfono. Funcionan con el PC apagado y sin red. Se piden los permisos
  `POST_NOTIFICATIONS` y `USE_EXACT_ALARM` (corresponde a una app de
  recordatorios). Los botones Hecha y Posponer modifican la copia local, que se
  sincroniza después.
- Si una tarea se completa en el PC, la siguiente sincronización cancela su aviso
  en el teléfono. `tasks_on` evita avisar dos veces.
- **Resumen del día y GitHub:** el teléfono los calcula por sí mismo, con la misma
  lógica que el daemon. `WorkManager` consulta GitHub (y sincroniza con el PC, si
  lo hay) cada 15 minutos, el mínimo de Android, cuando hay red. Esto supone hasta
  15 minutos de retraso, sin servidor de push.
- `tasks_on` decide si los avisos de tareas suenan en el escritorio, en el
  teléfono o en ambos. Si más adelante hace falta inmediatez, se puede usar **ntfy**, que se
  aloja a mano y es libre, sin pasar por Firebase.
- Un código Java/Kotlin mínimo en el paquete Android de Qt para las alarmas, el
  canal de notificaciones y las acciones. El resto, en QML y Go.

## Fase 5 · Publicación (M) — hecha en el código

Rama `feat/android-release`. Los pasos que quedan son de una persona (clave
de subida, cuenta, prueba cerrada, formularios): `docs/PUBLICAR_ANDROID.md`.

- **Tamaño:** de 79 a 56 MB de APK (26,6 MB el `.aab`, menos lo que descarga
  cada teléfono). Qt buscaba los `import` en todo `ui/qml`, también en los
  ajustes del escritorio, y metía siete estilos de Quick Controls, los
  diálogos y más. `ui/CMakeLists.txt` limita la búsqueda al QML del módulo
  móvil; `scripts/android-check.py` falla si vuelven. Más de la mitad de lo
  que queda es Qt Core/Gui/Quick/Qml y el núcleo Go (12 MB).
- **`make android-release`:** el `.aab` firmado con la clave de subida (las
  variables `QT_ANDROID_KEYSTORE_*`); `ANDROID_VERSION=x.y.z` da el
  `versionCode` (1.2.3 → 10203).
- **Comprobaciones:** 16 KB de página en cada `.so`, sin Quick Controls, el
  paquete firmado. Corren tras `make android` y `make android-release`.
- **Permisos:** solo `INTERNET` y `ACCESS_NETWORK_STATE`, escritos en el
  manifiesto; Qt añadía `WRITE_EXTERNAL_STORAGE` por su cuenta.
- **Copias de seguridad:** las de Android guardan tareas y ajustes, nunca
  `github.token`, `remote/` ni `pc.json` (`android/res/xml/`).
- **Ajustes → Acerca de:** la versión y las licencias (`ui/mobile/NOTICE.txt`,
  de `make android-notice`), en párrafos: un solo texto tan largo se dibujaba
  con glifos rotos.
- **Privacidad:** `docs/PRIVACIDAD.md`, la política que pide Play.
- **CI:** `.github/workflows/android.yml` compila el APK en cada cambio que
  toca la app y, con una etiqueta `android-v*`, el `.aab` firmado con los
  secretos del repositorio. Comprueba que `NOTICE.txt` lista cada módulo Go
  que enlaza el núcleo. No se ha ejecutado todavía: se estrena con el primer
  push.
- **Pruebas:** la lectura de horas (`23,20`, `11pm`, 午後…) y las vistas de
  tareas, en `ui/tests/tst_tasktime.qml`, dentro de `make test`.
- Distribución: Google Play; después GitHub Releases (Obtainium) y F-Droid.

## iPhone, más adelante

El mismo QML y el mismo núcleo Go (como `c-archive`). Cambia lo nativo:
`UNUserNotificationCenter` para los avisos locales y `BGAppRefreshTask` para la
sincronía en segundo plano, que iOS ejecuta cuando quiere: los avisos de GitHub
serían menos fiables que en Android sin un servicio de push.

## Repositorio

**El mismo repositorio**, no uno aparte: la app comparte el QML, los idiomas (y su
prueba), el código Go y el protocolo. Así un cambio que toca daemon, escritorio y
móvil va en una sola rama y un solo PR, y las pruebas lo cubren todo a la vez.

```
internal/mobile/        funciones que exporta la biblioteca Go para Android
ui/qml/                 QML compartido: temas, mosaicos, editor
ui/qml/mobile/          MobileMain.qml y las adaptaciones táctiles
ui/locales/             los diez idiomas, para escritorio y móvil
android/                lo propio de Android: manifiesto, iconos, el widget
                        de inicio en Java (y luego alarmas y avisos)
.github/workflows/android.yml   solo si cambian android/, ui/ o internal/
```

- Etiquetas de versión separadas: `v0.2.0` para el escritorio, `android-v0.1.0`
  para la app, cada una a su ritmo.
- Separarlo solo tendría sentido si otra persona llevara el móvil o dejara de
  compartir código; dividir un repositorio después es fácil, juntar dos no.

## Orden de trabajo

Una rama de tema por fase, fusionadas en orden en la rama de bloque:

1. `feat/task-sync-model`: fase 0 (hecha).
2. `feat/notifications`: fase 1 (hecha). Es útil por sí sola, aunque no exista el móvil.
3. `feat/device-login`: fase 1b (hecha).
4. `feat/phone-pairing`: fase 2 (hecha).
5. `feat/android-app`: fase 3 (hecha), con `fix/task-time` y
   `feat/phone-github` encima.
6. `feat/android-widget`: fase 3b (hecha, salvo completar desde el widget).
7. `feat/android-notifications`: fase 4.
8. `feat/android-release`: fase 5 (hecha en el código), adelantada a la 4.

## Riesgos

| Riesgo | Mitigación |
|---|---|
| Abrir un puerto en el PC | Desactivado por defecto; TLS mutuo con certificados fijados; solo dispositivos vinculados |
| Fabricantes que matan las apps en segundo plano (Xiaomi, Huawei…) | Las alarmas exactas sobreviven mejor que `WorkManager`; una guía para quitar la optimización de batería |
| Sin Tailscale, fuera de casa no hay sincronía | La app funciona sola; solo se retrasa lo que viene del PC |
| Dos dispositivos consultando GitHub | Cada token tiene su propio límite (5000 consultas por hora); de sobra |
| Integrar Qt Android con una biblioteca Go | Prototipo de una tarde al empezar la fase 3, antes de comprometer el diseño |
| Tamaño de Qt en Android | Solo los módulos Quick y Network; sin Quick Controls en el panel |

## Cómo sabremos que funciona

- Recién instalada, sin PC, la app muestra tus tareas y tu GitHub y avisa.
- Una tarea creada en el teléfono en modo avión aparece en el PC al volver a casa,
  y al revés.
- Completarla en un lado cancela su aviso en el otro.
- Con el PC apagado, el aviso de una tarea suena en el teléfono a su hora.
- Una CI rota avisa en el escritorio en el siguiente ciclo de GitHub y en el
  teléfono en menos de 20 minutos.
- La app reposa sin consumo apreciable de batería en 24 h (estadísticas de Android).
