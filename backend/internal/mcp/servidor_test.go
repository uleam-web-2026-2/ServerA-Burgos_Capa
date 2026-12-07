package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioPrueba struct{}

func (repositorioPrueba) ListarRutinas(context.Context, string, uint) ([]dominio.Rutina, error) {
	return nil, nil
}
func (repositorioPrueba) CrearRutina(context.Context, *dominio.Rutina) error { return nil }
func (repositorioPrueba) ObtenerRutina(context.Context, uint) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}
func (repositorioPrueba) ObtenerRutinaConCliente(context.Context, uint) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}
func (repositorioPrueba) ActualizarRutina(context.Context, uint, dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}
func (repositorioPrueba) EliminarRutina(context.Context, uint) (int64, error) {
	return 0, nil
}
func (repositorioPrueba) ActualizarEstado(context.Context, uint, string, string) (int64, error) {
	return 0, nil
}
func (repositorioPrueba) ListarRutinasPropias(context.Context, dominio.Actor, string) ([]dominio.Rutina, error) {
	return nil, nil
}
func (repositorioPrueba) CrearRutinaPropia(context.Context, dominio.Actor, *dominio.Rutina) error {
	return nil
}
func (repositorioPrueba) ObtenerRutinaPropia(context.Context, dominio.Actor, uint) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}
func (repositorioPrueba) ActualizarRutinaPropia(context.Context, dominio.Actor, uint, dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}
func (repositorioPrueba) EliminarRutinaPropia(context.Context, dominio.Actor, uint) (int64, error) {
	return 0, nil
}
func (repositorioPrueba) ActualizarEstadoPropia(context.Context, dominio.Actor, uint, string, string) (int64, error) {
	return 0, nil
}

type repositorioClientesPrueba struct {
	clientes []dominio.Cliente
}

func (repositorioClientesPrueba) ExisteEntrenador(context.Context, uint) (bool, error) {
	return true, nil
}
func (repositorioClientesPrueba) CrearCliente(context.Context, *dominio.Cliente) error {
	return nil
}
func (r repositorioClientesPrueba) ListarClientesPorEntrenador(_ context.Context, entrenadorID uint, _ string) ([]dominio.Cliente, error) {
	clientes := make([]dominio.Cliente, 0)
	for _, cliente := range r.clientes {
		if cliente.EntrenadorID == entrenadorID {
			clientes = append(clientes, cliente)
		}
	}
	return clientes, nil
}
func (repositorioClientesPrueba) PerteneceAEntrenador(context.Context, uint, uint) (bool, error) {
	return true, nil
}
func (repositorioClientesPrueba) ListarClientesPropios(context.Context, dominio.Actor, string) ([]dominio.Cliente, error) {
	return nil, nil
}
func (repositorioClientesPrueba) CrearClientePropio(context.Context, dominio.Actor, *dominio.Cliente) error {
	return nil
}

func servidorPrueba(t *testing.T) (*chi.Mux, *sesion.Tokens) {
	return servidorConClientesPrueba(t, repositorioClientesPrueba{})
}

func servidorConClientesPrueba(t *testing.T, repoClientes repositorioClientesPrueba) (*chi.Mux, *sesion.Tokens) {
	t.Helper()
	tokens := sesion.NuevosTokens("secreto-mcp-prueba")
	r := chi.NewRouter()
	servidor := &Servidor{
		Tokens:   tokens,
		Rutinas:  aplicacion.NuevoServicioRutinas(repositorioPrueba{}),
		Clientes: aplicacion.NuevoServicioClientes(repoClientes),
		Origen:   "http://localhost:5173",
	}
	servidor.Rutas(r)
	return r, tokens
}

func TestMCPRequiereAutenticacion(t *testing.T) {
	r, _ := servidorPrueba(t)
	peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401; llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMCPRechazaJWTEnQuery(t *testing.T) {
	r, tokens := servidorPrueba(t)
	entrenadorID := uint(7)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 7, Nombre: "luis", Rol: sesion.RolEntrenador, EntrenadorID: &entrenadorID,
	})
	if err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodGet, "/mcp?token="+token, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("el JWT en query debe rechazarse; llegó %d: %s", rec.Code, rec.Body.String())
	}
}

