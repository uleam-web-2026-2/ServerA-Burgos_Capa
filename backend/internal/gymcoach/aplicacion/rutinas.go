package aplicacion

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var ErrEstadoInvalido = errors.New("estado no permitido")
var ErrDatosRutinaAutonomaInvalidos = errors.New("datos de rutina autónoma inválidos")

type TransicionProhibidaError struct {
	De string
	A  string
}

func (e *TransicionProhibidaError) Error() string {
	return fmt.Sprintf("de %s no se puede pasar a %s", e.De, e.A)
}

type RepositorioRutinas interface {
	ListarRutinas(context.Context, string, uint) ([]dominio.Rutina, error)
	CrearRutina(context.Context, *dominio.Rutina) error
	ObtenerRutina(context.Context, uint) (dominio.Rutina, error)
	ObtenerRutinaConCliente(context.Context, uint) (dominio.Rutina, error)
	ActualizarRutina(context.Context, uint, dominio.Rutina) (dominio.Rutina, error)
	EliminarRutina(context.Context, uint) (int64, error)
	ActualizarEstado(context.Context, uint, string, string) (int64, error)
}

type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado"`
}

type Avisador interface {
	Enviar(clienteID uint, aviso Aviso)
}

type AvisadorCreacion interface {
	AvisarCreacion(entrenadorID uint, excluir string, aviso Aviso)
}

type ServicioRutinas struct {
	repositorio      RepositorioRutinas
	avisador         Avisador
	avisadorCreacion AvisadorCreacion
}

func NuevoServicioRutinas(repositorio RepositorioRutinas) *ServicioRutinas {
	return &ServicioRutinas{repositorio: repositorio}
}

func (s *ServicioRutinas) AvisarCon(avisador Avisador) {
	s.avisador = avisador
}

func (s *ServicioRutinas) AvisarCreacionCon(avisador AvisadorCreacion) {
	s.avisadorCreacion = avisador
}

func (s *ServicioRutinas) Listar(ctx context.Context, estado string, entrenadorID uint) ([]RutinaSalida, error) {
	rutinas, err := s.repositorio.ListarRutinas(ctx, estado, entrenadorID)
	if err != nil {
		return nil, err
	}
	respuesta := make([]RutinaSalida, 0, len(rutinas))
	for _, rutina := range rutinas {
		respuesta = append(respuesta, RutinaSalidaDesdeDominio(rutina))
	}
	return respuesta, nil
}

