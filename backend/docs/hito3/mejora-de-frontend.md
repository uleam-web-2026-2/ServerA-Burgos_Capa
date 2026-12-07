# Mejora integral del Frontend y Asistente IA especializado (Hito 3)

**Fecha:** 7 de diciembre de 2026  
**Alcance:** Aplicación web (`frontend/`) y puntos de integración con la API (`backend/`) para uso personal completo de **Cliente** y **Entrenador**, incluyendo un módulo de **Asistente IA especializado en entrenamiento de gimnasio**.

---

## 1. Objetivo

Transformar el frontend actual de GymCoach en una aplicación web pulida, responsiva y completa para el trabajo diario **1-a-1 entre entrenador personal y cliente**, garantizando que:

1. **Estética y usabilidad profesional:** interfaz limpia, moderna, pensada tanto para escritorio (planificación del entrenador) como para móvil dentro del gimnasio (ejecución y registro del cliente).
2. **Cobertura total de parámetros por rol:** exponer en la interfaz todos los parámetros que el modelo de dominio y la API ya soportan para cliente y entrenador, identificando además las pequeñas extensiones de backend recomendadas para cerrar flujos completos.
3. **Asistente IA especializado en gimnasio:** evolucionar el apartado actual de IA (`POST /reservas/interpretar`) hacia un asistente entrenado mediante instrucciones de sistema, contexto de entrenamiento (sin datos personales sensibles) y flujos diferenciados para entrenador y cliente.

---

## 2. Diagnóstico del estado actual (código inspeccionado)

Actualmente `frontend/src/` cuenta con React 19, TypeScript, Vite 8 y CSS puro (`App.css`, `index.css`), conectado a la API Go y WebSocket:

- **Lo que ya funciona:**
  - Embudo público (`AuthPanel.tsx`): aterrizaje, captura de `visitante_id`, `origen`, cupón `GYM20` (`data-cupon`), registro (`POST /registro`) y login (`POST /login`).
  - Sesión y tiempo real (`App.tsx`, `Workspace.tsx`): JWT en `sessionStorage`, separación por rol (`entrenador` / `cliente`), ticket de un solo uso (`POST /ws/ticket`) y escucha por `/ws`.
  - Entrenador (`TrainerWorkspace.tsx`): creación/listado de clientes, creación/edición de rutinas, asignación de ejercicios, creación/búsqueda/importación wger de ejercicios, historial de progreso y consulta GraphQL básica.
  - Cliente (`ClientWorkspace.tsx`): resumen, listado de rutinas propias (`GET /mis/rutinas`), cambio de estado (`PATCH /rutinas/{id}`), registro de resultados (`POST /rutinas/{id}/resultados`), creación/listado/cancelación de pagos (`tarjeta`, `deuna`, `efectivo`).
  - Asistente IA básico: formulario simple de texto contra `POST /reservas/interpretar`.

