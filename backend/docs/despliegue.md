# Despliegue seguro

Esta guía prepara el despliegue; no afirma que exista una instancia pública.
Configurar la plataforma, dominios y credenciales requiere acceso autorizado.

## Demostración temporal con Cloudflare Quick Tunnel

Se verificó el acceso HTTPS a la API local: `/salud` respondió HTTP 200 por un
Quick Tunnel. El túnel de prueba se cerró después de la verificación; no hay
URL pública activa. Para repetirlo en PowerShell:

```powershell
& "C:\Program Files (x86)\cloudflared\cloudflared.exe" tunnel --url http://127.0.0.1:8080
```

Con Compose activo, copia la URL `trycloudflare.com` que imprime el comando y
verifica `<URL>/salud`. Detén el túnel con `Ctrl+C`; al iniciarlo de nuevo se
genera otra URL. La computadora, API, PostgreSQL, Redis e Internet deben seguir
activos durante la demostración. Es solo para pruebas: el enlace es público
para quien lo tenga y no ofrece garantía de disponibilidad. Usa cuentas y
datos ficticios, nunca datos personales ni tarjetas reales.

El túnel apunta únicamente a la API local en `127.0.0.1:8080`; no publica
PostgreSQL. El contenedor PostgreSQL actual todavía publica `5432` en todas
las interfaces del equipo, así que no abras ese puerto en el router y
restríngelo antes de un despliegue o exposición más amplia.

## Blueprint Render preparado

La configuración está en [`render.yaml`](../../render.yaml). Solo define la API
Go, el consumidor de pagos y el frontend estático; **no** define ni crea una
base PostgreSQL o Redis. No se ha aplicado el Blueprint ni creado ningún
servicio.

La API y el consumidor usan el plan mínimo de pago de Render; revisar y aprobar
los costos antes de aplicar el archivo. El frontend estático no requiere un
plan de cómputo. El despliegue no puede funcionar hasta que Render tenga acceso
seguro a la base PostgreSQL `gymcoach` y al Redis existentes. No exponga los
puertos de Docker local a Internet ni coloque credenciales en este archivo.

Al crear los servicios, completar las variables marcadas `sync: false` desde
el panel de Render. `DATABASE_URL` y `PAGOS_DATABASE_URL` deben apuntar a la
misma base `gymcoach` con roles de mínimo privilegio distintos; usar TLS para
PostgreSQL y una conexión Redis segura. Tras obtener las URL públicas,
configurar `VITE_API_URL` con la URL HTTPS de la API y `ORIGEN_FRONT` con el
origen HTTPS exacto del frontend. La plantilla desactiva el despliegue
automático; no ejecutar el Blueprint hasta aprobar costos y conectividad.

## Variables de entorno

Configure secretos en el gestor de variables de la plataforma, nunca en Git:

| Variable | Uso |
|---|---|
| `DATABASE_URL` | PostgreSQL principal; producción debe exigir TLS (`sslmode=require`) |
| `CLAVE_FIRMA` | Secreto aleatorio de al menos 32 caracteres |
| `PORT` | Puerto asignado por la plataforma; la API lo usa si `PUERTO` no está definido |
| `ORIGEN_FRONT` | Origen HTTPS exacto del cliente, sin comodines |
| `PROXIES_CONFIABLES` | IP/CIDR de proxies controlados que pueden proporcionar `X-Forwarded-For` |
| `REDIS_URL` | Redis privado compartido por API y pagos |
| `PAGOS_DATABASE_URL` | Misma base PostgreSQL `gymcoach` usada por la API |
| `PAGOS_PUERTO` | Puerto HTTP del consumidor, normalmente `8081` |
| `EJECUTAR_MIGRACIONES` | `0` en procesos normales; migrar con una tarea administrativa separada |

Gemini/Groq solo requieren variables de IA si se selecciona ese proveedor.
Mantenga `CARGAR_DATOS_DEMO=0` en producción.

