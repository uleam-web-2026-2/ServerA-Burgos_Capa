# Fase 3 · interpretación con IA

## Contrato

- `POST /reservas/interpretar` requiere Bearer y aplica el límite por usuario.
- El cuerpo acepta `texto` y conserva `consulta` como alias.
- El texto debe tener entre 1 y 4000 caracteres.
- Respuesta `200`, texto vacío `422`, proveedor no disponible `503`, timeout
  `503` y límite alcanzado `429`.
- El cuerpo se limita a 1 MiB y debe contener un único objeto JSON.
- No se deben enviar datos personales, médicos o sensibles al proveedor.
- El contrato está en `docs/openapi.yaml`; las pruebas HTTP de los adaptadores
  usan servidores locales simulados y no requieren claves reales ni internet.
- Las pruebas de ruta verifican autenticación Bearer y que el límite por minuto
  se aplica independientemente a cada usuario autenticado.

## Proveedores

Configure `PROVEEDOR_IA=simulado`, `gemini` o `groq`.

| Variable | Propósito |
| --- | --- |
| `GEMINI_API_KEY` | Credencial Gemini |
| `GEMINI_MODELO` | Modelo Gemini |
| `GROQ_API_KEY` | Credencial Groq |
| `GROQ_MODELO` | Modelo Groq |
| `IA_TIEMPO_ESPERA_SEGUNDOS` | Timeout HTTP |
| `IA_INTENTOS_POR_USUARIO` | Solicitudes por minuto |

El simulador permite desarrollar sin claves ni cobros. Las claves nunca deben
versionarse ni mostrarse en evidencias.
