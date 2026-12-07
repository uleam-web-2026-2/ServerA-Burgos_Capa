# Pagos desacoplados

## Contrato

- `POST /ordenes-pago` y `GET /ordenes-pago` requieren una sesión Bearer con rol
  cliente.
- La solicitud incluye `plan`, `monto_centavos`, `cupon` opcional y
  `metodo_pago` (`tarjeta`, `deuna` o `efectivo`). Si se omite el medio, se
  conserva `tarjeta` por compatibilidad.
- La tarjeta requiere 16 dígitos y solo se usa con el medio `tarjeta`. Los
  medios DeUna y efectivo no aceptan número de tarjeta. La API solo conserva
  los últimos cuatro dígitos; el mensaje de Redis lleva esos cuatro dígitos y
  el resultado de simulación, nunca el número completo.
- La API registra una orden en PostgreSQL y publica el cobro en Redis. Devuelve
  `202` mientras el consumidor independiente procesa una tarjeta.
- El consumidor simula la pasarela y publica el resultado; la API actualiza el
  estado de la orden y puede notificar al cliente por WebSocket.
- La clave idempotente se genera para cada orden y el consumidor garantiza que
  una repetición del mensaje no produzca un segundo cobro.
- DeUna vence 24 horas después de crear la orden; efectivo vence en 2 horas.
  Una tarea de la API marca las órdenes vencidas y las consultas de pagos
  procesan vencimientos antes de devolver resultados.
- `POST /ordenes-pago/{id}/cancelar` permite cancelar una orden pendiente del
  cliente propietario. Resultados de tarjeta que lleguen después de cancelar
  no pueden reactivar la orden. No se conecta una pasarela real para DeUna o
  efectivo; esas órdenes se mantienen pendientes hasta vencer o cancelarse.

## Componentes

- `internal/gymcoach/aplicacion/pagos.go`: caso de uso y contratos de cola.
- `internal/gymcoach/repositorio/pagos.go`: órdenes PostgreSQL y colas Redis.
- `pagos/`: consumidor de cobros independiente y pasarela simulada.
- `compose.yaml`: servicios de API y pagos, Redis, migraciones separadas y
  permisos mínimos para las bases.
- `docs/pagos/index.html`: interfaz local mínima.

## Estados y tarjetas de prueba

Las órdenes pasan de `pendiente` a `pagada`, `rechazada`, `cancelada` o
`vencida`. La API acepta `4242424242424242` para simular una aprobación y
`4000000000000002` para simular un rechazo. La API no registra ni publica esos
números completos; el consumidor solo recibe el resultado simulado. No se mueve
dinero real y no se deben introducir tarjetas reales en este entorno.

## Ejecución local

Copie `.env.compose.example` a `.env.compose` y complete sus secretos locales.
Inicie PostgreSQL, Redis, las migraciones, la API y el consumidor:

```bash
docker compose --env-file .env.compose up -d --build
```

Sirva la interfaz en el origen autorizado por CORS:

```bash
python -m http.server 5173 --directory docs/pagos
```

Inicie sesión con una cuenta de cliente, copie el token y abra
`http://localhost:5173`. La interfaz permite elegir el medio de pago, consultar
las órdenes y cancelar una orden pendiente.
