# Despliegue seguro

Esta guía prepara el despliegue; no afirma que exista una instancia pública.
Configurar la plataforma, dominios y credenciales requiere acceso autorizado.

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
| `PAGOS_DATABASE_URL` | Base aislada `gymcoach_pagos` del consumidor |
| `PAGOS_PUERTO` | Puerto HTTP del consumidor, normalmente `8081` |
| `EJECUTAR_MIGRACIONES` | `0` en procesos normales; migrar con una tarea administrativa separada |

Gemini/Groq solo requieren variables de IA si se selecciona ese proveedor.
Mantenga `CARGAR_DATOS_DEMO=0` en producción.

## API y PostgreSQL

1. Crear PostgreSQL y el rol administrativo usado exclusivamente por una tarea
   de migración.
2. Ejecutar `go run .` una vez con `MIGRACION_SOLO=1` y
   `EJECUTAR_MIGRACIONES=1`, usando credenciales administrativas; para el
   servicio continuo usar un rol de mínimo privilegio y
   `EJECUTAR_MIGRACIONES=0`.
3. Configurar el servicio para ejecutar el binario desde la raíz del
   repositorio y escuchar en `PORT`.
4. Configurar el proxy/plataforma para terminar TLS y redirigir HTTPS a la API.
   No publique PostgreSQL ni Redis directamente a Internet.

## Servicio de pagos

Desplegar `pagos/` como proceso separado, con una base independiente, rol
limitado y el mismo Redis privado que usa la API. Las migraciones de pagos se
ejecutan una sola vez con un rol administrativo; el proceso normal debe usar
`EJECUTAR_MIGRACIONES=0`. El endpoint `/salud` confirma disponibilidad del
proceso, no que la cola o la base estén listas.

El consumidor de este repositorio simula tarjetas de prueba; no procesa dinero
real. DeUna y efectivo crean órdenes con vencimientos, pero no tienen un
proveedor externo conectado ni una confirmación pública.

## CORS, WebSocket y proxy confiable

- `ORIGEN_FRONT` debe ser el origen HTTPS exacto del cliente publicado.
- CORS no debe usar `*`; validar también el handshake de `/ws`.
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
origen autorizado, WebSocket, límite de login, pagos de prueba y acceso a los
servicios privados. Guardar evidencia real sin tokens, contraseñas, números
completos de tarjeta ni datos personales. No inventar URLs, analítica ni
resultados de usuarios.
