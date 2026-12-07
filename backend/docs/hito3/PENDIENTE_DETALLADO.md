# GymCoach - Hito 3: trabajo pendiente y detallado

Fecha de corte: 4 de diciembre de 2026.

> Este documento conserva el plan inicial con fecha de corte 4 de diciembre.
> Para el estado posterior de pagos, IA, MCP y despliegue, consultar
> [revision-requisitos.md](revision-requisitos.md), que refleja la inspección
> del árbol actual.
>
> Decisión posterior: API y pagos usan la base PostgreSQL existente `gymcoach`.
> No ejecutar los pasos históricos que piden crear `gymcoach_pagos` ni su rol
> de base independiente.

Este documento separa lo que ya existe, lo que existe parcialmente pero todavía no
está integrado, y lo que todavía falta crear. No considera terminado un componente
solo por tener archivos o funciones aisladas: debe estar conectado, ejecutarse,
estar documentado y tener pruebas verificables.

## Estado global

| Área | Estado real | Resultado |
|---|---|---|
| Entrenamiento detallado | Implementado parcialmente | Base funcional; falta validar la integración completa |
| WebSocket | Implementado | Avisos y pruebas existentes |
| GraphQL | Implementado parcialmente | Código, esquema y pruebas unitarias existen; falta integración en `main.go` y validación con Compose |
| Pagos | Implementado parcialmente | Microservicio, Redis, dominio, cola e idempotencia existen; falta cableado completo en API principal y migración/validación |
| Embudo y registro | Implementado parcialmente | Código existe; falta migrar tablas, conectarlo en `main.go` y publicar una interfaz real |
| IA / Gemini / Groq | No implementado como función | Solo existen variables de configuración |
| MCP | No implementado | No existe servidor, transporte ni herramientas |
| Cliente web | No implementado | No existe carpeta ni aplicación cliente |
| Evidencias de usuario | No implementadas | Faltan P1-P5, consentimiento, tiempos, SUS y cambios |
| Publicación y embudo externo | No implementada | Faltan publicación, analítica externa y capturas |
| HTTPS y publicación | No implementados | Compose usa HTTP local |
| Esquema SQL consolidado | No creado | Faltan `docs/hito3/esquema.sql` y su evidencia |

## 1. Integración base que debe hacerse antes de otros módulos

Estado actual: el proyecto pasa las pruebas de Go, pero no demuestra todavía el
estado completo del Hito 3.

Comando actualizado al corte:

```powershell
go test ./...
```

Resultado esperado registrado: todas las pruebas pasan.

### 1.1 Conectar los servicios existentes en `main.go`

Archivo principal:

- [main.go](../../main.go)

Actualmente `main.go` crea:

- servicio de clientes;
- servicio de rutinas;
- servicio de entrenamiento;
- tokens y login;
- avisos WebSocket.

Pero no pasa al `gymcoach.Manejador` los servicios siguientes, aunque sus campos existen:

- `ServicioRegistro`;
- `ServicioPagos`;
- `ServicioReportes`.

La estructura está en [manejadores.go](../../internal/gymcoach/manejadores.go),
líneas 20-28.

Trabajo requerido:

1. Crear `repositorio.Registro` con `db`.
2. Crear `aplicacion.NuevoServicioRegistro(...)`.
3. Crear `repositorio.OrdenesPago` con `db`.
4. Crear `repositorio.ColaRedis` con el cliente Redis de `REDIS_URL`.
5. Crear `aplicacion.NuevoServicioPagos(...)`.
6. Crear `repositorio.Reportes` con `db`.
7. Crear `aplicacion.NuevoServicioReportes(...)`.
8. Pasar los tres servicios al constructor usado por `.Rutas(...)`.
9. Arrancar `ColaRedis.EscucharResultados(...)` en segundo plano durante la vida
   del servidor.
10. Detener el consumidor al cerrar el servidor.

Archivos relacionados:

