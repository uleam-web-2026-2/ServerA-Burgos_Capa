package pagos

import (
	"context"
	"errors"
	"strings"
)

type Solicitud struct {
	ClaveIdempotente string  `json:"clave_idempotente"`
	MontoCents       int64   `json:"monto_cents"`
	Monto            float64 `json:"monto"`
	MontoUSD         float64 `json:"monto_usd"`
	Moneda           string  `json:"moneda"`
	Descripcion      string  `json:"descripcion"`
}

func (s Solicitud) validar(usuarioID uint) (Pago, error) {
	if usuarioID == 0 {
		return Pago{}, ErrPermisoDenegado
	}
	clave := strings.TrimSpace(s.ClaveIdempotente)
	if clave == "" {
		return Pago{}, ErrClaveRequerida
	}
	monto := s.MontoCents
	if monto == 0 {
		if s.Monto != 0 {
			monto = int64(s.Monto * 100)
		} else if s.MontoUSD != 0 {
			monto = int64(s.MontoUSD * 100)
		}
	}
	if monto <= 0 {
		return Pago{}, ErrMontoInvalido
	}
	moneda := strings.ToUpper(strings.TrimSpace(s.Moneda))
	if moneda == "" {
		moneda = "USD"
	}
	if moneda != "USD" {
		return Pago{}, ErrMonedaInvalida
	}
	descripcion := strings.TrimSpace(s.Descripcion)
	if descripcion == "" {
		return Pago{}, ErrDescripcionRequerida
	}
	return Pago{
		ClaveIdempotente: clave,
		UsuarioID:        usuarioID,
		MontoCents:       monto,
		Moneda:           moneda,
		Descripcion:      descripcion,
	}, nil
}

var (
	ErrPermisoDenegado      = errors.New("permiso denegado")
	ErrClaveRequerida       = errors.New("clave de idempotencia requerida")
	ErrMontoInvalido        = errors.New("el monto debe ser mayor que cero")
	ErrMonedaInvalida       = errors.New("solo se admite USD")
	ErrDescripcionRequerida = errors.New("la descripción es requerida")
)

type Servicio struct {
	repositorio Repositorio
}

func NuevoServicio(repositorio Repositorio) *Servicio {
	return &Servicio{repositorio: repositorio}
}

func NuevoServicioPagos(repositorio Repositorio) *Servicio {
	return NuevoServicio(repositorio)
}

func (s *Servicio) Solicitar(ctx context.Context, usuarioID uint, solicitud Solicitud) (Pago, bool, error) {
	pago, err := solicitud.validar(usuarioID)
	if err != nil {
		return Pago{}, false, err
	}
	return s.repositorio.Solicitar(ctx, pago)
}

func (s *Servicio) Crear(ctx context.Context, usuarioID uint, solicitud Solicitud) (Pago, bool, error) {
	return s.Solicitar(ctx, usuarioID, solicitud)
}

func (s *Servicio) Listar(ctx context.Context, usuarioID uint) ([]Pago, error) {
	if usuarioID == 0 {
		return nil, ErrPermisoDenegado
	}
	return s.repositorio.Listar(ctx, usuarioID)
}

func (s *Servicio) Obtener(ctx context.Context, usuarioID uint, clave string) (Pago, error) {
	if usuarioID == 0 {
		return Pago{}, ErrPermisoDenegado
	}
	if strings.TrimSpace(clave) == "" {
		return Pago{}, ErrClaveRequerida
	}
	return s.repositorio.Obtener(ctx, usuarioID, clave)
}
