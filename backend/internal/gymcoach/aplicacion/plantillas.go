package aplicacion

import (
	"context"
	"errors"
	"strings"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var ErrDatosPlantillaInvalidos = errors.New("datos de plantilla inválidos")

type EjercicioPlantillaEntrada struct {
	EjercicioID  uint   `json:"ejercicio_id"`
	Dia          int    `json:"dia"`
	Series       int    `json:"series"`
	Repeticiones int    `json:"repeticiones"`
	RangoRPE     string `json:"rango_rpe"`
	DescansoSeg  int    `json:"descanso_seg"`
	Notas        string `json:"notas"`
}

type PlantillaRutinaEntrada struct {
	Titulo      string                      `json:"titulo"`
	Descripcion string                      `json:"descripcion"`
	DiasSemana  int                         `json:"dias_semana"`
	Ejercicios  []EjercicioPlantillaEntrada `json:"ejercicios"`
}

type AsignarPlantillaEntrada struct {
	ClienteID uint `json:"cliente_id"`
}

type RepositorioPlantillas interface {
	ListarPlantillasPropias(context.Context, dominio.Actor) ([]dominio.PlantillaRutina, error)
	CrearPlantillaPropia(context.Context, dominio.Actor, *dominio.PlantillaRutina) error
	AsignarPlantillaPropia(context.Context, dominio.Actor, uint, uint) (dominio.Rutina, error)
}

type ServicioPlantillas struct {
	repositorio RepositorioPlantillas
}

func NuevoServicioPlantillas(repositorio RepositorioPlantillas) *ServicioPlantillas {
	return &ServicioPlantillas{repositorio: repositorio}
}

func (s *ServicioPlantillas) ListarPropias(ctx context.Context, actor dominio.Actor) ([]dominio.PlantillaRutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarPlantillasPropias(ctx, actor)
}

func (s *ServicioPlantillas) CrearPropia(ctx context.Context, actor dominio.Actor, entrada PlantillaRutinaEntrada) (dominio.PlantillaRutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.PlantillaRutina{}, dominio.ErrPermisoDenegado
	}
	entrada.Titulo = strings.TrimSpace(entrada.Titulo)
	entrada.Descripcion = strings.TrimSpace(entrada.Descripcion)
	if entrada.Titulo == "" || entrada.Descripcion == "" ||
		entrada.DiasSemana < 1 || entrada.DiasSemana > 7 ||
		len(entrada.Ejercicios) == 0 || len(entrada.Ejercicios) > 100 {
		return dominio.PlantillaRutina{}, ErrDatosPlantillaInvalidos
	}

	plantilla := dominio.PlantillaRutina{
		EntrenadorID: actor.EntrenadorID,
		Titulo:       entrada.Titulo,
		Descripcion:  entrada.Descripcion,
		DiasSemana:   entrada.DiasSemana,
		Ejercicios:   make([]dominio.PlantillaRutinaEjercicio, 0, len(entrada.Ejercicios)),
	}
	vistos := make(map[[2]uint]struct{}, len(entrada.Ejercicios))
	for _, entradaEjercicio := range entrada.Ejercicios {
		if entradaEjercicio.EjercicioID == 0 || entradaEjercicio.Dia < 1 || entradaEjercicio.Dia > 7 ||
			entradaEjercicio.Series < 1 || entradaEjercicio.Repeticiones < 1 ||
			entradaEjercicio.DescansoSeg < 0 || strings.TrimSpace(entradaEjercicio.RangoRPE) == "" {
			return dominio.PlantillaRutina{}, ErrDatosPlantillaInvalidos
		}
		clave := [2]uint{entradaEjercicio.EjercicioID, uint(entradaEjercicio.Dia)}
		if _, duplicado := vistos[clave]; duplicado {
			return dominio.PlantillaRutina{}, ErrDatosPlantillaInvalidos
		}
		vistos[clave] = struct{}{}
		plantilla.Ejercicios = append(plantilla.Ejercicios, dominio.PlantillaRutinaEjercicio{
			EjercicioID:  entradaEjercicio.EjercicioID,
			Dia:          entradaEjercicio.Dia,
			Series:       entradaEjercicio.Series,
			Repeticiones: entradaEjercicio.Repeticiones,
			RangoRPE:     strings.TrimSpace(entradaEjercicio.RangoRPE),
			DescansoSeg:  entradaEjercicio.DescansoSeg,
			Notas:        strings.TrimSpace(entradaEjercicio.Notas),
		})
	}
	if err := s.repositorio.CrearPlantillaPropia(ctx, actor, &plantilla); err != nil {
		return dominio.PlantillaRutina{}, err
	}
	return plantilla, nil
}

func (s *ServicioPlantillas) AsignarPropia(ctx context.Context, actor dominio.Actor, plantillaID uint, entrada AsignarPlantillaEntrada) (dominio.Rutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	if plantillaID == 0 || entrada.ClienteID == 0 {
		return dominio.Rutina{}, ErrDatosPlantillaInvalidos
	}
	return s.repositorio.AsignarPlantillaPropia(ctx, actor, plantillaID, entrada.ClienteID)
}
