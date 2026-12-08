package gymcoach

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
)

func (m *Manejador) crearComentarioEntrenador(w http.ResponseWriter, r *http.Request) {
	clienteID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	resultadoID, err := strconv.ParseUint(chi.URLParam(r, "resultadoID"), 10, 64)
	if err != nil || resultadoID == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id del resultado debe ser un entero positivo")
		return
	}
	var entrada struct {
		Texto string `json:"texto"`
	}
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Texto = strings.TrimSpace(entrada.Texto)
	if entrada.Texto == "" || utf8.RuneCountInString(entrada.Texto) > 2000 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "comentario_invalido", "El comentario debe tener entre 1 y 2000 caracteres")
		return
	}
	if m.ServicioEntrenamiento == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo guardar el comentario")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	comentario, err := m.ServicioEntrenamiento.CrearComentarioPropio(r.Context(), actor, clienteID, uint(resultadoID), entrada.Texto)
	switch {
	case errors.Is(err, aplicacion.ErrComentarioInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "comentario_invalido", "El comentario debe tener entre 1 y 2000 caracteres")
		return
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	case errors.Is(err, dominio.ErrResultadoNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "resultado_no_encontrado", "No se encontró el resultado de ese cliente")
		return
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el comentario")
		return
	}
	slog.Info("comentario_entrenador_creado", "usuario", actor.Nombre, "cliente_id", clienteID, "resultado_id", resultadoID, "comentario_id", comentario.ID, "resultado", "creado")
	m.avisarCliente(clienteID, "comentario_entrenador", comentario.ID, "nuevo")
	respuesta.Exito(w, http.StatusCreated, comentario)
}