## API y PostgreSQL

1. Configurar la instancia PostgreSQL autorizada para el proyecto y el rol
   administrativo usado exclusivamente por una tarea de migración. No se
   requiere crear una base adicional. La instancia debe ser alcanzable desde la
   plataforma mediante una conexión privada/TLS; no exponga el contenedor local
   ni abra su puerto a Internet. Si la instancia actual no es alcanzable,
   detenga el despliegue y solicite autorización antes de elegir otra.
2. Ejecutar `go run .` una vez con `MIGRACION_SOLO=1` y
   `EJECUTAR_MIGRACIONES=1`, usando credenciales administrativas; para el
   servicio continuo usar un rol de mínimo privilegio y
   `EJECUTAR_MIGRACIONES=0`.
3. Configurar el servicio para ejecutar el binario desde la raíz del
   repositorio y escuchar en `PORT`.
4. Configurar el proxy/plataforma para terminar TLS y redirigir HTTPS a la API.
   No publique PostgreSQL ni Redis directamente a Internet.

## Servicio de pagos

Desplegar `pagos/` como proceso separado, con un rol de mínimo privilegio sobre
la misma base PostgreSQL `gymcoach` y el mismo Redis privado que usa la API. No
se requiere una base adicional: las transacciones de pagos usan la tabla
`pagos_transacciones`. Las migraciones se ejecutan una sola vez con un rol
administrativo; el proceso normal debe usar `EJECUTAR_MIGRACIONES=0`. El
endpoint `/salud` confirma disponibilidad del proceso, no que la cola o la base
estén listas.

El consumidor de este repositorio simula tarjetas de prueba; no procesa dinero
real. DeUna y efectivo crean órdenes con vencimientos, pero no tienen un
proveedor externo conectado ni una confirmación pública.

## CORS, WebSocket y proxy confiable

- `ORIGEN_FRONT` debe ser el origen HTTPS exacto del cliente publicado.
- CORS no debe usar `*`; el handshake de `/ws` valida el origen y requiere un
  ticket de un solo uso emitido por `POST /ws/ticket` con sesión Bearer. El
  ticket vence en 30 segundos y se consume desde Redis al conectar; el JWT no
  debe viajar en la URL.
- Render termina TLS y entrega el servicio por HTTPS; el frontend debe usar la
  URL HTTPS pública de la API para que el navegador convierta el WebSocket a
  WSS. No se ha configurado un dominio propio ni una instancia de Render.
- HSTS debe habilitarse en la plataforma cuando el servicio público HTTPS esté
  creado; no se fuerza en el servidor local de desarrollo.
- La interfaz aún no tiene una política CSP servida por cabeceras HTTP. Añádala
  al hosting estático cuando se conozca el origen definitivo del frontend y de
  la API.
- El token de sesión del navegador sigue en `sessionStorage`; no envíe datos
  reales sensibles mientras exista riesgo de XSS. Los clientes MCP deben usar
  Bearer, no query tokens.
- Si el servicio está detrás de un proxy, configurar `PROXIES_CONFIABLES` con
  las IP/CIDR publicados por ese proveedor. Sin esa lista, la API ignora
  `X-Forwarded-For` y limita por la dirección remota del socket.
- No incluir todos los rangos de Internet como proxies confiables. Una
  cabecera reenviada por un origen no confiable no puede cambiar la IP usada
  para el límite de login.

## Verificación y evidencias

Antes de publicar:

```powershell
go test ./...
go vet ./...
go build ./...
npx @redocly/cli@1.34.24 lint docs/openapi.yaml --format=stylish
```

Después del despliegue, verificar por HTTPS `/salud`, login, CORS desde el
origen autorizado, WebSocket, límites de login/registro/embudo/tickets/pagos,
pagos de prueba y acceso a los servicios privados. Guardar evidencia real sin
tokens, contraseñas, números completos de tarjeta ni datos personales. No
inventar URLs, analítica ni resultados de usuarios.
