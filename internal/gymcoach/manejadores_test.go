package gymcoach

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func enrutadorDePrueba() http.Handler { return enrutadorCon(rolDePrueba) }

func TestCrearRutinaValidaDatosAntesDeAccederABase(t *testing.T) {
	casos := []struct {
		nombre string
		cuerpo string
		codigo int
	}{
		{"JSON roto", `{"titulo":"Fuerza"`, http.StatusBadRequest},
		{"campo desconocido", `{"titulo":"Fuerza","estado":"completada"}`, http.StatusBadRequest},
		{"título vacío", `{"titulo":" ","descripcion":"Rutina","dias_semana":3,"cliente_id":1}`, http.StatusUnprocessableEntity},
		{"días fuera de rango", `{"titulo":"Fuerza","descripcion":"Rutina","dias_semana":8,"cliente_id":1}`, http.StatusUnprocessableEntity},
		{"cliente ausente", `{"titulo":"Fuerza","descripcion":"Rutina","dias_semana":3}`, http.StatusUnprocessableEntity},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/rutinas", strings.NewReader(caso.cuerpo))
			rec := httptest.NewRecorder()
			enrutadorDePrueba().ServeHTTP(rec, req)
			if rec.Code != caso.codigo {
				t.Fatalf("se esperaba %d y llegó %d con cuerpo %s", caso.codigo, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestActualizarRutinaRechazaEstadoEnElCuerpoDelPut(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/rutinas/1", strings.NewReader(
		`{"titulo":"Fuerza","descripcion":"Rutina","dias_semana":3,"estado":"completada","cliente_id":1}`,
	))
	var entrada aplicacion.RutinaActualizacion
	if err := decodificar(req, &entrada); err == nil {
		t.Fatal("el DTO de actualización no debe aceptar el campo estado")
	}
}

func TestIDNoNumericoResponde400(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/rutinas/abc", nil)
	rec := httptest.NewRecorder()
	enrutadorDePrueba().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba %d y llegó %d", http.StatusBadRequest, rec.Code)
	}
}

type repositorioRutinasPermisoPrueba struct{}

func (repositorioRutinasPermisoPrueba) ListarRutinasPropias(_ context.Context, _ dominio.Actor, _ string) ([]dominio.Rutina, error) {
	return nil, nil
}

func (repositorioRutinasPermisoPrueba) CrearRutinaPropia(_ context.Context, _ dominio.Actor, _ *dominio.Rutina) error {
	return nil
}

func (repositorioRutinasPermisoPrueba) ObtenerRutinaPropia(_ context.Context, _ dominio.Actor, _ uint) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (repositorioRutinasPermisoPrueba) ActualizarRutinaPropia(_ context.Context, _ dominio.Actor, _ uint, _ dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (repositorioRutinasPermisoPrueba) EliminarRutinaPropia(_ context.Context, _ dominio.Actor, _ uint) (int64, error) {
	return 0, nil
}

func (repositorioRutinasPermisoPrueba) ActualizarEstadoPropia(_ context.Context, _ dominio.Actor, _ uint, _, _ string) (int64, error) {
	return 0, nil
}

func TestVerRutinaResponde403ParaRolNoPermitido(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	token, err := tokens.Emitir(sesion.Usuario{ID: 9, Nombre: "prueba", Rol: "desconocido"})
	if err != nil {
		t.Fatalf("no se pudo emitir el token de prueba: %v", err)
	}

	r := chi.NewRouter()
	servicio := aplicacion.NuevoServicioRutinas(repositorioRutinasPermisoPrueba{})
	(&Manejador{ServicioRutinas: servicio}).Rutas(r, tokens)

	req := httptest.NewRequest(http.MethodGet, "/rutinas/1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para el rol no permitido y llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestTransicionesDeRutina(t *testing.T) {
	casos := []struct {
		de, a string
		ok    bool
	}{
		{"pendiente", "en_progreso", true},
		{"en_progreso", "completada", true},
		{"pendiente", "completada", false},
		{"completada", "pendiente", false},
		{"completada", "en_progreso", false},
		{"desconocido", "pendiente", false},
	}
	for _, caso := range casos {
		t.Run(caso.de+"_a_"+caso.a, func(t *testing.T) {
			if resultado := puedeTransicionar(caso.de, caso.a); resultado != caso.ok {
				t.Fatalf("puedeTransicionar(%q, %q) = %v; se esperaba %v", caso.de, caso.a, resultado, caso.ok)
			}
		})
	}
}