- **Limitaciones y brechas detectadas en el frontend actual:**
  1. **Tipografía demasiado pequeña para uso real:** gran parte de `App.css` usa `9px`, `10px` y `11px` en etiquetas, tablas, descripciones y detalles de ejercicios. En pantalla móvil dentro del gimnasio dificulta la lectura rápida.
  2. **Fallo de navegación móvil:** en `App.css` (`@media (max-width: 780px)`), `.sidebar-bottom` tiene `display: none`, lo que **oculta el botón de cerrar sesión y el perfil del usuario en dispositivos móviles**.
  3. **Iconografía básica:** se usan caracteres Unicode (`⌂`, `▤`, `✳`, `◈`, `✦`) en lugar de iconografía SVG consistente.
  4. **Endpoints y parámetros existentes en backend sin aprovechar en la UI:**
     - `DELETE /rutinas/{id}` existe en `backend/internal/gymcoach/manejadores.go`, pero el entrenador no tiene botón para eliminar una rutina.
     - `GET /clientes?estado=...` y `GET /rutinas?estado=...` soportan filtrado por estado en el backend, pero la UI no ofrece filtros.
     - `GET /ejercicios?categoria=...&nivel=...` soporta filtros en backend, pero la UI solo lista todo el catálogo sin filtrar ni buscar.
     - `GET /clientes` devuelve `ClienteListaSalida` con `rutinas` anidadas por cliente, pero `ClientsPage` no las muestra ni permite abrir la ficha del cliente.
     - `Ejercicio.video_url` y `Ejercicio.guia` no se muestran de forma práctica (ni reproductor/enlace directo en la ficha del ejercicio durante la sesión).
     - `EjercicioRutina.descanso_seg` solo aparece como texto estático; no hay temporizador de descanso para el cliente.
     - `ResultadoEntrenamiento.notas` no se visualiza en la tabla de progreso del entrenador y `reporteProgresoClientes` en GraphQL también expone `correo` y `rutinas[]` que actualmente no se despliegan.
     - En búsqueda externa `wger`, `ExternalExercise` devuelve `musculos` y `equipo`, campos que hoy no se renderizan en las tarjetas de resultados.
  5. **WebSocket pasivo:** `Workspace.tsx` solo muestra los 3 últimos avisos en un bloque superior con ID numérico (`#id`), sin identificar el nombre de la rutina/orden ni refrescar automáticamente los datos en pantalla.
  6. **Pagos poco amigables:** el formulario pide "Monto de prueba (centavos)" (`2500`) en lugar de mostrar planes con precios claros en USD, desglose previo del cupón `GYM20` y guía visual para `DeUna` / `Efectivo` con su fecha límite (`vence_en`).
  7. **Asistente IA sin especialización de gimnasio:** `backend/internal/ia/adaptadores.go` envía el texto crudo del usuario a Gemini/Groq sin prompt de sistema de entrenamiento ni contexto de rutinas/progreso, y `ModeloSimulado` solo devuelve un eco (`"Interpretación simulada: " + texto`).

---

## 3. Mejoras de Diseño Visual y Experiencia de Usuario (UI/UX)

### 3.1 Sistema visual y legibilidad
- **Mantener e impulsar la identidad GymCoach:** conservar la paleta editorial actual (verde bosque `#2e7158` / `#1c4939`, acento terracota `#e98d5d`, fondos cálidos `#f5f7f4` y `#f3efe6`) elevando el acabado con mejor jerarquía de tarjetas, espaciados consistentes y estados interactivos claros.
- **Escala tipográfica legible:**
  - Texto base de interfaz: `14px` (nunca menor a `12px` en metadatos).
  - Inputs y controles táctiles en móvil: mínimo `16px` de fuente y `44px` de altura para evitar zoom involuntario en iOS/Android y facilitar el uso con una mano entre series.
- **Iconografía SVG uniforme:** incorporar iconos vectoriales limpios (por ejemplo `lucide-react` o un set SVG local ligero sin dependencias pesadas) para navegación, métricas, estados de carga, cronómetro, video y acciones.

### 3.2 Arquitectura de navegación y responsividad
- **Desktop (`> 780px`):** sidebar fijo refinado + barra superior con buscador rápido o acción principal contextual y estado de conexión WebSocket.
- **Móvil (`<= 780px`):**
  - Barra superior compacta con marca, estado en vivo, rol y **menú de perfil + botón visible de cerrar sesión** (corrigiendo la pérdida actual de `.sidebar-bottom`).
  - Navegación inferior fija (Bottom Navigation Bar) con las secciones principales del rol para acceso inmediato en sala de entrenamiento.
- **Contenedores enfocados:** usar paneles laterales (drawers) o modales de confirmación para formularios secundarios (crear cliente, editar rutina, eliminar rutina, ver ficha de ejercicio) en lugar de apilar formularios largos siempre abiertos.

### 3.3 Feedback en tiempo real y estados de interfaz
- **Todas las pantallas** deben mantener estados explícitos: `cargando` (skeletons o spinner contextual), `vacío` (con CTA directo), `error` (mensaje legible + botón `Reintentar`), `éxito` y `pendiente/vencido` en pagos.
- **Toasts e integración WebSocket:** cuando llegue un aviso (`estado_cambiado`, `nueva_rutina`, `pago_actualizado`), mostrar una notificación flotante no intrusiva y disparar recarga automática de la vista afectada (`rutinas` u `ordenes-pago`).

---

## 4. Especificación completa de parámetros y vistas: Entrenador

