package gymcoach

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrTicketNoEncontrado = errors.New("ticket de WebSocket inexistente o vencido")
	ErrTicketYaExiste     = errors.New("ticket de WebSocket duplicado")
)

type AlmacenTickets interface {
	Guardar(context.Context, string, []byte, time.Duration) error
	Consumir(context.Context, string) ([]byte, error)
}

type AlmacenTicketsRedis struct {
	Cliente *redis.Client
}

func NuevoAlmacenTicketsRedis(cliente *redis.Client) *AlmacenTicketsRedis {
	return &AlmacenTicketsRedis{Cliente: cliente}
}

func (a *AlmacenTicketsRedis) Guardar(ctx context.Context, clave string, valor []byte, ttl time.Duration) error {
	if a == nil || a.Cliente == nil {
		return errors.New("cliente Redis no configurado para tickets")
	}
	guardado, err := a.Cliente.SetNX(ctx, clave, valor, ttl).Result()
	if err != nil {
		return err
	}
	if !guardado {
		return ErrTicketYaExiste
	}
	return nil
}

func (a *AlmacenTicketsRedis) Consumir(ctx context.Context, clave string) ([]byte, error) {
	if a == nil || a.Cliente == nil {
		return nil, errors.New("cliente Redis no configurado para tickets")
	}
	valor, err := a.Cliente.GetDel(ctx, clave).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrTicketNoEncontrado
	}
	return valor, err
}
