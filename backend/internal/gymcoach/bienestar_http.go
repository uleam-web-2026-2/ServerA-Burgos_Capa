package gymcoach

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/nutricion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func (m *Manejador) actorBienestar(w http.ResponseWriter, r *http.Request, rol string) (dominio.Actor, bool) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != rol {
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para consultar estos datos")
		return dominio.Actor{}, false
	}
	if m.ServicioBienestar == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El seguimiento de bienestar no está disponible")
		return dominio.Actor{}, false
	}
	return actor, true
}

func (m *Manejador) verMiPerfilBienestar(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	perfil, err := m.ServicioBienestar.PerfilPropio(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener tu perfil de bienestar")
		return
	}
	respuesta.Exito(w, http.StatusOK, perfil)
}

func (m *Manejador) cambiarMiModalidad(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	var entrada aplicacion.ModalidadEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "Indica la modalidad y, si corresponde, tu entrenador")
		return
	}
	perfil, err := m.ServicioBienestar.CambiarModalidadPropia(r.Context(), actor, entrada)
	switch {
	case errors.Is(err, aplicacion.ErrDatosBienestarInvalidos), errors.Is(err, dominio.ErrEntrenadorInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "modalidad_invalida", "Selecciona una modalidad y un entrenador disponible si eliges el modo guiado")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "Necesitas un perfil de cliente")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo actualizar la modalidad")
	default:
		respuesta.Exito(w, http.StatusOK, perfil)
	}
}

func (m *Manejador) listarEntrenadoresDisponibles(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	entrenadores, err := m.ServicioBienestar.EntrenadoresDisponibles(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener la lista de entrenadores")
		return
	}
	respuesta.Exito(w, http.StatusOK, entrenadores)
}

func (m *Manejador) guardarMiPerfilBienestar(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	var entrada aplicacion.PerfilBienestarEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe contener estatura, objetivo y consentimiento válidos")
		return
	}
	perfil, err := m.ServicioBienestar.GuardarPerfilPropio(r.Context(), actor, entrada)
	switch {
	case errors.Is(err, aplicacion.ErrDatosBienestarInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_bienestar_invalidos", "Revisa la modalidad, entrenador, estatura y objetivo indicados")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para modificar este perfil")
	case errors.Is(err, dominio.ErrEntrenadorInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "entrenador_invalido", "Selecciona un entrenador disponible")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar tu perfil de bienestar")
	default:
		respuesta.Exito(w, http.StatusOK, perfil)
	}
}

func (m *Manejador) listarMisMediciones(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	mediciones, err := m.ServicioBienestar.MedicionesPropias(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudieron obtener tus mediciones")
		return
	}
	respuesta.Exito(w, http.StatusOK, mediciones)
}

func (m *Manejador) registrarMiMedicion(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	var entrada struct {
		PesoKg         float64  `json:"peso_kg"`
		GrasaCorporal  *float64 `json:"grasa_corporal_pct"`
		MasaMuscularKg *float64 `json:"masa_muscular_kg"`
		CinturaCm      *float64 `json:"cintura_cm"`
	}
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe contener una medición válida")
		return
	}
	medicion, err := m.ServicioBienestar.RegistrarMedicionPropia(r.Context(), actor, dominio.MedicionCorporal{
		PesoKg:         entrada.PesoKg,
		GrasaCorporal:  entrada.GrasaCorporal,
		MasaMuscularKg: entrada.MasaMuscularKg,
		CinturaCm:      entrada.CinturaCm,
	})
	switch {
	case errors.Is(err, aplicacion.ErrDatosBienestarInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "medicion_invalida", "Revisa los valores de la medición")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para registrar esta medición")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar la medición")
	default:
		respuesta.Exito(w, http.StatusCreated, medicion)
	}
}

func (m *Manejador) listarMiAlimentacion(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	registros, err := m.ServicioBienestar.AlimentacionPropia(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener tu registro de alimentos")
		return
	}
	respuesta.Exito(w, http.StatusOK, registros)
}

func (m *Manejador) registrarMiAlimentacion(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	var entrada struct {
		Nombre         string    `json:"nombre"`
		Marca          string    `json:"marca"`
		CodigoProducto string    `json:"codigo_producto"`
		CantidadGramos float64   `json:"cantidad_gramos"`
		CaloriasKcal   float64   `json:"calorias_kcal"`
		ProteinaG      float64   `json:"proteina_g"`
		CarbohidratosG float64   `json:"carbohidratos_g"`
		GrasaG         float64   `json:"grasa_g"`
		ConsumidoEn    time.Time `json:"consumido_en"`
		Fuente         string    `json:"fuente"`
	}
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe contener un registro de alimento válido")
		return
	}
	registro, err := m.ServicioBienestar.RegistrarAlimentacionPropia(r.Context(), actor, dominio.RegistroAlimentacion{
		Nombre:         entrada.Nombre,
		Marca:          entrada.Marca,
		CodigoProducto: entrada.CodigoProducto,
		CantidadGramos: entrada.CantidadGramos,
		CaloriasKcal:   entrada.CaloriasKcal,
		ProteinaG:      entrada.ProteinaG,
		CarbohidratosG: entrada.CarbohidratosG,
		GrasaG:         entrada.GrasaG,
		ConsumidoEn:    entrada.ConsumidoEn,
		Fuente:         entrada.Fuente,
	})
	switch {
	case errors.Is(err, aplicacion.ErrDatosBienestarInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "alimento_invalido", "Revisa el alimento, la porción y los nutrientes")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para guardar este alimento")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el alimento")
	default:
		respuesta.Exito(w, http.StatusCreated, registro)
	}
}