- [pagos.go](../../internal/gymcoach/repositorio/pagos.go)
- [registro.go](../../internal/gymcoach/repositorio/registro.go)
- [reportes.go](../../internal/gymcoach/repositorio/reportes.go)
- [pagos.go](../../internal/gymcoach/aplicacion/pagos.go)
- [registro.go](../../internal/gymcoach/aplicacion/registro.go)

Criterio de aceptación:

- `/registro` responde y crea usuario, cliente y vínculo con entrenador.
- `/embudo/llegada` persiste origen y cupón.
- `/graphql` devuelve datos reales, no `servicio_no_configurado`.
- `/ordenes-pago` crea una orden y devuelve su estado.
- Una respuesta aprobada o rechazada de Redis cambia el estado de la orden.

### 1.2 Migrar tablas del Hito 3

Estado actual: `ejecutarMigraciones()` migra entrenadores, clientes, rutinas,
ejercicios, asignaciones, resultados y usuarios.

No agrega en esa función:

- `dominio.EventoEmbudo`;
- `dominio.OrdenPago`.

Estas entidades existen en [hito3.go](../../internal/gymcoach/dominio/hito3.go),
pero no se ejecuta `db.AutoMigrate` para ellas.

Trabajo requerido:

- Agregar `db.AutoMigrate(&dominio.EventoEmbudo{}, &dominio.OrdenPago{})`
  dentro de `ejecutarMigraciones()`.
- Crear restricciones necesarias para estado, relaciones y cupón.
- Verificar que la tabla `ordenes_pago` tenga:
  - clave primaria;
  - `cliente_id` válido;
  - monto original positivo;
  - descuento no negativo;
  - monto final positivo;
  - `clave_idempotencia` única;
  - estado permitido.
- Verificar que `eventos_embudo` tenga:
  - `visitante_id` único;
  - origen;
  - cupón;
  - fecha de llegada;
  - fechas opcionales de registro y completado;
  - referencias opcionales a usuario y cliente.

Prueba mínima antes de producción:

1. Iniciar desde una base completamente nueva.
2. Ejecutar migraciones.
3. Confirmar todas las tablas.
4. Probar una base existente con datos anteriores.
5. Confirmar que no se pierden clientes, rutinas ni usuarios.
6. Probar de nuevo las migraciones sin `-migrate` o sin recrear la base.

Criterio de aceptación:

- No existen errores al iniciar API y migraciones.
- No se duplican restricciones en una segunda ejecución.
- Las tablas nuevas existen cuando `EJECUTAR_MIGRACIONES=1`.
- Un usuario API sin permisos administrativos no puede crear tablas.

## 2. Validar Compose, PostgreSQL y permisos

Archivo:

- [compose.yaml](../../compose.yaml)

Compose ya contiene servicios para:

- PostgreSQL;
- Redis;
- migración API;
- migración pagos;
- roles API y pagos;
- API;
- pagos.

Trabajo restante:

1. Levantar Compose desde cero.

```powershell
docker compose --env-file .env.compose up -d --build
docker compose ps
docker compose logs api
docker compose logs pagos
docker compose logs migracion
docker compose logs migracion-pagos
```

2. Confirmar que ambas bases existen:

- base principal definida por `POSTGRES_DB`;
- base independiente `gymcoach_pagos`.

3. Confirmar que los roles mínimos pueden ejecutar las operaciones definidas:

- `gymcoach_api`;
- `gymcoach_pagos_api`.

4. Confirmar que el rol `gymcoach_api` no puede:

- crear tablas;
- eliminar tablas;
- escribir fuera de las tablas autorizadas;
- administrar la base de pagos.

5. Confirmar que `gymcoach_pagos_api` solo puede:

- consultar y registrar `pagos_transacciones`;
- usar su secuencia;
- operar dentro de `gymcoach_pagos`.

Evidencia a guardar:

- salida de `docker compose ps`;
- logs reales de migraciones;
- resultado de permisos;
- comandos y respuestas reales para denegaciones;
- identificadores que no revelen secretos.

## 3. Completar el microservicio de pagos

