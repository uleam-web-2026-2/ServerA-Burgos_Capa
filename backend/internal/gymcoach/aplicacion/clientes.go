package aplicacion

import (
	"context"
	"strings"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// RepositorioClientes abstrae la persistencia de clientes y entrenadores.
type RepositorioClientes interface {
	ExisteEntrenador(ctx context.Context, entrenadorID uint) (bool, error)
	CrearCliente(ctx context.Context, cliente *dominio.Cliente) error
	ListarClientesPorEntrenador(ctx context.Context, entrenadorID uint, estado string) ([]dominio.Cliente, error)
	PerteneceAEntrenador(ctx context.Context, clienteID, entrenadorID uint) (bool, error)
}

// ServicioClientes coordina los casos de uso de clientes.
type ServicioClientes struct {
	repositorio RepositorioClientes
}

func NuevoServicioClientes(repositorio RepositorioClientes) *ServicioClientes {
	return &ServicioClientes{repositorio: repositorio}
}

func (s *ServicioClientes) Crear(ctx context.Context, entrada ClienteEntrada) (ClienteSalida, error) {
	existe, err := s.repositorio.ExisteEntrenador(ctx, entrada.EntrenadorID)
	if err != nil {
		return ClienteSalida{}, err
	}
	if !existe {
		return ClienteSalida{}, dominio.ErrEntrenadorInvalido
	}
	cliente := entrada.AModelo()
	cliente.Nombre = strings.TrimSpace(cliente.Nombre)
	cliente.Correo = strings.TrimSpace(cliente.Correo)
	cliente.Objetivo = strings.TrimSpace(cliente.Objetivo)
	if err := s.repositorio.CrearCliente(ctx, &cliente); err != nil {
		return ClienteSalida{}, err
	}
	return ClienteSalidaDesdeDominio(cliente), nil
}

func (s *ServicioClientes) Listar(ctx context.Context, entrenadorID uint, estado string) ([]ClienteListaSalida, error) {
	if estado != "" && !dominio.EstadoValido(estado) {
		return nil, ErrEstadoInvalido
	}
	clientes, err := s.repositorio.ListarClientesPorEntrenador(ctx, entrenadorID, estado)
	if err != nil {
		return nil, err
	}
	respuesta := make([]ClienteListaSalida, 0, len(clientes))
	for _, cliente := range clientes {
		respuesta = append(respuesta, ClienteListaSalidaDesdeDominio(cliente))
	}
	return respuesta, nil
}

func (s *ServicioClientes) PerteneceAEntrenador(ctx context.Context, clienteID, entrenadorID uint) (bool, error) {
	return s.repositorio.PerteneceAEntrenador(ctx, clienteID, entrenadorID)
}

func (s *ServicioClientes) ListarPropios(ctx context.Context, actor dominio.Actor, estado string) ([]ClienteListaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.Listar(ctx, actor.EntrenadorID, estado)
}

func (s *ServicioClientes) CrearPropio(ctx context.Context, actor dominio.Actor, entrada ClienteEntrada) (ClienteSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) || entrada.EntrenadorID != actor.EntrenadorID {
		return ClienteSalida{}, dominio.ErrPermisoDenegado
	}
	return s.Crear(ctx, entrada)
}

func actorValido(actor dominio.Actor, rol string) bool {
	if actor.UsuarioID == 0 || actor.Rol != rol {
		return false
	}
	switch rol {
	case dominio.RolCliente:
		return actor.ClienteID != 0
	case dominio.RolEntrenador:
		return actor.EntrenadorID != 0
	default:
		return false
	}
}
