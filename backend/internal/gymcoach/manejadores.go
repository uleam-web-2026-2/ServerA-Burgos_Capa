package gymcoach

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/nutricion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type Manejador struct {
	AvisosCliente         aplicacion.Avisador
	Tokens                *sesion.Tokens
	ServicioClientes      *aplicacion.ServicioClientes
	ServicioRutinas       *aplicacion.ServicioRutinas
	ServicioEntrenamiento *aplicacion.ServicioEntrenamiento
	ServicioPlantillas    *aplicacion.ServicioPlantillas
	ServicioRegistro      *aplicacion.ServicioRegistro
	ServicioBienestar     *aplicacion.ServicioBienestar
	ServicioPropuestas    *aplicacion.ServicioPropuestasRutina
	ServicioPagos         *aplicacion.ServicioPagos
	ServicioReportes      *aplicacion.ServicioReportes
	BuscadorAlimentos     nutricion.Buscador
	ProveedorIA           string
	LimitarRegistro       func(http.Handler) http.Handler
	LimitarEmbudo         func(http.Handler) http.Handler
	LimitarPagos          func(http.Handler) http.Handler
	LimitarAlimentos      func(http.Handler) http.Handler
	LimitarPropuestasIA   func(http.Handler) http.Handler
}

func (m *Manejador) avisarCliente(clienteID uint, tipo string, id uint, estado string) {
	if m.AvisosCliente != nil {
		m.AvisosCliente.Enviar(clienteID, aplicacion.Aviso{Tipo: tipo, ID: id, Estado: estado})
	}
}

const maximoJSONBytes int64 = 1 << 20

func postLimitado(r chi.Router, ruta string, handler http.HandlerFunc, limitar func(http.Handler) http.Handler) {
	if limitar == nil {
		r.Post(ruta, handler)
		return
	}
	r.With(limitar).Post(ruta, handler)
}

