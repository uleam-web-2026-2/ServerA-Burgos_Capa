package aplicacion

import (
	"context"
	"errors"
	"fmt"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var ErrEstadoInvalido = errors.New("estado no permitido")

type TransicionProhibidaError struct {
	De string
	A  string
}

func (e *TransicionProhibidaError) Error() string {
	return fmt.Sprintf("de %s no se puede pasar a %s", e.De, e.A)
}

type RepositorioRutinas interface {
	ListarRutinasPropias(context.Context, dominio.Actor, string) ([]dominio.Rutina, error)
	CrearRutinaPropia(context.Context, dominio.Actor, *dominio.Rutina) error
	ObtenerRutinaPropia(context.Context, dominio.Actor, uint) (dominio.Rutina, error)
	ActualizarRutinaPropia(context.Context, dominio.Actor, uint, dominio.Rutina) (dominio.Rutina, error)
	EliminarRutinaPropia(context.Context, dominio.Actor, uint) (int64, error)
	ActualizarEstadoPropia(context.Context, dominio.Actor, uint, string, string) (int64, error)
}

type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado"`
}

type Avisador interface {
	Enviar(usuarioID uint, aviso Aviso)
}

type ServicioRutinas struct {
	repositorio RepositorioRutinas
	avisador    Avisador
}

func NuevoServicioRutinas(repositorio RepositorioRutinas) *ServicioRutinas {
	return &ServicioRutinas{repositorio: repositorio}
}

func (s *ServicioRutinas) AvisarCon(avisador Avisador) {
	s.avisador = avisador
}

func (s *ServicioRutinas) Listar(ctx context.Context, actor dominio.Actor, estado string) ([]RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	rutinas, err := s.repositorio.ListarRutinasPropias(ctx, actor, estado)
	if err != nil {
		return nil, err
	}
	respuesta := make([]RutinaSalida, 0, len(rutinas))
	for _, rutina := range rutinas {
		respuesta = append(respuesta, RutinaSalidaDesdeDominio(rutina))
	}
	return respuesta, nil
}

func (s *ServicioRutinas) Crear(ctx context.Context, actor dominio.Actor, entrada RutinaEntrada) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	rutina := entrada.AModelo()
	rutina.Estado = "pendiente"
	if err := s.repositorio.CrearRutinaPropia(ctx, actor, &rutina); err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Obtener(ctx context.Context, actor dominio.Actor, id uint) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolCliente, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	rutina, err := s.repositorio.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Actualizar(ctx context.Context, actor dominio.Actor, id uint, entrada RutinaActualizacion) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	cambios := entrada.AModelo()
	rutina, err := s.repositorio.ActualizarRutinaPropia(ctx, actor, id, cambios)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Eliminar(ctx context.Context, actor dominio.Actor, id uint) (int64, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return 0, dominio.ErrPermisoDenegado
	}
	return s.repositorio.EliminarRutinaPropia(ctx, actor, id)
}

func (s *ServicioRutinas) Cambiar(ctx context.Context, actor dominio.Actor, id uint, nuevoEstado string) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	if !dominio.EstadoValido(nuevoEstado) {
		return RutinaSalida{}, ErrEstadoInvalido
	}

	rutina, err := s.repositorio.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	if !dominio.PuedeTransicionar(rutina.Estado, nuevoEstado) {
		return RutinaSalida{}, &TransicionProhibidaError{De: rutina.Estado, A: nuevoEstado}
	}

	filas, err := s.repositorio.ActualizarEstadoPropia(ctx, actor, id, rutina.Estado, nuevoEstado)
	if err != nil {
		return RutinaSalida{}, err
	}
	if filas == 0 {
		return RutinaSalida{}, dominio.ErrEstadoModificado
	}

	if s.avisador != nil {
		s.avisador.Enviar(actor.UsuarioID, Aviso{
			Tipo:   "estado_cambiado",
			ID:     id,
			Estado: nuevoEstado,
		})
	}

	actualizada, err := s.repositorio.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(actualizada), nil
}

func actorValido(actor dominio.Actor, roles ...string) bool {
	if actor.UsuarioID == 0 {
		return false
	}
	for _, rol := range roles {
		if actor.Rol == rol {
			return true
		}
	}
	return false
}
