package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioClientesPrueba struct {
	llamadas int
}

func (r *repositorioClientesPrueba) ListarClientesPropios(context.Context, dominio.Actor, string) ([]dominio.Cliente, error) {
	r.llamadas++
	return nil, nil
}

func (r *repositorioClientesPrueba) CrearClientePropio(context.Context, dominio.Actor, *dominio.Cliente) error {
	r.llamadas++
	return nil
}

func TestServicioClientesRechazaRolIncorrectoAntesDelRepositorio(t *testing.T) {
	repo := &repositorioClientesPrueba{}
	servicio := NuevoServicioClientes(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente}

	if _, err := servicio.Listar(context.Background(), actor, ""); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado al listar; llegó %v", err)
	}
	if _, err := servicio.Crear(context.Background(), actor, ClienteEntrada{}); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado al crear; llegó %v", err)
	}
	if repo.llamadas != 0 {
		t.Fatalf("el servicio no debe consultar el repositorio para el rol incorrecto; llamadas=%d", repo.llamadas)
	}
}