func getLimitado(r chi.Router, ruta string, handler http.HandlerFunc, limitar func(http.Handler) http.Handler) {
	if limitar == nil {
		r.Get(ruta, handler)
		return
	}
	r.With(limitar).Get(ruta, handler)
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	m.Tokens = tokens

	// Nivel 1 · Pública: cualquiera, sin token.
	postLimitado(r, "/registro", m.registrarUsuario, m.LimitarRegistro)
	postLimitado(r, "/embudo/llegada", m.registrarLlegadaEmbudo, m.LimitarEmbudo)

	// Nivel 2 · Con sesión: antes del manejador corre el guardia.
	conSesion := r.With(tokens.Autenticar)
	conSesion.Get("/mis/rutinas", m.listarMisRutinas)
	conSesion.Get("/rutinas", m.listarRutinas)
	conSesion.Get("/rutinas/{id}", m.verRutina)
	conSesion.Get("/ejercicios", m.listarEjercicios)
	conSesion.Get("/ejercicios/wger", m.buscarEjerciciosWger)
	conSesion.Get("/rutinas/{id}/ejercicios", m.listarEjerciciosRutina)

	// Nivel 3 · Solo entrenadores: después del guardia se revisa el rol.
	soloEntrenador := conSesion.With(sesion.SoloRol(sesion.RolEntrenador))
	soloEntrenador.Get("/clientes", m.listarClientes)
	soloEntrenador.Post("/clientes", m.crearCliente)
	soloEntrenador.Put("/clientes/{id}", m.actualizarCliente)
	soloEntrenador.Post("/rutinas", m.crearRutina)
	postLimitado(soloEntrenador, "/clientes/{id}/rutinas/propuestas", m.proponerRutinaEntrenador, m.LimitarPropuestasIA)
	postLimitado(soloEntrenador, "/clientes/{id}/rutinas/propuestas/aplicar", m.aplicarPropuestaEntrenador, m.LimitarPropuestasIA)
	soloEntrenador.Put("/rutinas/{id}", m.actualizarRutina)
	soloEntrenador.Delete("/rutinas/{id}", m.borrarRutina)
	soloEntrenador.Post("/ejercicios", m.crearEjercicio)
	soloEntrenador.Post("/ejercicios/wger/{id}/importar", m.importarEjercicioWger)
	soloEntrenador.Post("/rutinas/{id}/ejercicios", m.asignarEjercicioRutina)
	soloEntrenador.Get("/clientes/{id}/progreso", m.verProgresoCliente)
	soloEntrenador.Get("/clientes/{id}/bienestar", m.verBienestarCliente)
	soloEntrenador.Post("/clientes/{id}/progreso/{resultadoID}/comentarios", m.crearComentarioEntrenador)
	soloEntrenador.Get("/plantillas", m.listarPlantillas)
	soloEntrenador.Post("/plantillas", m.crearPlantilla)
	soloEntrenador.Post("/plantillas/{id}/asignar", m.asignarPlantilla)
	soloEntrenador.Post("/graphql", m.manejarGraphQL)

	// Nivel 3 · Solo clientes: el cambio de estado es de quien sigue la rutina.
	soloCliente := conSesion.With(sesion.SoloRol(sesion.RolCliente))
	soloCliente.Get("/mi/progreso", m.verMiProgreso)
	soloCliente.Get("/entrenadores/disponibles", m.listarEntrenadoresDisponibles)
	soloCliente.Get("/mis/ejercicios", m.listarEjerciciosPersonales)
	soloCliente.Post("/mis/ejercicios", m.crearEjercicio)
	soloCliente.Post("/mis/rutinas", m.crearRutinaAutonoma)
	soloCliente.Post("/mis/rutinas/{id}/ejercicios", m.asignarEjercicioRutinaAutonoma)
	postLimitado(soloCliente, "/mis/rutinas/propuestas", m.proponerRutinaAutonoma, m.LimitarPropuestasIA)
	postLimitado(soloCliente, "/mis/rutinas/propuestas/aplicar", m.aplicarPropuestaAutonoma, m.LimitarPropuestasIA)
	soloCliente.Get("/mi/perfil-bienestar", m.verMiPerfilBienestar)
	soloCliente.Put("/mi/perfil-bienestar", m.guardarMiPerfilBienestar)
	soloCliente.Patch("/mi/modalidad", m.cambiarMiModalidad)
	soloCliente.Get("/mi/mediciones", m.listarMisMediciones)
	soloCliente.Post("/mi/mediciones", m.registrarMiMedicion)
	soloCliente.Get("/mi/alimentacion", m.listarMiAlimentacion)
	soloCliente.Post("/mi/alimentacion", m.registrarMiAlimentacion)
	soloCliente.Get("/mi/sesiones", m.listarMisSesiones)
	soloCliente.Post("/mi/sesiones", m.registrarMiSesion)
	getLimitado(soloCliente, "/alimentos/open-food-facts", m.buscarAlimento, m.LimitarAlimentos)
	soloCliente.Patch("/rutinas/{id}", m.cambiarEstado)
	soloCliente.Post("/rutinas/{id}/resultados", m.registrarResultado)
	postLimitado(soloCliente, "/ordenes-pago", m.iniciarPago, m.LimitarPagos)
	soloCliente.Get("/ordenes-pago", m.listarPagosCliente)
	soloCliente.Post("/ordenes-pago/{id}/cancelar", m.cancelarPago)
}

func decodificar(w http.ResponseWriter, r *http.Request, destino any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoJSONBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destino); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("el cuerpo debe contener un solo objeto JSON")
	}
	return nil
}

func responderErrorJSON(w http.ResponseWriter, err error, mensaje string) {
	var limite *http.MaxBytesError
	if errors.As(err, &limite) {
		respuesta.Error(w, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande", "El cuerpo JSON no puede superar 1 MiB")
		return
	}
	respuesta.Error(w, http.StatusBadRequest, "json_invalido", mensaje)
}

func idDeRuta(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil || n == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id debe ser un entero positivo")
		return 0, false
	}
	return uint(n), true
}