func TestMCPListaCuatroHerramientas(t *testing.T) {
	r, tokens := servidorPrueba(t)
	entrenadorID := uint(7)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 7, Nombre: "luis", Rol: sesion.RolEntrenador, EntrenadorID: &entrenadorID,
	})
	if err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	peticion.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200; llegó %d: %s", rec.Code, rec.Body.String())
	}
	var respuesta struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatal(err)
	}
	if len(respuesta.Result.Tools) != 4 {
		t.Fatalf("se esperaban 4 herramientas; llegaron %d", len(respuesta.Result.Tools))
	}
}

func TestMCPUsaActorDelToken(t *testing.T) {
	r, tokens := servidorPrueba(t)
	clienteID := uint(8)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 8, Nombre: "ana", Rol: sesion.RolCliente, ClienteID: &clienteID,
	})
	if err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"listar_rutinas","arguments":{}}}`))
	peticion.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	var respuesta Respuesta
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatal(err)
	}
	if respuesta.Error == nil || respuesta.Error.Code != -32003 {
		t.Fatalf("el cliente no debe usar la herramienta exclusiva de entrenador: %+v", respuesta)
	}
}

func TestMCPListaSoloClientesDelEntrenadorAutenticado(t *testing.T) {
	r, tokens := servidorConClientesPrueba(t, repositorioClientesPrueba{clientes: []dominio.Cliente{
		{BaseModel: dominio.BaseModel{ID: 1}, Nombre: "Cliente Uno", EntrenadorID: 7},
		{BaseModel: dominio.BaseModel{ID: 2}, Nombre: "Cliente Dos", EntrenadorID: 8},
	}})
	ids := []uint{7, 8}
	nombres := []string{"Cliente Uno", "Cliente Dos"}
	for i, entrenadorID := range ids {
		id := entrenadorID
		token, err := tokens.Emitir(sesion.Usuario{
			ID: entrenadorID, Nombre: nombres[i], Rol: sesion.RolEntrenador, EntrenadorID: &id,
		})
		if err != nil {
			t.Fatal(err)
		}
		peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"listar_clientes","arguments":{}}}`))
		peticion.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, peticion)
		var respuesta struct {
			Result struct {
				Clientes []struct {
					Nombre string `json:"nombre"`
				} `json:"structuredContent"`
			} `json:"result"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || len(respuesta.Result.Clientes) != 1 ||
			respuesta.Result.Clientes[0].Nombre != nombres[i] {
			t.Fatalf("el entrenador %d recibió clientes ajenos: status=%d body=%s", entrenadorID, rec.Code, rec.Body.String())
		}
	}
}

func TestMCPArgumentosInvalidosDevuelvenCodigoInvalidParams(t *testing.T) {
	r, tokens := servidorPrueba(t)
	entrenadorID := uint(7)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 7, Nombre: "luis", Rol: sesion.RolEntrenador, EntrenadorID: &entrenadorID,
	})
	if err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"crear_rutina","arguments":{"titulo":"Fuerza","descripcion":"Rutina","dias_semana":8,"cliente_id":1}}}`))
	peticion.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	var respuesta Respuesta
	if err := json.Unmarshal(rec.Body.Bytes(), &respuesta); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || respuesta.Error == nil || respuesta.Error.Code != -32602 {
		t.Fatalf("se esperaba error JSON-RPC Invalid params; status=%d respuesta=%+v", rec.Code, respuesta)
	}
}

func TestMCPRechazaOrigenNoPermitido(t *testing.T) {
	r, tokens := servidorPrueba(t)
	entrenadorID := uint(7)
	token, err := tokens.Emitir(sesion.Usuario{
		ID: 7, Nombre: "luis", Rol: sesion.RolEntrenador, EntrenadorID: &entrenadorID,
	})
	if err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	peticion.Header.Set("Authorization", "Bearer "+token)
	peticion.Header.Set("Origin", "https://sitio-no-autorizado.example")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, peticion)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para origen no permitido; llegó %d: %s", rec.Code, rec.Body.String())
	}
}