### 4.1 Resumen del Entrenador (`overview`)
- **Métricas principales:** clientes activos, total de rutinas, rutinas por estado (`pendiente`, `en_progreso`, `completada`), y actividad reciente.
- **Panel de acción rápida:** accesos directos a *Nuevo cliente*, *Crear rutina*, *Explorar ejercicios* y *Consultar asistente IA*.
- **Resumen visual:** distribución de rutinas por estado (barra de progreso segmentada o gráfico ligero) conectada a los datos cargados o a GraphQL.

### 4.2 Gestión de Clientes (`clients`)
- **Parámetros de creación (`POST /clientes`):**
  - `nombre` (texto, máx. 120)
  - `correo` (email, máx. 254, validación de duplicado legible)
  - `objetivo` (texto descriptivo, máx. 300, con etiquetas sugeridas rápidas como *Hipertrofia*, *Fuerza*, *Pérdida de grasa*, *Movilidad*, *Resistencia*)
  - `entrenador_id` (derivado del perfil autenticado)
- **Filtros y listado (`GET /clientes?estado=...`):**
  - Buscador instantáneo por nombre, correo u objetivo.
  - Filtro por estado de rutina soportado por la API (`todos`, `pendiente`, `en_progreso`, `completada`).
- **Ficha completa del cliente (Drawer / Vista de detalle):**
  - Datos del perfil (`id`, `nombre`, `correo`, `objetivo`).
  - Rutinas asignadas al cliente (ya vienen en `ClienteListaSalida.rutinas`) con enlace directo a editarla o ver sus ejercicios.
  - Botón directo *"Crear rutina para este cliente"* y *"Ver progreso"* sin obligar a cambiar de pestaña y volver a seleccionarlo.

> **Nota sobre parámetros personales ampliados (requiere extensión opcional de backend):**  
> Si se desea que la ficha personal del cliente incluya datos físicos y de planificación como *fecha de nacimiento/edad, peso actual, estatura, nivel de experiencia, días disponibles por semana, equipo disponible o restricciones físicas*, deberán agregarse campos opcionales en `dominio.Cliente` y `aplicacion.ClienteEntrada/Salida` respetando el principio de privacidad de gymcoach (datos opcionales, sin diagnóstico médico).

### 4.3 Diseño y gestión de Rutinas (`routines`)
- **Parámetros de la rutina (`POST /rutinas`, `PUT /rutinas/{id}`, `DELETE /rutinas/{id}`):**
  - `titulo` (máx. 120)
  - `cliente_id` (selector con buscador o preseleccionado desde ficha de cliente)
  - `dias_semana` (1 a 7 días)
  - `descripcion` (máx. 500)
  - `estado` (solo lectura visual para el entrenador: `pendiente`, `en_progreso`, `completada`, actualizado por el cliente)
  - **Acción faltante en UI:** botón **"Eliminar rutina"** con modal de confirmación conectado a `DELETE /rutinas/{id}`.
- **Filtro de rutinas (`GET /rutinas?estado=...`):** filtro por estado y por cliente.
- **Constructor de plan por días (`GET/POST /rutinas/{id}/ejercicios`):**
  - Agrupar visualmente las asignaciones en **pestañas por día (`Día 1` … `Día N`)** según `dias_semana`.
  - Mostrar todos los parámetros de `EjercicioRutina`:
    - `ejercicio` (`nombre`, `categoria`, `nivel`, `guia`, `video_url`)
    - `dia` (1–7)
    - `series` (entero > 0)
    - `repeticiones` (entero > 0)
    - `rango_rpe` (texto, ej. `7-8`, con selector rápido o input)
    - `descanso_seg` (segundos, con presets como `60s`, `90s`, `120s`, `180s`)
    - `notas` (indicaciones técnicas del entrenador)

> **Mejora de backend recomendada para rutinas:**  
> Actualmente `manejadores.go` permite `POST /rutinas/{id}/ejercicios` y `GET /rutinas/{id}/ejercicios`, pero no existen rutas `PUT/PATCH` o `DELETE` para editar o quitar un ejercicio específico asignado (`rutina_ejercicios/{asignacionId}`). Agregar esas rutas permitiría al entrenador corregir series/RPE o reordenar días sin recrear la rutina.