Código existente:

- [pagos/main.go](../../pagos/main.go)
- [pagos/procesador.go](../../pagos/procesador.go)
- [pagos/procesador_test.go](../../pagos/procesador_test.go)
- [pagos/Dockerfile](../../pagos/Dockerfile)

Lo implementado incluye:

- `/salud`;
- cola Redis `cola:cobros`;
- cola Redis `cola:resultados_pago`;
- tabla `pagos_transacciones`;
- clave única de idempotencia;
- tarjetas aprobada y rechazada;
- descuento `GYM20` del 20 %;
- Dockerfile propio.

### 3.1 Falta integrar el flujo extremo a extremo

1. API principal crea una orden en estado `pendiente`.
2. API publica `SolicitudCobro` en Redis.
3. Pagos consume el mensaje.
4. Pagos valida la solicitud.
5. Pagos busca la clave de idempotencia.
6. Pagos registra o devuelve la transacción previa.
7. Pagos publica `ResultadoCobro`.
8. API consume el resultado.
9. API aplica el cambio con una actualización condicionada.
10. API envía WebSocket `pago_actualizado`.
11. Si el pago fue aprobado y tiene cupón, se marca el embudo completado.

Problema conocido:

- [pagos.go](../../internal/gymcoach/aplicacion/pagos.go) genera actualmente una
  clave con `time.Now().UnixNano()`.
- Esa clave no puede demostrarse como estable ante reintentos externos.
- Debe existir una clave proporcionada o derivada de manera determinista por el
  cliente y almacenada en la orden.

Trabajo requerido:

- Añadir validación fuerte de `numero_tarjeta`.
- Evitar que el número completo llegue a logs o respuestas.
- Almacenar solo los últimos cuatro dígitos.
- Verificar que el monto sea positivo.
- Verificar que el cupón solo admita `GYM20`.
- Definir qué ocurre si Redis no está disponible.
- Definir qué ocurre si API publica pero pagos queda caído.
- Definir una recuperación y reintento sin cobro doble.
- Añadir pruebas de concurrencia e idempotencia.

Tarjetas obligatorias:

- aprobada: `4242 4242 4242 4242`;
- rechazada: `4000 0000 0000 0002`.

Pruebas requeridas:

```powershell
cd pagos
go test ./...
```

Además de las pruebas existentes, añadir nombres exigidos por el Hito:

- `TestCriterio1Idempotencia...`;
- `TestCriterio2Cupon...`;
- `TestCriterio3TarjetaRechazada...`;
- `TestCriterio4Concurrencia...`.

Los nombres definitivos deben ajustarse a la rúbrica entregada por la profesora,
pero todas las pruebas deben estar identificadas con prefijo `TestCriterio`.

Criterio de aceptación:

- una orden pendiente recibe `pagada` o `rechazada`;
- reiniciar pagos no duplica el cobro;
- reenviar el mismo mensaje no cambia la cantidad cobrada;
- el cupón no puede aplicarse dos veces;
- no se publica ni registra el número completo de tarjeta;
- el estado final cumple la máquina de estados.

## 4. Completar GraphQL

Estado actual:

- Existe [esquema.graphql](../../docs/esquema.graphql).
- Existe `/graphql` en [manejadores.go](../../internal/gymcoach/manejadores.go).
- Existe implementación en [graphql.go](../../internal/gymcoach/graphql.go).
- Existe una prueba de permisos y profundidad.

Estado incompleto:

- `ServicioReportes` no está conectado en `main.go`.
- El contrato OpenAPI no incluye `/graphql`.
- Falta demostrar dos consultas reales sobre datos persistidos.
- Falta integrar el servicio reportes en el proceso y en Compose.

Trabajo requerido:

1. Conectar `ServicioReportes`.
2. Publicar el endpoint como `POST /graphql`.
3. Confirmar:
   - sin token: 401;
   - cliente: 403;
   - entrenador: 200.
