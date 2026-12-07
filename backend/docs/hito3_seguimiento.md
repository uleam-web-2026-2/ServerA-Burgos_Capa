# Hito 3 · plan de trabajo y seguimiento

> Registro de ejecución iniciado el 5 de diciembre de 2026. Sus estados y
> pendientes reflejan ese corte histórico; consultar
> [la revisión vigente](hito3/revision-requisitos.md) antes de usarlo como lista
> actual de trabajo.

Este documento divide los requisitos de las guías de Pagos, IA, MCP y
despliegue en fases verificables. Se actualizará al terminar cada fase;
ninguna tarea se marcará como completada sin código o evidencia comprobable.

## Resumen ejecutivo

### Implementado y verificable en código

- [x] WebSocket autenticado con entrega selectiva por ID de usuario.
- [x] Asociación explícita por ID entre cuentas y perfiles demo.
- [x] Filtros de propietario en clientes y rutinas dentro de los servicios.
- [x] Pagos con clave idempotente, transacción de pago y cola
  `cobro_pedido`, consumidor separado y publicación de `cobro_resuelto`.
- [x] Interfaz `Modelo` con adaptadores Gemini, Groq y proveedor simulado.
- [x] Endpoint `POST /reservas/interpretar`, timeout y límite por usuario.
- [x] Servidor MCP JSON-RPC en `/mcp` con cuatro herramientas:
  `listar_clientes`, `crear_cliente`, `listar_rutinas` y `crear_rutina`.
- [x] Interfaz local mínima para pagos e interpretación con IA.
- [x] Actualizaciones de README, esquema SQL, Docker Compose, OpenAPI y
  decisiones técnicas.

### Verificado automáticamente

- [x] Suite completa: `go test -p 1 ./... -count=1 -timeout 120s` pasa.
- [x] Build completo: `go build ./...` pasa.
- [x] Pruebas dirigidas de propiedad, pagos, IA y MCP pasan.
- [x] `git diff --check` pasa.

### Pendiente de verificación real

- [ ] Ejecutar migraciones y consumidores contra PostgreSQL real.
- [ ] Validar pagos con el consumidor activo y una pasarela simulada o real.
- [ ] Validar Gemini y Groq con credenciales propias sin publicar las claves.
- [ ] Probar manualmente todas las herramientas MCP con un cliente JSON-RPC.
- [ ] Ejecutar el lint de OpenAPI con Redocly.
- [ ] Ejecutar y guardar las evidencias HTTP y WebSocket de Taller 13.
- [ ] Completar despliegue en Render y Neon y guardar solo evidencias públicas
  sin tokens ni secretos.

El commit actual de estos avances es `6862b1e`
(`feat: integra pagos IA MCP y propietario`). Las fases siguientes no deben
presentarse como terminadas hasta repetir estas pruebas en PostgreSQL y contra
los servicios externos.

## Estado inicial

- Rama revisada: `taller13`; el árbol de trabajo estaba limpio al iniciar la revisión.
- La API existente está hecha en Go y usa PostgreSQL, sesiones Bearer,
  servicios de aplicación y un contrato OpenAPI en `docs/openapi.yaml`.
- No se encontraron implementaciones de la cola de pagos, los proveedores de
  IA ni el endpoint MCP.
- La configuración actual no contiene `PORT`, origen CORS de producción ni
  manejo de `CF-Connecting-IP`. El despliegue Render/Neon no está documentado.
- Taller 13 ya define el puerto de avisos de rutinas. El adaptador WebSocket
  quedó implementado en esta fase y sus pruebas automatizadas pasan; faltan las
  evidencias manuales de navegador y peticiones HTTP.
- `go test ./...` pasa en esta línea base.
- No se copiaron ni se registraron valores de `.env`.

## Fases

### Fase 0 · Inspección y planificación — completada

- [x] Revisar instrucciones, estado de Git, documentación y estructura del proyecto.
- [x] Contrastar las guías con las implementaciones existentes.
- [x] Registrar fases, dependencias y estado inicial en este archivo.
- [x] Ejecutar la suite base `go test ./...`.

### Fase 1 · Preparar la API y cerrar pendientes previos — en curso

- [x] Implementar `/ws` con validación de token y origen, entrega selectiva,
  varias conexiones por usuario y limpieza al desconectarse.
- [x] Evitar que el timeout HTTP cierre conexiones WebSocket y redactar el token
  de la query string en los logs.
- [x] Probar autenticación, origen, entrega selectiva, concurrencia y
  permanencia de la conexión; `go test ./...` y `go build ./...` pasan.
- [ ] Guardar las evidencias reales de `curl` y navegador indicadas en
  `docs/taller13/README.md`.
- [x] Vincular por ID las cuentas demo con los perfiles de entrenador/cliente y
  limitar operaciones de clientes y rutinas al propietario autenticado.
- [x] Probar el filtrado SQL por ID autenticado, los errores HTTP y la
  regresión; `go test -p 1 ./... -count=1 -timeout 120s -v` pasa.
- [ ] Verificar la migración en una instancia PostgreSQL y guardar evidencias
  manuales de `curl` y navegador.
- [ ] Definir/verificar los contratos de los casos de uso que necesitarán
  pagos, IA y MCP antes de añadir adaptadores.
- [x] Actualizar el contrato OpenAPI con autorización por propietario.
- [ ] Ejecutar su lint con Redocly; el CLI no está instalado y la resolución
  transitoria del paquete con `npx` no terminó.

