package gymcoach

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioReportesPrueba struct{}

func (*repositorioReportesPrueba) ContarRutinasPorEstado(context.Context, uint) ([]aplicacion.ConteoEstadoRutina, error) {
	return []aplicacion.ConteoEstadoRutina{
		{Estado: "pendiente", Cantidad: 2},
		{Estado: "en_progreso", Cantidad: 1},
		{Estado: "completada", Cantidad: 3},
	}, nil
}

func (*repositorioReportesPrueba) ResumirProgresoClientes(context.Context, uint) ([]aplicacion.ResumenProgresoCliente, error) {
	return []aplicacion.ResumenProgresoCliente{
		{
			ClienteID:       1,
			Nombre:          "Daniela Vera",
			Correo:          "daniela@example.test",
			TotalResultados: 4,
			PesoPromedioKg:  42.5,
			RPEPromedio:     7.5,
			Rutinas: []aplicacion.RutinaResumenReporte{
				{ID: 10, Titulo: "Fuerza inicial", Estado: "pendiente", DiasSemana: 3},
			},
		},
	}, nil
}

func enrutadorGraphQLPrueba(rol string) http.Handler {
	r := chi.NewRouter()
	(&Manejador{
		ServicioReportes: aplicacion.NuevoServicioReportes(&repositorioReportesPrueba{}),
	}).Rutas(r, tokensDePrueba)
	if rol == "" {
		return r
	}
	idPerfil := uint(1)
	usuario := sesion.Usuario{ID: 1, Nombre: "prueba", Rol: rol}
	if rol == sesion.RolCliente {
		usuario.ClienteID = &idPerfil
	} else {
		usuario.EntrenadorID = &idPerfil
	}
	token, _ := tokensDePrueba.Emitir(usuario)
	return http.HandlerFunc(func(w http.ResponseWriter, p *http.Request) {
		p.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, p)
	})
}

func TestEsquemaGraphQLCoincideConDocs(t *testing.T) {
	ruta := filepath.Join("..", "..", "docs", "esquema.graphql")
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer docs/esquema.graphql: %v", err)
	}
	normalizar := func(s string) string {
		return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	}
	if normalizar(string(contenido)) != normalizar(esquemaGraphQLTexto) {
		t.Fatal("docs/esquema.graphql difiere del esquema cargado en graphql.go")
	}
}

func TestGraphQLPermisosYConsultas(t *testing.T) {
	consultaValida := `{"query":"{ reporteRutinasPorEstado { estado cantidad } reporteProgresoClientes { clienteId nombre totalResultados rutinas { id titulo estado } } }"}`

	reqSinToken := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(consultaValida))
	recSinToken := httptest.NewRecorder()
	enrutadorGraphQLPrueba("").ServeHTTP(recSinToken, reqSinToken)
	if recSinToken.Code != http.StatusUnauthorized {
		t.Fatalf("sin token debía responder 401 y respondió %d", recSinToken.Code)
	}

	reqCliente := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(consultaValida))
	recCliente := httptest.NewRecorder()
	enrutadorGraphQLPrueba(sesion.RolCliente).ServeHTTP(recCliente, reqCliente)
	if recCliente.Code != http.StatusForbidden {
		t.Fatalf("rol cliente debía responder 403 y respondió %d", recCliente.Code)
	}

	reqEntrenador := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(consultaValida))
	recEntrenador := httptest.NewRecorder()
	enrutadorGraphQLPrueba(sesion.RolEntrenador).ServeHTTP(recEntrenador, reqEntrenador)
	if recEntrenador.Code != http.StatusOK {
		t.Fatalf("rol entrenador debía responder 200 y respondió %d (%s)", recEntrenador.Code, recEntrenador.Body.String())
	}
	var resp struct {
		Data   map[string]any `json:"data"`
		Errors []any          `json:"errors"`
	}
	if err := json.Unmarshal(recEntrenador.Body.Bytes(), &resp); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(resp.Errors) != 0 || resp.Data["reporteRutinasPorEstado"] == nil || resp.Data["reporteProgresoClientes"] == nil {
		t.Fatalf("respuesta GraphQL inesperada: %s", recEntrenador.Body.String())
	}
}

func TestGraphQLRechazaConsultaProfunda(t *testing.T) {
	consultaProfunda := `{"query":"{ reporteProgresoClientes { rutinas { cliente { rutinas { cliente { rutinas { id } } } } } } }"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(consultaProfunda))
	rec := httptest.NewRecorder()
	enrutadorGraphQLPrueba(sesion.RolEntrenador).ServeHTTP(rec, req)

	if rec.Code == http.StatusOK && !strings.Contains(rec.Body.String(), `"errors"`) {
		t.Fatalf("la consulta profunda debía rechazarse: %s", rec.Body.String())
	}
	var resp struct {
		Data   any   `json:"data"`
		Errors []any `json:"errors"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Errors) == 0 || resp.Data != nil {
		t.Fatalf("esperaba errors sin data al superar límite de profundidad, obtuvo: %s", rec.Body.String())
	}
}
