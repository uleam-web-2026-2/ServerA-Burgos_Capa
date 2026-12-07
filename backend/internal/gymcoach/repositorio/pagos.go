package repositorio

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// OrdenesPago persiste las órdenes de pago en la base de la API principal.
type OrdenesPago struct {
	DB *gorm.DB
}

func (r *OrdenesPago) CrearOrden(ctx context.Context, orden *dominio.OrdenPago) error {
	return r.DB.WithContext(ctx).Create(orden).Error
}

func (r *OrdenesPago) ObtenerOrden(ctx context.Context, id uint) (dominio.OrdenPago, error) {
	var orden dominio.OrdenPago
	err := r.DB.WithContext(ctx).First(&orden, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.OrdenPago{}, dominio.ErrOrdenPagoNoEncontrada
	}
	return orden, err
}

func (r *OrdenesPago) ListarOrdenesCliente(ctx context.Context, clienteID uint) ([]dominio.OrdenPago, error) {
	var ordenes []dominio.OrdenPago
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).Order("id DESC").Find(&ordenes).Error
	return ordenes, err
}

func (r *OrdenesPago) ActualizarEstadoOrden(ctx context.Context, id uint, actual, nuevo, detalle string) (int64, error) {
	res := r.DB.WithContext(ctx).Model(&dominio.OrdenPago{}).
		Where("id = ? AND estado = ?", id, actual).
		Updates(map[string]any{
			"estado":         nuevo,
			"detalle_estado": detalle,
		})
	return res.RowsAffected, res.Error
}

func (r *OrdenesPago) VencerOrdenesPago(ctx context.Context, ahora time.Time) ([]dominio.OrdenPago, error) {
	var candidatas []dominio.OrdenPago
	err := r.DB.WithContext(ctx).
		Where("estado = ? AND vence_en IS NOT NULL AND vence_en <= ?", dominio.EstadoPagoPendiente, ahora).
		Find(&candidatas).Error
	if err != nil {
		return nil, err
	}
	vencidas := make([]dominio.OrdenPago, 0, len(candidatas))
	for _, orden := range candidatas {
		detalle := "El plazo para completar el pago venció"
		res := r.DB.WithContext(ctx).Model(&dominio.OrdenPago{}).
			Where("id = ? AND estado = ? AND vence_en <= ?", orden.ID, dominio.EstadoPagoPendiente, ahora).
			Updates(map[string]any{
				"estado":         dominio.EstadoPagoVencida,
				"detalle_estado": detalle,
			})
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected > 0 {
			orden.Estado = dominio.EstadoPagoVencida
			orden.DetalleEstado = detalle
			vencidas = append(vencidas, orden)
		}
	}
	return vencidas, nil
}

// ColaRedis publica solicitudes de cobro y escucha respuestas desde pagos/.
type ColaRedis struct {
	Cliente *redis.Client
}

func (c *ColaRedis) PublicarCobro(ctx context.Context, solicitud aplicacion.SolicitudCobro) error {
	cuerpo, err := json.Marshal(solicitud)
	if err != nil {
		return err
	}
	return c.Cliente.RPush(ctx, aplicacion.ColaCobros, string(cuerpo)).Err()
}

// EscucharResultados lee respuestas publicadas por el microservicio pagos/.
func (c *ColaRedis) EscucharResultados(ctx context.Context, procesar func(context.Context, aplicacion.ResultadoCobro) error) {
	for {
		if ctx.Err() != nil {
			return
		}
		res, err := c.Cliente.BLPop(ctx, 2*time.Second, aplicacion.ColaResultadosPago).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || ctx.Err() != nil {
				continue
			}
			slog.Warn("cola_resultados_reintento", "detalle", err.Error())
			time.Sleep(time.Second)
			continue
		}
		if len(res) < 2 {
			continue
		}
		var resultado aplicacion.ResultadoCobro
		if err := json.Unmarshal([]byte(res[1]), &resultado); err != nil {
			slog.Warn("cola_resultado_invalido", "detalle", err.Error())
			continue
		}
		if err := procesar(ctx, resultado); err != nil {
			slog.Error("cola_resultado_error", "orden_id", resultado.OrdenID, "detalle", err.Error())
		} else {
			slog.Info("pago_orden_actualizada", "orden_id", resultado.OrdenID, "cliente_id", resultado.ClienteID, "estado", resultado.Estado, "resultado", "ok")
		}
	}
}
