package gymcoach

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func TestRutasAplicanLimitadoresConfigurados(t *testing.T) {
	limitarSiempre := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		})
	}
	tokens := sesion.NuevosTokens("secreto-de-prueba-con-32-bytes-minimo")
	perfilID := uint(9)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 9, Nombre: "cliente", Rol: sesion.RolCliente, ClienteID: &perfilID,
	})
	if err != nil {
		t.Fatal(err)
	}

	r := chi.NewRouter()
	(&Manejador{
		LimitarRegistro: limitarSiempre,
		LimitarEmbudo:   limitarSiempre,
		LimitarPagos:    limitarSiempre,
	}).Rutas(r, tokens)

	for _, ruta := range []string{"/registro", "/embudo/llegada"} {
		req := httptest.NewRequest(http.MethodPost, ruta, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusTooManyRequests {
			t.Errorf("%s: se esperaba 429, se recibió %d", ruta, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/ordenes-pago", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("/ordenes-pago: se esperaba 429, se recibió %d", rec.Code)
	}
}
