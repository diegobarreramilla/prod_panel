# Plan: avisos y ProdPanel en el teléfono

Objetivo: que las tareas y los avisos te acompañen fuera del escritorio sin
romper la promesa del proyecto: **tus datos no pasan por ningún servidor ajeno y
no hay cuentas.** El teléfono es otro panel, con los mismos temas, textos y
mosaicos.

## Decisiones

| Pregunta | Decisión | Por qué |
|---|---|---|
| Plataforma | **Android primero**; iPhone después | Un APK basta; iOS pide un Mac y 99 USD al año |
| Sincronía | **Directa con el PC**, emparejada con un QR; fuera de casa, por **Tailscale** | Sin servidor que mantener ni datos en terceros |
| App | **Panel completo**: tareas para leer y editar; tiempo, cifras, contribuciones y pendientes en solo lectura | Lo mismo que ves en el escritorio |
| Avisos | Tareas por vencer, resumen del día y GitHub | La meta diaria y los descansos quedan como ideas |
| Tecnología móvil | **Qt 6 para Android** con el mismo QML y el **núcleo en Go** compilado como biblioteca | Se reutilizan los temas, los idiomas, los mosaicos y las reglas de las tareas |

Lo que esto implica: con el PC apagado o sin Tailscale, el teléfono sigue
funcionando con su copia y sus propios avisos, y se pone al día cuando vuelve a
ver el PC. Los datos de GitHub llegan desde el PC, así que se refrescan cuando
el PC está accesible.

## Arquitectura

```
                 PC                                         Teléfono (Android)
 ┌──────────────────────────────────┐            ┌─────────────────────────────────┐
 │ prodpanel daemon                 │            │ app Qt                          │
 │  tareas · sesiones · GitHub      │  TLS mutuo │  QML del panel (mismos temas)   │
 │  avisos (D-Bus / toast)          │◄──────────►│  núcleo Go: tareas, copia local │
 │  socket local ─► prodpanel-ui    │ Wi-Fi o    │  avisos locales (AlarmManager)  │
 │  puerto de sincronía (opcional)  │ Tailscale  │  sincronía cada 15 min          │
 └──────────────────────────────────┘            └─────────────────────────────────┘
```

La pieza clave: **el teléfono habla el mismo protocolo que `prodpanel-ui`**, una
línea JSON por mensaje (estado completo + órdenes `task …`), pero sobre TLS en
lugar de un socket local. El `Backend` del móvil es casi el del escritorio.

## Fase 0 · Tareas preparadas para sincronizar (S)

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

## Fase 1 · Avisos en el escritorio (M)

En el **daemon**, que siempre está en marcha (la UI puede no estarlo).

- `internal/notify`, con una implementación por plataforma:
  - **Linux:** `org.freedesktop.Notifications` por D-Bus (`godbus/dbus`, Go puro,
    sin CGO). Botones **Hecha** y **Posponer 15 min**, que llegan con
    `ActionInvoked`. El "No molestar" de KDE y GNOME se respeta solo.
  - **Windows:** notificación *toast* con el AppUserModelID que ya registra el
    instalador. Los botones, en una segunda iteración.
- **Programación sin sondeo:** un solo temporizador apunta al próximo aviso
  (fecha límite − antelación, fecha límite, resumen de la mañana, de la tarde) y
  se recalcula cuando cambian las tareas o la configuración.
- **Sin repetir:** lo ya avisado se guarda en `kv`. Al arrancar, lo que venció con
  el equipo apagado se avisa una sola vez, agrupado.