4. Mantener profundidad máxima menor o igual a 5.
5. Mantener rechazo de mutaciones.
6. Añadir ambas consultas al contrato OpenAPI:
   - `reporteRutinasPorEstado`;
   - `reporteProgresoClientes`.
7. Ejecutar consultas con datos sembrados reales.
8. Confirmar aislamiento por entrenador.

Datos que deben verificarse:

- estado y cantidad de rutinas;
- cliente propietario;
- número de resultados;
- peso promedio;
- RPE promedio;
- rutinas visibles al entrenador.

Criterio de aceptación:

- [graphql_test.go](../../internal/gymcoach/graphql_test.go) pasa.
- La respuesta usa la envoltura GraphQL esperada: `data` y `errors`.
- El esquema publicado coincide byte por byte conceptualmente con el esquema Go.
- Una consulta que exceda profundidad responde error.
- Un entrenador no puede consultar progreso ajeno.

## 5. Crear registro público y embudo

Código existente pero no integrado:

- `POST /registro`;
- `POST /embudo/llegada`;
- tabla `eventos_embudo`;
- tabla `ordenes_pago`;
- cálculo de cupón `GYM20`.

Trabajo requerido:

1. Migrar `EventoEmbudo` y `OrdenPago`.
2. Conectar `ServicioRegistro`.
3. Conectar `ServicioPagos`.
4. Limitar registro público con validaciones y máximo 1 MiB.
5. Añadir errores legibles para usuario, correo y nombre duplicados.
6. Emitir token después de registrar un cliente.
7. Guardar origen y visitante sin datos personales innecesarios.
8. Registrar aceptación de contacto de forma opcional.
9. Marcar `fecha_completado` solo después de un pago aprobado.

Campos mínimos de llegada:

- `visitante_id`;
- `origen`;

Campos mínimos de registro:

- `nombre`;
- `correo`;
- `usuario`;
- `clave`;
- `objetivo`;
- `origen`;
- `visitante_id`;
- `acepta_contacto`.

Criterio de aceptación:

- llegada crea o reutiliza una fila por `visitante_id`;
- registro de esa llegada añade usuario y cliente;
- el cupón se conserva hasta completar el pago;
- el registro de correo duplicado no deja usuario parcial;
- el pago aprobado marca `fecha_completado`;
- toda operación falla de forma controlada sin filas huérfanas.

## 6. Implementar IA y recomendaciones

Estado actual: solo hay configuración.

Variables existentes:

- `IA_PROVEEDOR`;
- `GEMINI_API_KEY`;
- `GEMINI_MODELO`;
- `GROQ_API_KEY`;
- `GROQ_MODELO`.

No existen en el código:

- interfaz `Modelo`;
- adaptador Gemini;
- adaptador Groq;
- selección por variable;
- endpoint de recomendación;
- limitador por usuario;
- timeout de IA;
- prueba con proveedor falso.

Trabajo requerido:

1. Crear una interfaz similar a:

```go
type ModeloRecomendaciones interface {
    Recomendar(ctx context.Context, entrada ContextoRecomendacion) (Recomendacion, error)
}
```

2. Crear un adaptador para Gemini.
3. Crear un adaptador para Groq.
4. Seleccionar el proveedor según `IA_PROVEEDOR`.
5. Validar que el proveedor tenga API key.
6. Rechazar proveedores desconocidos al iniciar.
7. Crear una función de dominio que calcule datos de entrada desde:
   - rutina;
   - ejercicios asignados;
   - resultados;
   - peso;
   - repeticiones;
   - RPE;
   - sensación.
8. La salida debe ser concreta y útil, por ejemplo:
   - ajuste de series;
   - ajuste de repeticiones;
   - ajuste de carga;
   - descanso recomendado;
   - razón breve.
9. Añadir timeout menor a 15 segundos.
10. Aplicar límite de llamadas por usuario.
11. Evitar enviar datos personales innecesarios al proveedor externo.
12. Registrar uso sin guardar secretos o respuestas sensibles.
13. Mostrar el estado de carga y error en el cliente.

