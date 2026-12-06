package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistroEscribeJSONSinQueryToken(t *testing.T) {
	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	defer slog.SetDefault(anterior)

	handler := Registro(Recuperacion(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	req := httptest.NewRequest(http.MethodGet, "/ws?token=secreto-que-no-debe-salir", nil)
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
