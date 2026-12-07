# Fase 4 · servidor MCP

## Transporte

`POST /mcp` acepta mensajes JSON-RPC 2.0. `GET /mcp` devuelve información básica
del servicio. La autenticación requiere:

- Cabecera `Authorization: Bearer <token>`.

Los JWT en query se rechazan para evitar que terminen en historiales, registros
de proxy o herramientas de observabilidad. Se rechaza un origen distinto cuando
el cliente envía `Origin`.

## Métodos

- `initialize`
- `ping`
- `tools/list`
- `tools/call`

## Herramientas

| Herramienta | Permiso | Operación |
| --- | --- | --- |
| `listar_clientes` | Entrenador | Lista clientes propios |
| `crear_cliente` | Entrenador | Crea un cliente propio |
| `listar_rutinas` | Entrenador | Lista rutinas propias |
| `crear_rutina` | Entrenador | Crea una rutina para un cliente propio |

Todas delegan en `ServicioClientes` o `ServicioRutinas`. Las herramientas no
acceden directamente a GORM y reutilizan el ID y rol del JWT.

Los argumentos inválidos de `tools/call` responden con el código JSON-RPC
`-32602`; las operaciones denegadas por rol responden con `-32003`. Las pruebas
HTTP verifican autenticación, origen permitido, validación de argumentos y que
cada entrenador solo reciba sus propios clientes.

## Ejemplo

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "crear_rutina",
    "arguments": {
      "titulo": "Fuerza",
      "descripcion": "Tres días de fuerza",
      "dias_semana": 3,
      "cliente_id": 1
    }
  }
}
```