- **Agrupar:** si coinciden más de tres, un único aviso ("4 tareas vencen hoy").
- **GitHub:** se compara cada sincronización con la anterior: una CI que pasa a
  fallar en tus PR, una review nueva que te piden, un PR aceptado. La primera
  sincronización tras arrancar solo sirve de referencia. Para los aceptados hay
  que añadir la lista de PR fusionados recientes a la consulta GraphQL (hoy solo
  llega el número).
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
github_merged = false
# Dónde avisar de las tareas: desktop, phone o both.
tasks_on = "both"
```

- Textos `notify.*` en los diez idiomas. Pruebas: el cálculo del próximo aviso, la
  deduplicación y las diferencias de GitHub, con reloj falso. El envío por D-Bus,
  con un servidor de notificaciones falso en un bus privado (nunca en el de la
  sesión real).

## Fase 2 · El PC acepta al teléfono (M)

- **Desactivado por defecto.** Ajustes → Teléfono → "Vincular" lo activa y muestra
  un **QR** con: direcciones (IP de la LAN y nombre MagicDNS de Tailscale, si
  existe), puerto, huella del certificado del PC y un código de un solo uso
  (válido 5 minutos).
- **TLS mutuo con certificados fijados:** el PC y el teléfono generan cada uno su
  par de claves Ed25519. En la vinculación intercambian huellas y, desde entonces,
  solo aceptan esa pareja. Sin autoridad certificadora ni contraseñas.
- El QR se genera en Go y llega en el estado como una matriz de módulos; QML la
  dibuja con rectángulos (vale con el renderizador por software).
- Lista de dispositivos vinculados, con "Desvincular", y la fecha de su última conexión.
- Protocolo: el de `internal/ipc` sobre TLS, más dos órdenes:
  - `sync <cursor> <cambios>`: el teléfono envía lo que cambió sin conexión y
    recibe lo que cambió en el PC desde su cursor.
  - `ack <cursor>`.
- Escucha en la LAN y en la interfaz de Tailscale. Hay que documentar cómo abrir
  el puerto en firewalld/ufw y en el cortafuegos de Windows.

## Fase 3 · App de Android (L)

- **Reutilizado tal cual:** `Theme.qml` (los once temas y los colores de
  prioridad), `I18n.qml` y `ui/locales/`, `PText`, `TaskTime.qml` y los mosaicos.
- **Nuevo:** `MobileMain.qml`, una columna desplazable con los mosaicos en la
  disposición vertical (2 columnas de 168 dp caben en un móvil de 360 dp, a escala
  del ancho). El tema sigue al del PC o al modo claro/oscuro del teléfono.
- **Adaptado a lo táctil** (no hay "señalar"):

| Escritorio | Teléfono |
|---|---|
| Detalle al señalar | Detalle al tocar el mosaico |
| Círculo para completar | Igual, con la zona táctil a 44 dp |
| × al señalar una tarea hecha | Deslizar a la izquierda |
| Doble clic para editar | Tocar la tarea; el editor sale como hoja inferior |
| Rueda | Desplazamiento táctil |
| — | Tirar hacia abajo para sincronizar |

- **Núcleo en Go en el teléfono:** `store`, las reglas de las tareas (`CleanTask`,
  `sortTasks`) y el cliente de sincronía, compilados con el NDK como biblioteca
  compartida (`-buildmode=c-shared`, que en el móvil sí necesita CGO). Expone el
  mismo protocolo de líneas, así que el `Backend` cambia el transporte y nada más.
  Una sola implementación de las reglas en todas las plataformas.
- Funciona sin conexión: sus cambios se acumulan y se envían al volver a ver el PC.
- Muestra cuándo se sincronizó por última vez ("hace 12 min") en lugar de fingir
  que los datos son en vivo.

## Fase 4 · Avisos en Android (M)

- **Tareas:** avisos **locales**, programados con `AlarmManager` a partir de la
  copia del teléfono. Funcionan con el PC apagado y sin red. Se piden los permisos
  `POST_NOTIFICATIONS` y `USE_EXACT_ALARM` (corresponde a una app de
  recordatorios). Los botones Hecha y Posponer modifican la copia local, que se
  sincroniza después.
- Si una tarea se completa en el PC, la siguiente sincronización cancela su aviso
  en el teléfono. `tasks_on` evita avisar dos veces.
- **Resumen del día y GitHub:** `WorkManager` sincroniza cada 15 minutos (el
  mínimo de Android) cuando hay red. El PC le entrega los eventos pendientes y el
  teléfono los muestra. Esto supone hasta 15 minutos de retraso, sin servidor de
  push. Si más adelante hace falta inmediatez, se puede usar **ntfy**, que se
  aloja a mano y es libre, sin pasar por Firebase.
- Un código Java/Kotlin mínimo en el paquete Android de Qt para las alarmas, el
  canal de notificaciones y las acciones. El resto, en QML y Go.

## Fase 5 · Publicación (M)

- `.github/workflows/android.yml`: compila Qt para Android y la biblioteca Go
  (arm64-v8a y x86_64), firma y adjunta el APK a cada versión.
- Distribución: GitHub Releases (instalable con Obtainium); F-Droid después.
- Objetivo de tamaño: menos de 35 MB de APK, sin servicio en segundo plano
  permanente: solo alarmas y `WorkManager`.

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
android/                proyecto Gradle: Kotlin (alarmas, avisos, widget de
                        inicio), manifiesto e iconos
.github/workflows/android.yml   solo si cambian android/, ui/ o internal/
```

- Etiquetas de versión separadas: `v0.2.0` para el escritorio, `android-v0.1.0`
  para la app, cada una a su ritmo.
- Separarlo solo tendría sentido si otra persona llevara el móvil o dejara de
  compartir código; dividir un repositorio después es fácil, juntar dos no.

## Orden de trabajo

Una rama por fase, apiladas y fusionadas en orden:

1. `feat/task-sync-model`: fase 0.
2. `feat/notifications`: fase 1. Es útil por sí sola, aunque no exista el móvil.
3. `feat/phone-pairing`: fase 2.
4. `feat/android-app`: fase 3.
5. `feat/android-notifications`: fase 4.
6. `ci/android`: fase 5.

## Riesgos

| Riesgo | Mitigación |
|---|---|
| Abrir un puerto en el PC | Desactivado por defecto; TLS mutuo con certificados fijados; solo dispositivos vinculados |
| Fabricantes que matan las apps en segundo plano (Xiaomi, Huawei…) | Las alarmas exactas sobreviven mejor que `WorkManager`; una guía para quitar la optimización de batería |
| Sin Tailscale, fuera de casa no hay sincronía | El teléfono sigue con su copia y sus avisos; se dice claro en la vinculación |
| Integrar Qt Android con una biblioteca Go | Prototipo de una tarde al empezar la fase 3, antes de comprometer el diseño |
| Tamaño de Qt en Android | Solo los módulos Quick y Network; sin Quick Controls en el panel |

## Cómo sabremos que funciona

- Una tarea creada en el teléfono en modo avión aparece en el PC al volver a casa,
  y al revés.
- Completarla en un lado cancela su aviso en el otro.
- Con el PC apagado, el aviso de una tarea suena en el teléfono a su hora.
- Una CI rota avisa en el escritorio en el siguiente ciclo de GitHub y en el
  teléfono en menos de 20 minutos.
- La app reposa sin consumo apreciable de batería en 24 h (estadísticas de Android).