func (s *ServicioRutinas) Crear(ctx context.Context, entrada RutinaEntrada, creadoPor string, entrenadorID uint) (RutinaSalida, error) {
	rutina := entrada.AModelo()
	if entrenadorID != 0 {
		rutina.EntrenadorAutorID = &entrenadorID
	}
	rutina.Estado = "pendiente"
	if err := s.repositorio.CrearRutina(ctx, &rutina); err != nil {
		return RutinaSalida{}, err
	}
	if s.avisadorCreacion != nil {
		s.avisadorCreacion.AvisarCreacion(entrenadorID, creadoPor, Aviso{
			Tipo:   "rutina_nueva",
			ID:     rutina.ID,
			Estado: rutina.Estado,
		})
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Obtener(ctx context.Context, id uint) (RutinaSalida, error) {
	rutina, err := s.repositorio.ObtenerRutinaConCliente(ctx, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Actualizar(ctx context.Context, id uint, entrada RutinaActualizacion) (RutinaSalida, error) {
	cambios := entrada.AModelo()
	rutina, err := s.repositorio.ActualizarRutina(ctx, id, cambios)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) Eliminar(ctx context.Context, id uint) (int64, error) {
	return s.repositorio.EliminarRutina(ctx, id)
}

func (s *ServicioRutinas) Cambiar(ctx context.Context, id uint, nuevoEstado string) (RutinaSalida, error) {
	if !dominio.EstadoValido(nuevoEstado) {
		return RutinaSalida{}, ErrEstadoInvalido
	}

	rutina, err := s.repositorio.ObtenerRutinaConCliente(ctx, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	if !dominio.PuedeTransicionar(rutina.Estado, nuevoEstado) {
		return RutinaSalida{}, &TransicionProhibidaError{De: rutina.Estado, A: nuevoEstado}
	}

	filas, err := s.repositorio.ActualizarEstado(ctx, id, rutina.Estado, nuevoEstado)
	if err != nil {
		return RutinaSalida{}, err
	}
	if filas == 0 {
		return RutinaSalida{}, dominio.ErrEstadoModificado
	}

	if s.avisador != nil {
		s.avisador.Enviar(rutina.ClienteID, Aviso{
			Tipo:   "estado_cambiado",
			ID:     id,
			Estado: nuevoEstado,
		})
	}

	actualizada, err := s.repositorio.ObtenerRutinaConCliente(ctx, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(actualizada), nil
}

type repositorioRutinasPropias interface {
	ListarRutinasPropias(context.Context, dominio.Actor, string) ([]dominio.Rutina, error)
	CrearRutinaPropia(context.Context, dominio.Actor, *dominio.Rutina) error
	ObtenerRutinaPropia(context.Context, dominio.Actor, uint) (dominio.Rutina, error)
	ActualizarRutinaPropia(context.Context, dominio.Actor, uint, dominio.Rutina) (dominio.Rutina, error)
	EliminarRutinaPropia(context.Context, dominio.Actor, uint) (int64, error)
	ActualizarEstadoPropia(context.Context, dominio.Actor, uint, string, string) (int64, error)
}

type repositorioRutinasAutonomas interface {
	CrearRutinaAutonoma(context.Context, dominio.Actor, *dominio.Rutina) error
}

func (s *ServicioRutinas) ListarPropias(ctx context.Context, actor dominio.Actor, estado string) ([]RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) && !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return nil, errors.New("el repositorio no admite consultas por propietario")
	}
	rutinas, err := repo.ListarRutinasPropias(ctx, actor, estado)
	if err != nil {
		return nil, err
	}
	salida := make([]RutinaSalida, 0, len(rutinas))
	for _, rutina := range rutinas {
		salida = append(salida, RutinaSalidaDesdeDominio(rutina))
	}
	return salida, nil
}

func (s *ServicioRutinas) CrearPropia(ctx context.Context, actor dominio.Actor, entrada RutinaEntrada) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return RutinaSalida{}, errors.New("el repositorio no admite operaciones por propietario")
	}
	rutina := entrada.AModelo()
	rutina.EntrenadorAutorID = &actor.EntrenadorID
	rutina.Estado = "pendiente"
	if err := repo.CrearRutinaPropia(ctx, actor, &rutina); err != nil {
		return RutinaSalida{}, err
	}
	if s.avisadorCreacion != nil {
		s.avisadorCreacion.AvisarCreacion(actor.EntrenadorID, actor.Nombre, Aviso{
			Tipo:   "rutina_nueva",
			ID:     rutina.ID,
			Estado: rutina.Estado,
		})
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) CrearAutonoma(ctx context.Context, actor dominio.Actor, entrada RutinaAutonomaEntrada) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	entrada.Titulo = strings.TrimSpace(entrada.Titulo)
	entrada.Descripcion = strings.TrimSpace(entrada.Descripcion)
	if entrada.Titulo == "" || len([]rune(entrada.Titulo)) > 200 ||
		entrada.Descripcion == "" || len([]rune(entrada.Descripcion)) > 1000 ||
		entrada.DiasSemana < 1 || entrada.DiasSemana > 7 {
		return RutinaSalida{}, ErrDatosRutinaAutonomaInvalidos
	}
	repo, ok := s.repositorio.(repositorioRutinasAutonomas)
	if !ok {
		return RutinaSalida{}, errors.New("el repositorio no admite rutinas autónomas")
	}
	rutina := dominio.Rutina{
		Titulo:      entrada.Titulo,
		Descripcion: entrada.Descripcion,
		DiasSemana:  entrada.DiasSemana,
		Estado:      "pendiente",
		ClienteID:   actor.ClienteID,
	}
	if err := repo.CrearRutinaAutonoma(ctx, actor, &rutina); err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) ObtenerPropia(ctx context.Context, actor dominio.Actor, id uint) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolCliente) && !actorValido(actor, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return RutinaSalida{}, errors.New("el repositorio no admite consultas por propietario")
	}
	rutina, err := repo.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) ActualizarPropia(ctx context.Context, actor dominio.Actor, id uint, entrada RutinaActualizacion) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return RutinaSalida{}, errors.New("el repositorio no admite operaciones por propietario")
	}
	rutina, err := repo.ActualizarRutinaPropia(ctx, actor, id, entrada.AModelo())
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(rutina), nil
}

func (s *ServicioRutinas) EliminarPropia(ctx context.Context, actor dominio.Actor, id uint) (int64, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return 0, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return 0, errors.New("el repositorio no admite operaciones por propietario")
	}
	return repo.EliminarRutinaPropia(ctx, actor, id)
}

func (s *ServicioRutinas) CambiarPropia(ctx context.Context, actor dominio.Actor, id uint, nuevoEstado string) (RutinaSalida, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return RutinaSalida{}, dominio.ErrPermisoDenegado
	}
	if !dominio.EstadoValido(nuevoEstado) {
		return RutinaSalida{}, ErrEstadoInvalido
	}
	repo, ok := s.repositorio.(repositorioRutinasPropias)
	if !ok {
		return RutinaSalida{}, errors.New("el repositorio no admite operaciones por propietario")
	}
	rutina, err := repo.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	if !dominio.PuedeTransicionar(rutina.Estado, nuevoEstado) {
		return RutinaSalida{}, &TransicionProhibidaError{De: rutina.Estado, A: nuevoEstado}
	}
	filas, err := repo.ActualizarEstadoPropia(ctx, actor, id, rutina.Estado, nuevoEstado)
	if err != nil {
		return RutinaSalida{}, err
	}
	if filas == 0 {
		return RutinaSalida{}, dominio.ErrEstadoModificado
	}
	if s.avisador != nil {
		s.avisador.Enviar(actor.ClienteID, Aviso{Tipo: "estado_cambiado", ID: id, Estado: nuevoEstado})
	}
	actualizada, err := repo.ObtenerRutinaPropia(ctx, actor, id)
	if err != nil {
		return RutinaSalida{}, err
	}
	return RutinaSalidaDesdeDominio(actualizada), nil
}
