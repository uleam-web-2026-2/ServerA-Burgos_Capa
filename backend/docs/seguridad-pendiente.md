# GymCoach: API, seguridad y estado

Actualizado: 6 de diciembre de 2026.

## Resumen

- GymCoach tiene una API propia en Go/Chi. No se descargó de Render ni de otro
  proveedor.
- Para el catálogo de ejercicios se consume la API externa de
  [wger](https://wger.de/en/software/api); el cliente del proyecto está en
  [`internal/gymcoach/wger/client.go`](../internal/gymcoach/wger/client.go).
- La API funciona localmente en `http://127.0.0.1:8080`. `/salud` respondió
  HTTP 200 tanto localmente como durante una prueba HTTPS temporal.
- Cloudflare Quick Tunnel se probó y luego se cerró. No hay una URL pública
  activa ni se desplegó la API en Render.
- Se mantiene una sola base PostgreSQL autorizada: `gymcoach`. El consumidor
  de pagos es otro proceso Go conectado a Redis, no otra API contratada ni otra
  base de datos.
- La base revisada contiene 2 usuarios, 2 clientes y 1 entrenador de prueba;
  no se encontraron resultados de entrenamiento, órdenes de pago ni eventos
  del embudo. No se copiaron ni mostraron nombres o correos.

## Qué API se usa y cómo funciona

1. **Frontend:** React, TypeScript y Vite envían solicitudes JSON a la URL
   configurada en `VITE_API_URL`. En local esa URL es
   `http://127.0.0.1:8080`.
2. **API GymCoach:** Go/Chi recibe las solicitudes, aplica CORS, autenticación,
   límites y validaciones, y delega la lógica en servicios de aplicación.
   Responde con `ok` y `datos` si la operación funciona, o `ok` y `error` si
   falla.
3. **Sesión y permisos:** `POST /registro` crea una cuenta de cliente;
   `POST /login` autentica y entrega un JWT. Las rutas privadas esperan
   `Authorization: Bearer <token>` y verifican si la sesión es de cliente o
   entrenador. El entrenador administra clientes y rutinas; el cliente accede
   solo a sus rutinas, resultados y órdenes de pago. El JWT del navegador
   actualmente se guarda en `sessionStorage`.
4. **Datos internos:** los repositorios consultan la base PostgreSQL `gymcoach`.
   API y consumidor de pagos comparten esa base con roles limitados distintos.
   Redis se usa para la cola de pagos y para consumir tickets WebSocket de un
   solo uso. No hay una base separada para pagos.
5. **API externa wger:** la interfaz no llama directamente a wger; consulta
   GymCoach. `GET /ejercicios/wger?q=...` busca ejercicios en wger y
   `POST /ejercicios/wger/{id}/importar` permite a un entrenador importar uno
   al catálogo local. Se conserva atribución/licencia, se evita duplicarlo y
   las búsquedas se cachean durante seis horas.
6. **Otros componentes:** GraphQL entrega reportes; IA admite el proveedor
   simulado o proveedores configurados; MCP ofrece herramientas JSON-RPC con
   Bearer; `/ws` entrega avisos en tiempo real. Los pagos son una simulación:
   no se procesa dinero real.

El contrato de rutas y respuestas está en
[`docs/openapi.yaml`](openapi.yaml). La implementación de rutas está en
[`internal/gymcoach/manejadores.go`](../internal/gymcoach/manejadores.go).

```text
Navegador -> Frontend React/Vite -> API propia Go/Chi
                                      |-> Servicios/repositorios -> PostgreSQL gymcoach
                                      |-> Redis: tickets WSS y cola de pagos
                                      |-> API externa wger: búsqueda/importación de ejercicios
Consumidor Go de pagos <------------ Redis -> PostgreSQL gymcoach
```

GORM y sqlc se usan en la persistencia. El consumidor `pagos/` procesa órdenes
simuladas y devuelve resultados por Redis; no crea ni mantiene una base propia.

## Acceso local y demostración temporal

- Compose publica la API solo en `127.0.0.1:8080`. Cloudflare Tunnel se conecta
  a esa dirección local y entrega una URL temporal HTTPS; no se debe cambiar
  `127.0.0.1` por la IP de la universidad.
- El túnel de prueba respondió HTTP 200 en `<URL>/salud` y luego se cerró. La
  URL no quedó activa. Cada nuevo inicio genera otra URL; no expira por un
  temporizador fijo de 15 minutos. La computadora, internet y los servicios
  locales deben permanecer activos durante la demo.
- En PowerShell se inicia con:

  ```powershell
  & "C:\Program Files (x86)\cloudflared\cloudflared.exe" tunnel --url http://127.0.0.1:8080
  ```

- El túnel dirige tráfico solo a la API; no publica PostgreSQL ni Redis. El
  contenedor `gymcoach-db` usa el puerto 5432 del equipo; el 5433 corresponde
  a `ceish_postgres`, que no utiliza GymCoach. PostgreSQL sigue publicado en
  todas las interfaces del equipo: no abras ese puerto en el router y
  restríngelo antes de una exposición más amplia.
- Usa solo cuentas y datos ficticios en la presentación. El enlace temporal
  es público para quien lo tenga y no ofrece garantía de disponibilidad.

## Estado de Render

[`render.yaml`](../../render.yaml) es solo una plantilla: define API, worker
de pagos y frontend estático, pero no se ha aplicado. No se crearon servicios,
bases PostgreSQL ni Redis en Render. La API y el worker están configurados con
planes de pago; no aplicar el Blueprint sin aprobar costos y resolver antes el
acceso seguro a PostgreSQL y Redis existentes. El servicio web gratuito de
Render puede suspenderse por inactividad y no hay worker gratuito, por lo que
no reemplaza el stack local actual.

## Ya implementado en el código

- WebSocket: `POST /ws/ticket` requiere sesión Bearer y emite un ticket
  aleatorio. Redis guarda su hash por 30 segundos y `GET /ws` lo consume una
  sola vez; se valida el origen. El frontend ya no pone el JWT en la URL.
- MCP: se acepta autenticación solo con `Authorization: Bearer`; `?token=`
  queda rechazado.
- Pagos: los mensajes nuevos de Redis llevan los últimos cuatro dígitos y el
  resultado simulado, no el número completo. La base guarda solo los últimos
  cuatro. El consumidor conserva compatibilidad temporal para procesar mensajes
  antiguos que sí pudieran contener el número completo.
- HTTP: se agregaron `nosniff`, protección contra framing, política de
  referer/permisos, plazos para peticiones HTTP normales y límites de cabeceras.
  `/ws` queda fuera de esos plazos para no cortar conexiones largas.
- La documentación de despliegue, pagos, MCP y OpenAPI fue actualizada.

## Pendientes antes de producción

1. **Reconstruir para la demostración:** la API se recreó para limitar su puerto
   local, pero se usó la imagen existente sin `--build`; por tanto, no se ha
   comprobado que el contenedor ejecute todo el código fuente actual. Antes de
   presentar, reconstruir API y pagos desde el código vigente y verificar
   `/salud`, registro e inicio de sesión. Mantener
   `EJECUTAR_MIGRACIONES=0`; no se necesita crear otra base.
2. **Validar Redis real:** probar emisión, vencimiento y rechazo de replay del
   ticket con el Redis del Compose. No borrar la cola de pagos para limpiarla;
   primero dejar que el consumidor compatible procese mensajes antiguos.
   Cuando se confirme que la cola antigua está vacía, retirar el campo de
   compatibilidad `NumeroTarjetaLegada`.
3. **Despliegue Render/WSS:** el Blueprint no se ha aplicado; no hay servicios
   Render ni dominio propio. Para producción, aprobar costos, resolver acceso
   seguro a los servicios existentes y configurar las URL HTTPS. El Quick
   Tunnel solo sirve para una demostración temporal; el handshake `wss://` aún
   debe probarse expresamente.
4. **Base de datos:** mantener la única base autorizada `gymcoach`. Render debe
   poder conectarse a esa instancia con TLS y sin exponer PostgreSQL a Internet.
   Si no es alcanzable de forma segura, detener el despliegue y pedir
   autorización antes de crear o migrar a otra base.
5. **Cabeceras de producción:** habilitar HSTS en la plataforma cuando exista
   HTTPS público y configurar CSP para el sitio estático cuando se conozcan los
   orígenes definitivos. El backend no activa HSTS en desarrollo.
6. **Sesión web:** el JWT continúa en `sessionStorage`, accesible a JavaScript.
   Evaluar cookies `HttpOnly`, `Secure` y `SameSite` junto con CORS y los
   dominios finales; no almacenar datos reales sensibles mientras exista riesgo
   de XSS.
7. **Límites de abuso:** login y registro tienen límite de 5 por IP/minuto;
   embudo, 30 por IP/minuto; tickets, 20 por usuario/minuto; pagos, 5 por
   usuario/minuto; IA limita por usuario. `httprate` mantiene contadores en
   memoria por instancia: si se escala a varias instancias, usar un contador
   compartido en Redis y revisar estas cuotas con datos de uso.
8. **Pagos reales:** el flujo actual es únicamente una simulación. No introducir
   tarjetas reales. Antes de cobrar dinero, integrar una pasarela que tokenice
   la tarjeta y no reciba ni almacene PAN en la API, Redis o logs.
9. **Readiness:** `/salud` indica que el proceso vive, no que PostgreSQL y Redis
   estén disponibles. Añadir/validar una comprobación de disponibilidad antes
   del despliegue y probar recuperación ante fallos.

## Validación conocida

Pasaron `go test ./...` desde `backend/` después de añadir los límites. En la
ejecución completa anterior también pasaron `go vet ./...`, `go build ./...`,
las pruebas de `backend/pagos`, `npm run build`, `npm run lint` y Redocly.
Repetir la validación completa antes de desplegar.

La arquitectura detallada, el flujo de solicitudes y las URLs de demostración
están descritos arriba y en [`docs/despliegue.md`](despliegue.md). El WSS de
producción y las cabeceras del hosting no pueden verificarse hasta que exista
un servicio público estable.