**Criterio de salida:** pruebas de autorización por propietario y rol,
regresión de la API aprobada y, si se completa el trabajo previo, pruebas del
WebSocket con entrega selectiva; quedan además las evidencias manuales
pendientes. Esta fase es requisito para exponer operaciones de negocio mediante
IA o MCP con permisos coherentes.

### Fase 2 · Pagos desacoplados — en curso

- [x] Registrar la solicitud y el mensaje `cobro_pedido` en
  `cola.mensajes` dentro de una misma transacción.
- [x] Implementar el consumidor de pagos separado de la API HTTP y publicar
  `cobro_resuelto`.
- [x] Proteger la clave idempotente con una restricción `PRIMARY KEY` o
  `UNIQUE` en la base de datos.
- [x] Añadir una prueba `TestMismoPagoDosVecesSeCobraUnaVez`.
- [ ] Ejecutar pruebas completas con PostgreSQL y validar reintentos/fallos.
- [ ] Completar evidencia manual y decisión final de integración con pasarela.
- [x] Actualizar el contrato OpenAPI y crear la interfaz local mínima.

**Criterio de salida:** una repetición del mismo pago no produce un segundo
cobro; el registro de la solicitud y su mensaje no quedan parcialmente
confirmados.

### Fase 3 · Interpretación con IA — en curso

- [x] Definir la interfaz de negocio `Modelo` y sus adaptadores Gemini y Groq.
- [x] Seleccionar el adaptador con `PROVEEDOR_IA`, validando configuración al
  iniciar y sin incluir claves en el código ni en archivos versionados.
- [x] Implementar `POST /reservas/interpretar` con proveedor simulado local.
- [x] Añadir timeout, respuesta 503 ante indisponibilidad y límite por usuario
  con respuesta 429.
- [ ] Probar selección real de proveedores, errores y límites; documentar
  privacidad y completar evidencias de la guía.
- [x] Actualizar el contrato OpenAPI y preparar una interfaz local mínima.

**Criterio de salida:** la lógica de negocio no depende de un proveedor
concreto; los errores y límites tienen respuestas verificadas.

### Fase 4 · Servidor MCP — en curso

- [x] Implementar el endpoint `/mcp` y cuatro herramientas de negocio:
  listar/crear clientes y listar/crear rutinas.
- [x] Delegar en `ServicioClientes` y `ServicioRutinas`, reutilizando los
  permisos y filtros por propietario de la API.
- [x] Añadir autenticación Bearer y el mecanismo `?token=`, evitando registrar
  el token mediante la redacción existente del logger.
- [ ] Ejecutar pruebas completas de herramientas, errores y notificaciones
  WebSocket.
- [x] Documentar nombres, esquemas y seguridad; mantener OpenAPI para HTTP
  separado de JSON-RPC si corresponde.

**Criterio de salida:** las cuatro herramientas pasan pruebas de contrato y
autorización; ninguna permite eludir las reglas del servicio de negocio.

### Fase 5 · Despliegue y verificación pública — pendiente

- [ ] Preparar API en Render y PostgreSQL en Neon según la guía, leyendo
  secretos exclusivamente de variables de entorno.
- [ ] Configurar `PORT` y el origen CORS exacto de producción.
- [ ] Usar `CF-Connecting-IP` solo bajo la configuración de proxy confiable
  prevista por la guía; no confiar en cabeceras enviadas directamente por
  clientes.
- [ ] Separar migraciones de la ejecución normal de la API cuando corresponda.
- [ ] Crear `docs/despliegue.md` con pasos reproducibles y sin credenciales.
- [ ] Verificar desde la URL pública login, CORS y límite de solicitudes; guardar
  únicamente evidencias reales y sin tokens.

**Criterio de salida:** la API publicada supera las verificaciones externas y
la documentación permite repetir el despliegue sin exponer secretos.

## Orden de ejecución

1. Fase 1: prerrequisitos de autorización y pendientes previos.
2. Fase 2: pagos.
3. Fase 3: IA.
4. Fase 4: MCP.
5. Fase 5: despliegue final de los componentes ya probados.

Las fases 2 y 3 pueden desarrollarse de forma independiente una vez que la
Fase 1 asegure la base común. La publicación se deja al final para desplegar
una versión integrada, no componentes incompletos.

## Registro de cambios

| Fecha | Fase | Resultado |
| --- | --- | --- |
| 2026-12-05 | 0 | Inspección inicial completada; `go test ./...` pasa. No se modificó código. |
| 2026-12-05 | 1 | WebSocket y asociación cuenta-perfil por ID implementados; consultas de clientes/rutinas limitadas al propietario; suite Go completa y build pasan; OpenAPI y documentación actualizados. Falta lint OpenAPI, probar la migración en PostgreSQL y guardar evidencias manuales. |
| 2026-12-05 | 2 | Implementados pagos con transacción PostgreSQL, clave idempotente, cola `cobro_pedido`, consumidor separado, reintentos y `cobro_resuelto`. Añadidas interfaz local y pruebas unitarias; falta validación con PostgreSQL real y pasarela real. |
| 2026-12-05 | 3 | Implementada la interfaz `Modelo`, adaptadores Gemini/Groq, proveedor simulado, endpoint `/reservas/interpretar`, timeout y límite por usuario. Falta validar proveedores reales y completar las evidencias. |
| 2026-12-05 | 4 | Implementado `/mcp` con JSON-RPC, Bearer/`?token=`, herramientas de clientes/rutinas, validación de permisos y pruebas dirigidas. Falta validar herramientas/evidencias manuales reales. |
