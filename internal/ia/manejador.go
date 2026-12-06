package ia

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type Manejador struct {
	Servicio  *Servicio
	Proveedor string
}

func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens, intentos int) {
	r.With(
		tokens.Autenticar,
		httprate.LimitBy(intentos, time.Minute, claveUsuarioIA),
	).Post("/reservas/interpretar", m.interpretar)
}

func claveUsuarioIA(r *http.Request) (string, error) {
	s, ok := sesion.De(r)
	if !ok || s.UsuarioID == 0 {
		return "ia-sin-sesion", nil
	}
	return "ia-usuario-" + fmtUint(s.UsuarioID), nil
}

func fmtUint(valor uint) string {
	return fmt.Sprintf("%d", valor)
}

func (m *Manejador) interpretar(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Texto    string `json:"texto"`
		Consulta string `json:"consulta"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entrada); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo debe ser un único JSON válido")
		return
	}
	if entrada.Texto == "" {
		entrada.Texto = entrada.Consulta
	}
	if m.Servicio == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", "El servicio de IA no está disponible")
		return
	}
	texto, err := m.Servicio.Interpretar(r.Context(), entrada.Texto)
	switch {
	case errors.Is(err, ErrTextoRequerido), errors.Is(err, ErrTextoMuyLargo):
		respuesta.Error(w, http.StatusUnprocessableEntity, "texto_invalido", err.Error())
	case errors.Is(err, ErrProveedorNoDisponible), errors.Is(err, ErrProveedorInvalido):
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", "El proveedor de IA no está disponible")
	case err != nil:
		respuesta.Error(w, http.StatusBadGateway, "ia_error", "No se pudo interpretar el texto")
	default:
		respuesta.Exito(w, http.StatusOK, map[string]any{
			"proveedor":      m.Proveedor,
			"interpretacion": texto,
		})
	}
}
