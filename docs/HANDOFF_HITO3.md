# Estado y continuación del Hito 3

## Funcionalidades presentes en el código

- API de clientes, rutinas y entrenamiento con autorización por perfil propietario.
- Catálogo de ejercicios, asignaciones y registro de resultados.
- GraphQL para entrenadores autenticados.
- Interpretación de texto mediante Gemini, Groq o proveedor simulado, con límite por usuario.
- Endpoint MCP JSON-RPC con herramientas de clientes y rutinas.
- Pagos asíncronos mediante Redis y el consumidor independiente de `pagos/`, con idempotencia y pasarela simulada.
- Interfaz local de demostración y contrato de pago en [docs/pagos/](pagos/) y [docs/pagos.md](pagos.md).
- CI con formato Go, OpenAPI, pruebas, vet, build y `govulncheck`.

La IA queda configurada en modo simulado para el desarrollo local. El flujo de
pagos usa tarjetas de prueba y no realiza cobros reales.

## Estado actual de la integración

La rama `taller13` está integrando los avances de `main` para resolver los
conflictos del PR #6 sin reemplazar los pagos, entrenamiento ni otros módulos
que ya existían en `main`. El merge continúa local y sin commit; el PR aún no
está actualizado ni fusionado. No se debe cambiar la autoría de commits
existentes.

El árbol combinado todavía no ha superado las pruebas. El proyecto requiere Go
1.27.4, pero el entorno local disponible es Go 1.27.0 y la descarga automática
de la versión requerida no concluyó.

## Pendiente antes de actualizar el PR

1. Ejecutar `go test ./...`, `go vet ./...` y `go build ./...` con Go 1.27.4.
2. Validar las migraciones, permisos y flujo de pagos en PostgreSQL/Compose, en una base nueva y una existente.
3. Actualizar y validar el contrato OpenAPI y la documentación generada para las rutas añadidas por esta integración.
4. Revisar `git diff --check`, los marcadores de conflicto y el estado del merge.
5. Crear el commit de integración y actualizar el PR #6 solo después de superar las comprobaciones.

## Pendiente del Hito 3

- Crear el cliente web completo en `cliente/` con vistas para entrenador y cliente, estados de carga/vacío/error, privacidad, cupón y etiquetas Open Graph. La demostración `docs/pagos/` no reemplaza esta interfaz.
- Preparar despliegue HTTPS para API, pagos, MCP y cliente; restringir CORS al dominio de publicación.
- Completar evidencias: publicación y analítica, pruebas P1–P5 con consentimiento, SUS, resultados y esquema SQL final.
- Cuando se publique el pedido del cambio de cliente, preparar primero `docs/hito3/prediccion.md` y realizar esa tarea en su rama y PR propios.

## Comandos de validación

```powershell
go test ./...
go vet ./...
go build ./...
npx @redocly/cli@1.34.24 lint docs/openapi.yaml --format=stylish
npx @redocly/cli@1.34.24 build-docs docs/openapi.yaml -o docs/api.html
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```
