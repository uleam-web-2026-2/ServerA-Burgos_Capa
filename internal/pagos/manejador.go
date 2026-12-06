package pagos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type Manejador struct {
	Servicio *Servicio
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolEntrenador)).Post("/pagos", m.crear)
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolEntrenador)).Post("/pagos/cobrar", m.crear)
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolEntrenador)).Get("/pagos", m.listar)
	r.With(tokens.Autenticar, sesion.SoloRol(sesion.RolEntrenador)).Get("/pagos/{clave}", m.obtener)
}

func actorUsuario(r *http.Request) (uint, bool) {
	s, ok := sesion.De(r)
	return s.UsuarioID, ok && s.UsuarioID != 0
}

func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	if m.Servicio == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo registrar el pago")
		return
	}
	var solicitud Solicitud
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&solicitud); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo debe ser un único JSON válido")
		return
	}
	if solicitud.ClaveIdempotente == "" {
		solicitud.ClaveIdempotente = r.Header.Get("Idempotency-Key")
	}
	if solicitud.ClaveIdempotente == "" {
		solicitud.ClaveIdempotente = r.Header.Get("X-Idempotency-Key")
	}
	usuarioID, ok := actorUsuario(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	pago, creado, err := m.Servicio.Solicitar(r.Context(), usuarioID, solicitud)
	switch {
	case errors.Is(err, ErrClaveRequerida), errors.Is(err, ErrMontoInvalido),
		errors.Is(err, ErrMonedaInvalida), errors.Is(err, ErrDescripcionRequerida):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_invalidos", err.Error())
	case errors.Is(err, ErrClaveConflictiva):
		respuesta.Error(w, http.StatusConflict, "clave_conflictiva", "La clave ya fue usada con datos distintos")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo registrar el pago")
	default:
		estado := http.StatusAccepted
		if !creado {
			estado = http.StatusOK
		}
		respuesta.Exito(w, estado, pago)
	}
}

func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	if m.Servicio == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo listar los pagos")
		return
	}
	usuarioID, ok := actorUsuario(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	pagos, err := m.Servicio.Listar(r.Context(), usuarioID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudieron listar los pagos")
		return
	}
	respuesta.Exito(w, http.StatusOK, pagos)
}

func (m *Manejador) obtener(w http.ResponseWriter, r *http.Request) {
	if m.Servicio == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo consultar el pago")
		return
	}
	usuarioID, ok := actorUsuario(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	clave := strings.TrimSpace(chi.URLParam(r, "clave"))
	pago, err := m.Servicio.Obtener(r.Context(), usuarioID, clave)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "Pago no encontrado")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo consultar el pago")
		return
	}
	respuesta.Exito(w, http.StatusOK, pago)
}
