package gymcoach

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioRegistroHTTPPrueba struct{}

func (*repositorioRegistroHTTPPrueba) RegistrarLlegada(_ context.Context, visitanteID, origen, cupon string, ahora time.Time) (dominio.EventoEmbudo, error) {
	return dominio.EventoEmbudo{VisitanteID: visitanteID, Origen: origen, Cupon: cupon, FechaLlegada: ahora}, nil
}

func (*repositorioRegistroHTTPPrueba) RegistrarClienteYUsuario(_ context.Context, cliente *dominio.Cliente, usuario *sesion.Usuario, _ dominio.EventoEmbudo) error {
	cliente.ID = 12
	usuario.ID = 21
	clienteID := cliente.ID
	usuario.ClienteID = &clienteID
	return nil
}

func (*repositorioRegistroHTTPPrueba) RegistrarEntrenadorYUsuario(_ context.Context, entrenador *dominio.Entrenador, usuario *sesion.Usuario, _ dominio.EventoEmbudo) error {
	entrenador.ID = 17
	usuario.ID = 22
	entrenadorID := entrenador.ID
	usuario.EntrenadorID = &entrenadorID
	return nil
}

func (*repositorioRegistroHTTPPrueba) MarcarEmbudoCompletado(context.Context, uint, time.Time) error {
	return nil
}

func TestRegistrarEntrenadorDevuelvePerfilYRol(t *testing.T) {
	manejador := &Manejador{
		ServicioRegistro: aplicacion.NuevoServicioRegistro(&repositorioRegistroHTTPPrueba{}),
		Tokens:           tokensDePrueba,
	}
	req := httptest.NewRequest(http.MethodPost, "/registro", strings.NewReader(
		`{"nombre":"Alex Coach","correo":"alex@example.test","usuario":"alex","clave":"clave-segura","rol":"entrenador"}`,
	))
	rec := httptest.NewRecorder()
	manejador.registrarUsuario(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("se esperaba 201 y llegó %d con cuerpo %s", rec.Code, rec.Body.String())
	}

	var respuesta struct {
		Ok    bool `json:"ok"`
		Datos struct {
			Token      string          `json:"token"`
			Rol        string          `json:"rol"`
			Cliente    json.RawMessage `json:"cliente"`
			Entrenador struct {
				ID     uint   `json:"id"`
				Nombre string `json:"nombre"`
			} `json:"entrenador"`
		} `json:"datos"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&respuesta); err != nil {
		t.Fatalf("respuesta JSON inválida: %v", err)
	}
	if !respuesta.Ok || respuesta.Datos.Token == "" ||
		respuesta.Datos.Rol != sesion.RolEntrenador ||
		respuesta.Datos.Entrenador.ID != 17 ||
		respuesta.Datos.Entrenador.Nombre != "Alex Coach" ||
		len(respuesta.Datos.Cliente) != 0 {
		t.Fatalf("respuesta de registro de entrenador inesperada: %+v", respuesta)
	}
}

func TestRegistrarRechazaUnTercerRol(t *testing.T) {
	manejador := &Manejador{
		ServicioRegistro: aplicacion.NuevoServicioRegistro(&repositorioRegistroHTTPPrueba{}),
		Tokens:           tokensDePrueba,
	}
	req := httptest.NewRequest(http.MethodPost, "/registro", strings.NewReader(
		`{"nombre":"Alex","correo":"alex@example.test","usuario":"alex","clave":"clave-segura","rol":"admin"}`,
	))
	rec := httptest.NewRecorder()
	manejador.registrarUsuario(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("se esperaba 422 y llegó %d con cuerpo %s", rec.Code, rec.Body.String())
	}
}