Rutas mínimas sugeridas:

- `POST /rutinas/{id}/recomendacion`;
- `POST /clientes/{id}/recomendacion`.

La ruta final debe decidirse en una edición coherente del contrato OpenAPI.

Criterio de aceptación:

- Gemini puede seleccionarse por entorno.
- Groq puede seleccionarse por entorno.
- Si no hay proveedor o API key, responde un error controlado.
- Una prueba usa un proveedor falso y no hace internet.
- Timeout menor a 15 segundos.
- El límite por usuario devuelve 429.
- Un usuario solo puede pedir recomendaciones de sus rutinas o clientes.

## 7. Crear el servidor MCP

Estado actual: no existe ningún servidor MCP ni transporte.

Trabajo requerido:

1. Crear un módulo o carpeta `mcp/` dentro del repositorio.
2. Usar transporte Streamable HTTP.
3. Añadir autenticación con token Bearer por header o query.
4. Validar la sesión y el rol antes de ejecutar herramientas.
5. Implementar mínimo tres herramientas.
6. Incluir al menos una consulta y una modificación.
7. Las herramientas deben llamar a casos de uso.
8. Las herramientas no deben usar GORM ni sqlc directamente.

Herramientas mínimas sugeridas:

| Herramienta | Rol | Acción |
|---|---|---|
| `consultar_clientes` | Entrenador | Lista solo clientes propios |
| `consultar_rutinas` | Entrenador o cliente | Lista solo rutinas autorizadas |
| `consultar_progreso` | Entrenador | Consulta progreso de un cliente propio |
| `registrar_resultado` | Cliente | Registra una serie o resultado autorizado |

Puede añadirse una herramienta de recomendación después de implementar IA.

Seguridad obligatoria:

- una persona sin token recibe 401;
- un cliente no puede usar herramientas exclusivas de entrenador;
- un entrenador no puede acceder a clientes ajenos;
- las entradas deben validar IDs y tipos;
- las operaciones de modificación respetan la máquina de estados;
- las respuestas no exponen modelos completos ni datos ajenos;
- los logs son JSON;
- cada log incluye herramienta, usuario y resultado sin secretos.

Criterio de aceptación:

- MCP arranca en su puerto o ruta documentada;
- mínimo tres herramientas aparecen en el servidor;
- una herramienta consulta datos reales;
- una herramienta modifica datos reales;
- una prueba demuestra permisos;
- el contrato o guía de uso queda documentado.

## 8. Crear el cliente web

Estado actual: no existe aplicación cliente.

La ubicación recomendada es una carpeta `cliente/`.

Tecnologías posibles: React/Vite o una página estática servida por Go.
La elección debe quedar documentada antes de implementar.

Pantallas mínimas:

### Entrenador

- login;
- listado de clientes;
- creación de clientes;
- listado de rutinas;
- creación y edición de rutinas;
- catálogo de ejercicios;
- asignación de ejercicios;
- progreso de un cliente;
- reportes GraphQL;
- manejo de errores.

### Cliente

- registro;
- llegada desde publicación;
- login;
- listado de rutinas propias;
- detalle de rutina;
- cambio de estado;
- registro de resultados;
- listado de pagos;
- inicio de pago;
- manejo de estados pendientes.

Estados obligatorios en todas las pantallas:

- carga;
- vacío;
- error;
- éxito;
- datos antiguos o pendientes cuando corresponda.

Política y privacidad:

- aviso claro de uso de datos;
- explicación de contacto;
- opción de aceptación de contacto;
- no solicitar datos sensibles de salud innecesarios;
- no guardar secretos en almacenamiento público.

Embudo:

- publicar un cupón visible mediante `data-cupon="GYM20"`;
- preservar `visitante_id`;
- enviar origen real al endpoint de llegada;
- enviar el cupón al registro;
- mostrar confirmación antes y después del pago.

Publicación:

- añadir etiquetas Open Graph;
- definir título;
- definir descripción;
- definir imagen;
- definir URL canónica;
- evitar contenido sensible en las previews.

