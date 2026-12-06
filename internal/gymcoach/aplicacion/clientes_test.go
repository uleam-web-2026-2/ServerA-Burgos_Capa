package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioClientesPropiosPrueba struct {
	llamadas int
}

func (*repositorioClientesPropiosPrueba) ExisteEntrenador(context.Context, uint) (bool, error) {
	return true, nil
}

func (*repositorioClientesPropiosPrueba) CrearCliente(context.Context, *dominio.Cliente) error {
	return nil
}

func (*repositorioClientesPropiosPrueba) ListarClientesPorEntrenador(context.Context, uint, string) ([]dominio.Cliente, error) {
	return nil, nil
}

func (*repositorioClientesPropiosPrueba) PerteneceAEntrenador(context.Context, uint, uint) (bool, error) {
	return true, nil
}

func (r *repositorioClientesPropiosPrueba) ListarClientesPropios(context.Context, dominio.Actor, string) ([]dominio.Cliente, error) {
	r.llamadas++
	return nil, nil
}

func (r *repositorioClientesPropiosPrueba) CrearClientePropio(context.Context, dominio.Actor, *dominio.Cliente) error {
	r.llamadas++
	return nil
}

func TestServicioClientesRechazaRolIncorrectoAntesDelRepositorio(t *testing.T) {
	repo := &repositorioClientesPropiosPrueba{}
	servicio := NuevoServicioClientes(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente, ClienteID: 12}

	if _, err := servicio.ListarPropios(context.Background(), actor, ""); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado al listar; llegó %v", err)
	}
	if _, err := servicio.CrearPropio(context.Background(), actor, ClienteEntrada{}); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado al crear; llegó %v", err)
	}
	if repo.llamadas != 0 {
		t.Fatalf("el servicio no debe consultar el repositorio para el rol incorrecto; llamadas=%d", repo.llamadas)
	}
}
