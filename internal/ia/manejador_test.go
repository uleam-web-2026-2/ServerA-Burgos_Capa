package ia

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
