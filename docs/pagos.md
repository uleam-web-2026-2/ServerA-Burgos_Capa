# Fase 2 · pagos desacoplados

## Contrato

- `POST /pagos` y `POST /pagos/cobrar` requieren una sesión Bearer con rol
  entrenador.
- La clave idempotente puede enviarse en `Idempotency-Key`,
  `X-Idempotency-Key` o `clave_idempotente` del cuerpo.
- El cuerpo acepta `monto`/`monto_usd` como número decimal o `monto_cents`
  como entero. La moneda admitida por el MVP es `USD`.
- Una clave nueva devuelve `202` y crea el pago junto con `cobro_pedido` en una
  única transacción PostgreSQL.
- Repetir la misma clave con los mismos datos devuelve `200` y no crea otro
  mensaje ni otro cobro.
- Reutilizar una clave con datos distintos devuelve `409`.
- `GET /pagos` lista los pagos propios y `GET /pagos/{clave}` consulta uno.

## Componentes

- `internal/pagos/modelos.go`: entidades persistidas.
- `internal/pagos/repositorio.go`: transacción de solicitud y cola.
- `internal/pagos/consumidor.go`: procesamiento separado y reintentos.
- `internal/pagos/manejador.go`: transporte HTTP.
- `cmd/pagos-consumidor/main.go`: proceso worker independiente.
- `docs/pagos/index.html`: interfaz local mínima.

## Estados

`pendiente -> procesando -> pagado`. Después de tres intentos fallidos pasa a
`fallido`. El reintento usa esperas de 2, 4 y 8 segundos.

## Proveedor

El MVP usa `ProveedorSimulado`: no se cobra dinero real ni se guarda una clave
externa. Para integrar una pasarela real se implementa `pagos.Proveedor` y se
inyecta desde el worker, sin cambiar el contrato de cola.

## Ejecución local

Inicie la API y el consumidor. El ejemplo usa Docker Compose:

```bash
docker compose --env-file .env.compose up -d postgres migracion permisos-api api consumidor-pagos
```

La interfaz local está en `docs/pagos/index.html`; inicia primero sesión en
`POST /login`, pega el token Bearer y usa una clave distinta para cada pago.
