# GymCoach

**Hilo Servidor · ULEAM · Período 2026-2**
API SaaS para que entrenadores personales administren clientes y rutinas de gimnasio.

## Integrantes

| Integrante | Usuario de GitHub | Paralelo |
| --- | --- | --- |
| Capa Vargas Renato David | Renato-capa | Servidor Web A |
| Burgos Macias Adrian Omar | adrian03 | Servidor Web A |

## Requisitos

- Go compatible con la versión indicada en `go.mod`.
- PostgreSQL 16.
- Node.js 20 o superior para validar y generar la documentación OpenAPI.
- Bash, `curl` y `jq` para ejecutar `pruebas.sh`.

## Configuración y ejecución

1. Cree una base de datos llamada `gymcoach`.
2. Copie `.env.example` a `.env`, reemplace `CLAVE_FIRMA` por un secreto aleatorio largo y ajuste `DATABASE_URL` si su configuración local es distinta.
3. Inicie el servidor:

```bash
go run .
```

El servidor escucha en `http://localhost:8080` y crea las tablas necesarias. Los datos y usuarios ficticios se cargan solo cuando `CARGAR_DATOS_DEMO=1`.

### Variables de entorno

La aplicación carga las variables de `.env` al iniciar. Configure:

| Variable | Propósito | Valor local de referencia |
| --- | --- | --- |
| `DATABASE_URL` | Conexión a PostgreSQL. | `postgres://usuario:contraseña@localhost:5432/gymcoach?sslmode=disable` |
| `CLAVE_FIRMA` | Secreto para firmar los tokens de sesión. | Use un valor aleatorio propio; no publique el valor real. |
| `PUERTO` | Puerto HTTP de la API. | `8080` si no se define. |
| `TIEMPO_ESPERA_SEGUNDOS` | Tiempo máximo de espera de las peticiones. | `5` si no se define. |
| `ORIGEN_FRONT` | Origen autorizado para CORS y WebSocket. | `http://localhost:5173` si no se define. |
| `PROXIES_CONFIABLES` | Lista opcional de IP/CIDR de proxies autorizados para leer `X-Forwarded-For`. | Vacío; se usa la IP del socket. |
| `CARGAR_DATOS_DEMO` | Carga perfiles, rutinas y cuentas ficticias cuando vale `1`. | Desactivado si no se define. |

PostgreSQL debe estar iniciado y accesible en el puerto indicado por
`DATABASE_URL` antes de ejecutar `go run .`. Si la conexión falla, revise el
servicio de PostgreSQL, el nombre de la base, el usuario, la contraseña y el
puerto. No comparta ni suba `.env`; el archivo de ejemplo no debe contener
credenciales reales.

Este proyecto reutiliza el PostgreSQL existente `gymcoach-db`; no ejecute un
`docker run` para crear otro servidor o base. Si el contenedor existente no está
disponible, deténgase y confirme antes de aprovisionar otro.

No reutilice las credenciales de ejemplo fuera de una máquina local. El archivo `.env` está excluido del repositorio.
Para preparar la publicación HTTPS y configurar proxies confiables, consulte
[docs/despliegue.md](docs/despliegue.md).

### Compose local con PostgreSQL existente

`compose.yaml` reutiliza el contenedor PostgreSQL `gymcoach-db` en `host.docker.internal:5432`;
no crea otro servidor PostgreSQL. Inicie ese contenedor antes de Compose y copie
`.env.compose.example` a `.env.compose`. Configure `POSTGRES_USER` y
`POSTGRES_PASSWORD` con las credenciales existentes del contenedor y mantenga
`POSTGRES_DB=gymcoach`.
El puerto publicado de la API queda limitado a `127.0.0.1`; el túnel temporal
puede llegar a la API local sin publicar el puerto de la API en la red local.

Desde `backend/`, ejecute:

```bash
docker start gymcoach-db
docker compose --env-file .env.compose up -d --build
```

La migración amplía la base `gymcoach` existente. El servicio de pagos guarda
su tabla `pagos_transacciones` en esa misma base, con un usuario PostgreSQL
restringido a sus tablas; no se crea otra base ni otro servidor. No se copian
datos ni se elimina el volumen existente. `docker compose down` detiene los
servicios de la aplicación, pero no el contenedor `gymcoach-db`.

## API disponible

Todas las respuestas JSON correctas usan la envoltura `ok` y `datos`; los errores usan `ok` y `error`.
Se limitan login/registro a 5 solicitudes por IP/minuto, embudo a 30 por IP/minuto,
emisión de tickets a 20 por usuario/minuto y órdenes de pago a 5 por
usuario/minuto. Los contadores son por instancia.