Criterio de aceptación:

- el cliente arranca y puede usar API y WebSocket;
- todas las pantallas tienen carga, vacío y error;
- el usuario solo ve datos propios;
- el registro y el pago pueden completarse;
- el cupón puede rastrearse;
- existe aviso de privacidad.

## 9. Seguridad y publicación

Trabajo obligatorio:

- usar HTTPS para API;
- usar HTTPS para pagos;
- usar HTTPS para MCP;
- usar HTTPS para el cliente;
- limitar CORS al dominio público real;
- no permitir el origen `*`;
- confirmar bloqueo de login por ráfaga;
- confirmar 429 después de cinco intentos por minuto;
- no subir `.env` ni claves reales;
- no subir logs con tokens;
- no subir números completos de tarjetas;
- ejecutar gitleaks;
- ejecutar govulncheck;
- ejecutar lint OpenAPI;
- actualizar `docs/api.html`.

Comandos mínimos:

```powershell
npx @redocly/cli@1.34.24 lint docs/openapi.yaml --format=stylish
npx @redocly/cli@1.34.24 build-docs docs/openapi.yaml -o docs/api.html
go vet ./...
go test ./...
go build ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
gitleaks detect --source . --no-banner
```

Criterio de aceptación:

- no hay secretos en Git;
- el dominio público no permite otro origen CORS;
- login ráfaga responde 429;
- OpenAPI pasa lint;
- documentación HTML se genera;
- govulncheck no encuentra vulnerabilidades alcanzables.

## 10. Evidencias del Hito 3

Esta parte no puede completarse solo modificando código.

Estructura objetivo:

```text
docs/hito3/
  PENDIENTE_DETALLADO.md
  pruebas/
  red_social/
  capturas/
  esquema.sql
```

### 10.1 Pruebas P1-P5

Crear una carpeta `docs/hito3/pruebas/` con:

- guion de tareas;
- formulario de consentimiento;
- tabla P1-P5;
- duración por tarea;
- sistema operativo o navegador;
- respuestas a cuestionario SUS;
- problemas encontrados;
- decisión de cambio;
- evidencia de corrección;
- fecha de ejecución.

La tabla debe contener, como mínimo:

| Participante | Tarea | Tiempo | Éxito | Error | SUS | Problema | Cambio aplicado |
|---|---|---:|---|---|---:|---|---|

Recomendaciones:

- no guardar nombres completos si no son necesarios;
- no guardar correo real;
- no guardar caras;
- no guardar grabaciones sin consentimiento;
- usar etiquetas P1-P5;
- indicar versión del sistema probado.

### 10.2 Red social

Crear `docs/hito3/red_social/` con:

- enlace público de la publicación;
- captura de publicación;
- fecha y hora;
- plataforma;
- alcance mostrado por analítica;
- número de visitas;
- número de clics;
- origen registrado;
- capturas públicas sin datos privados.

La publicación debe conducir a una página que:

- tenga Open Graph;
- registre llegada;
- permita registrar;
- tenga `data-cupon="GYM20"`;
- muestre privacidad.

### 10.3 Analítica y embudo

Guardar la tabla de eventos por visitante anonimizado:

| Visitante ID | Origen | Llegada | Cupón | Registro | Pago completado |
|---|---|---|---|---|---|

Campos reales previstos en `eventos_embudo`:

- `visitante_id`;
- `origen`;
- `cupon`;
- `fecha_llegada`;
- `fecha_registro`;
- `fecha_completado`.

Reconciliar estos datos con analítica externa sin publicar información personal.

### 10.4 Capturas

Guardar solo evidencias útiles y reales:

- login;
- creación de rutina;
- cambio de estado;
- ejercicios;
- resultados;
- progreso;
- GraphQL;
- MCP;
- pago aprobado;
- pago rechazado;
- idempotencia;
- WebSocket;
- permisos denegados;
- respuesta pública desplegada.

