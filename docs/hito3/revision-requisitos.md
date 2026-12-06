# Revisión de requisitos de Hito 3

Este inventario contrasta las guías de pagos, IA, MCP y despliegue, además del
cambio anunciado del cliente, con el estado del repositorio inspeccionado. Los
estados describen el código y la documentación presentes; tener un archivo no
significa que el flujo esté integrado o validado de extremo a extremo.

## Resumen

| Área | Estado | Evidencia actual | Trabajo pendiente |
|---|---|---|---|
| Cambio de pagos del cliente | Implementado parcialmente | Criterios 8/9 en API/dominio; pruebas nuevas; medios con vencimientos y cancelación condicional | Validar con PostgreSQL y ampliar la simulación de confirmación DeUna/efectivo |
| Servicio de pagos | Parcial, integrado en Compose | `pagos/` separado, Redis, base y rol independientes, migraciones y claves idempotentes | Validar el recorrido completo con Docker y garantizar reintentos ante fallos |
| IA | Implementado parcialmente | Interfaz Gemini/Groq, simulador, timeout, límite por usuario, OpenAPI y pruebas HTTP locales | Validar límite extremo a extremo y privacidad en el cliente |
| MCP | Implementado en código | `/mcp`, JSON-RPC y cuatro herramientas que usan servicios de aplicación y el actor autenticado | Completar validación de contrato y casos de autorización/error que faltan |
| Despliegue | Parcial, local | Variables por entorno, PostgreSQL, Compose, CORS restringido y guía HTTPS/proxy | Configurar y verificar un despliegue real; requiere acceso a proveedor y dominio |
| Cliente web | Ausente | No existe carpeta ni aplicación de cliente en la raíz | Definir e implementar la interfaz del hito; conectarla con API y WebSocket |
| Evidencia externa | Ausente | No hay resultados de P1–P5, publicación ni analítica verificable en `docs/hito3/` | Recopilar evidencia real con consentimiento y acceso a la plataforma |

## Hallazgos por guía

### Cambio del cliente y pagos

- La API acepta tarjeta, DeUna y efectivo; las órdenes incluyen método y
  vencimiento cuando aplica. La tarjeta completa solo se conserva en el mensaje
  de la cola; la respuesta devuelve como máximo los últimos cuatro dígitos.
- El consumidor en `pagos/` simula tarjetas aprobadas/rechazadas y protege la
  persistencia con una clave de idempotencia.
- DeUna vence en 24 horas y efectivo en 2 horas; la API marca los vencimientos.
  La cancelación solo aplica a órdenes pendientes del cliente dueño y los
  resultados asíncronos no reactivan órdenes terminales.
- `compose.yaml` declara el consumidor, su migración, base `gymcoach_pagos` y
  rol limitado. El flujo aún necesita validación con Docker/PostgreSQL.
- La guía del cambio limita el alcance de esta parte: implementar criterios 8 y
  9, agregar pruebas nuevas `TestCriterio8...` y `TestCriterio9...`, actualizar
  el contrato y no modificar `pagos/` ni pruebas existentes.

### Guía de IA

- `internal/ia/` contiene la interfaz de modelo, adaptadores Gemini/Groq y un
  proveedor simulado. La configuración valida proveedor y clave, define timeout
  y limita solicitudes por usuario.
- `POST /reservas/interpretar` valida texto y entrega errores controlados.
  `docs/ia.md` indica no enviar datos personales o sensibles al proveedor.
- El endpoint está documentado en OpenAPI. Pruebas nuevas usan servidores HTTP
  locales para verificar los formatos Gemini/Groq, respuestas indisponibles y
  timeout; no se pudo completar su ejecución en este entorno.

### Guía de MCP

- `internal/mcp/servidor.go` implementa JSON-RPC sobre `/mcp`, autenticación
  Bearer (y token en query para clientes compatibles), validación de origen y
  cuatro herramientas de clientes/rutinas.
- Las herramientas delegan en servicios de aplicación y derivan rol/propietario
  de la sesión autenticada. Hay pruebas de autenticación, listado y denegación
  de una herramienta a un cliente.
- `go test ./internal/mcp` pasa tras actualizar los repositorios falsos y las
  identidades de prueba para ajustarlos a las interfaces y tokens actuales.
- `docs/mcp.md` documenta el protocolo y las herramientas. Falta ampliar las
  pruebas de llamadas válidas, entradas inválidas y aislamiento entre
  propietarios; el contrato MCP no está incluido en OpenAPI.

### Guía de despliegue

- Configuración por entorno, PostgreSQL, CORS con un origen específico y
  plantillas sin credenciales reales están presentes.
- No hay configuración de TLS/HTTPS en el repositorio ni evidencia de un
  despliegue público. HTTPS requiere un dominio/proveedor y secretos que no se
  deben inventar ni versionar.
- La API limita por IP remota por defecto y acepta `X-Forwarded-For` solo
  cuando la conexión procede de una red configurada en `PROXIES_CONFIABLES`.
- `docs/despliegue.md` detalla la terminación TLS, variables, tareas de
  migración, CORS y comprobaciones. No se realizó un despliegue real.

## Trabajo propuesto

1. **Pagos:** verificar Compose, migraciones, permisos y flujo de punta a punta.
   DeUna/efectivo aún no tienen integración con pasarelas ni confirmación de
   pago; no se simula un cobro real.
2. **IA y MCP:** ampliar las pruebas de autorización y límite por usuario; validar
   en runtime las rutas documentadas.
3. **Despliegue:** configurar y comprobar el despliegue real, terminación TLS,
   CORS de producción y CIDR de proxy. No publicar ni guardar evidencia hasta
   disponer de acceso y dominio autorizados.
4. **Interfaz y evidencia:** crear la interfaz completa prevista en la guía y completar
   las pruebas con participantes, publicación y analítica únicamente con
   consentimiento y datos reales anonimizados.

## Límites de esta revisión

El árbol de Git ya tenía numerosos cambios staged y unstaged antes de esta
revisión. Se preservaron; no se crearon commits ni se publicaron cambios. La
validación realizada fue:

- Pasan `go test ./internal/gymcoach/aplicacion`,
  `go test ./internal/gymcoach/dominio` y `go test ./internal/mcp`.
- `docker compose --env-file .env.compose.example config` valida la sintaxis y
  la interpolación del Compose. No se levantaron contenedores.
- `git diff --check` no detectó errores de whitespace.
- No terminaron `go test ./...`, las pruebas focalizadas de configuración/IA ni
  `go test ./...` del módulo `pagos`: el compilador quedó ocupado durante varios
  minutos con `github.com/redis/go-redis/v9`. El acceso a `proxy.golang.org`
  también agotó el tiempo de espera, así que no se descargaron dependencias.

Las pruebas manuales que requieren PostgreSQL, Redis, Docker en ejecución,
proveedores externos, participantes o un servicio público no se consideran
hechas por inspección del código.