### 4.4 Biblioteca de Ejercicios (`exercises`)
- **Catálogo local (`GET /ejercicios?categoria=...&nivel=...`):**
  - Filtros activos conectados al backend por `categoria` y `nivel` (`principiante`, `intermedio`, `avanzado`) + búsqueda por nombre en cliente.
  - Tarjetas limpias con acceso a modal/detalle que muestre la `guia` completa de ejecución y vista previa/enlace seguro al `video_url` HTTPS.
  - Badge de atribución cuando el ejercicio provenga de `wger` (`fuente`, `licencia`, `autor_fuente`, `url_licencia`, `url_fuente`).
- **Creación local (`POST /ejercicios`):**
  - Todos los campos: `nombre`, `descripcion`, `categoria` (con sugerencias existentes), `nivel`, `guia`, `video_url` (validación HTTPS en vivo).
- **Importación desde wger (`GET /ejercicios/wger?q=...` y `POST /ejercicios/wger/{id}/importar`):**
  - Mostrar **todos** los campos devueltos por `ExternalExercise`: `nombre`, `categoria`, `musculos`, `equipo`, `guia`/`descripcion`, `autor`, `licencia`, `url_fuente`, `url_licencia`.
  - Indicar si un ejercicio ya fue importado al catálogo local para evitar intentos repetidos.

### 4.5 Progreso del Cliente y Reportes GraphQL (`progress`)
- **Historial detallado (`GET /clientes/{id}/progreso`):**
  - Mostrar todos los campos de `ResultadoEntrenamiento`: `created_at` (fecha y hora), ejercicio asociado (`rutina_ejercicio_id` cruzado con el plan cuando esté disponible), `series_completadas`, `repeticiones`, `peso_kg`, volumen calculado (`series × reps × peso_kg`), `rpe`, `sensacion` (`bien`, `regular`, `dificil`) y `notas`.
  - **Visualización gráfica:** gráfica de evolución de peso máximo/promedio y RPE a lo largo del tiempo (implementada con SVG ligero o librería de gráficos liviana) para detectar sobrecarga progresiva o fatiga.
- **Reportes GraphQL (`POST /graphql`):**
  - Carga automática al abrir la pestaña (con botón de refresco manual) mostrando:
    - `reporteRutinasPorEstado` (`estado`, `cantidad`) en tarjetas/barras.
    - `reporteProgresoClientes` (`clienteId`, `nombre`, `correo`, `totalResultados`, `pesoPromedioKg`, `rpePromedio`, y detalle desplegable de `rutinas { id titulo estado diasSemana }`).

---

## 5. Especificación completa de parámetros y vistas: Cliente

### 5.1 Mi Espacio (`overview`)
- **Saludo y contexto personal:** nombre del cliente, resumen de su objetivo/plan actual y estado de conexión en vivo.
- **Tarjetas de métricas útiles:**
  - Rutina activa actual y progreso de estado (`pendiente`, `en_progreso`, `completada`).
  - Total de rutinas completadas / asignadas.
  - Estado de membresía o pagos pendientes/activos.
- **Acceso directo:** botón principal *"Ir a mi rutina de hoy"* para entrar en 1 clic desde el teléfono.

### 5.2 Mis Rutinas y Modo Entrenamiento (`routines`)
- **Listado y filtros (`GET /mis/rutinas`):** filtrar por estado (`todas`, `pendiente`, `en_progreso`, `completada`).
- **Vista por días (`Día 1` … `Día N`):** organizar los ejercicios de la rutina seleccionada por día de entrenamiento para no mostrar una lista interminable.
- **Tarjeta interactiva de cada ejercicio (`EjercicioRutina`):**
  - Mostrar prescripción completa: `series × repeticiones`, `rango_rpe`, `descanso_seg`, `notas` del entrenador.
  - Desplegable de técnica: `guia` de ejecución, `categoria`, `nivel` y botón para abrir/reproducir `video_url` HTTPS.
  - **Cronómetro de descanso integrado:** al guardar una serie/resultado o al pulsar *"Iniciar descanso"*, arranca una cuenta regresiva con el valor exacto de `descanso_seg` (con pausar/reiniciar/+15s).
- **Formulario completo de registro (`POST /rutinas/{id}/resultados`):**
  - `series_completadas` (stepper +/- táctil además de input numérico)
  - `repeticiones` (stepper +/-)
  - `peso_kg` (soporte decimal `0.5 kg` / `0.1 kg` con botones rápidos)
  - `rpe` (selector visual del 1 al 10 con descripción corta de esfuerzo, ej. 7 = *exigente pero con 3 reps en reserva*, 9 = *casi al límite*)
  - `sensacion` (selector visual con botones: `Bien`, `Regular`, `Difícil`)
  - `notas` (opcional, máx. 500 caracteres, ej. *"molestia leve en hombro"* o *"subir 2.5 kg la próxima"*)
