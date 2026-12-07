package gymcoach

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioRegistroManejadorPrueba struct{}

func (repositorioRegistroManejadorPrueba) RegistrarLlegada(context.Context, string, string, string, time.Time) (dominio.EventoEmbudo, error) {
	return dominio.EventoEmbudo{}, nil
}

func (repositorioRegistroManejadorPrueba) RegistrarClienteYUsuario(_ context.Context, cliente *dominio.Cliente, usuario *sesion.Usuario, _ dominio.EventoEmbudo) error {
	cliente.ID = 1
	usuario.ID = 1
	clienteID := cliente.ID
	usuario.ClienteID = &clienteID
	return nil
}

func (repositorioRegistroManejadorPrueba) RegistrarEntrenadorYUsuario(_ context.Context, entrenador *dominio.Entrenador, usuario *sesion.Usuario, _ dominio.EventoEmbudo) error {
	entrenador.ID = 1
	usuario.ID = 1
	entrenadorID := entrenador.ID
	usuario.EntrenadorID = &entrenadorID
	return nil
}

func (repositorioRegistroManejadorPrueba) MarcarEmbudoCompletado(context.Context, uint, time.Time) error {
	return nil
}

func enrutadorDePrueba() http.Handler { return enrutadorCon(rolDePrueba) }

func TestRegistroEmiteTokenUsandoTokensDeRutas(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-de-prueba")
	r := chi.NewRouter()
	(&Manejador{
		ServicioRegistro: aplicacion.NuevoServicioRegistro(repositorioRegistroManejadorPrueba{}),
	}).Rutas(r, tokens)

	req := httptest.NewRequest(http.MethodPost, "/registro", strings.NewReader(
		`{"nombre":"Cliente de prueba","correo":"cliente@example.test","usuario":"cliente-prueba","clave":"clave-segura"}`,
	))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba %d y llegó %d con cuerpo %s", http.StatusCreated, rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"token"`) {
		t.Fatalf("la respuesta no incluyó el token de sesión: %s", rec.Body.String())
	}
}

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
	if err := decodificar(httptest.NewRecorder(), req, &entrada); err == nil {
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

func TestBuscarEjerciciosWgerExigeConsultaValida(t *testing.T) {
	for _, ruta := range []string{"/ejercicios/wger", "/ejercicios/wger?q=a"} {
		req := httptest.NewRequest(http.MethodGet, ruta, nil)
		rec := httptest.NewRecorder()
		enrutadorDePrueba().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: se esperaba %d y llegó %d", ruta, http.StatusBadRequest, rec.Code)
		}
	}
}

func TestImportarEjercicioWgerSoloPermiteEntrenador(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/ejercicios/wger/1/importar", nil)
	rec := httptest.NewRecorder()
	enrutadorCon("cliente").ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba %d y llegó %d", http.StatusForbidden, rec.Code)
	}
}

func TestListarMisRutinasRequiereUnClienteAutenticado(t *testing.T) {
	casos := []struct {
		rol        string
		statusCode int
	}{
		{rol: sesion.RolCliente, statusCode: http.StatusInternalServerError},
		{rol: sesion.RolEntrenador, statusCode: http.StatusForbidden},
		{rol: "", statusCode: http.StatusUnauthorized},
	}
	for _, caso := range casos {
		t.Run(caso.rol, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/mis/rutinas", nil)
			rec := httptest.NewRecorder()
			enrutadorCon(caso.rol).ServeHTTP(rec, req)
			if rec.Code != caso.statusCode {
				t.Fatalf("se esperaba %d y llegó %d: %s", caso.statusCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListaEntrenadoresDisponiblesSoloParaClientes(t *testing.T) {
	casos := []struct {
		rol        string
		statusCode int
	}{
		{rol: sesion.RolCliente, statusCode: http.StatusInternalServerError},
		{rol: sesion.RolEntrenador, statusCode: http.StatusForbidden},
		{rol: "", statusCode: http.StatusUnauthorized},
	}
	for _, caso := range casos {
		t.Run(caso.rol, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/entrenadores/disponibles", nil)
			rec := httptest.NewRecorder()
			enrutadorCon(caso.rol).ServeHTTP(rec, req)
			if rec.Code != caso.statusCode {
				t.Fatalf("se esperaba %d y llegó %d: %s", caso.statusCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCreacionDeRutinaAutonomaSoloPermiteCliente(t *testing.T) {
	casos := []struct {
		rol        string
		statusCode int
	}{
		{rol: sesion.RolCliente, statusCode: http.StatusInternalServerError},
		{rol: sesion.RolEntrenador, statusCode: http.StatusForbidden},
		{rol: "", statusCode: http.StatusUnauthorized},
	}
	for _, caso := range casos {
		t.Run(caso.rol, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/mis/rutinas", strings.NewReader(`{"titulo":"Plan","descripcion":"Personal","dias_semana":3}`))
			rec := httptest.NewRecorder()
			enrutadorCon(caso.rol).ServeHTTP(rec, req)
			if rec.Code != caso.statusCode {
				t.Fatalf("se esperaba %d y llegó %d: %s", caso.statusCode, rec.Code, rec.Body.String())
			}
		})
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
			if resultado := dominio.PuedeTransicionar(caso.de, caso.a); resultado != caso.ok {
				t.Fatalf("dominio.PuedeTransicionar(%q, %q) = %v; se esperaba %v", caso.de, caso.a, resultado, caso.ok)
			}
		})
	}
}
