# Taller 13 · pendientes y bloqueos

## Línea de base HTTP

**Responsable: Persona 2, por acuerdo de la pareja.**

Se intentó iniciar GymCoach localmente con `EJECUTAR_MIGRACIONES=0` y
`MIGRACION_SOLO=0`, para no modificar el esquema ni sembrar datos. La API no
respondió en `http://localhost:8080`; las pruebas con `curl` terminaron en
timeout o reinicio de conexión, no en una respuesta HTTP de la aplicación.

Por eso `peticiones.md` conserva sus seis respuestas como pendientes: esos
intentos no cuentan como evidencia. Antes de repetirlos, confirmar que el
servicio PostgreSQL local esté disponible y que la configuración de `.env` sea
válida, sin copiar valores secretos a los archivos del taller.

## Prueba de navegador

**Responsable: Persona 2, por acuerdo de la pareja.**

La ruta `/ws` ya está implementada y sus pruebas automatizadas pasan. La página
de dos ventanas sigue preparada; faltan las pruebas manuales con dos cuentas,
la captura `aviso_navegador.png` y `logs_avisos.txt` sin tokens.

Antes de ejecutar la demostración, confirmar que PostgreSQL esté disponible y
que la configuración local sea válida. No se deben registrar intentos fallidos
como respuestas de la API ni copiar secretos a las evidencias.