- **Control de estado de rutina (`PATCH /rutinas/{id}`):**
  - Transición clara `pendiente` → `en_progreso` → `completada` con confirmación antes de marcar como completada.

> **Mejora de backend recomendada para el cliente:**  
> Actualmente `GET /clientes/{id}/progreso` es exclusivo del entrenador (`SoloRol(RolEntrenador)`). Añadir `GET /mis/progreso` para el cliente autenticado le permitiría ver su propio historial de pesos/RPE y recordar cuánto levantó en la sesión anterior.

### 5.3 Pagos y Suscripción (`payments`)
- **Selector de planes claro (sin exponer "centavos" como input técnico):**
  - Tarjetas de planes sugeridos (por ejemplo: *Plan Mensual — $25.00*, *Plan Trimestral — $65.00*, *Coaching Personalizado — $45.00*) más opción de monto personalizado si se requiere para pruebas.
  - Conversión transparente a `monto_centavos` al enviar a `POST /ordenes-pago`.
- **Simulador / Calculadora de cupón en tiempo real:**
  - Mostrar desglose antes de confirmar: `Subtotal`, `Descuento (GYM20 · 20%)` y `Total final estimado`, validando visualmente que coincida con la regla del backend.
- **Métodos de pago soportados (`tarjeta`, `deuna`, `efectivo`):**
  - **Tarjeta:** input formateado (`4242 4242 4242 4242` / `4000 0000 0000 0002`), sin almacenar el PAN en `sessionStorage` ni estado persistente; solo se muestran los últimos 4 dígitos devueltos por la API (`ultimos_cuatro`).
  - **DeUna:** explicar claramente que queda `pendiente` con vigencia de **24 horas** (`vence_en`) mientras se confirma.
  - **Efectivo:** explicar que queda `pendiente` con vigencia de **2 horas** (`vence_en`).
  - Banner transparente indicando el carácter simulado/educativo del flujo de pago.
- **Historial de órdenes (`GET /ordenes-pago` y `POST /ordenes-pago/{id}/cancelar`):**
  - Mostrar `plan`, `metodo_pago`, `ultimos_cuatro` (si aplica), `monto_original_centavos`, `descuento_centavos`, `monto_final_centavos`, `cupon`, `estado` (`pendiente`, `pagada`, `rechazada`, `cancelada`, `vencida`), `detalle_estado` y tiempo restante de `vence_en`.
  - Botón de cancelar visible solo cuando `estado === 'pendiente'`.

---

## 6. Apartado de Asistente IA especializado en Gym

### 6.1 ¿Cómo lograr una IA realmente especializada en temas de gimnasio?
No es necesario entrenar un modelo neuronal desde cero: los modelos configurables en el backend (**Gemini** vía `GEMINI_MODELO` y **Groq** vía `GROQ_MODELO` en `backend/internal/ia/adaptadores.go`) ya poseen amplio conocimiento de fisiología del ejercicio, biomecánica, hipertrofia, fuerza y programación. Lo que falta para que se comporte como un **asistente experto de gimnasio** dentro de GymCoach es estructurar **cuatro piezas concretas**:

1. **System Prompt especializado por dominio y rol (Backend - `internal/ia/adaptadores.go`):**
   - Actualmente `AdaptadorHTTP.Interpretar` envía únicamente el mensaje del usuario (`contents` en Gemini / `role: "user"` en Groq) sin instrucciones de sistema.
   - **Mejora:** incorporar `systemInstruction` (Gemini) y mensaje `role: "system"` (Groq) definiendo al asistente como **GymCoach AI, especialista en entrenamiento físico y programación de rutinas**, con reglas estrictas:
     - Responder **solo sobre temas de gimnasio, entrenamiento, técnica, programación, RPE, descansos, recuperación y hábitos deportivos generales** (rechazar educadamente temas ajenos o diagnósticos médicos/clínicos).
     - Adaptar el tono y profundidad según el rol:
       - **Modo Entrenador:** lenguaje técnico de programación (volumen semanal, RIR/RPE, sobrecarga progresiva, progresiones de carga, periodización, sustituciones biomecánicas).
       - **Modo Cliente:** explicaciones prácticas, claras y seguras (ejecución técnica paso a paso, errores comunes, alternativas si una máquina está ocupada, interpretación de RPE, calentamiento).
     - Exigir salidas estructuradas y accionables (por ejemplo: tabla de ejercicios con `Series`, `Reps`, `RPE`, `Descanso` y `Notas`).

