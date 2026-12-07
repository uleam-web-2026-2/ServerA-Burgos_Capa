package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	appmiddleware "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/middleware"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func TestCORSOrigenPermitidoYPreflight(t *testing.T) {
	r := chi.NewRouter()
	r.Use(configurarCORS("http://localhost:5173"))
	r.Post("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("origen permitido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		res := httptest.NewRecorder()

		r.ServeHTTP(res, req)

		if res.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
			t.Fatalf("falta la cabecera CORS permitida: %q", res.Header().Get("Access-Control-Allow-Origin"))
		}
	})

	t.Run("origen no permitido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.Header.Set("Origin", "http://malicioso.example")
		res := httptest.NewRecorder()

		r.ServeHTTP(res, req)

		if res.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("un origen no permitido recibió CORS: %q", res.Header().Get("Access-Control-Allow-Origin"))
		}
	})

	t.Run("preflight permitido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/login", nil)
		req.Header.Set("Origin", "http://localhost:5173")
		req.Header.Set("Access-Control-Request-Method", http.MethodPatch)
		req.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")
		res := httptest.NewRecorder()

		r.ServeHTTP(res, req)

		if res.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
			t.Fatalf("el preflight permitido perdió su origen: %q", res.Header().Get("Access-Control-Allow-Origin"))
		}
		if !strings.Contains(res.Header().Get("Access-Control-Allow-Methods"), http.MethodPatch) {
			t.Fatalf("el preflight no permitió PATCH: %q", res.Header().Get("Access-Control-Allow-Methods"))
		}
		allowedHeaders := strings.ToLower(res.Header().Get("Access-Control-Allow-Headers"))
		if !strings.Contains(allowedHeaders, "authorization") || !strings.Contains(allowedHeaders, "content-type") {
			t.Fatalf("el preflight no permitió los headers necesarios: %q", res.Header().Get("Access-Control-Allow-Headers"))
		}
	})
}

func TestURIDeRegistroNoExponeTokenDeQuery(t *testing.T) {
	var registros bytes.Buffer
	loggerAnterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&registros, nil)))
	defer slog.SetDefault(loggerAnterior)

	for _, ruta := range []string{
		"/ws?ticket=secreto-de-prueba&vista=avisos",
		"/ws?TICKET=secreto-mayusculas",
	} {
		req := httptest.NewRequest(http.MethodGet, ruta, nil)
		registros.Reset()
		handler := appmiddleware.Registro(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		handler.ServeHTTP(httptest.NewRecorder(), req)
		if strings.Contains(registros.String(), "secreto-") {
			t.Fatalf("el registro expuso el token: %s", registros.String())
		}
		if !strings.Contains(registros.String(), `"ruta":"/ws"`) {
			t.Fatalf("el registro no contiene únicamente la ruta: %s", registros.String())
		}
	}
}

func TestLimitadorLoginBloqueaSextoIntento(t *testing.T) {
	r := chi.NewRouter()
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.With(limitadorLogin()).Post("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	for intento := 1; intento <= 6; intento++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "192.0.2.10:4321"
		res := httptest.NewRecorder()

		r.ServeHTTP(res, req)

		if intento <= 5 && res.Code != http.StatusUnauthorized {
			t.Fatalf("intento %d: esperado 401, obtenido %d", intento, res.Code)
		}
		if intento == 6 && res.Code != http.StatusTooManyRequests {
			t.Fatalf("intento 6: esperado 429, obtenido %d", res.Code)
		}
		if intento == 6 {
			retryAfter, err := strconv.Atoi(res.Header().Get("Retry-After"))
			if err != nil || retryAfter <= 0 {
				t.Fatalf("el 429 debe indicar Retry-After positivo; obtenido %q", res.Header().Get("Retry-After"))
			}
			if res.Header().Get("X-RateLimit-Limit") != "5" || res.Header().Get("X-RateLimit-Remaining") != "0" {
				t.Fatalf("cabeceras inesperadas en 429: limit=%q remaining=%q", res.Header().Get("X-RateLimit-Limit"), res.Header().Get("X-RateLimit-Remaining"))
			}
		}
	}
}

func TestLimitadorIPBloqueaDespuesDelMaximo(t *testing.T) {
	r := chi.NewRouter()
	r.With(limitadorIP(2, time.Minute, nil)).Post("/registro", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	for intento := 1; intento <= 3; intento++ {
		req := httptest.NewRequest(http.MethodPost, "/registro", nil)
		req.RemoteAddr = "192.0.2.20:4321"
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)

		esperado := http.StatusNoContent
		if intento == 3 {
			esperado = http.StatusTooManyRequests
		}
		if res.Code != esperado {
			t.Fatalf("intento %d: esperado %d, obtenido %d", intento, esperado, res.Code)
		}
	}
}

func TestLimitadorUsuarioAislaCuentas(t *testing.T) {
	tokens := sesion.NuevosTokens(strings.Repeat("s", 32))
	emitir := func(id uint) string {
		t.Helper()
		perfilID := id
		token, err := tokens.Emitir(sesion.Usuario{
			ID: id, Nombre: "cliente", Rol: sesion.RolCliente, ClienteID: &perfilID,
		})
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	token1 := emitir(10)
	token2 := emitir(11)

	r := chi.NewRouter()
	r.With(tokens.Autenticar, limitadorUsuario(1, time.Minute)).Post("/ws/ticket", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	for _, prueba := range []struct {
		token    string
		esperado int
	}{
		{token: token1, esperado: http.StatusNoContent},
		{token: token1, esperado: http.StatusTooManyRequests},
		{token: token2, esperado: http.StatusNoContent},
	} {
		req := httptest.NewRequest(http.MethodPost, "/ws/ticket", nil)
		req.Header.Set("Authorization", "Bearer "+prueba.token)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != prueba.esperado {
			t.Fatalf("esperado %d, obtenido %d", prueba.esperado, res.Code)
		}
	}
}
