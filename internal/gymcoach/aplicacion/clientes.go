package aplicacion

import (
	"context"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type RepositorioClientes interface {
	ListarClientesPropios(context.Context, dominio.Actor, string) ([]dominio.Cliente, error)
	CrearClientePropio(context.Context, dominio.Actor, *dominio.Cliente) error
}

type ServicioClientes struct {
	repositorio RepositorioClientes
}

func NuevoServicioClientes(repositorio RepositorioClientes) *ServicioClientes {
	return &ServicioClientes{repositorio: repositorio}
}

func (s *ServicioClientes) Listar(ctx context.Context, actor dominio.Actor, estado string) ([]ClienteListaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	clientes, err := s.repositorio.ListarClientesPropios(ctx, actor, estado)
	if err != nil {
		return nil, err
	}
	respuesta := make([]ClienteListaSalida, 0, len(clientes))
	for _, cliente := range clientes {
		respuesta = append(respuesta, ClienteListaSalidaDesdeDominio(cliente))
	}
	return respuesta, nil
}

func (s *ServicioClientes) Crear(ctx context.Context, actor dominio.Actor, entrada ClienteEntrada) (ClienteSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return ClienteSalida{}, dominio.ErrPermisoDenegado
	}
	cliente := entrada.AModelo()
	if err := s.repositorio.CrearClientePropio(ctx, actor, &cliente); err != nil {
		return ClienteSalida{}, err
	}
	return ClienteSalidaDesdeDominio(cliente), nil
}
