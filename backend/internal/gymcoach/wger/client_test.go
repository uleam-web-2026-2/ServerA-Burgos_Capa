package wger

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBuscarEjerciciosMapeaTraduccionSeguraYCacheaCatalogo(t *testing.T) {
	var solicitudes int32
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&solicitudes, 1)
		if r.URL.Path != "/api/v2/exerciseinfo/" || r.URL.Query().Get("limit") != "1000" {
			t.Errorf("solicitud inesperada a wger: %s", r.URL.String())
		}
		fmt.Fprint(w, `{
			"next": null,
			"results": [{
				"id": 42,
				"category": {"name": "Piernas"},
				"muscles": [{"name": "Quadriceps", "name_en": "Quads"}],
				"equipment": [{"name": "Barbell"}],
				"license": {"short_name": "CC-BY-SA 4", "url": "https://creativecommons.org/licenses/by-sa/4.0/"},
				"license_author": "autora",
				"translations": [
					{"language": 2, "name": "Squat", "description": "<p>English guide</p>"},
					{"language": 4, "name": "Sentadilla", "description": "<ol><li>Baje &amp; suba.</li><li>Mantenga control.</li></ol>"}
				]
			}]
		}`)
	}))
	defer servidor.Close()

	client := newClient(servidor.URL+"/api/v2", servidor.Client())
	resultados, err := client.Buscar(context.Background(), "SENTADILLA")
	if err != nil {
		t.Fatalf("Buscar devolvió error: %v", err)
	}
	if len(resultados) != 1 {
		t.Fatalf("se esperaba un resultado, llegaron %d", len(resultados))
	}
	ejercicio := resultados[0]
	if ejercicio.Nombre != "Sentadilla" || ejercicio.Guia != "Baje & suba.\nMantenga control." {
		t.Fatalf("no se eligió/trató correctamente la traducción: %+v", ejercicio)
	}
	if ejercicio.Fuente != "wger" || ejercicio.Licencia != "CC-BY-SA 4" || ejercicio.Autor != "autora" {
		t.Fatalf("se perdió la atribución: %+v", ejercicio)
	}
	if _, err := client.Obtener(context.Background(), "42"); err != nil {
		t.Fatalf("Obtener debía usar el catálogo cacheado: %v", err)
	}
	if got := atomic.LoadInt32(&solicitudes); got != 1 {
		t.Fatalf("se esperaba una solicitud por caché, llegaron %d", got)
	}
}

func TestBuscarPropagaErroresHTTPDeWger(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer servidor.Close()

	client := newClient(servidor.URL+"/api/v2", servidor.Client())
	if _, err := client.Buscar(context.Background(), "press"); err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("se esperaba propagar el estado de wger, llegó %v", err)
	}
}

func TestBuscarRechazaPaginacionFueraDelHostConfigurado(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"next":"https://evil.example/api/v2/exerciseinfo/?offset=1","results":[]}`)
	}))
	defer servidor.Close()

	client := newClient(servidor.URL+"/api/v2", servidor.Client())
	if _, err := client.Buscar(context.Background(), "press"); err == nil || !strings.Contains(err.Error(), "no confiable") {
		t.Fatalf("se esperaba rechazar la paginación externa, llegó %v", err)
	}
}
