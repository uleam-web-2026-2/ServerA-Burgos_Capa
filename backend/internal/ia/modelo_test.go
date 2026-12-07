package ia

import (
	"context"
	"encoding/json"
	"testing"
)

func TestModeloSimuladoDevuelveJSONDeRutinaEstructurada(t *testing.T) {
	entrada := `{
		"modo":"rutina_estructurada",
		"objetivo":"Mejorar fuerza",
		"dias_semana":2,
		"candidatos":[{"id":7},{"id":9}]
	}`
	resultado, err := (ModeloSimulado{}).Interpretar(context.Background(), entrada)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}

	var plan struct {
		DiasSemana int `json:"dias_semana"`
		Ejercicios []struct {
			EjercicioID uint `json:"ejercicio_id"`
			Dia         int  `json:"dia"`
		} `json:"ejercicios"`
	}
	if err := json.Unmarshal([]byte(resultado), &plan); err != nil {
		t.Fatalf("el modo simulado debe devolver JSON válido: %v", err)
	}
	if plan.DiasSemana != 2 || len(plan.Ejercicios) != 4 {
		t.Fatalf("estructura inesperada: %+v", plan)
	}
	for dia := 1; dia <= plan.DiasSemana; dia++ {
		encontro := false
		for _, ejercicio := range plan.Ejercicios {
			if ejercicio.Dia == dia && (ejercicio.EjercicioID == 7 || ejercicio.EjercicioID == 9) {
				encontro = true
			}
		}
		if !encontro {
			t.Errorf("no se propuso ningún ejercicio permitido para el día %d", dia)
		}
	}
}
