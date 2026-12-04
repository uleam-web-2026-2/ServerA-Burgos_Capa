# Estado y continuación del Hito 3

## Qué quedó realizado

### Modelo de entrenador personal

Se amplió el dominio con:

- `Ejercicio`: catálogo con nombre, descripción, categoría, nivel, video y guía.
- `RutinaEjercicio`: ejercicio asignado a una rutina con día, series, repeticiones, RPE, descanso y notas.
- `ResultadoEntrenamiento`: carga realizada, repeticiones, series, RPE, sensación y notas del cliente.
- Cuentas vinculadas a perfiles por ID, con validación del rol y del perfil en los JWT.
- Autorización de rutinas/clientes/resultados por el entrenador o cliente propietario.
- Avisos WebSocket aislados por ID de cliente/entrenador, sin difusión a entrenadores ajenos.
- Restricciones de dominio para nivel, carga, RPE, día, series, repeticiones y descanso.
- Límite de 1 MiB y rechazo de JSON extra/desconocido en los cuerpos de la API y el login.
- Go actualizado a 1.27.4 tras detectar vulnerabilidades corregidas en la biblioteca estándar; `govulncheck` no reportó vulnerabilidades alcanzables con esa versión.

Los archivos principales son:

- [modelos.go](/C:/Users/USUARIO/ServerA-Burgos_Capa/internal/gymcoach/dominio/modelos.go)
- [manejadores.go](/C:/Users/USUARIO/ServerA-Burgos_Capa/internal/gymcoach/manejadores.go)
- [semilla.go](/C:/Users/USUARIO/ServerA-Burgos_Capa/internal/gymcoach/semilla.go)
- [schema.sql](/C:/Users/USUARIO/ServerA-Burgos_Capa/db/schema.sql)

También se añadió:

- `GET /salud`.
- `GET /ejercicios`.
- `POST /ejercicios`.
- `GET /rutinas/{id}/ejercicios`.
- `POST /rutinas/{id}/ejercicios`.
- `POST /rutinas/{id}/resultados`.
- `GET /clientes/{id}/progreso`.

El proyecto pasó `go test ./...` y `go vet ./...` después de estos cambios. Falta validar los cambios de migración contra PostgreSQL/Compose.

### Organización documental

- [Hoja del Hito 3](/C:/Users/USUARIO/ServerA-Burgos_Capa/docs/hito3_hoja.md).
- Carpeta [docs/hito3/](/C:/Users/USUARIO/ServerA-Burgos_Capa/docs/hito3).
- CI comprueba formato de Go en los archivos modificados, lint de OpenAPI, build, pruebas, vet y `govulncheck` con versión fijada.
- Contrato OpenAPI ampliado para ejercicios, asignaciones, resultados y progreso; `docs/api.html` regenerado.

## Qué falta implementar

Trabajar en este orden:

1. Validar las migraciones y permisos contra PostgreSQL/Compose.
   - Probar una base nueva y una base existente.
   - Ejecutar la API como `gymcoach_api` y confirmar los permisos mínimos.
   - Verificar relaciones/checks de `usuarios`, catálogo, asignaciones y resultados.

2. Crear `pagos/`.
   - Proyecto Go propio y `Dockerfile`.
   - Base o esquema propio.
   - Tabla de pedidos/pagos pendientes.
   - Clave única de idempotencia.
   - Colas o tabla de pendientes.
   - Tarjetas aprobada/rechazada indicadas por el Hito 3.
   - `GET /salud`.

3. Cambiar el estado pagado.
   - La API principal escribe un mensaje pendiente, no llama HTTP a pagos.
   - Pagos responde por cola o tabla.
   - La API aplica el estado respetando su máquina de estados.
   - Añadir prueba `TestCriterio...` o prueba de idempotencia con nombre exigido por la hoja.

4. Crear GraphQL.
   - `docs/esquema.graphql`.
   - Endpoint `POST /graphql`.
   - Al menos dos consultas usadas por el cliente.
   - Sin token = 401; otro rol = 403.
   - Límite de profundidad 8 o menor.

5. Agregar IA.
   - Interfaz `Modelo`.
   - Adaptadores Gemini y Groq.
   - Variable de entorno para seleccionar proveedor.
   - Recomendación concreta basada en rutinas y resultados.
   - Timeout menor de 15 segundos.
   - Límite de llamadas por usuario.

6. Agregar MCP.
   - Transporte Streamable HTTP publicado.
   - Mínimo tres herramientas.
   - Al menos una herramienta de consulta y una de modificación.
   - Token por header o query.
   - Llamadas a casos de uso, nunca a GORM/sqlc directamente.
   - Logs JSON con herramienta, usuario y resultado.

7. Crear `cliente/`.
   - Elegir web para simplificar publicación.
   - Pantallas para entrenador y cliente.
   - Carga, vacío y error en todas las pantallas.
   - Aviso de privacidad.
   - Analítica de tercero.
   - Cupón con `data-cupon`.
   - Etiquetas Open Graph.

8. Completar seguridad y publicación.
   - HTTPS para API, pagos, MCP y cliente.
   - CORS solo con el dominio público.
   - Confirmar 429 de login.
   - No secretos en Git.
   - Ejecutar el perfil de permisos PostgreSQL en Compose y validar las migraciones de restricciones.
   - Ejecutar gitleaks y `govulncheck`.

9. Completar evidencias.
   - Publicar en una red social y guardar enlace/capturas.
   - Ejecutar P1–P5 con consentimiento.
   - Guardar tabla obligatoria, SUS y problema/cambio.
   - Guardar analítica y estadísticas externas.
   - Crear `docs/hito3/esquema.sql`.

10. Preparar el cambio anunciado.
   - Esperar el pedido publicado el domingo 6.
   - Crear primero `docs/hito3/prediccion.md` en commit propio.
   - Implementar en `cambio-del-cliente`.
   - Abrir pull request hacia `main`.
   - Añadir contratos y pruebas `TestCriterio<n>`.

## Comandos de validación

```powershell
cd C:\Users\USUARIO\ServerA-Burgos_Capa
$goFiles = git diff HEAD --name-only -- '*.go'
if ($goFiles) { gofmt -w $goFiles }
go test ./...
go vet ./...
npx @redocly/cli@1.34.24 lint docs/openapi.yaml --format=stylish
npx @redocly/cli@1.34.24 build-docs docs/openapi.yaml -o docs/api.html
go build ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

## Nota de continuidad

El contrato OpenAPI ya fue ampliado y regenerado. Próximo paso: validar migraciones, permisos y flujos completos contra PostgreSQL/Compose, y luego agregar pruebas de integración. Después implementar pagos; a continuación GraphQL, IA y MCP; por último publicar el cliente y levantar las evidencias reales.
