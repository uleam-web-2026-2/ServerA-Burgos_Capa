package ia

import (
	"context"
	"errors"
)

var (
	ErrTextoRequerido        = errors.New("el texto es requerido")
	ErrTextoMuyLargo         = errors.New("el texto supera el límite de 4000 caracteres")
	ErrProveedorNoDisponible = errors.New("el proveedor de IA no está disponible")
	ErrProveedorInvalido     = errors.New("proveedor de IA no configurado")
)

type Modelo interface {
	Interpretar(ctx context.Context, texto string) (string, error)
}

type ModeloSimulado struct{}

func (ModeloSimulado) Interpretar(_ context.Context, texto string) (string, error) {
	return "Interpretación simulada: " + texto, nil
}

type Servicio struct {
	modelo Modelo
}

func NuevoServicio(modelo Modelo) *Servicio {
	return &Servicio{modelo: modelo}
}

func (s *Servicio) Interpretar(ctx context.Context, texto string) (string, error) {
	if s == nil || s.modelo == nil {
		return "", ErrProveedorInvalido
	}
	if len([]rune(texto)) == 0 {
		return "", ErrTextoRequerido
	}
	if len([]rune(texto)) > 4000 {
		return "", ErrTextoMuyLargo
	}
	return s.modelo.Interpretar(ctx, texto)
}
