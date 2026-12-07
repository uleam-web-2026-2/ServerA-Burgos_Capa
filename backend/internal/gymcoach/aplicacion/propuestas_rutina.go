package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var (
	ErrObjetivoPropuestaInvalido   = errors.New("objetivo o frecuencia inválidos")
	ErrPropuestaIAInvalida         = errors.New("la propuesta de IA no cumple el formato seguro")
	ErrCatalogoPropuestaVacio      = errors.New("el catálogo no contiene ejercicios")
	ErrModeloPropuestaNoDisponible = errors.New("no se pudo consultar el modelo de propuestas")
	ErrContextoPropuestaMuyLargo   = errors.New("la solicitud para generar la propuesta es demasiado larga")
)

type ModeloPropuestasRutina interface {
	Interpretar(context.Context, string) (string, error)
}

type CatalogoPropuestasRutina interface {
	ListarEjercicios(context.Context, string, string) ([]dominio.Ejercicio, error)
}

type RepositorioAplicarPropuesta interface {
	AplicarPropuestaRutina(context.Context, dominio.Actor, uint, *dominio.Rutina, []dominio.RutinaEjercicio) error
}

type EjercicioPropuesto struct {
	EjercicioID     uint   `json:"ejercicio_id"`
	EjercicioNombre string `json:"ejercicio_nombre,omitempty"`
	Dia             int    `json:"dia"`
	Series          int    `json:"series"`
	Repeticiones    int    `json:"repeticiones"`
	RangoRPE        string `json:"rango_rpe"`
	DescansoSeg     int    `json:"descanso_seg"`
	Notas           string `json:"notas,omitempty"`
}

type PropuestaRutina struct {
	Titulo      string               `json:"titulo"`
	Descripcion string               `json:"descripcion"`
	DiasSemana  int                  `json:"dias_semana"`
	Ejercicios  []EjercicioPropuesto `json:"ejercicios"`
}

type ServicioPropuestasRutina struct {
	modelo      ModeloPropuestasRutina
	catalogo    CatalogoPropuestasRutina
	repositorio RepositorioAplicarPropuesta
	avisador    AvisadorCreacion
}

func NuevoServicioPropuestasRutina(
	modelo ModeloPropuestasRutina,
	catalogo CatalogoPropuestasRutina,
	repositorio RepositorioAplicarPropuesta,
) *ServicioPropuestasRutina {
	return &ServicioPropuestasRutina{modelo: modelo, catalogo: catalogo, repositorio: repositorio}
}

func (s *ServicioPropuestasRutina) AvisarCreacionCon(avisador AvisadorCreacion) {
	s.avisador = avisador
}

func (s *ServicioPropuestasRutina) Proponer(ctx context.Context, objetivo string, diasSemana int) (PropuestaRutina, error) {
	objetivo = limpiarTextoPropuesta(objetivo, 300)
	if objetivo == "" || utf8.RuneCountInString(objetivo) > 300 || diasSemana < 1 || diasSemana > 7 {
		return PropuestaRutina{}, ErrObjetivoPropuestaInvalido
	}
	if s == nil || s.modelo == nil || s.catalogo == nil {
		return PropuestaRutina{}, errors.New("servicio de propuestas no configurado")
	}
	ejercicios, err := s.catalogo.ListarEjercicios(ctx, "", "")
	if err != nil {
		return PropuestaRutina{}, err
	}
	if len(ejercicios) == 0 {
		return PropuestaRutina{}, ErrCatalogoPropuestaVacio
	}
	if len(ejercicios) > 12 {
		ejercicios = ejercicios[:12]
	}

	candidatos := make([]ejercicioCandidato, 0, len(ejercicios))
	porID := make(map[uint]dominio.Ejercicio, len(ejercicios))
	for _, ejercicio := range ejercicios {
		nombre := limpiarTextoPropuesta(ejercicio.Nombre, 80)
		if ejercicio.ID == 0 || nombre == "" {
			continue
		}
		candidatos = append(candidatos, ejercicioCandidato{
			ID: ejercicio.ID, Nombre: nombre,
			Categoria: limpiarTextoPropuesta(ejercicio.Categoria, 40), Nivel: limpiarTextoPropuesta(ejercicio.Nivel, 20),
		})
		porID[ejercicio.ID] = ejercicio
	}
	if len(candidatos) == 0 {
		return PropuestaRutina{}, ErrCatalogoPropuestaVacio
	}

	entradaIA := solicitudPropuesta{
		Modo: "rutina_estructurada", Objetivo: objetivo, DiasSemana: diasSemana,
		Instrucciones: `Devuelve exclusivamente un objeto JSON con titulo, descripcion, dias_semana y ejercicios.
Usa solo ejercicio_id presentes en candidatos, cubre cada día del plan con al menos un ejercicio, máximo 5 por día y no repitas el mismo ejercicio en un día.
Cada ejercicio debe contener ejercicio_id, dia, series (2 a 5), repeticiones (5 a 20), rango_rpe (uno de 5-6, 6-7, 6-8 o 7-8), descanso_seg (45 a 300) y notas opcionales.
No añadas Markdown ni texto fuera del JSON. La propuesta es general, gradual y no sustituye consejo médico.`,
		Ejercicios: candidatos,
	}
	prompt, err := json.Marshal(entradaIA)
	if err != nil {
		return PropuestaRutina{}, err
	}
	if utf8.RuneCount(prompt) > 4000 {
		return PropuestaRutina{}, ErrContextoPropuestaMuyLargo
	}
	respuesta, err := s.modelo.Interpretar(ctx, string(prompt))
	if err != nil {
		return PropuestaRutina{}, fmt.Errorf("%w: %v", ErrModeloPropuestaNoDisponible, err)
	}
	if utf8.RuneCountInString(respuesta) > 16000 {
		return PropuestaRutina{}, ErrPropuestaIAInvalida
	}
	propuesta, err := decodificarPropuestaModelo(respuesta)
	if err != nil {
		return PropuestaRutina{}, err
	}
	if propuesta.DiasSemana != diasSemana {
		return PropuestaRutina{}, ErrPropuestaIAInvalida
	}
	if err := validarPropuesta(&propuesta, porID); err != nil {
		return PropuestaRutina{}, err
	}
	return propuesta, nil
}

