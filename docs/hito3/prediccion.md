# Predicción del cambio del cliente

## Alcance predicho

El cambio de pagos debe permitir solicitar órdenes mediante DeUna y efectivo,
además del flujo de tarjeta ya existente. Las órdenes que esperan confirmación
deben tener una fecha límite: 24 horas para DeUna y 2 horas para efectivo.
Cancelar una orden todavía pendiente debe impedir que una respuesta tardía de la
cola la convierta en pagada o rechazada.

## Criterios 8 y 9

- **Criterio 8 — efectivo:** aceptar el medio de pago efectivo sin número de
  tarjeta, crear la orden como pendiente y registrar su vencimiento a dos horas.
  Cuando vence, la orden debe pasar a un estado terminal y no poder completarse.
- **Criterio 9 — cancelar pago pendiente:** permitir al cliente dueño cancelar
  su orden pendiente. Una orden cancelada no debe cambiar de estado por
  resultados asíncronos posteriores, y otro cliente no debe poder cancelarla.

## Cambios previstos

- Añadir medio de pago y fecha de vencimiento a la orden y a la respuesta API.
- Ampliar la máquina de estados y la persistencia para vencimiento/cancelación.
- Añadir pruebas nuevas `TestCriterio8...` y `TestCriterio9...`, sin modificar
  pruebas existentes ni los archivos de `pagos/`.
- Actualizar rutas y esquemas de `docs/openapi.yaml`.

## Supuestos y verificación

Se mantendrá la tarjeta como opción predeterminada para no romper clientes
actuales. DeUna se abordará después de cerrar 8 y 9, con vencimiento a 24 horas.
Los valores temporales se guardarán en UTC. Se probarán la fecha de vencimiento,
la transición al vencer, la cancelación por propietario y el rechazo de
resultados tardíos.
