# Protocolo entre el PC y el teléfono

Cómo hablan el daemon del PC y la app del teléfono. Lo implementa
`internal/remote`: `server.go` es el lado del PC y `client.go` el del teléfono,
que la app de Android usará compilado como biblioteca (fase 3 de
[PLAN_MOVIL.md](PLAN_MOVIL.md)). Los tests (`remote_test.go`) son el ejemplo
de uso más completo.

## Resumen

```
 Teléfono                                   PC (daemon)
 ────────                                   ───────────
 escanea el QR ─── TLS 1.3, certificados ──► puerto 7381 (solo mientras haga falta)
   pair {secret, name}            ─────────►
                                  ◄───────── paired {name}
 más tarde, cada vez:
   hello {protocol, name, cursor} ─────────►
                                  ◄───────── welcome {protocol, name, hosts}
   look {look} (si cambió el aspecto) ─────►
                                  ◄───────── look_ok {look}                  (tras look)
   push {tasks} (si hay cambios)  ─────────►
                                  ◄───────── changes {tasks, cursor}   (si hay)
                                  ◄───────── state {state}
                                  ◄───────── synced {cursor}
                                  ◄───────── ack                       (tras push)
 si sigue conectado:                         changes / state cada vez que cambian
```

## Identidad y confianza

- Cada dispositivo genera una vez un par de claves **Ed25519** y un certificado
  autofirmado (`LoadIdentity`). En el PC viven en
  `~/.local/share/prodpanel/remote/{cert,key}.pem` (0600); en el teléfono, en el
  almacenamiento privado de la app. La clave nunca sale del dispositivo.
- La **huella** de un certificado es SHA-256 de su DER en base64url sin relleno
  (`Fingerprint`). Es lo único que se compara: no hay autoridad certificadora
  ni se mira la fecha de caducidad.
- TLS 1.3 obligatorio y **mutuo**. El teléfono solo acepta el certificado con la
  huella del QR; el PC acepta cualquier certificado en el saludo TLS, pero tras
  él solo atiende `pair` (con el código correcto) o a un dispositivo cuya huella
  esté en `devices.json`.

## El código QR

Una URI:

```
prodpanel://pair?v=1&h=192.168.1.20,100.101.102.103,desk.tail1234.ts.net&p=7381&fp=<huella>&s=<secreto>
```

| Campo | Qué es |
|---|---|
| `v` | Versión del formato del QR (`inviteVersion`, 1), no del protocolo. Si es mayor que la del teléfono: `update_phone` |
| `h` | Direcciones donde probar, en orden: LAN, IP de Tailscale, nombre MagicDNS |
| `p` | Puerto (`[phone] port`, 7381 por defecto) |
| `fp` | Huella del certificado del PC |
| `s` | Secreto de un solo uso: 16 bytes aleatorios en base64url |

El código caduca a los **5 minutos**, sirve para **un** teléfono y se anula tras
**5 intentos** con un secreto equivocado. Las direcciones salen de `remote.Hosts`,
que descarta las interfaces virtuales (Docker, libvirt, VirtualBox…) y pregunta
a `tailscale status` por el nombre MagicDNS si Tailscale está instalado.

El teléfono prueba las direcciones en orden, 3 s cada una, y las guarda
(`PC{Name, Hosts, Port, Fingerprint}`) para conectar después.

## Cuando el PC cambia de dirección

Una IP de la LAN cambia con el DHCP. El teléfono sigue al PC de tres formas:

1. **`welcome` trae `hosts`** (protocolo 2): las direcciones actuales del PC
   (`remote.Hosts`, recalculadas cada minuto como mucho). Tras cada ronda, el
   teléfono guarda primero la que respondió y luego esas (`MergeHosts`, 8 como
   mucho). Así aprende la nueva IP mientras aún llega por otra (Tailscale) o
   antes de que caduque la vieja.
2. **Escanear de nuevo el QR del mismo PC** (misma huella) solo actualiza
   nombre, puerto y direcciones: conserva los cursores y la última
   sincronización (`repaired` en `internal/mobile/core.go`). No se pierde nada.