func (s *ServicioPropuestasRutina) Aplicar(ctx context.Context, actor dominio.Actor, clienteID uint, propuesta PropuestaRutina) (dominio.Rutina, error) {
	if !actorValido(actor, dominio.RolCliente) && !actorValido(actor, dominio.RolEntrenador) {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	if clienteID == 0 || s == nil || s.catalogo == nil || s.repositorio == nil {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	ejercicios, err := s.catalogo.ListarEjercicios(ctx, "", "")
	if err != nil {
		return dominio.Rutina{}, err
	}
	porID := make(map[uint]dominio.Ejercicio, len(ejercicios))
	for _, ejercicio := range ejercicios {
		porID[ejercicio.ID] = ejercicio
	}
	if err := validarPropuesta(&propuesta, porID); err != nil {
		return dominio.Rutina{}, err
	}

	rutina := dominio.Rutina{
		Titulo: propuesta.Titulo, Descripcion: propuesta.Descripcion,
		DiasSemana: propuesta.DiasSemana, Estado: "pendiente", ClienteID: clienteID,
	}
	asignaciones := make([]dominio.RutinaEjercicio, 0, len(propuesta.Ejercicios))
	for _, ejercicio := range propuesta.Ejercicios {
		asignaciones = append(asignaciones, dominio.RutinaEjercicio{
			EjercicioID: ejercicio.EjercicioID, Dia: ejercicio.Dia,
			Series: ejercicio.Series, Repeticiones: ejercicio.Repeticiones,
			RangoRPE: ejercicio.RangoRPE, DescansoSeg: ejercicio.DescansoSeg,
			Notas: ejercicio.Notas,
		})
	}
	if err := s.repositorio.AplicarPropuestaRutina(ctx, actor, clienteID, &rutina, asignaciones); err != nil {
		return dominio.Rutina{}, err
	}
	if actor.Rol == dominio.RolEntrenador && s.avisador != nil {
		s.avisador.AvisarCreacion(actor.EntrenadorID, actor.Nombre, Aviso{
			Tipo: "rutina_nueva", ID: rutina.ID, Estado: rutina.Estado,
		})
	}
	return rutina, nil
}

type ejercicioCandidato struct {
	ID        uint   `json:"id"`
	Nombre    string `json:"nombre"`
	Categoria string `json:"categoria"`
	Nivel     string `json:"nivel"`
}

type solicitudPropuesta struct {
	Modo          string               `json:"modo"`
	Objetivo      string               `json:"objetivo"`
	DiasSemana    int                  `json:"dias_semana"`
	Instrucciones string               `json:"instrucciones"`
	Ejercicios    []ejercicioCandidato `json:"candidatos"`
}

type respuestaPropuestaModelo struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	DiasSemana  int    `json:"dias_semana"`
	Ejercicios  []struct {
		EjercicioID  uint   `json:"ejercicio_id"`
		Dia          int    `json:"dia"`
		Series       int    `json:"series"`
		Repeticiones int    `json:"repeticiones"`
		RangoRPE     string `json:"rango_rpe"`
		DescansoSeg  int    `json:"descanso_seg"`
		Notas        string `json:"notas"`
	} `json:"ejercicios"`
}

func decodificarPropuestaModelo(texto string) (PropuestaRutina, error) {
	decoder := json.NewDecoder(strings.NewReader(strings.TrimSpace(texto)))
	decoder.DisallowUnknownFields()
	var respuesta respuestaPropuestaModelo
	if err := decoder.Decode(&respuesta); err != nil {
		return PropuestaRutina{}, fmt.Errorf("%w: %v", ErrPropuestaIAInvalida, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return PropuestaRutina{}, ErrPropuestaIAInvalida
	}
	propuesta := PropuestaRutina{
		Titulo: respuesta.Titulo, Descripcion: respuesta.Descripcion,
		DiasSemana: respuesta.DiasSemana,
		Ejercicios: make([]EjercicioPropuesto, 0, len(respuesta.Ejercicios)),
	}
	for _, ejercicio := range respuesta.Ejercicios {
		propuesta.Ejercicios = append(propuesta.Ejercicios, EjercicioPropuesto{
			EjercicioID: ejercicio.EjercicioID, Dia: ejercicio.Dia, Series: ejercicio.Series,
			Repeticiones: ejercicio.Repeticiones, RangoRPE: ejercicio.RangoRPE,
			DescansoSeg: ejercicio.DescansoSeg, Notas: ejercicio.Notas,
		})
	}
	return propuesta, nil
}

func validarPropuesta(propuesta *PropuestaRutina, catalogo map[uint]dominio.Ejercicio) error {
	propuesta.Titulo = strings.TrimSpace(propuesta.Titulo)
	propuesta.Descripcion = strings.TrimSpace(propuesta.Descripcion)
	if propuesta.Titulo == "" || utf8.RuneCountInString(propuesta.Titulo) > 120 ||
		propuesta.Descripcion == "" || utf8.RuneCountInString(propuesta.Descripcion) > 500 ||
		propuesta.DiasSemana < 1 || propuesta.DiasSemana > 7 ||
		len(propuesta.Ejercicios) < propuesta.DiasSemana || len(propuesta.Ejercicios) > propuesta.DiasSemana*5 {
		return ErrPropuestaIAInvalida
	}
	dias := make([]int, propuesta.DiasSemana+1)
	asignaciones := make(map[string]struct{}, len(propuesta.Ejercicios))
	for i := range propuesta.Ejercicios {
		ejercicio := &propuesta.Ejercicios[i]
		canonico, existe := catalogo[ejercicio.EjercicioID]
		if !existe || ejercicio.Dia < 1 || ejercicio.Dia > propuesta.DiasSemana ||
			ejercicio.Series < 2 || ejercicio.Series > 5 ||
			ejercicio.Repeticiones < 5 || ejercicio.Repeticiones > 20 ||
			(ejercicio.RangoRPE != "5-6" && ejercicio.RangoRPE != "6-7" &&
				ejercicio.RangoRPE != "6-8" && ejercicio.RangoRPE != "7-8") ||
			ejercicio.DescansoSeg < 45 || ejercicio.DescansoSeg > 300 ||
			utf8.RuneCountInString(ejercicio.Notas) > 300 {
			return ErrPropuestaIAInvalida
		}
		llave := fmt.Sprintf("%d:%d", ejercicio.EjercicioID, ejercicio.Dia)
		if _, repetido := asignaciones[llave]; repetido {
			return ErrPropuestaIAInvalida
		}
		asignaciones[llave] = struct{}{}
		dias[ejercicio.Dia]++
		ejercicio.EjercicioNombre = canonico.Nombre
		ejercicio.Notas = strings.TrimSpace(ejercicio.Notas)
	}
	for dia := 1; dia <= propuesta.DiasSemana; dia++ {
		if dias[dia] == 0 {
			return ErrPropuestaIAInvalida
		}
	}
	return nil
}

func recortarRunas(texto string, maximo int) string {
	runas := []rune(texto)
	if len(runas) > maximo {
		return string(runas[:maximo])
	}
	return texto
}

func limpiarTextoPropuesta(texto string, maximo int) string {
	var resultado strings.Builder
	for _, caracter := range texto {
		if unicode.IsControl(caracter) {
			resultado.WriteRune(' ')
		} else {
			resultado.WriteRune(caracter)
		}
	}
	return recortarRunas(strings.Join(strings.Fields(resultado.String()), " "), maximo)
}
