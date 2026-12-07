package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioRutinaAutonomaPrueba struct {
	RepositorioRutinas
	rutina dominio.Rutina
	err    error
}

func (r *repositorioRutinaAutonomaPrueba) CrearRutinaAutonoma(_ context.Context, _ dominio.Actor, rutina *dominio.Rutina) error {
	rutina.ID = 17
	r.rutina = *rutina
	return r.err
}

func TestCrearRutinaAutonomaVinculaClienteAutenticado(t *testing.T) {
	repo := &repositorioRutinaAutonomaPrueba{}
	servicio := NuevoServicioRutinas(repo)
	actor := dominio.Actor{UsuarioID: 2, Rol: dominio.RolCliente, ClienteID: 23}

	rutina, err := servicio.CrearAutonoma(context.Background(), actor, RutinaAutonomaEntrada{
		Titulo: "  Fuerza  ", Descripcion: "  Plan personal  ", DiasSemana: 3,
	})
	if err != nil {
		t.Fatalf("no se pudo crear la rutina autónoma: %v", err)
	}
	if rutina.ID != 17 || rutina.ClienteID != actor.ClienteID || rutina.Titulo != "Fuerza" ||
		rutina.Descripcion != "Plan personal" || rutina.Estado != "pendiente" {
		t.Fatalf("rutina creada incorrectamente: %+v", rutina)
	}
}

func TestCrearRutinaAutonomaRechazaEntradaInvalidaAntesDelRepositorio(t *testing.T) {
	repo := &repositorioRutinaAutonomaPrueba{}
	servicio := NuevoServicioRutinas(repo)
	actor := dominio.Actor{UsuarioID: 2, Rol: dominio.RolCliente, ClienteID: 23}

	_, err := servicio.CrearAutonoma(context.Background(), actor, RutinaAutonomaEntrada{
		Titulo: "Rutina", Descripcion: "Plan", DiasSemana: 8,
	})
	if !errors.Is(err, ErrDatosRutinaAutonomaInvalidos) {
		t.Fatalf("se esperaba rechazar días fuera de rango: %v", err)
	}
	if repo.rutina.ID != 0 {
		t.Fatal("no debía intentarse crear una rutina con datos inválidos")
	}
}
