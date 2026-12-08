# GymCoach

Documentación unificada del proyecto, sus hitos académicos y los talleres
semanales. Actualizada el 7 de diciembre de 2026.

## Contenido

1. [Resumen del proyecto](#resumen-del-proyecto)
2. [Arquitectura y componentes](#arquitectura-y-componentes)
3. [Funciones y reglas del negocio](#funciones-y-reglas-del-negocio)
4. [API, autenticación y permisos](#api-autenticación-y-permisos)
5. [Ejecución local](#ejecución-local)
6. [Integraciones externas](#integraciones-externas)
7. [Seguridad y datos](#seguridad-y-datos)
8. [Pruebas y estado conocido](#pruebas-y-estado-conocido)
9. [Hitos académicos](#hitos-académicos)
10. [Talleres](#talleres)
11. [Despliegue y demostración](#despliegue-y-demostración)
12. [Estructura del repositorio](#estructura-del-repositorio)

## Resumen del proyecto

GymCoach es una aplicación web para que entrenadores personales organicen sus
clientes, asignen rutinas y acompañen el progreso del entrenamiento. El proyecto
se desarrolla para la asignatura Servidor Web, ULEAM, período 2026-2.

La propuesta de negocio es un servicio SaaS para entrenadores personales, con
una suscripción mensual en USD como hipótesis por validar con usuarios. El MVP
prioriza una experiencia móvil y guarda los datos necesarios para gestionar
cuentas y entrenamiento; evita diagnósticos e información médica que no hacen
falta para las funciones actuales.

## Arquitectura y componentes

```text
Navegador
  React + TypeScript + Vite
        | REST / GraphQL / WebSocket
        v
API propia GymCoach (Go + Chi)
  | servicios de aplicación y reglas de negocio
  | repositorios GORM y sqlc
  +---- PostgreSQL: base existente `gymcoach`
  +---- Redis: tickets de WebSocket y cola de pagos
  +---- wger: búsqueda de ejercicios
  +---- Gemini / Groq: proveedor IA opcional
  +---- MCP: herramientas JSON-RPC autenticadas

Consumidor Go de pagos
  +---- Redis <----> API GymCoach
  +---- PostgreSQL `gymcoach` (tabla de transacciones y rol separado)
```

- **Backend:** Go, Chi, PostgreSQL, GORM, sqlc, Redis, REST, GraphQL y WebSocket.
- **Frontend:** React, TypeScript y Vite.
- **Pagos:** consumidor Go independiente; comparte la base `gymcoach` y Redis
  con permisos de base separados. Es una simulación, no una pasarela bancaria.
- **Ejercicios:** se consulta la API pública wger desde el backend; los
  resultados se pueden importar al catálogo local con atribución y licencia.
- **IA:** proveedor simulado por defecto; Gemini o Groq se pueden configurar
  mediante variables de entorno.
- **MCP:** endpoint JSON-RPC autenticado que expone herramientas de negocio,
  sin acceso directo a la base desde las herramientas.

La API devuelve JSON con una envoltura `ok` y `datos` en operaciones correctas,
o `ok` y `error` cuando la operación falla. El contrato HTTP está en
[backend/docs/openapi.yaml](backend/docs/openapi.yaml).

## Funciones y reglas del negocio

### Entrenadores

- Administran clientes y sus perfiles.
- Comparten un enlace de invitación desde Clientes. La cuenta del cliente se vincula cuando la persona confirma la elección del entrenador en Mis rutinas.
- Crean y editan rutinas, organizadas por días y ejercicios.
- Consultan progreso e informes de los clientes que tienen asignados.
- Cada entrenador consulta los planes que asignó y sus resultados mientras el cliente siga vinculado. Las rutinas personales quedan en el espacio del cliente.
- Consultan estatura, objetivo y mediciones corporales solo si el cliente registra su consentimiento.
- Pueden buscar ejercicios en wger e importarlos al catálogo local.
- Reciben avisos de nuevas rutinas según el rol y la suscripción autenticados.

### Clientes

- Eligen entre entrenamiento autónomo y guiado; en el modo guiado seleccionan explícitamente a su entrenador.
- Consultan solo las rutinas asignadas a su perfil.
- Cambian el estado de una rutina siguiendo las transiciones permitidas.
- Registran resultados: series, repeticiones, peso, RPE, sensación y notas.
- Registran estatura, objetivo y mediciones corporales; los datos de grasa corporal y masa muscular se guardan como mediciones declaradas, no se infieren del peso.
- Pueden retirar el consentimiento de compartir perfil y mediciones con su entrenador; el diario de alimentos no se comparte.
- En modo autónomo, su perfil y progreso no aparecen en las listas ni informes de entrenadores.
- En modo autónomo, crean sus propias rutinas y agregan ejercicios del catálogo común o de su biblioteca personal mientras el plan esté pendiente o en progreso.
- Registran alimentos manualmente o consultan productos por código de barras en Open Food Facts; pueden revisar y corregir los nutrientes antes de guardar la porción.
- Cronometran sesiones completas y consultan duración y calorías estimadas. La estimación usa un valor MET de entrenamiento de fuerza y el peso registrado más reciente; no es una medición clínica.
- En Entrenar hoy, reutilizan cualquier rutina propia, eligen el día y guardan las series de cada sesión. Pueden consultar su último registro, filtrar su historial y sustituir un ejercicio por una opción del mismo grupo muscular durante esa sesión.
- Consultan y cancelan sus órdenes pendientes de pago.

Las rutinas recorren la máquina de estados `pendiente → en_progreso → completada`. El cliente inicia y completa su rutina. No se permite completar
una rutina que nunca empezó ni retroceder su estado; un entrenador crea otra
rutina si hace falta un plan nuevo.

Las cuentas de cliente existentes conservan como guiada su relación previa con el entrenador. Las nuevas cuentas de cliente comienzan en modo autónomo y privado hasta que el cliente elija un entrenador.

El registro web permite crear cuentas de **cliente** y **entrenador**. El login
usa el nombre de usuario y contraseña, no el correo como nombre de usuario.
El alta valida los campos y la longitud mínima de la contraseña, pero no
equivale por sí misma a verificar que el usuario controla el correo ingresado.

## API, autenticación y permisos

La API GymCoach es propia. No es una API descargada de Render. Algunas rutas
principales:

| Ruta                                               | Uso                                                                                              |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /salud`                                     | Comprueba que el proceso HTTP responde; no garantiza que PostgreSQL o Redis estén listos.       |
| `POST /registro`                                 | Registro público de una cuenta de cliente.                                                      |
| `POST /login`                                    | Inicio de sesión con `usuario` y `clave`; devuelve un JWT.                                  |
| `GET/POST /mis/rutinas`                          | Consulta rutinas o crea una rutina propia en modo autónomo.                                     |
| `POST /mis/rutinas/propuestas`                   | Genera un borrador de rutina autónoma con IA; no se guarda hasta que el cliente lo acepte.      |
| `POST /mis/rutinas/propuestas/aplicar`           | Valida y crea atómicamente la propuesta aceptada por el cliente.                                |
| `POST /mis/rutinas/{id}/ejercicios`              | Agrega un ejercicio a una rutina propia autónoma pendiente o en progreso.                       |
| `GET/POST /mis/ejercicios`                       | Consulta el catálogo común y los ejercicios propios, o guarda un ejercicio personal.           |
| `PATCH /mi/modalidad`                            | Cambia entre entrenar por cuenta propia o con un entrenador, sin requerir mediciones.            |
| `POST /clientes/{id}/rutinas/propuestas`         | Genera un borrador para un cliente guiado del entrenador autenticado.                            |
| `POST /clientes/{id}/rutinas/propuestas/aplicar` | Aprueba y asigna la propuesta al cliente guiado, validando propiedad y catálogo.                |
| `GET /entrenadores/disponibles`                  | Nombres de entrenadores para que el cliente elija el modo guiado.                                |
| `/clientes`, `/rutinas`                        | Gestión de clientes y rutinas, según rol y propiedad.                                          |
| `/ejercicios`, `/ejercicios/wger`              | Catálogo local y búsqueda externa de ejercicios.                                               |
| `/rutinas/{id}/resultados`                       | Registro de entrenamiento por el cliente dueño.                                                 |
| `GET/PUT /mi/perfil-bienestar`                   | Consulta y actualización de modalidad, entrenador elegido, objetivo, estatura y consentimiento. |
| `GET/POST /mi/mediciones`                        | Historial de peso y mediciones corporales declaradas por el cliente.                             |
| `GET/POST /mi/alimentacion`                      | Historial privado de alimentos y sus nutrientes por porción.                                    |
| `GET /alimentos/open-food-facts`                 | Busca un producto por código de barras; limitada a 10 consultas por usuario y minuto.           |
| `GET/POST /mi/sesiones`                          | Consulta y registra sesiones cronometradas del cliente.                                          |
| `GET /clientes/{id}/bienestar`                   | Perfil y mediciones de un cliente, solo para su entrenador y con consentimiento vigente.         |
| `/ordenes-pago`                                  | Creación y consulta de órdenes de pago simuladas.                                              |
| `POST /reservas/interpretar`                     | Interpretación de texto mediante el proveedor IA configurado.                                   |
| `POST /graphql`                                  | Consultas de informes para entrenadores autenticados.                                            |
| `/mcp`                                           | JSON-RPC con herramientas de clientes y rutinas; requiere Bearer.                                |
| `/ws` y `POST /ws/ticket`                      | Notificaciones en tiempo real con ticket de uso único.                                          |

El usuario inicia sesión y obtiene un JWT firmado. Las rutas privadas esperan
`Authorization: Bearer <token>` y autorizan por rol y perfil propietario.
Actualmente el frontend conserva el JWT en `sessionStorage`. La descripción
completa de las rutas HTTP y esquemas está en el contrato OpenAPI.

## Ejecución local

### Requisitos

- Go según la versión fijada en `backend/go.mod`.
- Node.js y npm para el frontend.
- Docker Desktop/Compose para Redis, consumidor de pagos y servicios de apoyo.
- La base PostgreSQL local `gymcoach`, si se usa la configuración de Compose
  actual descrita abajo.

### Backend con Docker Compose

El Compose de `backend/compose.yaml` conecta API y pagos a la base PostgreSQL
existente `gymcoach` en el host, por medio de `host.docker.internal:5432`.
No inicia ni crea otra base PostgreSQL. Redis corre como servicio Compose.
El archivo `.env.compose` contiene configuración local y secretos, y no debe
subirse al repositorio.

Desde PowerShell:

```powershell
Set-Location .\backend
Copy-Item .env.compose.example .env.compose
# Edita .env.compose localmente y completa los valores requeridos.
docker compose --env-file .env.compose config --quiet
docker compose --env-file .env.compose up -d --build
docker compose --env-file .env.compose ps
```

La primera inicialización puede ejecutar migraciones administrativas y
configurar los roles limitados de la API y del consumidor de pagos. La API
normal se ejecuta con `EJECUTAR_MIGRACIONES=0`. Revisa la configuración y los
servicios antes de ejecutar comandos de inicio; no borres la base existente.
`docker compose down -v` elimina volúmenes del proyecto Compose y no debe
usarse si no se desea perder los datos que ese volumen contenga. No abras ni
reenvíes el puerto PostgreSQL a Internet.

La cuenta creada por el formulario queda en PostgreSQL. En este equipo la base
`gymcoach-db` usa un volumen Docker persistente: apagar la computadora o cerrar
el navegador no elimina la cuenta. No elimines el volumen ni el contenedor con
sus datos. Para iniciar sesión después, vuelve a levantar Docker y los
servicios; usa el nombre de usuario y la contraseña que registraste.

### Frontend

Desde otra terminal PowerShell:

```powershell
Set-Location .\frontend
Copy-Item .env.example .env
npm install
npm run dev -- --host 127.0.0.1
```

Abre [http://127.0.0.1:5173](http://127.0.0.1:5173). La variable
`VITE_API_URL` debe apuntar a la API, normalmente
`http://127.0.0.1:8080`. Para compilar y revisar estilo:

```powershell
npm run build
npm run lint
```

Para desarrollo directo del backend, configura `backend/.env` según
`backend/.env.example`, inicia PostgreSQL/Redis requeridos y ejecuta `go run .`
desde `backend/`. Nunca publiques `.env`, `.env.compose`, claves IA, claves de
firma, contraseñas ni tokens.

## Integraciones externas

### wger: catálogo de ejercicios

El navegador llama a GymCoach y la API GymCoach consulta wger; el navegador no
consume wger directamente. `GET /ejercicios/wger?q=...` busca ejercicios y un
entrenador puede importar uno con
`POST /ejercicios/wger/{id}/importar`. El backend conserva atribución/licencia,
evita duplicados y mantiene caché de búsqueda por seis horas.

### IA: Gemini, Groq o modo simulado

`POST /reservas/interpretar` requiere sesión. El modo `simulado` permite
desarrollo sin clave externa. Para seleccionar Gemini o Groq se configuran el
proveedor, la clave y el modelo en variables de entorno. Hay límites de uso y
tiempos de espera. No envíes datos personales, médicos o sensibles a un
proveedor externo. El asistente actual responde consultas conversacionales; la
generación y asignación automática de rutinas estructuradas aún no forma parte
de esta integración.

### Open Food Facts: alimentos

GymCoach consulta el endpoint v3 de producto mediante código de barras. No se
envían el nombre, correo, peso ni otros datos de la cuenta al proveedor. La
persona revisa los valores nutricionales y el tamaño de porción antes de
guardarlos. Los datos pueden estar incompletos o ser aportados por usuarios;
verifica la etiqueta del producto. Se muestra la atribución a Open Food Facts.

### MCP

El endpoint `/mcp` usa JSON-RPC y Bearer por cabecera. Expone herramientas para
listar/crear clientes y listar/crear rutinas, con permisos y propiedad tomados
de la sesión autenticada. No se acepta el JWT en la query de URL.

### Pagos simulados

La API crea órdenes; Redis transporta solicitudes y resultados; el consumidor
Go registra transacciones idempotentes y responde a la API. Se conservan solo
los últimos cuatro dígitos de tarjeta, y el flujo no cobra dinero real. DeUna
y efectivo crean órdenes pendientes con vencimiento, pero no tienen un
proveedor de pago externo conectado. Usa únicamente medios y datos ficticios
de prueba; nunca ingreses tarjetas reales.

### Avisos WebSocket

El frontend solicita un ticket mediante `POST /ws/ticket` con Bearer. Redis
guarda el hash del ticket durante 30 segundos y `/ws` lo consume una sola vez.
Se valida el origen; el JWT no viaja en la URL. Los avisos de cambio de estado
se dirigen al cliente dueño y los de creación de rutina a entrenadores, de
acuerdo con la lógica implementada.

## Seguridad y datos

- CORS se limita al origen definido por `ORIGEN_FRONT`; no usar `*` en
  producción.
- Login y registro: límite de 5 solicitudes por IP/minuto; embudo:
  30 por IP/minuto; tickets: 20 por usuario/minuto; órdenes de pago:
  5 por usuario/minuto. Los contadores actuales son por instancia.
- Las migraciones y permisos se separan de los roles de ejecución; API y pagos
  usan roles distintos sobre la misma base.
- Los mensajes de pago a Redis no necesitan el número completo de tarjeta.
- Los pagos son de demostración. No enviar tarjetas reales ni datos de pago
  productivos.
- Los perfiles y registros de usuarios se guardan en la base `gymcoach`.
  Restringe accesos y utiliza solo datos ficticios para pruebas y presentaciones.
- El token permanece en `sessionStorage`; evalúa riesgo de XSS antes de
  incorporar datos reales sensibles.
- El túnel de demostración solo publica la API local; no debe publicar
  PostgreSQL ni Redis.
- `/salud` indica que el proceso vive, no que todos sus servicios dependientes
  estén disponibles.
- Para producción faltan dominio/despliegue estable, WSS público comprobado,
  HSTS y CSP configurados para los dominios finales, y validación de
  disponibilidad de dependencias.

## Pruebas y estado conocido

Comandos de validación:

```powershell
# Desde backend
go test ./...
go vet ./...
go build ./...

# Desde frontend
npm run build
npm run lint
```

También se valida OpenAPI con Redocly usando
`backend/docs/openapi.yaml`. Los documentos previos registraban como aprobados
los comandos Go, build/lint frontend y validación Redocly; vuelve a ejecutarlos
después de cambios antes de una entrega.

El workflow de GitHub Actions ejecuta estas mismas comprobaciones del frontend
con `npm ci`, `npm run build` y `npm run lint`. Las pruebas Go tienen un límite
de 120 segundos para que una dependencia o prueba bloqueada produzca un fallo
visible en CI.

Para validar el recorrido integrado local, inicia primero PostgreSQL y Redis,
configura `backend/.env` y ejecuta la API y el consumidor de pagos. Después
ejecuta `backend/pruebas.sh http://localhost:8080` desde un entorno Bash con
`curl` y `jq`. Este recorrido comprueba autenticación, permisos, creación de
rutinas, transiciones de estado, actualización y eliminación lógica. No sustituye
la validación de un despliegue público ni las pruebas con proveedores externos.

El 7 de diciembre de 2026 se corrigió un error de registro: `Manejador.Rutas`
no asociaba los tokens de sesión al manejador, por lo que un registro válido
terminaba en HTTP 500. Se añadió una prueba de regresión, pasó
`go test ./internal/gymcoach -run '^TestRegistroEmiteTokenUsandoTokensDeRutas$'`,
se reconstruyó y reinició la API sin ejecutar migraciones, y `/salud` respondió
HTTP 200. El frontend local también respondió HTTP 200. El registro exitoso
inicia sesión automáticamente.

La página de revisión del Hito 3 documentaba como tareas aún por validar:
recorridos completos con PostgreSQL/Redis y consumidor de pagos, proveedores
IA reales, llamadas MCP contra datos locales y pruebas públicas de WSS.
No se deben confundir pruebas unitarias con pruebas integradas o despliegue.

## Hitos académicos

### Hito 1 · idea de negocio y diseño

- Definió GymCoach como producto para entrenadores personales, con clientes,
  objetivos generales y rutinas.
- Modeló las relaciones Entrenador 1:N Cliente y Cliente 1:N Rutina.
- Definió la máquina de estados `pendiente → en_progreso → completada` y
  separó responsabilidades por rol.
- Consideró adaptación local a Ecuador, experiencia móvil, pagos y privacidad.
- Preparó el modelo, boceto, guion de presentación y secuencia del caso de uso.
- Las pruebas y capturas reales pendientes en los primeros borradores no se
  trataron como evidencia ejecutada; los resultados posteriores se anotaron en
  los talleres correspondientes.

### Hito 2 · API, roles y demostración

- Implementó API REST, persistencia PostgreSQL, autenticación Bearer y
  autorización por rol.
- Las pruebas de demostración comprueban `401` sin sesión, login `200`,
  acceso autenticado `200`, rechazo del entrenador para cambiar estado `403`,
  transición válida `200` y transición prohibida `422`.
- Añadió pruebas automatizadas de rutas y reglas de dominio, el contrato
  OpenAPI y una colección Bruno.
- Durante la evolución posterior se añadió el vínculo real entre cuentas y
  perfiles y se reforzó el filtro por propietario.
- Las credenciales de demostración que aparecen en los materiales académicos
  son ficticias y solo para desarrollo. No usarlas en producción.

### Hito 3 · integración y producto web

- Integró registro y embudo, GraphQL, catálogo wger, pagos asíncronos, IA,
  servidor MCP, frontend y notificaciones.
- El servicio de pagos incorpora idempotencia, vencimientos y cancelación de
  órdenes; continúa siendo una simulación.
- El frontend contiene espacios por rol, rutinas, ejercicios, progreso,
  pagos simulados, consultas IA y avisos.
- La revisión de requisitos separa lo implementado en código de lo que
  requiere pruebas en servicios o entornos reales.
- Los planes iniciales de trabajo del Hito 3 se consolidan aquí como historia;
  la revisión de requisitos y los resultados más recientes prevalecen frente a
  sus listas de pendientes antiguas.

## Talleres

### Taller 10 · DTO, sqlc y persistencia

- Añadió consultas sqlc para leer rutinas y cambiar estado con una escritura
  condicional, evitando sobrescribir cambios concurrentes.
- Introdujo DTO de entrada/salida para que los modelos de GORM no fueran el
  contrato JSON de la API ni expusieran campos internos.
- Conservó GORM para persistencia no cubierta por sqlc.
- Documentó migraciones transaccionales y actualizaciones atómicas.
- Se registró una matriz de seis peticiones de autenticación y transición; el
  registro histórico aclara que ciertas verificaciones manuales debían
  repetirse contra la revisión final.

### Taller 11 · Docker y Compose

- Preparó una imagen multi-etapa Go con ejecución mínima Distroless `nonroot`
  y usuario no privilegiado.
- Añadió `.dockerignore` para excluir secretos y `.git`, dejando disponible la
  plantilla `.env.example`.
- Probó API en contenedor y guardó evidencias de tamaño, capas, contexto,
  usuario y logs.
- Diseñó Compose con healthcheck, red/servicios, configuración por variables y
  persistencia; en el entorno de este taller también se probó una base aislada
  para evitar modificar la PostgreSQL existente.
- Registró diferencias de Windows y puertos ocupados sin detener procesos
  ajenos. El registro histórico distingue sus resultados de la configuración
  Compose posterior que usa la base existente `gymcoach`.

### Taller 12 · seguridad HTTP y privilegios mínimos

- Auditó consultas y confirmó el uso de parámetros en GORM/sqlc para los
  valores de filtros e identificadores.
- Configuró CORS para un origen concreto y añadió pruebas de origen permitido,
  rechazado y preflight.
- Aplicó cinco intentos de login por IP/minuto y comprobó el rechazo `429`.
- Separó tareas de migración/administración del rol operativo `gymcoach_api`,
  con permisos mínimos por tabla y secuencias.
- Documentó que CORS no reemplaza autenticación y que no se deben confiar
  cabeceras de proxy no configuradas.

### Taller 13 · WebSocket y notificaciones

- Añadió una interfaz de avisos en la aplicación y un adaptador WebSocket con
  entrega por identidad/perfil y rol.
- En la etapa inicial del taller `/ws` usaba token y origen validados; en la
  evolución posterior se reemplazó el JWT en URL por tickets Bearer de un solo
  uso con hash en Redis y vencimiento de 30 segundos.
- Mantuvo las reglas de negocio: el cliente dueño recibe avisos de cambio de
  estado; entrenadores reciben avisos de nuevas rutinas según rol.
- Añadió pruebas para autorización, origen, entrega selectiva, varias
  conexiones, desconexión y concurrencia.
- La documentación histórica identifica evidencias manuales de navegador y
  algunos recorridos integrados como actividades distintas de las pruebas
  unitarias.

## Despliegue y demostración

### Estado de Render

[render.yaml](render.yaml) es una plantilla, no un despliegue efectuado.
Describe API, consumidor de pagos y frontend estático; no crea PostgreSQL ni
Redis. API y consumidor están configurados con planes de pago. Antes de
aplicarlo hay que aprobar costos y resolver conectividad segura a la base
existente y a Redis. No ejecutar el Blueprint por accidente.

### Túnel local temporal

Se probó Cloudflare Quick Tunnel hacia `http://127.0.0.1:8080` y
`/salud` respondió HTTP 200. El túnel se detuvo y no existe una URL pública
activa garantizada. Al volver a iniciarlo, el enlace normalmente cambia; la
computadora, la API, las dependencias e Internet deben permanecer activos.
El túnel publica solo la API, no PostgreSQL ni Redis.

PowerShell:

```powershell
& "C:\Program Files (x86)\cloudflared\cloudflared.exe" tunnel --url http://127.0.0.1:8080
```

Usa solo cuentas ficticias durante la demostración. No abras el puerto 5432
del PostgreSQL en el router. La red de una universidad puede bloquear el
túnel; no cambies `127.0.0.1` por la IP de esa red para resolverlo.

## Estructura del repositorio

```text
backend/
  main.go                 composición de servicios y servidor Go
  internal/config/        variables de entorno
  internal/gymcoach/      rutas, casos de uso, dominio y repositorios
  internal/sesion/        JWT, autenticación y roles
  pagos/                  consumidor asíncrono de pagos simulados
  db/                     esquema y consultas sqlc
  compose.yaml            servicios locales
  docs/openapi.yaml       contrato HTTP
  docs/api.html           referencia renderizada de OpenAPI
frontend/
  src/                    aplicación React/TypeScript
  package.json            comandos y dependencias del cliente
render.yaml               plantilla de despliegue no aplicada
README.md                 documentación unificada del proyecto
```

Los documentos Markdown de hitos y talleres se consolidaron en este archivo.
Se conservan los artefactos no Markdown que forman parte de la implementación
o de las evidencias, como el contrato OpenAPI, archivos de configuración,
presentaciones y capturas.
