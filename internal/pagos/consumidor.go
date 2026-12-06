package pagos

import (
	"context"
	"errors"
	"time"
)

type Proveedor interface {
	Cobrar(context.Context, Pago) error
}

type ProveedorSimulado struct {
	Funcionar func(Pago) error
}

func (p ProveedorSimulado) Cobrar(ctx context.Context, pago Pago) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if p.Funcionar != nil {
		return p.Funcionar(pago)
	}
	return nil
}

type Consumidor struct {
	repositorio Repositorio
	proveedor   Proveedor
	Intervalo   time.Duration
}

func NuevoConsumidor(repositorio Repositorio, proveedor Proveedor) *Consumidor {
	return &Consumidor{
		repositorio: repositorio,
		proveedor:   proveedor,
		Intervalo:   time.Second,
	}
}

func (c *Consumidor) ProcesarUno(ctx context.Context) (bool, error) {
	mensaje, disponible, err := c.repositorio.TomarPendiente(ctx)
	if err != nil {
		return false, err
	}
	if !disponible {
		return false, nil
	}
	pago, err := mensaje.DatosPago()
	if err != nil {
		return true, c.repositorio.MarcarFallido(ctx, mensaje.ID, pago, "payload de pago inválido")
	}
	if err := c.proveedor.Cobrar(ctx, pago); err != nil {
		return true, c.repositorio.MarcarFallido(ctx, mensaje.ID, pago, err.Error())
	}
	if err := c.repositorio.MarcarProcesado(ctx, mensaje.ID, pago); err != nil {
		return true, err
	}
	return true, nil
}

func (c *Consumidor) Ejecutar(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		_, err := c.ProcesarUno(ctx)
		if err != nil && !errors.Is(err, context.Canceled) {
			time.Sleep(c.Intervalo)
			continue
		}
		timer := time.NewTimer(c.Intervalo)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}