func rutinaVisiblePara(rutina aplicacion.RutinaSalida, identidad sesion.Sesion) bool {
	if rutina.Cliente == nil {
		return false
	}
	switch identidad.Rol {
	case sesion.RolCliente:
		return identidad.ClienteID != 0 && rutina.ClienteID == identidad.ClienteID
	case sesion.RolEntrenador:
		return identidad.EntrenadorID != 0 &&
			rutina.EntrenadorAutorID != nil && *rutina.EntrenadorAutorID == identidad.EntrenadorID &&
			rutina.Cliente.ModalidadEntrenamiento == dominio.ModalidadGuiada &&
			rutina.Cliente.EntrenadorID == identidad.EntrenadorID
	default:
		return false
	}
}

func actorDePeticion(r *http.Request) (dominio.Actor, bool) {
	identidad, ok := sesion.De(r)
	if !ok {
		return dominio.Actor{}, false
	}
	return dominio.Actor{
		UsuarioID:    identidad.UsuarioID,
		Nombre:       identidad.Nombre,
		Rol:          identidad.Rol,
		ClienteID:    identidad.ClienteID,
		EntrenadorID: identidad.EntrenadorID,
	}, true
}

func (m *Manejador) crearCliente(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.ClienteEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	entrada.Correo = strings.TrimSpace(entrada.Correo)
	entrada.Objetivo = strings.TrimSpace(entrada.Objetivo)
	if entrada.Nombre == "" || entrada.Correo == "" || entrada.Objetivo == "" || entrada.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos", "Nombre, correo, objetivo y entrenador_id son obligatorios")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 || entrada.EntrenadorID != identidad.EntrenadorID {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_autorizado", "Solo puede agregar clientes a su propio perfil")
		return
	}
	if m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo guardar el cliente")
		return
	}
	actor, _ := actorDePeticion(r)
	creado, err := m.ServicioClientes.CrearPropio(r.Context(), actor, entrada)
	switch {
	case errors.Is(err, dominio.ErrEntrenadorInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "entrenador_invalido", "El entrenador indicado no existe")
		return
	case errors.Is(err, dominio.ErrClienteNoGuardado):
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_no_guardado", "No se pudo guardar el cliente; verifique que el correo no esté registrado")
		return
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_autorizado", "Solo puede agregar clientes a su propio perfil")
		return
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar el entrenador")
		return
	}
	slog.Info("cliente_creado", "usuario", identidad.Nombre, "rol", identidad.Rol, "cliente_id", creado.ID, "resultado", "creado")
	respuesta.Exito(w, http.StatusCreated, creado)
}

func (m *Manejador) actualizarCliente(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var entrada aplicacion.ClienteActualizacion
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe contener el nombre, correo y objetivo")
		return
	}
	if m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo actualizar el cliente")
		return
	}
	actor, _ := actorDePeticion(r)
	cliente, err := m.ServicioClientes.ActualizarPropio(r.Context(), actor, id, entrada)
	switch {
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para editar clientes")
	case errors.Is(err, dominio.ErrClienteInvalido):
		respuesta.Error(w, http.StatusNotFound, "cliente_no_encontrado", "No se encontró el cliente asignado")
	case errors.Is(err, aplicacion.ErrDatosClienteInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_cliente_invalidos", "Revisa el nombre, el correo y el objetivo")
	case errors.Is(err, aplicacion.ErrCorreoClienteDuplicado):
		respuesta.Error(w, http.StatusConflict, "correo_registrado", "El correo ya está registrado")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo actualizar el cliente")
	default:
		respuesta.Exito(w, http.StatusOK, cliente)
	}
}

func (m *Manejador) listarClientes(w http.ResponseWriter, r *http.Request) {
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	estado := r.URL.Query().Get("estado")
	if estado != "" && !dominio.EstadoValido(estado) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "El filtro de estado de rutina no es válido")
		return
	}
	if m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo obtener la lista de clientes")
		return
	}
	actor, _ := actorDePeticion(r)
	respuestaSalida, err := m.ServicioClientes.ListarPropios(r.Context(), actor, estado)
	if err != nil {
		if errors.Is(err, aplicacion.ErrEstadoInvalido) {
			respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "El filtro de estado de rutina no es válido")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener la lista de clientes")
		return
	}
	respuesta.Exito(w, http.StatusOK, respuestaSalida)
}

