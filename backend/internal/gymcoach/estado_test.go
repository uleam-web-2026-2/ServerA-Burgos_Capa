package gymcoach

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

// El cliente cambia el estado: lo que se valida ANTES de tocar la base.
func TestCambiarEstadoValidaAntesDeAccederABase(t *testing.T) {
	casos := []struct {
		nombre, ruta, cuerpo string
		codigo               int
	}{
		{"id no numérico", "/rutinas/abc", `{"estado":"en_progreso"}`, http.StatusBadRequest},
		{"JSON roto", "/rutinas/1", `{"estado":`, http.StatusBadRequest},
		{"campo desconocido", "/rutinas/1", `{"estado":"en_progreso","otro":1}`, http.StatusBadRequest},
		{"estado inventado", "/rutinas/1", `{"estado":"inventado"}`, http.StatusUnprocessableEntity},
		{"estado vacío", "/rutinas/1", `{}`, http.StatusUnprocessableEntity},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, c.ruta, strings.NewReader(c.cuerpo))
			rec := httptest.NewRecorder()
			enrutadorCon(sesion.RolCliente).ServeHTTP(rec, req)
			if rec.Code != c.codigo {
				t.Fatalf("se esperaba %d y llegó %d con cuerpo %s", c.codigo, rec.Code, rec.Body.String())
			}
		})
	}
}

// El entrenador no cambia el estado: el guardia de rol responde 403.
func TestEntrenadorNoCambiaElEstado(t *testing.T) {
	req := httptest.NewRequest(http.MethodPatch, "/rutinas/1", strings.NewReader(`{"estado":"en_progreso"}`))
	rec := httptest.NewRecorder()
	enrutadorCon(sesion.RolEntrenador).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 y llegó %d con cuerpo %s", rec.Code, rec.Body.String())
	}
}

func TestCambiarEstadoRechazaCuerpoJSONExcesivo(t *testing.T) {
	cuerpo := `{"estado":"en_progreso","extra":"` + strings.Repeat("x", int(maximoJSONBytes)) + `"}`
	req := httptest.NewRequest(http.MethodPatch, "/rutinas/1", strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()
	enrutadorCon(sesion.RolCliente).ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("se esperaba 413 y llegó %d con cuerpo %s", rec.Code, rec.Body.String())
	}
}

// El cliente no entra a las rutas del entrenador.
func TestClienteNoUsaLasRutasDelEntrenador(t *testing.T) {
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/clientes"},
		{"POST", "/clientes"},
		{"POST", "/rutinas"},
		{"PUT", "/rutinas/1"},
		{"DELETE", "/rutinas/1"},
		{"POST", "/ejercicios"},
		{"POST", "/ejercicios/wger/1/importar"},
		{"POST", "/rutinas/1/ejercicios"},
		{"GET", "/clientes/1/progreso"},
		{"GET", "/plantillas"},
		{"POST", "/plantillas"},
		{"POST", "/plantillas/1/asignar"},
		{"POST", "/clientes/1/progreso/1/comentarios"},
	}
	for _, p := range rutas {
		t.Run(p.metodo+" "+p.ruta, func(t *testing.T) {
			req := httptest.NewRequest(p.metodo, p.ruta, strings.NewReader(`{}`))
			rec := httptest.NewRecorder()
			enrutadorCon(sesion.RolCliente).ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("se esperaba 403 y llegó %d", rec.Code)
			}
		})
	}
}

func TestListarRutinasRechazaFiltroInvalidoAntesDeAccederABase(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/rutinas?estado=terminada", nil)
	rec := httptest.NewRecorder()
	enrutadorCon(sesion.RolEntrenador).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("se esperaba %d y llegó %d con cuerpo %s",
			http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	}
}

func TestClientePuedeConsultarSusRutinas(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/rutinas?estado=terminada", nil)
	rec := httptest.NewRecorder()
	enrutadorCon(sesion.RolCliente).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("el filtro inválido debe responder 422 antes de consultar el servicio; llegó %d con cuerpo %s", rec.Code, rec.Body.String())
	}
}

func TestLecturasDeCatalogoYPlanificacionAceptanAmbosRoles(t *testing.T) {
	casos := []struct {
		rol, ruta string
	}{
		{sesion.RolEntrenador, "/ejercicios"},
		{sesion.RolCliente, "/ejercicios"},
		{sesion.RolEntrenador, "/ejercicios/wger?q=press"},
		{sesion.RolCliente, "/ejercicios/wger?q=press"},
		{sesion.RolEntrenador, "/rutinas/1/ejercicios"},
		{sesion.RolCliente, "/rutinas/1/ejercicios"},
	}
	for _, caso := range casos {
		t.Run(caso.rol+" "+caso.ruta, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, caso.ruta, nil)
			rec := httptest.NewRecorder()
			enrutadorCon(caso.rol).ServeHTTP(rec, req)
			if rec.Code == http.StatusForbidden {
				t.Fatalf("la ruta compartida rechazó al rol %s: %s", caso.rol, rec.Body.String())
			}
		})
	}
}

func TestRutinaVisibleSoloParaSuClienteOEntrenador(t *testing.T) {
	autor := uint(8)
	rutina := aplicacion.RutinaSalida{
		EntrenadorAutorID: &autor,
		ClienteID:         21,
		Cliente: &aplicacion.ClienteSalida{
			ID: 21, EntrenadorID: 8, ModalidadEntrenamiento: dominio.ModalidadGuiada,
		},
	}
	casos := []struct {
		nombre string
		sesion sesion.Sesion
		ok     bool
	}{
		{"cliente dueño", sesion.Sesion{Rol: sesion.RolCliente, ClienteID: 21}, true},
		{"cliente ajeno", sesion.Sesion{Rol: sesion.RolCliente, ClienteID: 22}, false},
		{"entrenador dueño", sesion.Sesion{Rol: sesion.RolEntrenador, EntrenadorID: 8}, true},
		{"entrenador ajeno", sesion.Sesion{Rol: sesion.RolEntrenador, EntrenadorID: 9}, false},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if visible := rutinaVisiblePara(rutina, caso.sesion); visible != caso.ok {
				t.Fatalf("rutinaVisiblePara() = %v; esperado %v", visible, caso.ok)
			}
		})
	}
	rutina.EntrenadorAutorID = nil
	if rutinaVisiblePara(rutina, sesion.Sesion{Rol: sesion.RolEntrenador, EntrenadorID: autor}) {
		t.Fatal("la modalidad guiada no comparte las rutinas personales")
	}
}
