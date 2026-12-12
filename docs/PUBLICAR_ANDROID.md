# Publicar la app de Android

Cómo pasar de `make android` a una versión en Google Play. Lo que hace el
código ya está; lo que queda en esta guía son pasos de una persona: claves,
cuenta y formularios.

## 1. La clave de subida (una vez)

Google firma la app que reciben los usuarios (*Play App Signing*); tú firmas
lo que subes con una **clave de subida**. Si se pierde, Google puede
cambiarla, pero tarda días: guárdala con su contraseña en un gestor de
contraseñas y fuera del repositorio.

```sh
keytool -genkeypair -keystore ~/claves/prodpanel-upload.jks -alias upload \
  -keyalg RSA -keysize 4096 -validity 10000
```

## 2. El paquete para Play

```sh
export QT_ANDROID_KEYSTORE_PATH=~/claves/prodpanel-upload.jks
export QT_ANDROID_KEYSTORE_ALIAS=upload
export QT_ANDROID_KEYSTORE_STORE_PASS=…   # o deja que lo pregunte
export QT_ANDROID_KEYSTORE_KEY_PASS=…
make android-release ANDROID_VERSION=0.1.0
```

Deja `build/mobile/android-build/build/outputs/bundle/release/android-build-release.aab`.
Antes de terminar, `scripts/android-check.py` comprueba que:

- cada biblioteca nativa carga en páginas de 16 KB, que Play exige;
- no han vuelto las bibliotecas de Qt Quick Controls, que el teléfono no usa;
- el paquete está firmado.

**Versiones.** Play rechaza un `versionCode` que ya subiste. Sale de la versión
`x.y.z` (1.2.3 → 10203), así que cada subida lleva una versión mayor. En el
repositorio, la etiqueta es `android-v0.1.0`; las del escritorio siguen siendo
`v…`.

**En GitHub Actions.** `.github/workflows/android.yml` compila un APK sin
firmar en cada cambio que toca la app. Con una etiqueta `android-v*` también
genera el `.aab` firmado, si el repositorio tiene estos secretos:

| Secreto | Valor |
|---|---|
| `ANDROID_UPLOAD_KEYSTORE` | `base64 -w0 prodpanel-upload.jks` |
| `ANDROID_UPLOAD_ALIAS` | `upload` |
| `ANDROID_UPLOAD_STORE_PASS` | la contraseña del almacén |
| `ANDROID_UPLOAD_KEY_PASS` | la de la clave (igual, salvo que la cambiaras) |

## 3. La cuenta de desarrollador

- Alta en <https://play.google.com/console> (pago único de 25 USD) y
  verificación de identidad.
- Una cuenta **personal** creada después del 13 de noviembre de 2023 no puede
  publicar en producción hasta hacer una **prueba cerrada con al menos 12
  personas durante 14 días seguidos**. Conviene empezar a reunirlas pronto:
  cada una se apunta con una cuenta de Google y debe tener la app instalada
  durante todo el periodo.

## 4. La ficha y los formularios

| Formulario | Qué poner |
|---|---|
| Política de privacidad | Una URL pública con `docs/PRIVACIDAD.md` (GitHub Pages, o el archivo en GitHub) |
| Acceso a la app | Funciona sin iniciar sesión; GitHub y el PC son opcionales |
| Anuncios | No contiene |
| Seguridad de los datos | Ver abajo |
| Clasificación de contenido (IARC) | Utilidad, sin contenido sensible |
| Público objetivo | Mayores de 18 (herramienta para programadores) |
| Ficha | Nombre, descripción corta y larga, icono de 512 px, imagen destacada de 1024×500, al menos 2 capturas de teléfono |

**Seguridad de los datos.** La app no envía nada al desarrollador ni a
terceros para sus propios fines: lo que va a GitHub lo pide el usuario al
conectar su cuenta, y lo que va al PC va a su propio equipo. Con las
definiciones de Play, la respuesta probable es «no recopila ni comparte
datos», con cifrado en tránsito (HTTPS y TLS). Revísala con el texto vigente
del formulario antes de enviarla; responder mal es motivo de rechazo.

**Licencias.** ProdPanel es MIT; Qt se usa bajo LGPLv3, enlazado
dinámicamente (cada módulo es su propia `.so` en el paquete), y la app
muestra todas las licencias en Ajustes → Acerca de. Con el código fuente
público, quien quiera puede recompilarla con otro Qt, que es lo que pide la
LGPL. Tras cambiar dependencias de Go o la versión de Qt: `make android-notice`.

## 5. Antes de la primera subida

- Probar en un **teléfono real** (el emulador traduce el código arm64): el
  inicio de sesión con GitHub completo, vincular con el PC, el widget,
  girar la pantalla y el modo oscuro.
- En el emulador, el texto muestra a veces una costura vertical cerca del
  centro de la pantalla. Comprobar si también pasa en el teléfono.
- **Android 17** (`targetSdk 37`, que Play exigirá previsiblemente desde agosto de 2027) pedirá el
  permiso `ACCESS_LOCAL_NETWORK` en tiempo de ejecución para hablar con el PC
  en la red local. Hoy la app apunta a 36 y no lo necesita.