func (m *Manejador) listarRutinas(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")
	if estado != "" && !dominio.EstadoValido(estado) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido",
			"El filtro de estado de rutina no es válido")
		return
	}
	if m.ServicioRutinas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo obtener la lista de rutinas")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	actor, _ := actorDePeticion(r)
	rutinas, err := m.ServicioRutinas.ListarPropias(r.Context(), actor, estado)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base",
			"No se pudo obtener la lista de rutinas")
		return
	}
	respuesta.Exito(w, http.StatusOK, rutinas)
}

func (m *Manejador) listarMisRutinas(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolCliente || actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente vinculado puede consultar sus rutinas")
		return
	}
	if m.ServicioRutinas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo obtener la lista de rutinas")
		return
	}
	rutinas, err := m.ServicioRutinas.ListarPropias(r.Context(), actor, r.URL.Query().Get("estado"))
	if errors.Is(err, dominio.ErrPermisoDenegado) {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente vinculado puede consultar sus rutinas")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener la lista de rutinas")
		return
	}
	respuesta.Exito(w, http.StatusOK, rutinas)
}

func (m *Manejador) crearRutinaAutonoma(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolCliente || actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente puede crear una rutina autónoma")
		return
	}
	if m.ServicioRutinas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo guardar la rutina")
		return
	}
	var entrada aplicacion.RutinaAutonomaEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	rutina, err := m.ServicioRutinas.CrearAutonoma(r.Context(), actor, entrada)
	switch {
	case errors.Is(err, aplicacion.ErrDatosRutinaAutonomaInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "rutina_invalida", "Revisa el título, descripción y días por semana")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "modo_no_autonomo", "Cambia a modo autónomo para crear tus rutinas")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar la rutina")
	default:
		respuesta.Exito(w, http.StatusCreated, rutina)
	}
}

func (m *Manejador) crearRutina(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.RutinaEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Titulo = strings.TrimSpace(entrada.Titulo)
	entrada.Descripcion = strings.TrimSpace(entrada.Descripcion)
	if entrada.Titulo == "" || entrada.Descripcion == "" || entrada.ClienteID == 0 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos", "Título, descripción y cliente_id son obligatorios")
		return
	}
	if entrada.DiasSemana < 1 || entrada.DiasSemana > 7 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "dias_semana_invalidos", "dias_semana debe estar entre 1 y 7")
		return
	}
	if m.ServicioRutinas == nil || m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo guardar la rutina")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	pertenece, err := m.ServicioClientes.PerteneceAEntrenador(r.Context(), entrada.ClienteID, identidad.EntrenadorID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar el cliente")
		return
	}
	if !pertenece {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente no pertenece a este entrenador")
		return
	}
	actor, _ := actorDePeticion(r)
	rutina, err := m.ServicioRutinas.CrearPropia(r.Context(), actor, entrada)
	if errors.Is(err, dominio.ErrClienteInvalido) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente indicado no existe")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar la rutina")
		return
	}
	slog.Info("rutina_creada", "usuario", identidad.Nombre, "rol", identidad.Rol, "rutina_id", rutina.ID, "resultado", "creada")
	m.avisarCliente(rutina.ClienteID, "rutina_asignada", rutina.ID, rutina.Estado)
	respuesta.Exito(w, http.StatusCreated, rutina)
}

func (m *Manejador) verRutina(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if m.ServicioRutinas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "Error al buscar la rutina")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	rutina, err := m.ServicioRutinas.ObtenerPropia(r.Context(), actor, id)
	if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	if errors.Is(err, dominio.ErrPermisoDenegado) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "Error al buscar la rutina")
		return
	}
	respuesta.Exito(w, http.StatusOK, rutina)
}