3. **Búsqueda en la red local (mDNS / DNS-SD).** Mientras escucha, el PC se
   anuncia como `_prodpanel._tcp` con el TXT `v=1` y `fp=<16 primeros
   caracteres de la huella>` (`internal/mdns`: Avahi por D-Bus en Linux,
   `DnsServiceRegister` en Windows 10 1903+). Cuando una ronda falla con
   `offline` o `no_answer`, la app busca 10 s con `NsdManager` (como mucho cada
   2 minutos) y pasa al núcleo `found <fp> <host> <puerto>`. Si `fp` es el
   principio de la huella del PC vinculado, el núcleo pone esa dirección la
   primera y reintenta. El anuncio no es de confianza: la conexión sigue
   comprobando la huella completa del certificado.

## Mensajes

Una línea JSON por mensaje, en los dos sentidos, de 8 MiB como mucho
(`Message` en `proto.go`). `type` dice qué campos lleva:

| `type` | Sentido | Campos | Cuándo |
|---|---|---|---|
| `pair` | → PC | `secret`, `name` | Primera línea al vincular |
| `paired` | → teléfono | `name` (del PC) | Vinculado; puede seguir con `hello` o cerrar |
| `hello` | → PC | `protocol`, `name`, `cursor` | Primera línea de cada conexión (tras `paired`, la segunda) |
| `welcome` | → teléfono | `protocol`, `name`, `hosts` (2+) | Saludo aceptado |
| `look` | → PC | `look` (un cambio) | El usuario cambió el tema o el acento en el teléfono (3+) |
| `look_ok` | → teléfono | `look` (el aspecto del PC tras el cambio) | Respuesta a `look` |
| `push` | → PC | `tasks` (hasta 10 000) | Cambios del teléfono |
| `ack` | → teléfono | — | El PC guardó el último `push` |
| `changes` | → teléfono | `tasks`, `cursor` | Tareas del PC cambiadas después del cursor |
| `state` | → teléfono | `state` | Lo que solo sabe el PC (ver abajo) |
| `synced` | → teléfono | `cursor` | Ya se envió todo lo pendiente al conectar |
| `error` | → teléfono | `code`, `detail` | Y el PC suele cerrar |

Códigos de error: `unpaired` (el PC ya no conoce este teléfono: hay que volver a
vincular), `bad_secret` (código equivocado o caducado), `update_pc` /
`update_phone` (versiones distintas: el texto debe decir cuál actualizar),
`bad_message`.

### Tareas

Las tareas viajan como `store.Task`, con su `uid` común, `updated` (marca del
reloj lógico híbrido, `internal/hlc`) y `deleted` para las lápidas. Cada lado las
mezcla con `store.Merge`: gana el `updated` mayor y, si empatan, una regla fija
sobre el contenido, así que mezclar dos veces lo mismo no cambia nada. El PC
valida cada tarea con `CleanTask` antes de guardarla; si una no vale rechaza el
`push` entero (`error` sin cerrar la conexión) y no guarda ninguna.

### Cursores

El teléfono guarda dos por PC (`Cursors`):

- `received`: el `updated` mayor recibido del PC. Va en `hello`; el PC responde
  con lo cambiado después, del más antiguo al más nuevo, y `changes.cursor` es el
  nuevo valor. Solo se guarda después de mezclar ese lote.
- `sent`: el `updated` mayor enviado y confirmado con `ack`. El siguiente `push`
  lleva `Changes(sent)` del almacén local.

Lo recibido del PC conserva su `updated`, así que puede volver en el siguiente
`push`. No pasa nada: mezclarlo de nuevo no cambia el resultado. Si se pierde la
conexión a mitad, los cursores no avanzan y la siguiente ronda repite el trabajo.

### Estado del PC

`state` es un objeto JSON con lo que el teléfono no puede calcular solo; el PC
lo reenvía cuando cambia:

```json
{
  "focus": { "today": 10440, "goal": 14400, "week": [ … ], … },
  "commits_today": 6,
  "unpushed": [ { "name": "prod_panel", "commits": 2, "changes": 1, "url": "…" } ],
  "github": { … }
}
```

`focus` y `unpushed` tienen la forma del estado del panel
(`internal/app/snapshot.go`). `github` es la caché del PC sin avatares: le sirve
al teléfono para no empezar en blanco al vincular, aunque luego consulte GitHub
con su propio inicio de sesión. Puede ser `null`. `look` es el aspecto del
panel (ver abajo).

### El aspecto (tema y colores)

