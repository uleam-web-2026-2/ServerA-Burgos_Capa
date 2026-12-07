# Revisión de requisitos de Hito 3

Estado del repositorio verificado el 6 de diciembre de 2026. Este es el resumen
vigente; `hito3_hoja.md` y `hito3_seguimiento.md` conservan planes y estados
anteriores, y no deben usarse como inventario actual.

Este inventario contrasta las guías de pagos, IA, MCP y despliegue, además del
cambio anunciado del cliente, con el estado del repositorio inspeccionado. Los
estados describen el código y la documentación presentes; tener un archivo no
significa que el flujo esté integrado o validado de extremo a extremo.

## Resumen

| Área | Estado | Evidencia actual | Trabajo pendiente |
|---|---|---|---|
| Catálogo de ejercicios | Integrado en backend y frontend | Búsqueda e importación local desde wger; caché de seis horas, atribución/licencia y controles desde la interfaz | Verificarlo con API y base de datos en ejecución |
| Cambio de pagos del cliente | Implementado parcialmente | Criterios 8/9 en API/dominio; pruebas nuevas; medios con vencimientos y cancelación condicional | Validar con PostgreSQL y ampliar la simulación de confirmación DeUna/efectivo |
| Servicio de pagos | Integrado en Compose, simulación | `pagos/` separado, Redis, tabla `pagos_transacciones` en la base existente `gymcoach`, rol limitado e idempotencia | Validar el recorrido completo con Docker y garantizar reintentos ante fallos |
| Registro, embudo y GraphQL | Cableado en la API principal | `main.go` construye `ServicioRegistro` y `ServicioReportes`; las tablas están en migraciones y GraphQL tiene pruebas de manejador | Validar registro, embudo y reportes contra PostgreSQL con datos reales |
| IA | Implementada y probada por HTTP | Adaptadores Gemini/Groq, simulador, timeout, límite por usuario, pruebas de autenticación/cuota aislada y estados en la interfaz | Probar proveedores reales con claves propias |
| MCP | Implementado y probado por HTTP | `/mcp`, JSON-RPC, cuatro herramientas, autenticación/origen, validación de argumentos y aislamiento de clientes por entrenador | Validar contra PostgreSQL y ampliar pruebas de llamadas de escritura y aislamiento de rutinas |
| Hardening HTTP/WSS | Implementado en código, sin despliegue | Tickets WebSocket de un solo uso, rechazo de JWT en query para MCP, cabeceras seguras y límites HTTP | Verificar WSS/HSTS y aplicar CSP al crear los servicios públicos |
| Despliegue | Parcial, local | Variables por entorno, PostgreSQL, Compose, CORS restringido y guía HTTPS/proxy | Configurar y verificar un despliegue real; requiere acceso a proveedor y dominio |
| Cliente web | Implementado, validación local | React + TypeScript + Vite; vistas por rol, registro/login, clientes, rutinas, ejercicios, progreso, pagos simulados, IA y WebSocket | Probar recorridos con API/servicios reales y configurar URL canónica al desplegar |
| Evidencia externa | Ausente | No hay resultados de P1–P5, publicación ni analítica verificable en `docs/hito3/` | Recopilar evidencia real con consentimiento y acceso a la plataforma |

## Hallazgos por guía

### Cambio del cliente y pagos

- La API acepta tarjeta, DeUna y efectivo; las órdenes incluyen método y
  vencimiento cuando aplica. La solicitud HTTP contiene temporalmente la
  tarjeta, pero la orden y el mensaje de Redis conservan solo los últimos
  cuatro dígitos; Redis también recibe el resultado de simulación, no el PAN.
- El consumidor en `pagos/` simula tarjetas aprobadas/rechazadas y protege la
  persistencia con una clave de idempotencia.
- DeUna vence en 24 horas y efectivo en 2 horas; la API marca los vencimientos.
  La cancelación solo aplica a órdenes pendientes del cliente dueño y los
  resultados asíncronos no reactivan órdenes terminales.
- `compose.yaml` declara el consumidor y Redis; API y pagos reutilizan la base
  existente `gymcoach`, con un rol limitado para `pagos_transacciones`. No se
  crea una base adicional. El flujo necesita validación de extremo a extremo.
- La guía del cambio limita el alcance de esta parte: implementar criterios 8 y
  9, agregar pruebas nuevas `TestCriterio8...` y `TestCriterio9...`, actualizar
  el contrato y no modificar `pagos/` ni pruebas existentes.

### Catálogo de ejercicios con wger

- El backend busca en el catálogo público de wger y permite importar resultados
  al catálogo local; la importación repetida no crea duplicados.
- Se prioriza la traducción española y se conservan los datos de autoría y
  licencia. El catálogo queda en caché por seis horas.
- Las pruebas cubren el mapeo, la selección de idioma, la caché y errores de
  upstream, usando un servidor HTTP local simulado.
- Aún no se ha probado el recorrido en ejecución con PostgreSQL ni desde una
  interfaz frontend. Las imágenes no se importan porque su licencia requiere
  una comprobación separada.

