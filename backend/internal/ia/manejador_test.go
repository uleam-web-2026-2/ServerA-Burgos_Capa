package ia

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func TestIARateLimitEsPorUsuarioAutenticado(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-ia-prueba")
	r := chi.NewRouter()
	(&Manejador{Servicio: NuevoServicio(ModeloSimulado{})}).Rutas(r, tokens, 1)

	tokenUsuario1 := tokenIAPrueba(t, tokens, 1)
	for intento := 0; intento < 2; intento++ {
		peticion := httptest.NewRequest(http.MethodPost, "/reservas/interpretar",
			strings.NewReader(`{"consulta":"rutina de fuerza"}`))
		peticion.Header.Set("Authorization", "Bearer "+tokenUsuario1)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, peticion)
		esperado := http.StatusOK
		if intento == 1 {
			esperado = http.StatusTooManyRequests
		}
		if rec.Code != esperado {
			t.Fatalf("intento %d: se esperaba %d; llegó %d: %s", intento+1, esperado, rec.Code, rec.Body.String())
		}
	}

	peticion := httptest.NewRequest(http.MethodPost, "/reservas/interpretar",
		strings.NewReader(`{"texto":"rutina de movilidad"}`))
	peticion.Header.Set("Authorization", "Bearer "+tokenIAPrueba(t, tokens, 2))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusOK {
		t.Fatalf("un usuario distinto debe conservar su cuota; llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestIARutaRequiereAutenticacion(t *testing.T) {
	r := chi.NewRouter()
	tokens := sesion.NuevosTokens("secreto-ia-prueba")
	(&Manejador{Servicio: NuevoServicio(ModeloSimulado{})}).Rutas(r, tokens, 2)

	peticion := httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(`{"texto":"rutina"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401; llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func tokenIAPrueba(t *testing.T, tokens *sesion.Tokens, id uint) string {
	t.Helper()
	perfilID := id
	token, err := tokens.Emitir(sesion.Usuario{
		ID: id, Nombre: fmt.Sprintf("usuario-%d", id), Rol: sesion.RolEntrenador, EntrenadorID: &perfilID,
	})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestManejadorIARechazaJSONAdicional(t *testing.T) {
	manejador := &Manejador{Servicio: NuevoServicio(ModeloSimulado{})}
	req := httptest.NewRequest(http.MethodPost, "/reservas/interpretar",
		strings.NewReader(`{"texto":"primero"} {"texto":"segundo"}`))
	rec := httptest.NewRecorder()

	manejador.interpretar(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400; llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestManejadorIALimitaTamanioDelCuerpo(t *testing.T) {
	manejador := &Manejador{Servicio: NuevoServicio(ModeloSimulado{})}
	cuerpo := `{"texto":"` + strings.Repeat("x", 1<<20) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/reservas/interpretar", strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()

	manejador.interpretar(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("se esperaba 413; llegó %d: %s", rec.Code, rec.Body.String())
	}
}