El tema y los colores se comparten en los dos sentidos: cambiarlos en el PC o en
el teléfono los cambia en el otro en la siguiente ronda. El teléfono puede
desactivarlo («Mismo tema y colores en el PC»); entonces usa su propio aspecto.

- **Del PC al teléfono:** `state.look` lleva `theme`, `accent`, `background`,
  `text`, `radius`, `border` y `updated`, el momento (ms) en que cambió
  cualquiera de ellos.
- **Del teléfono al PC** (protocolo 3): `look {"updated": ms, "set":
  {"panel.theme": "\"nord\"", …}}`, solo con las opciones cambiadas, como
  valores de la configuración. El teléfono cambia hoy `panel.theme` y
  `panel.accent`; el PC acepta las seis de arriba y valida cada valor (un id de
  tema, un color `#rrggbb`, un radio de 0 a 48) antes de tocar nada.
- **Gana el cambio más reciente, opción a opción.** El PC guarda cuándo cambió
  cada opción (`phone.look` en la base de datos, `internal/app/look.go`), sea
  desde sus ajustes, a mano en `config.toml` o desde un teléfono. Aplica una
  opción del teléfono solo si su `updated` es más nuevo, y guarda la marca
  antes de escribir el archivo, para que releerlo no cuente como un cambio en
  el PC. Responde con `look_ok` y su aspecto resultante, o con `error` si el
  cambio no vale (la ronda sigue).
- **El teléfono** guarda los cambios que el PC aún no confirmó
  (`look_pending` en `settings.json`) y los muestra ya, sobre el aspecto del PC.
  Su marca es `max(ahora, último updated visto del PC + 1)`: un cambio hecho
  después de ver el del PC gana aunque el reloj del PC vaya adelantado. Se
  envían en cada ronda hasta que llega `look_ok` o `error`.
- Un PC con protocolo 2 o anterior no recibe `look`: el teléfono muestra su
  cambio y lo guarda hasta que el PC se actualice.
- Antes de esto, el tema `"pc"` del teléfono significaba seguir al PC. Al
  actualizar, `"pc"` pasa a compartir el aspecto, y un tema elegido sigue
  siendo propio, sin compartir.

## Dos formas de usarlo

- **Ronda corta** (`Sync`): lo que hará el trabajo en segundo plano de Android.
  Conecta, envía su `push`, espera `synced` y `ack`, guarda los cursores y cierra.
- **Conexión viva** (`Connect` + `Next`): con la app abierta. Tras `synced`, el
  PC sigue enviando `changes` y `state` cuando cambian; el teléfono envía `push`
  cuando el usuario toca algo.

## En el PC

- **Solo escucha mientras hace falta:** con al menos un teléfono vinculado o una
  vinculación en curso. Sin teléfonos, el puerto está cerrado.
- Escucha en todas las interfaces (LAN y Tailscale). Ver
  [CONFIGURACION.md](CONFIGURACION.md#teléfono): los ajustes abren el puerto en el
  cortafuegos (`internal/firewall`) si el usuario lo permite.
- `~/.local/share/prodpanel/remote/devices.json` (0600) guarda los vinculados:
  `id` (los 12 primeros caracteres de la huella), `name`, `fingerprint`, `paired`
  y `last_seen`.
- Desvincular cierra en el acto las conexiones abiertas de ese teléfono.
- Las tareas llegan desde la goroutine de cada conexión al bucle del daemon por
  un canal (`pushRequest`), porque el bucle es el único dueño del estado.

## Cambiar el protocolo

Sube `remote.Protocol` cuando un lado necesite saber si el otro entiende algo
nuevo. Un campo nuevo y opcional no lo necesita: el JSON desconocido se ignora.

| Versión | Qué añade |
|---|---|
| 1 | La primera |
| 2 | `hosts` en `welcome` |
| 3 | `look` y `look_ok`: el teléfono envía sus cambios de tema y colores |

- El PC atiende cualquier `hello` desde `remote.MinProtocol` (1) hasta el suyo,
  y solo envía a cada teléfono lo que su versión entiende. Uno más nuevo recibe
  `update_pc`; uno más antiguo que `MinProtocol`, `update_phone`.
- Si un PC más antiguo responde `update_pc`, el teléfono repite el saludo con
  `MinProtocol`. Así se pueden actualizar en días distintos.
- El QR lleva su propia versión (`inviteVersion`): no cambia con el protocolo.