### Guía de IA

- `internal/ia/` contiene la interfaz de modelo, adaptadores Gemini/Groq y un
  proveedor simulado. La configuración valida proveedor y clave, define timeout
  y limita solicitudes por usuario.
- `POST /reservas/interpretar` valida texto y entrega errores controlados.
  `docs/ia.md` indica no enviar datos personales o sensibles al proveedor.
- El endpoint está documentado en OpenAPI. Pruebas nuevas usan servidores HTTP
  locales para verificar los formatos Gemini/Groq, respuestas indisponibles y
  timeout; pruebas de ruta verifican autenticación y cuota por usuario. La suite
  automatizada actual pasa. No se validaron llamadas con credenciales reales de
  Gemini o Groq. La interfaz incluye estados de espera y error para la consulta.

### Guía de MCP

- `internal/mcp/servidor.go` implementa JSON-RPC sobre `/mcp`, autenticación
  solo mediante Bearer, validación de origen y cuatro herramientas de
  clientes/rutinas. Los JWT en query se rechazan.
- Las herramientas delegan en servicios de aplicación y derivan rol/propietario
  de la sesión autenticada. Hay pruebas de autenticación, listado y denegación
  de una herramienta a un cliente, origen no permitido, argumentos inválidos y
  listado aislado por entrenador.
- Las pruebas del paquete MCP y la suite completa pasan.
- `docs/mcp.md` documenta el protocolo y las herramientas. Falta ampliar las
  pruebas de operaciones de escritura y aislamiento de rutinas. El contrato MCP
  no está incluido en OpenAPI.

### Cliente web

- `frontend/` usa React, TypeScript y Vite; los comandos de desarrollo y
  validación están documentados en su README.
- La interfaz separa entrenadores y clientes según el rol del token, mantiene
  el token en `sessionStorage` y consume REST, GraphQL y WebSocket. Para
  WebSocket solicita un ticket autenticado de un solo uso; ya no envía el JWT
  en la URL.
- Se añadió `GET /mis/rutinas` para que un cliente autenticado consulte solo
  rutinas asociadas a su perfil; el servicio y el repositorio validan el rol y
  filtran por el ID derivado del token.
- El frontend compila y pasa lint. No se conectó a PostgreSQL/Redis real; el
  navegador local confirmó la vista pública, pero el registro/login completo
  depende de que la API esté en ejecución.

### Guía de despliegue

- Configuración por entorno, PostgreSQL, CORS con un origen específico y
  plantillas sin credenciales reales están presentes.
- `/ws/ticket` requiere sesión Bearer; Redis conserva el hash del ticket por 30
  segundos y `GET /ws` lo consume una sola vez. El JWT no viaja en la URL.
- El middleware agrega cabeceras HTTP seguras y aplica plazos a peticiones
  normales sin cortar conexiones WebSocket. MCP solo acepta Bearer en cabecera.
- Límites actuales: login/registro 5 por IP/minuto, embudo 30 por IP/minuto,
  tickets 20 por usuario/minuto y órdenes de pago 5 por usuario/minuto; los
  contadores `httprate` son locales a cada instancia.
- La sesión web permanece en `sessionStorage`; HSTS y CSP del frontend aún
  requieren configuración en la plataforma cuando se conozcan los dominios.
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
2. **IA y MCP:** las pruebas HTTP de autenticación, límite por usuario,
   validación de argumentos y aislamiento de clientes pasan; validar IA con
   credenciales reales y MCP contra PostgreSQL cuando estén disponibles.
3. **Despliegue:** configurar y comprobar el despliegue real, terminación TLS,
   CORS de producción y CIDR de proxy. No publicar ni guardar evidencia hasta
   disponer de acceso y dominio autorizados.
4. **Interfaz y evidencia:** probar todos los flujos con la API disponible;
   configurar URL canónica y despliegue; completar pruebas con participantes,
   publicación y analítica únicamente con consentimiento y datos anonimizados.

## Límites de esta revisión

El árbol de Git ya tenía numerosos cambios staged y unstaged antes de esta
revisión. Se preservaron; no se crearon commits ni se publicaron cambios. La
validación realizada el 6 de diciembre de 2026 fue:

- Pasaron `go test ./...`, `go vet ./...` y `go build ./...` desde `backend/`.
- Pasaron `npm run build` y `npm run lint` desde `frontend/`.
- Se abrió el frontend local en el navegador; la vista pública se mostró y
  comunicó explícitamente que la API no estaba disponible.
- Redocly validó `docs/openapi.yaml` y regeneró `docs/api.html`.
- `git diff --check` no detectó errores de whitespace.
- No se levantaron PostgreSQL, Redis ni los contenedores de Compose en esta
  revisión; tampoco se probaron credenciales externas, frontend, participantes
  ni un despliegue público.

El registro, embudo, reportes y cliente web están cableados en código; los
recorridos completos con PostgreSQL, Redis, proveedor IA y consumidor de pagos
siguen pendientes de validación en ejecución.
