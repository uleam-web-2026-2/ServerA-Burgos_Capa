package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRegistroEscribeJSONSinQueryToken(t *testing.T) {
	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	defer slog.SetDefault(anterior)

	handler := Registro(Recuperacion(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	req := httptest.NewRequest(http.MethodGet, "/ws?ticket=secreto-que-no-debe-salir", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("se esperaba 204 y llegó %d", rec.Code)
	}
	if strings.Contains(buf.String(), "secreto-que-no-debe-salir") {
		t.Fatalf("el log filtró el token de la query: %s", buf.String())
	}

	var entrada map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entrada); err != nil {
		t.Fatalf("el log no es JSON válido: %v (%s)", err, buf.String())
	}
	if entrada["msg"] != "peticion_http" || entrada["ruta"] != "/ws" {
		t.Fatalf("campos JSON inesperados: %+v", entrada)
	}
	if _, tieneTiempo := entrada["time"]; !tieneTiempo {
		t.Fatalf("falta campo time en el registro JSON: %+v", entrada)
	}
}

func TestCabecerasSeguridadEnTodasLasRespuestas(t *testing.T) {
	handler := CabecerasSeguridad(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/ws/ticket", nil))

	cabeceras := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"Permissions-Policy":     "camera=(), microphone=(), geolocation=()",
	}
	for nombre, esperado := range cabeceras {
		if actual := rec.Header().Get(nombre); actual != esperado {
			t.Errorf("%s: esperado %q, se recibió %q", nombre, esperado, actual)
		}
	}
}

type responseWriterConLimites struct {
	http.ResponseWriter
	lectura   time.Time
	escritura time.Time
}

func (w *responseWriterConLimites) SetReadDeadline(deadline time.Time) error {
	w.lectura = deadline
	return nil
}

func (w *responseWriterConLimites) SetWriteDeadline(deadline time.Time) error {
	w.escritura = deadline
	return nil
}

func TestLimitesHTTPNoCortaWebSocket(t *testing.T) {
	for _, ruta := range []string{"/api", "/ws"} {
		base := httptest.NewRecorder()
		w := &responseWriterConLimites{ResponseWriter: base}
		limitesAplicados := false
		handler := LimitesHTTP(time.Second)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			limitado, ok := w.(*responseWriterConLimites)
			limitesAplicados = ok && !limitado.lectura.IsZero() && !limitado.escritura.IsZero()
			w.WriteHeader(http.StatusNoContent)
		}))
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, ruta, nil))

		if ruta == "/ws" && limitesAplicados {
			t.Fatal("no se debían fijar plazos para WebSocket")
		}
		if ruta == "/api" && !limitesAplicados {
			t.Fatal("faltan plazos HTTP")
		}
	}
}
