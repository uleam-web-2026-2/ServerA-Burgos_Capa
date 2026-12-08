package gymcoach

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
)

func (m *Manejador) listarPlantillas(w http.ResponseWriter, r *http.Request) {
	if m.ServicioPlantillas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudieron consultar las plantillas")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	plantillas, err := m.ServicioPlantillas.ListarPropias(r.Context(), actor)
	if errors.Is(err, dominio.ErrPermisoDenegado) {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudieron consultar las plantillas")
		return
	}
	respuesta.Exito(w, http.StatusOK, plantillas)
}

func (m *Manejador) crearPlantilla(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.PlantillaRutinaEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	if m.ServicioPlantillas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo guardar la plantilla")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	plantilla, err := m.ServicioPlantillas.CrearPropia(r.Context(), actor, entrada)
	switch {
	case errors.Is(err, aplicacion.ErrDatosPlantillaInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_plantilla_invalidos", "Revise el título, descripción, días y ejercicios de la plantilla")
		return
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	case errors.Is(err, dominio.ErrEjercicioInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "ejercicio_invalido", "Uno o más ejercicios no existen")
		return
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar la plantilla")
		return
	}
	slog.Info("plantilla_creada", "usuario", actor.Nombre, "plantilla_id", plantilla.ID, "resultado", "creada")
	respuesta.Exito(w, http.StatusCreated, plantilla)
}

func (m *Manejador) asignarPlantilla(w http.ResponseWriter, r *http.Request) {
	plantillaID, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	var entrada aplicacion.AsignarPlantillaEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	if m.ServicioPlantillas == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo asignar la plantilla")
		return
	}
	actor, ok := actorDePeticion(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "se requiere una sesión válida")
		return
	}
	rutina, err := m.ServicioPlantillas.AsignarPropia(r.Context(), actor, plantillaID, entrada)
	switch {
	case errors.Is(err, aplicacion.ErrDatosPlantillaInvalidos):
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_plantilla_invalidos", "cliente_id debe ser un entero positivo")
		return
	case errors.Is(err, dominio.ErrPermisoDenegado):
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "La cuenta no tiene un perfil de entrenador asociado")
		return
	case errors.Is(err, dominio.ErrPlantillaNoEncontrada):
		respuesta.Error(w, http.StatusNotFound, "plantilla_no_encontrada", "Plantilla no encontrada")
		return
	case errors.Is(err, dominio.ErrClienteInvalido):
		respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente no pertenece a este entrenador")
		return
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo asignar la plantilla")
		return
	}
	slog.Info("plantilla_asignada", "usuario", actor.Nombre, "plantilla_id", plantillaID, "cliente_id", entrada.ClienteID, "rutina_id", rutina.ID, "resultado", "creada")
	m.avisarCliente(rutina.ClienteID, "rutina_asignada", rutina.ID, rutina.Estado)
	respuesta.Exito(w, http.StatusCreated, aplicacion.RutinaSalidaDesdeDominio(rutina))
}