func (m *Manejador) actualizarRutina(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if m.ServicioRutinas == nil || m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "Error al buscar la rutina")
		return
	}
	rutina, err := m.ServicioRutinas.Obtener(r.Context(), id)
	if err != nil {
		if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
			respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "Error al buscar la rutina")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.Rol != sesion.RolEntrenador || !rutinaVisiblePara(rutina, identidad) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	var entrada aplicacion.RutinaActualizacion
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Titulo = strings.TrimSpace(entrada.Titulo)
	entrada.Descripcion = strings.TrimSpace(entrada.Descripcion)
	if entrada.Titulo == "" || entrada.Descripcion == "" || entrada.ClienteID == 0 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos", "Título, descripción y cliente_id son obligatorios")
		return
	}
	if entrada.DiasSemana < 1 || entrada.DiasSemana > 7 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "dias_semana_invalidos", "dias_semana debe estar entre 1 y 7")
		return
	}
	pertenece, err := m.ServicioClientes.PerteneceAEntrenador(r.Context(), entrada.ClienteID, identidad.EntrenadorID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar el cliente")
		return
	}
	if !pertenece {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente no pertenece a este entrenador")
		return
	}
	actor, _ := actorDePeticion(r)
	actualizada, err := m.ServicioRutinas.ActualizarPropia(r.Context(), actor, id, entrada)
	if errors.Is(err, dominio.ErrClienteInvalido) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente indicado no existe")
		return
	}
	if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo actualizar la rutina")
		return
	}
	slog.Info("rutina_actualizada", "usuario", identidad.Nombre, "rol", identidad.Rol, "rutina_id", actualizada.ID, "resultado", "actualizada")
	respuesta.Exito(w, http.StatusOK, actualizada)
}

func (m *Manejador) borrarRutina(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if m.ServicioRutinas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo eliminar la rutina")
		return
	}
	rutina, err := m.ServicioRutinas.Obtener(r.Context(), id)
	if err != nil {
		if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
			respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo buscar la rutina")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.Rol != sesion.RolEntrenador || !rutinaVisiblePara(rutina, identidad) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	actor, _ := actorDePeticion(r)
	filas, err := m.ServicioRutinas.EliminarPropia(r.Context(), actor, id)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo eliminar la rutina")
		return
	}
	if filas == 0 {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	slog.Info("rutina_eliminada", "usuario", identidad.Nombre, "rol", identidad.Rol, "rutina_id", id, "resultado", "eliminada")
	respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "Rutina eliminada"})
}

func (m *Manejador) listarEjercicios(w http.ResponseWriter, r *http.Request) {
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El catálogo no está disponible")
		return
	}
	categoria := strings.TrimSpace(r.URL.Query().Get("categoria"))
	nivel := strings.TrimSpace(r.URL.Query().Get("nivel"))
	ejercicios, err := m.ServicioEntrenamiento.ListarEjercicios(r.Context(), categoria, nivel)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el catálogo de ejercicios")
		return
	}
	respuesta.Exito(w, http.StatusOK, ejercicios)
}

func (m *Manejador) listarEjerciciosPersonales(w http.ResponseWriter, r *http.Request) {
	actor, _ := actorDePeticion(r)
	if actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "Necesitas un perfil de cliente")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo no está disponible")
		return
	}
	ejercicios, err := m.ServicioEntrenamiento.ListarEjerciciosPersonales(r.Context(), actor, r.URL.Query().Get("categoria"), r.URL.Query().Get("nivel"))
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener tu catálogo de ejercicios")
		return
	}
	respuesta.Exito(w, http.StatusOK, ejercicios)
}

