# GymCoach web

Interfaz de GymCoach construida con React, TypeScript y Vite.

## Desarrollo local

1. Inicia la API desde `backend/` y configura PostgreSQL, Redis y el consumidor
   de pagos según el README del backend.
2. Copia `.env.example` como `.env` y ajusta `VITE_API_URL` si la API no está en
   `http://localhost:8080`.
3. Instala y ejecuta:

   ```bash
   npm install
   npm run dev
   ```

Vite usa `http://localhost:5173`, origen permitido por defecto en la API. Para
otros orígenes, configura `ORIGEN_FRONT` en el backend. La interfaz autentica
con Bearer y conserva el token solo en `sessionStorage`; el acceso a recursos
sigue validándose en el servidor. Para las notificaciones solicita
`POST /ws/ticket` con el Bearer y conecta a `/ws` con un ticket de un solo uso;
el JWT no se envía en la URL del WebSocket.

## Funciones

- Registro público, inicio de sesión y atribución de visita/cupón.
- Espacios por rol: clientes, rutinas y progreso para entrenadores; rutinas,
  resultados y órdenes de pago para clientes.
- Catálogo local y búsqueda/importación de ejercicios wger con atribución.
- Reportes GraphQL, sugerencias de IA y notificaciones WebSocket.
- Mensajes de carga, error, vacío y confirmación en los flujos principales.

La pasarela de pago es simulada. No uses datos de tarjetas reales ni incluyas
información médica o sensible en las consultas de IA.

## Validación

```bash
npm run build
npm run lint
```