2. **Contexto seguro de entrenamiento (Backend - cumplimiento de `docs/ia.md`):**
   - Respetar la regla de `docs/ia.md`: **nunca enviar datos personales, correos, nombres reales ni información médica sensible al proveedor externo**.
   - Enviar únicamente datos técnicos anonimizados cuando el usuario seleccione un contexto:
     - En **Rutina:** título genérico o enfoque, días por semana, lista de ejercicios asignados (`nombre`, `series`, `repeticiones`, `rango_rpe`, `descanso_seg`).
     - En **Progreso reciente:** últimos registros anonimizados (`peso_kg`, `repeticiones`, `rpe`, `sensacion`) para detectar estancamientos o exceso de fatiga.
   - Esto se alinea directamente con las rutas ya previstas en `PENDIENTE_DETALLADO.md`:
     - `POST /rutinas/{id}/recomendacion`
     - `POST /clientes/{id}/recomendacion`
     - Más la ruta existente `POST /reservas/interpretar` (que puede ampliarse para aceptar contexto opcional de rol/modo o evolucionar a `POST /asistente/consultar` manteniendo retrocompatibilidad con OpenAPI).

3. **Proveedor simulado inteligente para pruebas locales:**
   - Mejorar `ModeloSimulado` en `internal/ia/modelo.go` para que, cuando `PROVEEDOR_IA=simulado`, devuelva respuestas realistas estructuradas de gimnasio según palabras clave (fuerza, hipertrofia, movilidad, descanso, RPE) en lugar de repetir el texto literal.

4. **Puente con el catálogo y servidor MCP existente:**
   - Aprovechar los casos de uso ya expuestos en `internal/mcp/servidor.go` y los endpoints REST para que las recomendaciones generadas por la IA puedan convertirse en acciones dentro de la app (por ejemplo, que el entrenador copie o prellene el formulario de nueva rutina o asignación de ejercicios con los valores sugeridos).

### 6.2 Experiencia del Asistente IA en el Frontend
- **Interfaz conversacional moderna (Chat + Panel de Contexto):**
  - Reemplazar el formulario plano actual por una vista de conversación con burbujas diferenciadas para usuario y GymCoach AI, historial de la sesión actual (en memoria) y botón para limpiar conversación.
- **Prompts rápidos (Chips) diferenciados por rol:**
  - *Para el Entrenador:*
    - *"Diseña un bloque torso/pierna de 4 días para hipertrofia"*
    - *"Cómo progresar cargas si mi cliente marcó RPE 9.5 y sensación difícil"*
    - *"Sustituciones para sentadilla con barra con menor carga lumbar"*
    - *"Estructura de calentamiento específico para día de empuje"*
  - *Para el Cliente:*
    - *"Explícame la técnica correcta y errores comunes de este ejercicio"*
    - *"La máquina está ocupada, ¿qué ejercicio equivalente puedo hacer?"*
    - *"¿Qué significa trabajar a RPE 8 y cuánto debo descansar?"*
    - *"Rutina rápida de movilidad de 10 minutos antes de entrenar"*
- **Selector opcional de contexto (sin PII):**
  - El **Entrenador** puede seleccionar una de sus rutinas o métricas anónimas de progreso para pedir ajustes concretos.
  - El **Cliente** puede seleccionar una de sus rutinas/ejercicios asignados para preguntar sobre técnica, orden o alternativas.
- **Renderizado rico de respuestas:**
  - Formatear listas, negritas y bloques estructurados (ejercicios, series, repeticiones, RPE, descanso) para lectura inmediata sin bloques de texto plano difíciles de seguir.
  - Mostrar badge discreto del proveedor (`Gemini`, `Groq` o `Modo simulado`), contador de caracteres (`0/4000`), aviso claro de privacidad y manejo amigable de límites (`429 Too Many Requests` cuando se supera `IA_INTENTOS_POR_USUARIO` por minuto, o `503` si el proveedor no responde dentro de `IA_TIEMPO_ESPERA_SEGUNDOS`).