func (m *Manejador) buscarEjerciciosWger(w http.ResponseWriter, r *http.Request) {
	consulta := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(consulta)) < 2 || len([]rune(consulta)) > 100 {
		respuesta.Error(w, http.StatusBadRequest, "consulta_invalida", "q debe contener entre 2 y 100 caracteres")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo externo no está disponible")
		return
	}
	ejercicios, err := m.ServicioEntrenamiento.BuscarEjerciciosExternos(r.Context(), consulta)
	if err != nil {
		if errors.Is(err, aplicacion.ErrCatalogoExternoNoConfigurado) {
			respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo externo no está disponible")
			return
		}
		respuesta.Error(w, http.StatusBadGateway, "error_catalogo_externo", "No se pudo consultar el catálogo de ejercicios")
		return
	}
	respuesta.Exito(w, http.StatusOK, ejercicios)
}

func (m *Manejador) importarEjercicioWger(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	identificador, err := strconv.ParseUint(id, 10, 64)
	if err != nil || identificador == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id externo debe ser un entero positivo")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo externo no está disponible")
		return
	}
	ejercicio, err := m.ServicioEntrenamiento.ImportarEjercicioExterno(r.Context(), id)
	if err != nil {
		if errors.Is(err, aplicacion.ErrCatalogoExternoNoConfigurado) {
			respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo externo no está disponible")
			return
		}
		if errors.Is(err, aplicacion.ErrEjercicioExternoNoEncontrado) {
			respuesta.Error(w, http.StatusNotFound, "ejercicio_externo_no_encontrado", "El ejercicio no existe en el catálogo externo")
			return
		}
		if errors.Is(err, dominio.ErrEjercicioNoGuardado) {
			respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el ejercicio importado")
			return
		}
		respuesta.Error(w, http.StatusBadGateway, "error_catalogo_externo", "No se pudo importar el ejercicio")
		return
	}
	identidad, _ := sesion.De(r)
	slog.Info("ejercicio_wger_importado", "usuario", identidad.Nombre, "ejercicio_id", ejercicio.ID, "fuente_id", id, "resultado", "ok")
	respuesta.Exito(w, http.StatusOK, ejercicio)
}

func (m *Manejador) crearEjercicio(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.EjercicioEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	entrada.Descripcion = strings.TrimSpace(entrada.Descripcion)
	entrada.Categoria = strings.TrimSpace(entrada.Categoria)
	entrada.Nivel = strings.TrimSpace(entrada.Nivel)
	entrada.Guia = strings.TrimSpace(entrada.Guia)
	entrada.VideoURL = strings.TrimSpace(entrada.VideoURL)
	if entrada.Nombre == "" || entrada.Descripcion == "" || entrada.Categoria == "" || entrada.Nivel == "" || entrada.Guia == "" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos",
			"Nombre, descripción, categoría, nivel y guía son obligatorios")
		return
	}
	if entrada.Nivel != "principiante" && entrada.Nivel != "intermedio" && entrada.Nivel != "avanzado" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "nivel_invalido", "El nivel debe ser principiante, intermedio o avanzado")
		return
	}
	if entrada.VideoURL != "" {
		videoURL, err := url.Parse(entrada.VideoURL)
		if err != nil || videoURL.Scheme != "https" || videoURL.Host == "" || videoURL.User != nil {
			respuesta.Error(w, http.StatusUnprocessableEntity, "video_url_invalida", "video_url debe ser una dirección HTTPS válida")
			return
		}
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El catálogo no está disponible")
		return
	}
	if len([]rune(entrada.Nombre)) > 120 || len([]rune(entrada.Categoria)) > 80 ||
		len([]rune(entrada.Descripcion)) > 2000 || len([]rune(entrada.Guia)) > 2000 ||
		len([]rune(strings.TrimSpace(entrada.Equipo))) > 160 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "ejercicio_invalido", "Revisa el tamaño del nombre, categoría, descripción y guía")
		return
	}
	identidad, _ := sesion.De(r)
	var ejercicio dominio.Ejercicio
	var err error
	if identidad.Rol == sesion.RolCliente {
		actor, _ := actorDePeticion(r)
		ejercicio, err = m.ServicioEntrenamiento.CrearEjercicioPersonal(r.Context(), actor, entrada)
	} else {
		ejercicio, err = m.ServicioEntrenamiento.CrearEjercicio(r.Context(), entrada)
	}
	if err != nil {
		if errors.Is(err, dominio.ErrPermisoDenegado) {
			respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "Necesitas un perfil de cliente")
			return
		}
		if errors.Is(err, dominio.ErrEjercicioNoGuardado) {
			respuesta.Error(w, http.StatusUnprocessableEntity, "ejercicio_no_guardado", "No se pudo guardar el ejercicio")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el ejercicio")
		return
	}
	slog.Info("ejercicio_creado", "usuario", identidad.Nombre, "rol", identidad.Rol, "ejercicio_id", ejercicio.ID, "resultado", "creado")
	respuesta.Exito(w, http.StatusCreated, ejercicio)
}