| Método y ruta | Función |
| --- | --- |
| `POST /login` | Público. Recibe `usuario` y `clave`; entrega un token Bearer. |
| `GET /clientes` | Solo entrenador. Lista clientes con entrenador y rutinas; admite filtro `?estado=`. |
| `POST /clientes` | Solo entrenador. Crea un cliente asociado a un entrenador existente. |
| `GET /rutinas` | Solo entrenador. Lista rutinas con su cliente; admite filtro `?estado=`. |
| `GET /mis/rutinas` | Solo cliente. Lista rutinas asociadas a su perfil autenticado. |
| `POST /rutinas` | Solo entrenador. Crea una rutina en estado `pendiente`. |
| `GET /rutinas/{id}` | Requiere sesión. Solo consulta una rutina propia o asignada al entrenador. |
| `PUT /rutinas/{id}` | Solo entrenador. Actualiza datos de la rutina; no cambia el estado. |
| `PATCH /rutinas/{id}` | Solo cliente. Cambia el estado siguiendo la máquina de estados; transición inválida responde 422. |
| `DELETE /rutinas/{id}` | Solo entrenador. Elimina lógicamente una rutina. |

### Entrenamiento detallado

GymCoach también permite administrar ejercicios y rendimiento:

| Método y ruta | Función |
| --- | --- |
| `GET /ejercicios` | Lista el catálogo por categoría o nivel. |
| `POST /ejercicios` | Solo entrenador. Crea un ejercicio y su guía. |
| `GET /ejercicios/wger?q=press` | Requiere sesión. Busca en el catálogo público de wger. |
| `POST /ejercicios/wger/{id}/importar` | Solo entrenador. Importa al catálogo local y conserva atribución/licencia. |
| `GET /rutinas/{id}/ejercicios` | Consulta los ejercicios prescritos a una rutina propia o asignada al entrenador. |
| `POST /rutinas/{id}/ejercicios` | Solo entrenador. Asigna series, repeticiones, RPE y descanso. |
| `POST /rutinas/{id}/resultados` | Solo cliente. Registra el trabajo realizado. |
| `GET /clientes/{id}/progreso` | Solo entrenador. Consulta el historial de resultados. |
| `GET /salud` | Público. Indica que la API está disponible. |
| `POST /ordenes-pago` | Solo cliente. Encola una orden de pago para procesamiento asíncrono. |
| `GET /ordenes-pago` | Solo cliente. Lista las órdenes del cliente autenticado. |
| `POST /ordenes-pago/{id}/cancelar` | Solo el cliente propietario. Cancela una orden pendiente; no se reactiva con respuestas tardías. |
| `POST /ws/ticket` | Requiere Bearer. Emite un ticket WebSocket de un solo uso, válido por 30 segundos. |
| `GET /ws?ticket=...` | Handshake WebSocket; requiere el ticket y el origen autorizado. No acepta JWT en la URL. |
| `POST /graphql` | Solo entrenador. Ejecuta consultas de reportes; requiere migraciones y datos para devolver resultados reales. |
| `POST /reservas/interpretar` | Requiere sesión. Interpreta texto mediante el proveedor IA configurado. |
| `GET, POST /mcp` | Endpoint JSON-RPC para las herramientas MCP; requiere `Authorization: Bearer`. JWT en query se rechaza. |

La secuencia permitida es `pendiente → en_progreso → completada`. Cada token se vincula a un perfil y las consultas de clientes, rutinas y progreso se limitan al propietario correspondiente. Los usuarios `ana` / `ana-2026` (cliente) y `luis` / `luis-2026` (entrenador) son credenciales ficticias; habilite la carga solo para desarrollo mediante `CARGAR_DATOS_DEMO=1`. Antes de producción aún se requieren registro y recuperación de cuenta, despliegue HTTPS y credenciales reales seguras.