---

## 7. Resumen de dependencias: Solo Frontend vs Backend + Frontend

| Mejora | Capa afectada | Estado / Nota |
|---|---|---|
| Rediseño UI/UX, escala tipográfica, iconos SVG, menú móvil con logout visible | **Solo Frontend** | Puede implementarse inmediatamente sin tocar API |
| Filtros por estado en clientes/rutinas (`?estado=`) y categoría/nivel en ejercicios (`?categoria=&nivel=`) | **Solo Frontend** | Endpoints y query params ya existen en `manejadores.go` |
| Botón eliminar rutina (`DELETE /rutinas/{id}`), ficha de cliente con `rutinas[]`, vista `musculos`/`equipo` de wger | **Solo Frontend** | Datos y rutas ya existen en `manejadores.go` y `dtos.go` |
| Modo entrenamiento por días, visualización de `guia`/`video_url` y cronómetro de `descanso_seg` | **Solo Frontend** | Todos los campos ya llegan en `EjercicioRutina` |
| Pagos con selector de planes, calculadora de cupón `GYM20` y cuenta regresiva `vence_en` | **Solo Frontend** | Reglas ya implementadas en `dominio/hito3.go` |
| Auto-recarga y toasts de WebSocket + expansión completa de GraphQL | **Solo Frontend** | `/ws/ticket`, `/ws` y `/graphql` ya existen |
| System Prompt experto en Gym en Gemini/Groq y mejora de `ModeloSimulado` | **Backend (`internal/ia/`)** | Cambio acotado sin romper `/reservas/interpretar` |
| Recomendaciones IA con contexto de rutina/progreso (`POST /rutinas/{id}/recomendacion`, `/clientes/{id}/recomendacion`) | **Backend + Frontend** | Prevista en `PENDIENTE_DETALLADO.md` + contrato OpenAPI |
| Historial de progreso visible para el propio cliente (`GET /mis/progreso`) | **Backend + Frontend** | Hoy `GET /clientes/{id}/progreso` es solo para entrenador |
| Editar o quitar un ejercicio asignado (`PUT/DELETE /rutinas/{id}/ejercicios/{asignacionId}`) | **Backend + Frontend** | Opcional para edición fina del plan por el entrenador |

---

## 8. Plan de ejecución recomendado

1. **Fase 1 · Base visual, responsividad y componentes (`frontend/src/index.css`, `App.css`, `ui.tsx`, `Workspace.tsx`):**
   - Corregir navegación móvil y visibilidad de perfil/logout.
   - Subir escala tipográfica y área táctil; integrar iconos SVG y sistema de toasts con auto-refresco WebSocket.
2. **Fase 2 · Experiencia completa del Entrenador (`TrainerWorkspace.tsx`):**
   - Ficha de cliente, filtros por estado, constructor de rutinas por días con `DELETE /rutinas/{id}`, filtros de catálogo, reproductor/guía de `video_url`, progreso con notas y gráficas, y reporte GraphQL completo.
3. **Fase 3 · Experiencia completa del Cliente (`ClientWorkspace.tsx`):**
   - Vista de rutina por días, guía + video, cronómetro de descanso (`descanso_seg`), registro completo de resultados con selector visual de RPE y sensación, y módulo de pagos con planes y vista de vencimiento.
4. **Fase 4 · Asistente IA especializado en Gym (`backend/internal/ia/` + vista de chat en `frontend/`):**
   - Añadir System Prompt especializado en gimnasio para Gemini/Groq y respuesta estructurada en simulado.
   - Construir chat contextual en frontend con prompts rápidos por rol, formateo legible y manejo de `429`/`503`.
   - (Opcional según alcance del Hito) Añadir `POST /rutinas/{id}/recomendacion`, `POST /clientes/{id}/recomendacion` y `GET /mis/progreso` actualizando `docs/openapi.yaml`.
5. **Fase 5 · Validación técnica y de usuario:**
   - Ejecutar `npm run lint` y `npm run build` en `frontend/`.
   - Ejecutar `go test ./...` y `go vet ./...` en `backend/`.
   - Validar flujos reales contra PostgreSQL/Redis/API y documentar capturas y pruebas P1–P5 en `docs/hito3/`.