func (m *Manejador) listarEjerciciosRutina(w http.ResponseWriter, r *http.Request) {
	rutinaID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if m.ServicioRutinas == nil || m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "La planificación no está disponible")
		return
	}
	rutina, err := m.ServicioRutinas.Obtener(r.Context(), rutinaID)
	if err != nil {
		if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
			respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo buscar la rutina")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || !rutinaVisiblePara(rutina, identidad) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	}
	asignaciones, err := m.ServicioEntrenamiento.ListarEjerciciosRutina(r.Context(), rutinaID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener la planificación")
		return
	}
	if identidad.Rol == sesion.RolEntrenador {
		visibles := asignaciones[:0]
		for _, asignacion := range asignaciones {
			if asignacion.Ejercicio.ClientePropietarioID == nil {
				visibles = append(visibles, asignacion)
			}
		}
		asignaciones = visibles
	}
	respuesta.Exito(w, http.StatusOK, asignaciones)
}

func (m *Manejador) asignarEjercicioRutina(w http.ResponseWriter, r *http.Request) {
	rutinaID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var entrada aplicacion.RutinaEjercicioEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido")
		return
	}
	if entrada.EjercicioID == 0 || entrada.Dia < 1 || entrada.Dia > 7 || entrada.Series < 1 ||
		entrada.Repeticiones < 1 || entrada.DescansoSeg < 0 || strings.TrimSpace(entrada.RangoRPE) == "" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos",
			"Ejercicio, día, series, repeticiones, rango RPE y descanso son obligatorios")
		return
	}
	if m.ServicioRutinas == nil || m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "La planificación no está disponible")
		return
	}
	rutina, err := m.ServicioRutinas.Obtener(r.Context(), rutinaID)
	if err != nil {
		if errors.Is(err, dominio.ErrRutinaNoEncontrada) {
			respuesta.Error(w, http.StatusNotFound, "rutina_no_encontrada", "Rutina no encontrada")
			return
		}
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo buscar la rutina")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.Rol != sesion.RolEntrenador || !rutinaVisiblePara(rutina, identidad) {
		respuesta.Error(w, http.StatusNotFound, "rutina_no_encontrada", "Rutina no encontrada")
		return
	}
	asignacion, err := m.ServicioEntrenamiento.AsignarEjercicioRutina(r.Context(), rutinaID, entrada)
	if errors.Is(err, dominio.ErrEjercicioInvalido) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "ejercicio_invalido", "El ejercicio indicado no existe")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo asignar el ejercicio")
		return
	}
	slog.Info("ejercicio_asignado", "usuario", identidad.Nombre, "rol", identidad.Rol, "rutina_id", rutinaID, "asignacion_id", asignacion.ID, "resultado", "creada")
	m.avisarCliente(rutina.ClienteID, "plan_actualizado", rutina.ID, rutina.Estado)
	respuesta.Exito(w, http.StatusCreated, asignacion)
}

