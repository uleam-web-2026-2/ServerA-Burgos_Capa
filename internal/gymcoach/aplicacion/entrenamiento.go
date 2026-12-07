package aplicacion

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var ErrComentarioInvalido = errors.New("comentario inválido")

// RepositorioEntrenamiento abstrae la persistencia de ejercicios, asignaciones y resultados.
type RepositorioEntrenamiento interface {
	ListarEjercicios(ctx context.Context, categoria, nivel string) ([]dominio.Ejercicio, error)
	CrearEjercicio(ctx context.Context, ejercicio *dominio.Ejercicio) error
	ListarEjerciciosRutina(ctx context.Context, rutinaID uint) ([]dominio.RutinaEjercicio, error)
	ExisteEjercicio(ctx context.Context, ejercicioID uint) (bool, error)
	AsignarEjercicioRutina(ctx context.Context, asignacion *dominio.RutinaEjercicio) error
	ExisteRutinaDeCliente(ctx context.Context, rutinaID, clienteID uint) (bool, error)
	ExisteAsignacionEnRutina(ctx context.Context, asignacionID, rutinaID uint) (bool, error)
	RegistrarResultado(ctx context.Context, resultado *dominio.ResultadoEntrenamiento) error
	ListarProgresoCliente(ctx context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error)
}

// ServicioEntrenamiento coordina catálogo de ejercicios, planificación y resultados.
type ServicioEntrenamiento struct {
	repositorio RepositorioEntrenamiento
}

type repositorioComentarios interface {
	CrearComentarioEntrenador(context.Context, dominio.Actor, uint, uint, string) (dominio.ComentarioEntrenamiento, error)
}

func NuevoServicioEntrenamiento(repositorio RepositorioEntrenamiento) *ServicioEntrenamiento {
	return &ServicioEntrenamiento{repositorio: repositorio}
}

func (s *ServicioEntrenamiento) ListarEjercicios(ctx context.Context, categoria, nivel string) ([]dominio.Ejercicio, error) {
	return s.repositorio.ListarEjercicios(ctx, strings.TrimSpace(categoria), strings.TrimSpace(nivel))
}

func (s *ServicioEntrenamiento) CrearEjercicio(ctx context.Context, entrada EjercicioEntrada) (dominio.Ejercicio, error) {
	ejercicio := dominio.Ejercicio{
		Nombre:      strings.TrimSpace(entrada.Nombre),
		Descripcion: strings.TrimSpace(entrada.Descripcion),
		Categoria:   strings.TrimSpace(entrada.Categoria),
		Nivel:       strings.TrimSpace(entrada.Nivel),
		VideoURL:    strings.TrimSpace(entrada.VideoURL),
		Guia:        strings.TrimSpace(entrada.Guia),
	}
	if err := s.repositorio.CrearEjercicio(ctx, &ejercicio); err != nil {
		return dominio.Ejercicio{}, err
	}
	return ejercicio, nil
}

func (s *ServicioEntrenamiento) ListarEjerciciosRutina(ctx context.Context, rutinaID uint) ([]dominio.RutinaEjercicio, error) {
	return s.repositorio.ListarEjerciciosRutina(ctx, rutinaID)
}

func (s *ServicioEntrenamiento) AsignarEjercicioRutina(ctx context.Context, rutinaID uint, entrada RutinaEjercicioEntrada) (dominio.RutinaEjercicio, error) {
	existe, err := s.repositorio.ExisteEjercicio(ctx, entrada.EjercicioID)
	if err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	if !existe {
		return dominio.RutinaEjercicio{}, dominio.ErrEjercicioInvalido
	}
	asignacion := dominio.RutinaEjercicio{
		RutinaID:     rutinaID,
		EjercicioID:  entrada.EjercicioID,
		Dia:          entrada.Dia,
		Series:       entrada.Series,
		Repeticiones: entrada.Repeticiones,
		RangoRPE:     strings.TrimSpace(entrada.RangoRPE),
		DescansoSeg:  entrada.DescansoSeg,
		Notas:        strings.TrimSpace(entrada.Notas),
	}
	if err := s.repositorio.AsignarEjercicioRutina(ctx, &asignacion); err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	return asignacion, nil
}

func (s *ServicioEntrenamiento) RegistrarResultado(ctx context.Context, rutinaID, clienteID uint, entrada ResultadoEntrenamientoEntrada) (dominio.ResultadoEntrenamiento, error) {
	perteneceRutina, err := s.repositorio.ExisteRutinaDeCliente(ctx, rutinaID, clienteID)
	if err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	if !perteneceRutina {
		return dominio.ResultadoEntrenamiento{}, dominio.ErrRutinaNoEncontrada
	}
	perteneceAsignacion, err := s.repositorio.ExisteAsignacionEnRutina(ctx, entrada.RutinaEjercicioID, rutinaID)
	if err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	if !perteneceAsignacion {
		return dominio.ResultadoEntrenamiento{}, dominio.ErrAsignacionInvalida
	}
	resultado := dominio.ResultadoEntrenamiento{
		RutinaEjercicioID: entrada.RutinaEjercicioID,
		ClienteID:         clienteID,
		SeriesCompletadas: entrada.SeriesCompletadas,
		Repeticiones:      entrada.Repeticiones,
		PesoKg:            entrada.PesoKg,
		RPE:               entrada.RPE,
		Sensacion:         strings.TrimSpace(entrada.Sensacion),
		Notas:             strings.TrimSpace(entrada.Notas),
	}
	if err := s.repositorio.RegistrarResultado(ctx, &resultado); err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	return resultado, nil
}

func (s *ServicioEntrenamiento) ListarProgresoCliente(ctx context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error) {
	return s.repositorio.ListarProgresoCliente(ctx, clienteID)
}

func (s *ServicioEntrenamiento) ListarProgresoPropio(ctx context.Context, actor dominio.Actor) ([]dominio.ResultadoEntrenamiento, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarProgresoCliente(ctx, actor.ClienteID)
}

func (s *ServicioEntrenamiento) CrearComentarioPropio(ctx context.Context, actor dominio.Actor, clienteID, resultadoID uint, texto string) (dominio.ComentarioEntrenamiento, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ComentarioEntrenamiento{}, dominio.ErrPermisoDenegado
	}
	texto = strings.TrimSpace(texto)
	if clienteID == 0 || resultadoID == 0 || texto == "" || utf8.RuneCountInString(texto) > 2000 {
		return dominio.ComentarioEntrenamiento{}, ErrComentarioInvalido
	}
	repo, ok := s.repositorio.(repositorioComentarios)
	if !ok {
		return dominio.ComentarioEntrenamiento{}, errors.New("el repositorio no admite comentarios de entrenador")
	}
	return repo.CrearComentarioEntrenador(ctx, actor, clienteID, resultadoID, texto)
}