La búsqueda de ejercicios usa el catálogo público de [wger](https://wger.de/).
Por ejemplo, `GET /ejercicios/wger?q=sentadilla` busca ejercicios y
`POST /ejercicios/wger/9/importar` los copia a la base local para poder asignarlos a
rutinas. La búsqueda devuelve hasta 50 coincidencias y el catálogo externo se
conserva en caché durante seis horas; la
importación repetida no duplica el registro. Se elige primero la traducción
española disponible y, si falta, la inglesa. wger no provee nivel de dificultad,
por lo que los importados reciben el nivel predeterminado del proyecto
(`principiante`). Los ejercicios importados incluyen sus datos de atribución y
licencia; consérvelos al mostrarlos o redistribuirlos. La API y las traducciones
están documentadas en [wger API](https://wger.readthedocs.io/en/latest/api/api.html).
No se importan imágenes porque sus datos de licencia y atribución son específicos
por imagen y requieren un mapeo separado.

### Pagos, IA y MCP

Los pagos con tarjeta se guardan como órdenes en la API y se procesan de forma
asíncrona mediante Redis y el consumidor independiente de `pagos/`. También se
puede crear una orden DeUna (vence en 24 horas) o efectivo (vence en 2 horas);
ambas quedan pendientes hasta vencer o cancelarse, sin una pasarela externa
conectada. Use solo las tarjetas de prueba documentadas en [docs/pagos.md](docs/pagos.md);
no se efectúan cobros reales. Redis recibe únicamente los últimos cuatro dígitos
y el resultado simulado, nunca el número completo. La interfaz local se
encuentra en [docs/pagos/](docs/pagos/).

La IA usa `IA_PROVEEDOR=simulado` por defecto. Para Gemini o Groq configure el
proveedor y su clave correspondiente (`GEMINI_API_KEY` o `GROQ_API_KEY`). El
endpoint MCP expone herramientas de lectura y modificación de clientes/rutinas
con el alcance del perfil autenticado.

Las respuestas de rutinas y clientes usan DTOs de la API, no serializan los
modelos completos de GORM ni incluyen sus marcas de tiempo internas. La ruta
`GET /clientes` incluye los datos del entrenador y una lista de rutinas;
`PUT /rutinas/{id}` no acepta `estado` (use `PATCH` para cambiarlo).

## Transacciones de base de datos

La migración de datos antiguos se ejecuta dentro de una transacción GORM en
`internal/gymcoach/migracion.go`. La preparación de clientes y rutinas —incluidos
los valores predeterminados y las relaciones que falten— se confirma en conjunto
si todas las operaciones terminan correctamente. Si una operación falla, se
devuelve el error y PostgreSQL revierte los cambios de esa migración.

El cambio de estado de una rutina usa una estrategia distinta: sqlc ejecuta un
`UPDATE` atómico condicionado por el estado actual (`estado = estado_actual`) y
por la rutina no eliminada. Así se detecta si otra petición modificó el estado
entre la lectura y la escritura; si no se actualiza ninguna fila, el servicio
responde con conflicto en lugar de sobrescribir el cambio concurrente. Esta
operación no envuelve la lectura y la escritura en una transacción explícita.

## Pruebas

```bash
go test ./...
```

El script `pruebas.sh` ejecuta comprobaciones contra `localhost:8080`, inicia sesión con los usuarios ficticios y verifica los códigos HTTP y la transición de estado. El contrato OpenAPI está en [docs/openapi.yaml](docs/openapi.yaml).

Para validar y regenerar la documentación del contrato:

```bash
npx @redocly/cli@1.34.24 lint docs/openapi.yaml --format=stylish
npx @redocly/cli@1.34.24 build-docs docs/openapi.yaml -o docs/api.html
```

Se fija la versión de Redocly CLI para que la documentación generada conserve
el renderizador Redoc 2 usado por `docs/api.html`.

Las credenciales `ana` / `ana-2026` y `luis` / `luis-2026` son ficticias y solo sirven para pruebas locales.

## Hito 1

- [Ficha del negocio](docs/hito1_ficha_del_negocio.md)
- [Addendum técnico](docs/hito1_addendum.md)
- [Presentación en PowerPoint](docs/hito1_presentacion.pptx)
- [Presentación en PDF](docs/hito1_presentacion.pdf)
- [Guion de diapositivas](docs/hito1_presentacion.md)
- [Decisiones de arquitectura](docs/decisiones.md)

## Hito 2

- [Hoja de demostración](docs/hito2_hoja.md)
- [Colección Bruno](docs/hito2_bruno/)
- [Capturas de respaldo](docs/hito2_capturas/)
- [Contrato OpenAPI](docs/openapi.yaml), validado con Redocly CLI 1.34.24.

La guía de `docs/hito2_bruno/` explica cómo preparar los tokens, crear una rutina nueva y guardar su id en `rutina_id`. La secuencia de demostración usa Ana para probar el permiso por rol y el cambio de estado. No reemplaces las capturas por ejemplos: guarda respuestas reales de tu servidor y la salida real de `go test ./...`.

## Estructura

```text
main.go                          → configuración de servidor, PostgreSQL y rutas
internal/config/                 → carga de variables de entorno
internal/gymcoach/               → manejadores HTTP, modelos, migraciones y pruebas
internal/gymcoach/dominio/        → entidades y reglas de negocio sin HTTP
internal/gymcoach/aplicacion/     → casos de uso y DTOs de la API
internal/gymcoach/repositorio/    → persistencia GORM/sqlc de Rutinas
db/                               → esquema y consultas de sqlc
internal/respuesta/              → formato JSON compartido para respuestas
docs/hito1_ficha_del_negocio.md  → ficha del Hito 1
docs/hito1_addendum.md           → addendum técnico del Hito 1
docs/openapi.yaml                → contrato de la API
```
