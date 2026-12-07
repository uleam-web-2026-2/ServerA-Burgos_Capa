# GymCoach · Hoja del Hito 3

> Hoja de planificación inicial; sus estados de pagos, GraphQL, IA y MCP han
> quedado desactualizados. Para el estado vigente, consultar
> [la revisión de requisitos](hito3/revision-requisitos.md).

## 1. Direcciones y acceso

| Recurso | Dirección actual |
|---|---|
| API local | `http://localhost:8080` |
| API pública | Pendiente de despliegue |
| Microservicio de pagos | Pendiente |
| Cliente web | Pendiente |
| Servidor MCP | Pendiente |
| Contrato publicado | Pendiente |

Usuarios ficticios locales:

| Usuario | Rol | Uso |
|---|---|---|
| `luis` / `luis-2026` | Entrenador | Diseñar rutinas, registrar ejercicios y revisar progreso |
| `ana` / `ana-2026` | Cliente | Ejecutar rutinas y registrar resultados |

La petición principal de progreso es `PATCH /rutinas/{id}` con `{"estado":"en_progreso"}`.

## 2. El producto para entrenadores personales

GymCoach permite:

- registrar clientes y objetivos;
- crear rutinas de varios días;
- administrar un catálogo de ejercicios;
- asignar series, repeticiones, RPE, descanso y notas;
- registrar el rendimiento real del cliente;
- revisar historial de peso, repeticiones y sensación;
- publicar avisos cuando una rutina cambia de estado.

## 3. Matriz rol × ruta

| Ruta | Sin sesión | Cliente | Entrenador |
|---|---:|---:|---:|
| `GET /salud` | Permitido | Permitido | Permitido |
| `POST /login` | Permitido | Permitido | Permitido |
| `GET /clientes` | 401 | 403 | Permitido |
| `POST /clientes` | 401 | 403 | Permitido |
| `GET /ejercicios` | 401 | Permitido | Permitido |
| `POST /ejercicios` | 401 | 403 | Permitido |
| `GET /rutinas` | 401 | 403 | Permitido |
| `POST /rutinas` | 401 | 403 | Permitido |
| `GET /rutinas/{id}` | 401 | Permitido | Permitido |
| `PUT /rutinas/{id}` | 401 | 403 | Permitido |
| `PATCH /rutinas/{id}` | 401 | Permitido | 403 |
| `DELETE /rutinas/{id}` | 401 | 403 | Permitido |
| `GET /rutinas/{id}/ejercicios` | 401 | Permitido | Permitido |
| `POST /rutinas/{id}/ejercicios` | 401 | 403 | Permitido |
| `POST /rutinas/{id}/resultados` | 401 | Permitido | 403 |
| `GET /clientes/{id}/progreso` | 401 | 403 | Permitido |

## 4. Modelado de ejercicios

Un ejercicio contiene nombre, descripción, categoría, nivel, URL opcional de video y una guía textual.

Una asignación a rutina contiene día de entrenamiento, series, repeticiones, rango RPE, descanso y notas.

Un resultado contiene series completadas, repeticiones realizadas, peso, RPE percibido, sensación y notas.

## 5. Pagos

Implementado como consumidor separado en `pagos/`, con idempotencia y una
simulación de tarjeta. Comparte la base PostgreSQL `gymcoach`; no requiere otra
base. Solo almacena los últimos cuatro dígitos y no publica el número completo
de tarjeta en Redis.

## 6. WebSocket

`POST /ws/ticket` exige sesión y emite un ticket temporal de un solo uso.
`GET /ws?ticket=<ticket>` consume el ticket y envía JSON con `tipo`, `id` y
`estado`. El JWT no viaja en la URL; los avisos `estado_cambiado` llegan al
usuario dueño de la rutina.

## 7. GraphQL

Pendiente: crear `docs/esquema.graphql`, endpoint `/graphql`, autenticación por rol y reportes de progreso.

## 8. IA y MCP

Pendiente:

- una función de negocio que genere recomendaciones a partir de rendimiento;
- adaptadores Gemini y Groq seleccionados por variable de entorno;
- herramientas MCP para consultar clientes, rutinas y progreso;
- una herramienta MCP que registre o cambie datos respetando los permisos.

## 9. Pruebas con usuarios

Pendiente. Deben realizarse cinco pruebas reales P1–P5, con consentimiento, tareas, tiempos, SUS y cambios documentados.

## 10. Embudo

Pendiente. Crear publicación, analytics de tercero, cupón `data-cupon`, tabla de origen/registro/completado y evidencias externas.
