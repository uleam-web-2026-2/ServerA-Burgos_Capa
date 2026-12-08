package gymcoach

import (
	"errors"
	"net/http"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/ia"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type solicitudPropuestaRutina struct {
	Objetivo   string `json:"objetivo"`
	DiasSemana int    `json:"dias_semana"`
}

func (m *Manejador) proponerRutinaAutonoma(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolCliente || actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente vinculado puede solicitar una propuesta")
		return
	}
	if m.ServicioBienestar == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo validar la modalidad de entrenamiento")
		return
	}
	perfil, err := m.ServicioBienestar.PerfilPropio(r.Context(), actor)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar la modalidad de entrenamiento")
		return
	}
	if perfil.ModalidadEntrenamiento != dominio.ModalidadAutonoma {
		respuesta.Error(w, http.StatusForbidden, "modo_no_autonomo", "Las propuestas personales están disponibles en modo autónomo")
		return
	}
	m.proponerRutina(w, r, actor)
}

func (m *Manejador) proponerRutinaEntrenador(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	clienteID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if !m.clienteGuiadoDelEntrenador(w, r, clienteID, actor.EntrenadorID) {
		return
	}
	m.proponerRutina(w, r, actor)
}

func (m *Manejador) proponerRutina(w http.ResponseWriter, r *http.Request, actor dominio.Actor) {
	if m.ServicioPropuestas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo generar la propuesta")
		return
	}
	var entrada solicitudPropuestaRutina
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe incluir objetivo y dias_semana en un único JSON válido")
		return
	}
	propuesta, err := m.ServicioPropuestas.Proponer(
		ia.ConRol(r.Context(), actor.Rol),
		entrada.Objetivo,
		entrada.DiasSemana,
	)
	switch {
	case errors.Is(err, aplicacion.ErrObjetivoPropuestaInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "objetivo_invalido", "Indica un objetivo de hasta 300 caracteres y entre 1 y 7 días")
	case errors.Is(err, aplicacion.ErrPropuestaIAInvalida):
		respuesta.Error(w, http.StatusBadGateway, "propuesta_ia_invalida", "La IA no devolvió una propuesta válida; inténtalo nuevamente")
	case errors.Is(err, aplicacion.ErrCatalogoPropuestaVacio),
		errors.Is(err, aplicacion.ErrModeloPropuestaNoDisponible),
		errors.Is(err, ia.ErrProveedorNoDisponible), errors.Is(err, ia.ErrProveedorInvalido):
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", "No se pudo generar una propuesta en este momento")
	case errors.Is(err, aplicacion.ErrContextoPropuestaMuyLargo):
		respuesta.Error(w, http.StatusServiceUnavailable, "catalogo_no_disponible", "El catálogo es demasiado amplio para generar una propuesta ahora")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo generar la propuesta")
	default:
		respuesta.Exito(w, http.StatusOK, map[string]any{
			"proveedor": m.ProveedorIA,
			"propuesta": propuesta,
		})
	}
}

func (m *Manejador) aplicarPropuestaAutonoma(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolCliente || actor.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "rol_no_permitido", "Solo un cliente vinculado puede aplicar una propuesta")
		return
	}
	m.aplicarPropuesta(w, r, actor, actor.ClienteID)
}

func (m *Manejador) aplicarPropuestaEntrenador(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorDePeticion(r)
	if !ok || actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	clienteID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	if !m.clienteGuiadoDelEntrenador(w, r, clienteID, actor.EntrenadorID) {
		return
	}
	m.aplicarPropuesta(w, r, actor, clienteID)
}

func (m *Manejador) aplicarPropuesta(w http.ResponseWriter, r *http.Request, actor dominio.Actor, clienteID uint) {
	if m.ServicioPropuestas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo aplicar la propuesta")
		return
	}
	var propuesta aplicacion.PropuestaRutina
	if err := decodificar(w, r, &propuesta); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe incluir una propuesta de rutina válida")
		return
	}
	rutina, err := m.ServicioPropuestas.Aplicar(r.Context(), actor, clienteID, propuesta)
	switch {
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "modo_no_permitido", "La propuesta no se puede aplicar en esta modalidad o cuenta")
	case errors.Is(err, aplicacion.ErrPropuestaIAInvalida), errors.Is(err, dominio.ErrEjercicioInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "propuesta_invalida", "La propuesta ya no es válida; genera una nueva")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo aplicar la propuesta")
	default:
		if actor.Rol == dominio.RolEntrenador {
			m.avisarCliente(rutina.ClienteID, "rutina_asignada", rutina.ID, rutina.Estado)
		}
		respuesta.Exito(w, http.StatusCreated, aplicacion.RutinaSalidaDesdeDominio(rutina))
	}
}

func (m *Manejador) clienteGuiadoDelEntrenador(w http.ResponseWriter, r *http.Request, clienteID, entrenadorID uint) bool {
	if m.ServicioClientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo validar el cliente")
		return false
	}
	pertenece, err := m.ServicioClientes.PerteneceAEntrenador(r.Context(), clienteID, entrenadorID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo validar el cliente")
		return false
	}
	if !pertenece {
		respuesta.Error(w, http.StatusNotFound, "cliente_no_encontrado", "No se encontró un cliente guiado de este entrenador")
		return false
	}
	return true
}