No usar capturas simuladas como sustituto de respuestas reales.

## 11. Contratos, pruebas y documentación

Actualizar [openapi.yaml](../../docs/openapi.yaml) para incluir al menos:

- GraphQL;
- registro;
- llegada embudo;
- ordenes de pago;
- recomendaciones IA;
- cualquier ruta MCP;
- esquemas de entrada y salida;
- códigos 401, 403, 422, 429 y 500 cuando correspondan.

Agregar [api.html](../../docs/api.html) regenerado después de modificar OpenAPI.

Actualizar el README con:

- URL pública;
- URL local;
- microservicio pagos;
- cliente;
- MCP;
- variables nuevas;
- comando Compose completo;
- proceso de prueba.

## 12. Cambio anunciado del cliente

Trabajo de gestión pendiente:

1. Esperar el pedido publicado el domingo indicado por la asignación.
2. Crear primero `docs/hito3/prediccion.md`.
3. Mantener esa predicción en un commit propio.
4. Crear la rama `cambio-del-cliente`.
5. Implementar únicamente el cambio solicitado.
6. Abrir pull request hacia `main`.
7. Añadir contratos nuevos.
8. Añadir pruebas `TestCriterio<n>`.
9. Registrar qué cambió y por qué.

Hasta que exista el pedido publicado, no se debe inventar el requerimiento ni
predecir una funcionalidad concreta.

## 13. Orden recomendado de trabajo

### Bloque A - integración necesaria

1. Migrar `EventoEmbudo` y `OrdenPago`.
2. Conectar registro, pagos y reportes en `main.go`.
3. Conectar el consumidor Redis.
4. Probar el flujo API-pagos-API.
5. Validar Compose y permisos.

### Bloque B - interfaces

6. Completar GraphQL y contrato OpenAPI.
7. Crear cliente web.
8. Implementar rutas de IA.
9. Implementar MCP.

### Bloque C - evidencia

10. Publicar red social.
11. Ejecutar P1-P5.
12. Completar capturas y analítica.
13. Crear `docs/hito3/esquema.sql`.

### Bloque D - cierre

14. HTTPS y CORS público.
15. gitleaks y govulncheck.
16. Desplegar API, pagos, MCP y cliente.
17. Ejecutar pruebas finales reales.
18. Actualizar README y contrato.
19. Preparar el cambio anunciado cuando llegue el pedido.

## 14. Lista de comprobación final

- [ ] Migraciones incluyen todas las tablas del Hito 3.
- [ ] Compose inicia desde cero.
- [ ] API usa el rol PostgreSQL restringido.
- [ ] Pagos usa su propia base y su propio rol.
- [ ] Redis entrega aprobados y rechazados.
- [ ] Idempotencia evita cobros dobles.
- [ ] WebSocket informa cambios de pago.
- [ ] Registro público crea clientes sin filas huérfanas.
- [ ] El embudo conserva origen y cupón.
- [ ] GraphQL exige entrenador y profundidad máxima.
- [ ] IA tiene Gemini y Groq.
- [ ] IA tiene timeout y límite por usuario.
- [ ] MCP tiene transporte HTTP y tres herramientas.
- [ ] MCP aplica permisos por rol.
- [ ] El cliente tiene pantallas de entrenador y cliente.
- [ ] Todas las pantallas tienen carga, vacío y error.
- [ ] Existe política de privacidad.
- [ ] Existe `data-cupon="GYM20"`.
- [ ] Existen etiquetas Open Graph.
- [ ] Se hizo una publicación real.
- [ ] Se ejecutaron P1-P5 con consentimiento.
- [ ] Existe tabla SUS y problema/cambio.
- [ ] Existe analítica real.
- [ ] Existen capturas reales.
- [ ] Existe `docs/hito3/esquema.sql`.
- [ ] HTTPS está activo en cada servicio público.
- [ ] CORS está limitado al dominio real.
- [ ] No hay secretos ni datos personales innecesarios en Git.
- [ ] Todas las pruebas pasan.