func (m *Manejador) asignarEjercicioRutinaAutonoma(w http.ResponseWriter, r *http.Request) {
	rutinaID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolCliente || actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente puede planificar una rutina autónoma")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "La planificación no está disponible")
		return
	}
	var entrada aplicacion.RutinaEjercicioEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	asignacion, err := m.ServicioEntrenamiento.AsignarEjercicioRutinaAutonoma(r.Context(), actor, rutinaID, entrada)
	switch {
	case errors.Is(err, dominio.ErrEjercicioInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "ejercicio_invalido", "El ejercicio indicado no existe")
	case errors.Is(err, dominio.ErrAsignacionInvalida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "asignacion_invalida", "Revisa los datos del ejercicio asignado")
	case errors.Is(err, dominio.ErrDiaRutinaInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "dia_invalido", "El día indicado excede la duración de la rutina")
	case errors.Is(err, dominio.ErrRutinaNoEditable):
		respuesta.Error(w, http.StatusConflict, "rutina_no_editable", "Puedes agregar ejercicios a rutinas pendientes o en progreso")
	case errors.Is(err, dominio.ErrEjercicioYaAsignado):
		respuesta.Error(w, http.StatusConflict, "ejercicio_duplicado", "Ese ejercicio ya está en el día seleccionado")
	case errors.Is(err, dominio.ErrRutinaNoEncontrada):
		respuesta.Error(w, http.StatusNotFound, "rutina_no_encontrada", "Rutina no encontrada")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo asignar el ejercicio")
	default:
		respuesta.Exito(w, http.StatusCreated, asignacion)
	}
}

func (m *Manejador) registrarResultado(w http.ResponseWriter, r *http.Request) {
	rutinaID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var entrada aplicacion.ResultadoEntrenamientoEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido")
		return
	}
	if entrada.RutinaEjercicioID == 0 || entrada.SeriesCompletadas < 0 ||
		entrada.Repeticiones < 0 || entrada.PesoKg < 0 || entrada.RPE < 1 || entrada.RPE > 10 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos",
			"rutina_ejercicio_id, series, repeticiones, peso y RPE válido son obligatorios")
		return
	}

	sesionActual, ok := sesion.De(r)
	if !ok || sesionActual.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "cliente_no_vinculado", "La cuenta no tiene un perfil de cliente asociado")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo registrar el entrenamiento")
		return
	}
	resultado, err := m.ServicioEntrenamiento.RegistrarResultado(r.Context(), rutinaID, sesionActual.ClienteID, entrada)
	switch {
	case errors.Is(err, dominio.ErrRutinaNoEncontrada):
		respuesta.Error(w, http.StatusNotFound, "no_encontrada", "Rutina no encontrada")
		return
	case errors.Is(err, dominio.ErrAsignacionInvalida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "asignacion_invalida", "El ejercicio no pertenece a esta rutina")
		return
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el resultado")
		return
	}
	slog.Info("resultado_registrado", "usuario", sesionActual.Nombre, "rol", sesionActual.Rol, "rutina_id", rutinaID, "resultado_id", resultado.ID, "resultado", "creado")
	respuesta.Exito(w, http.StatusCreated, resultado)
}

func (m *Manejador) verMiProgreso(w http.ResponseWriter, r *http.Request) {
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo obtener el progreso")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	resultados, err := m.ServicioEntrenamiento.ListarProgresoPropio(r.Context(), actor)
	if errors.Is(err, dominio.ErrPermisoDenegado) {
		respuesta.Error(w, http.StatusForbidden, "cliente_no_vinculado", "La cuenta no tiene un perfil de cliente asociado")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el progreso")
		return
	}
	respuesta.Exito(w, http.StatusOK, resultados)
}

func (m *Manejador) verProgresoCliente(w http.ResponseWriter, r *http.Request) {
	clienteID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	if m.ServicioClientes == nil || m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo obtener el progreso")
		return
	}
	pertenece, err := m.ServicioClientes.PerteneceAEntrenador(r.Context(), clienteID, identidad.EntrenadorID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar el cliente")
		return
	}
	if !pertenece {
		respuesta.Error(w, http.StatusNotFound, "cliente_no_encontrado", "Cliente no encontrado")
		return
	}
	actor, _ := actorDePeticion(r)
	resultados, err := m.ServicioEntrenamiento.ListarProgresoGuiado(r.Context(), actor, clienteID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el progreso")
		return
	}
	respuesta.Exito(w, http.StatusOK, resultados)
}
