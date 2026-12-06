package ia

import (
	"context"
	"errors"
	"testing"
	"time"
)

type modeloPrueba struct {
	texto string
	err   error
}

func (m modeloPrueba) Interpretar(_ context.Context, _ string) (string, error) {
	return m.texto, m.err
}

func TestServicioValidaTextoAntesDelModelo(t *testing.T) {
	llamadas := 0
	servicio := NuevoServicio(modeloPrueba{})
	_ = llamadas
	if _, err := servicio.Interpretar(context.Background(), ""); !errors.Is(err, ErrTextoRequerido) {
		t.Fatalf("se esperaba ErrTextoRequerido; llegó %v", err)
	}
	texto := make([]rune, 4001)
	for i := range texto {
		texto[i] = 'x'
	}
	if _, err := servicio.Interpretar(context.Background(), string(texto)); !errors.Is(err, ErrTextoMuyLargo) {
		t.Fatalf("se esperaba ErrTextoMuyLargo; llegó %v", err)
	}
}

func TestSeleccionDeAdaptador(t *testing.T) {
	casos := []struct {
		proveedor string
		clave     string
		modelo    string
		ok        bool
	}{
		{"simulado", "", "", true},
		{"gemini", "clave", "modelo", true},
		{"groq", "clave", "modelo", true},
		{"gemini", "", "modelo", false},
		{"desconocido", "clave", "modelo", false},
	}
	for _, caso := range casos {
		t.Run(caso.proveedor, func(t *testing.T) {
			adaptador, err := NuevoAdaptador(caso.proveedor, caso.clave, caso.modelo, time.Second)
			if caso.ok && err != nil {
				t.Fatalf("no se esperaba error: %v", err)
			}
			if !caso.ok && err == nil {
				t.Fatal("se esperaba error de configuración")
			}
			if adaptador != nil && caso.proveedor == "simulado" {
				texto, err := adaptador.Interpretar(context.Background(), "Crear rutina")
				if err != nil || texto == "" {
					t.Fatalf("el adaptador simulado no respondió: texto=%q err=%v", texto, err)
				}
			}
		})
	}
}

func TestServicioPropagaRespuestaDelModelo(t *testing.T) {
	servicio := NuevoServicio(modeloPrueba{texto: "Rutina de tres días"})
	texto, err := servicio.Interpretar(context.Background(), "Objetivo fuerza")
	if err != nil || texto != "Rutina de tres días" {
		t.Fatalf("respuesta inesperada: texto=%q err=%v", texto, err)
	}
}