func (m *Manejador) buscarAlimento(w http.ResponseWriter, r *http.Request) {
	if m.BuscadorAlimentos == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "busqueda_no_disponible", "La búsqueda de alimentos no está configurada")
		return
	}
	codigo := strings.TrimSpace(r.URL.Query().Get("codigo"))
	producto, err := m.BuscadorAlimentos.BuscarPorCodigo(r.Context(), codigo)
	switch {
	case errors.Is(err, nutricion.ErrCodigoProductoInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "codigo_invalido", "Ingresa un código de barras numérico de 8 a 14 dígitos")
	case errors.Is(err, nutricion.ErrProductoNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "producto_no_encontrado", "No se encontró el producto en Open Food Facts")
	case errors.Is(err, nutricion.ErrNutricionNoDisponible):
		respuesta.Error(w, http.StatusUnprocessableEntity, "nutricion_no_disponible", "El producto no tiene datos nutricionales completos")
	case err != nil:
		respuesta.Error(w, http.StatusBadGateway, "proveedor_no_disponible", "No se pudo consultar Open Food Facts; intenta de nuevo más tarde")
	default:
		respuesta.Exito(w, http.StatusOK, producto)
	}
}

func (m *Manejador) listarMisSesiones(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	sesiones, err := m.ServicioBienestar.SesionesPropias(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudieron obtener tus sesiones")
		return
	}
	respuesta.Exito(w, http.StatusOK, sesiones)
}

func (m *Manejador) registrarMiSesion(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolCliente)
	if !ok {
		return
	}
	var entrada struct {
		RutinaID        *uint                           `json:"rutina_id"`
		DuracionMinutos int                             `json:"duracion_minutos"`
		Dia             *int                            `json:"dia"`
		ClaveRegistro   *string                         `json:"clave_registro"`
		Series          []aplicacion.SerieSesionEntrada `json:"series"`
	}
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe contener una duración válida")
		return
	}
	series := make([]dominio.ResultadoEntrenamiento, 0, len(entrada.Series))
	for _, serie := range entrada.Series {
		series = append(series, dominio.ResultadoEntrenamiento{
			EjercicioRealizadoID: serie.EjercicioRealizadoID,
			RutinaEjercicioID:    serie.RutinaEjercicioID, NumeroSerie: &serie.NumeroSerie,
			Repeticiones: serie.Repeticiones, PesoKg: serie.PesoKg, RPE: serie.RPE,
		})
	}
	sesionGuardada, err := m.ServicioBienestar.RegistrarSesionPropia(r.Context(), actor, dominio.SesionEntrenamiento{
		RutinaID:          entrada.RutinaID,
		DuracionMinutos:   entrada.DuracionMinutos,
		Dia:               entrada.Dia,
		ClaveRegistro:     entrada.ClaveRegistro,
		SeriesRegistradas: series,
	})
	switch {
	case errors.Is(err, aplicacion.ErrDatosBienestarInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "duracion_invalida", "La duración debe estar entre 1 y 600 minutos")
	case errors.Is(err, aplicacion.ErrSesionInvalida), errors.Is(err, dominio.ErrDiaRutinaInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "sesion_invalida", "Revisa los datos de la sesión y el día de entrenamiento")
	case errors.Is(err, dominio.ErrAsignacionInvalida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "asignacion_invalida", "Uno de los ejercicios no pertenece al día seleccionado")
	case errors.Is(err, dominio.ErrEjercicioInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "alternativa_invalida", "Uno de los ejercicios alternativos ya no está disponible")
	case errors.Is(err, dominio.ErrRutinaNoEncontrada):
		respuesta.Error(w, http.StatusNotFound, "rutina_no_encontrada", "La rutina indicada no pertenece a tu cuenta")
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "permiso_denegado", "No tienes permiso para registrar esta sesión")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar la sesión")
	default:
		respuesta.Exito(w, http.StatusCreated, sesionGuardada)
	}
}

func (m *Manejador) verBienestarCliente(w http.ResponseWriter, r *http.Request) {
	actor, ok := m.actorBienestar(w, r, sesion.RolEntrenador)
	if !ok {
		return
	}
	clienteID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	datos, err := m.ServicioBienestar.CompartidoConEntrenador(r.Context(), actor, clienteID)
	switch {
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "bienestar_no_compartido", "El cliente no te ha dado permiso para ver su perfil y mediciones")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el seguimiento del cliente")
	default:
		respuesta.Exito(w, http.StatusOK, datos)
	}
}
