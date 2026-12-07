package aplicacion

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type catalogoPropuestaPrueba struct {
	ejercicios []dominio.Ejercicio
}

func (c catalogoPropuestaPrueba) ListarEjercicios(context.Context, string, string) ([]dominio.Ejercicio, error) {
	return c.ejercicios, nil
}

type modeloPropuestaPrueba struct {
	respuesta string
	prompt    string
}

func (m *modeloPropuestaPrueba) Interpretar(_ context.Context, prompt string) (string, error) {
	m.prompt = prompt
	return m.respuesta, nil
}

type repositorioPropuestaPrueba struct {
	llamadas     int
	actor        dominio.Actor
	clienteID    uint
	rutina       *dominio.Rutina
	asignaciones []dominio.RutinaEjercicio
}

func (r *repositorioPropuestaPrueba) AplicarPropuestaRutina(
	_ context.Context,
	actor dominio.Actor,
	clienteID uint,
	rutina *dominio.Rutina,
	asignaciones []dominio.RutinaEjercicio,
) error {
	r.llamadas++
	r.actor = actor
	r.clienteID = clienteID
	r.rutina = rutina
	r.asignaciones = asignaciones
	rutina.ID = 42
	return nil
}

func TestServicioPropuestasRutinaGeneraSoloCatalogoValido(t *testing.T) {
	modelo := &modeloPropuestaPrueba{respuesta: `{
		"titulo":"Plan de fuerza",
		"descripcion":"Progresión general para fuerza.",
		"dias_semana":2,
		"ejercicios":[
			{"ejercicio_id":10,"dia":1,"series":3,"repeticiones":8,"rango_rpe":"6-8","descanso_seg":120},
			{"ejercicio_id":11,"dia":2,"series":3,"repeticiones":10,"rango_rpe":"6-7","descanso_seg":90}
		]
	}`}
	catalogo := catalogoPropuestaPrueba{ejercicios: []dominio.Ejercicio{
		{BaseModel: dominio.BaseModel{ID: 10}, Nombre: "Sentadilla"},
		{BaseModel: dominio.BaseModel{ID: 11}, Nombre: "Remo"},
	}}
	servicio := NuevoServicioPropuestasRutina(modelo, catalogo, nil)

	propuesta, err := servicio.Proponer(context.Background(), "Mejorar fuerza", 2)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if propuesta.Ejercicios[0].EjercicioNombre != "Sentadilla" ||
		propuesta.Ejercicios[1].EjercicioNombre != "Remo" {
		t.Fatalf("los nombres deben venir del catálogo: %+v", propuesta.Ejercicios)
	}
	if !strings.Contains(modelo.prompt, `"modo":"rutina_estructurada"`) ||
		!strings.Contains(modelo.prompt, `"candidatos"`) {
		t.Fatalf("el modelo no recibió el contexto estructurado esperado: %s", modelo.prompt)
	}
}

func TestServicioPropuestasRutinaRechazaRespuestasFueraDeReglas(t *testing.T) {
	catalogo := catalogoPropuestaPrueba{ejercicios: []dominio.Ejercicio{
		{BaseModel: dominio.BaseModel{ID: 10}, Nombre: "Sentadilla"},
	}}
	respuestas := []string{
		`no es JSON`,
		`{"titulo":"Plan","descripcion":"Plan general","dias_semana":1,"ejercicios":[{"ejercicio_id":999,"dia":1,"series":3,"repeticiones":8,"rango_rpe":"6-8","descanso_seg":90}]}`,
		`{"titulo":"Plan","descripcion":"Plan general","dias_semana":1,"ejercicios":[{"ejercicio_id":10,"dia":1,"series":1,"repeticiones":8,"rango_rpe":"6-8","descanso_seg":90}]}`,
		`{"titulo":"Plan","descripcion":"Plan general","dias_semana":2,"ejercicios":[{"ejercicio_id":10,"dia":1,"series":3,"repeticiones":8,"rango_rpe":"6-8","descanso_seg":90}]}`,
	}
	for _, respuesta := range respuestas {
		servicio := NuevoServicioPropuestasRutina(&modeloPropuestaPrueba{respuesta: respuesta}, catalogo, nil)
		if _, err := servicio.Proponer(context.Background(), "Fuerza", 1); !errors.Is(err, ErrPropuestaIAInvalida) {
			t.Errorf("respuesta no válida debía rechazarse; respuesta=%s error=%v", respuesta, err)
		}
	}
}

func TestServicioPropuestasRutinaRevalidaAntesDeAplicar(t *testing.T) {
	catalogo := catalogoPropuestaPrueba{ejercicios: []dominio.Ejercicio{
		{BaseModel: dominio.BaseModel{ID: 10}, Nombre: "Sentadilla"},
	}}
	repositorio := &repositorioPropuestaPrueba{}
	servicio := NuevoServicioPropuestasRutina(nil, catalogo, repositorio)
	actor := dominio.Actor{UsuarioID: 3, Rol: dominio.RolCliente, ClienteID: 7}
	propuesta := PropuestaRutina{
		Titulo: "Plan", Descripcion: "Plan general", DiasSemana: 1,
		Ejercicios: []EjercicioPropuesto{{
			EjercicioID: 10, EjercicioNombre: "Nombre falsificado", Dia: 1,
			Series: 3, Repeticiones: 8, RangoRPE: "6-8", DescansoSeg: 90,
		}},
	}

	rutina, err := servicio.Aplicar(context.Background(), actor, 7, propuesta)
	if err != nil {
		t.Fatalf("no se esperaba error al aplicar una propuesta válida: %v", err)
	}
	if rutina.ID != 42 || repositorio.llamadas != 1 || repositorio.clienteID != 7 ||
		repositorio.rutina.Titulo != "Plan" || len(repositorio.asignaciones) != 1 ||
		repositorio.asignaciones[0].EjercicioID != 10 {
		t.Fatalf("propuesta no aplicada correctamente: rutina=%+v repo=%+v", rutina, repositorio)
	}

	propuesta.Ejercicios[0].EjercicioID = 999
	if _, err := servicio.Aplicar(context.Background(), actor, 7, propuesta); !errors.Is(err, ErrPropuestaIAInvalida) {
		t.Fatalf("se esperaba rechazar el ID fuera del catálogo; llegó %v", err)
	}
	if repositorio.llamadas != 1 {
		t.Fatalf("el repositorio no debe recibir una propuesta inválida, llamadas=%d", repositorio.llamadas)
	}

	actor.UsuarioID = 0
	if _, err := servicio.Aplicar(context.Background(), actor, 7, propuesta); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba negar un actor inválido, llegó %v", err)
	}
}
