package pagos

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrPagoYaExiste     = errors.New("ya existe un pago con esa clave")
	ErrClaveConflictiva = errors.New("la clave ya fue usada con otros datos")
)

type Repositorio interface {
	Solicitar(ctx context.Context, pago Pago) (Pago, bool, error)
	Listar(ctx context.Context, usuarioID uint) ([]Pago, error)
	Obtener(ctx context.Context, usuarioID uint, clave string) (Pago, error)
	TomarPendiente(ctx context.Context) (MensajeCola, bool, error)
	MarcarProcesado(ctx context.Context, mensajeID uint, pago Pago) error
	MarcarFallido(ctx context.Context, mensajeID uint, pago Pago, motivo string) error
}

type RepositorioGorm struct {
	DB *gorm.DB
}

func NuevoRepositorio(db *gorm.DB) *RepositorioGorm {
	return &RepositorioGorm{DB: db}
}

func (r *RepositorioGorm) Solicitar(ctx context.Context, pago Pago) (Pago, bool, error) {
	var resultado Pago
	var creado bool
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existente Pago
		err := tx.First(&existente, "clave_idempotente = ?", pago.ClaveIdempotente).Error
		if err == nil {
			resultado = existente
			if existente.UsuarioID != pago.UsuarioID ||
				existente.MontoCents != pago.MontoCents ||
				existente.Moneda != pago.Moneda ||
				existente.Descripcion != pago.Descripcion {
				return ErrClaveConflictiva
			}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		pago.Estado = EstadoPendiente
		pago.Error = ""
		if err := tx.Create(&pago).Error; err != nil {
			return err
		}
		payload, err := json.Marshal(pago)
		if err != nil {
			return err
		}
		mensaje := MensajeCola{
			Tipo:         MensajeCobroPedido,
			ClavePago:    pago.ClaveIdempotente,
			Payload:      string(payload),
			DisponibleAt: time.Now(),
			Estado:       EstadoMensajePendiente,
		}
		if err := tx.Create(&mensaje).Error; err != nil {
			return err
		}
		resultado = pago
		creado = true
		return nil
	})
	return resultado, creado, err
}

func (r *RepositorioGorm) Listar(ctx context.Context, usuarioID uint) ([]Pago, error) {
	var pagos []Pago
	err := r.DB.WithContext(ctx).Where("usuario_id = ?", usuarioID).Order("created_at DESC").Find(&pagos).Error
	return pagos, err
}

func (r *RepositorioGorm) Obtener(ctx context.Context, usuarioID uint, clave string) (Pago, error) {
	var pago Pago
	err := r.DB.WithContext(ctx).Where("usuario_id = ? AND clave_idempotente = ?", usuarioID, clave).First(&pago).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Pago{}, gorm.ErrRecordNotFound
	}
	return pago, err
}

func (r *RepositorioGorm) TomarPendiente(ctx context.Context) (MensajeCola, bool, error) {
	var mensaje MensajeCola
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Where(
			"tipo = ? AND estado = ? AND disponible_at <= ?",
			MensajeCobroPedido, EstadoMensajePendiente, time.Now(),
		).Order("id ASC").First(&mensaje).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		resultado := tx.Model(&mensaje).Updates(map[string]any{
			"intentos":   gorm.Expr("intentos + 1"),
			"estado":     EstadoMensajeProcesando,
			"updated_at": time.Now(),
		})
		if resultado.Error != nil {
			return resultado.Error
		}
		mensaje.Intentos++
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return MensajeCola{}, false, nil
	}
	if err != nil {
		return MensajeCola{}, false, err
	}
	if mensaje.ID == 0 {
		return MensajeCola{}, false, nil
	}
	return mensaje, true, nil
}

func (r *RepositorioGorm) MarcarProcesado(ctx context.Context, mensajeID uint, pago Pago) error {
	ahora := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pago.Estado = EstadoPagado
		pago.Error = ""
		if err := tx.Model(&Pago{}).Where("clave_idempotente = ?", pago.ClaveIdempotente).
			Updates(map[string]any{"estado": pago.Estado, "error": "", "updated_at": ahora}).Error; err != nil {
			return err
		}
		if err := tx.Model(&MensajeCola{}).Where("id = ?", mensajeID).
			Updates(map[string]any{"estado": EstadoMensajeResuelto, "procesado_at": ahora, "updated_at": ahora}).Error; err != nil {
			return err
		}
		resuelto, err := json.Marshal(pago)
		if err != nil {
			return err
		}
		var existente MensajeCola
		err = tx.First(&existente, "tipo = ? AND clave_pago = ?", MensajeCobroResuelto, pago.ClaveIdempotente).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&MensajeCola{
				Tipo:         MensajeCobroResuelto,
				ClavePago:    pago.ClaveIdempotente,
				Payload:      string(resuelto),
				DisponibleAt: ahora,
				ProcesadoAt:  &ahora,
			}).Error
		}
		return err
	})
}

func (r *RepositorioGorm) MarcarFallido(ctx context.Context, mensajeID uint, pago Pago, motivo string) error {
	ahora := time.Now()
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var mensaje MensajeCola
		if err := tx.First(&mensaje, mensajeID).Error; err != nil {
			return err
		}
		if mensaje.Intentos >= 3 {
			pago.Estado = EstadoFallido
			pago.Error = motivo
			if err := tx.Model(&Pago{}).Where("clave_idempotente = ?", pago.ClaveIdempotente).
				Updates(map[string]any{"estado": pago.Estado, "error": motivo, "updated_at": ahora}).Error; err != nil {
				return err
			}
			if err := tx.Model(&mensaje).Updates(map[string]any{
				"procesado_at": ahora,
				"error":        motivo,
				"estado":       EstadoMensajeFallido,
				"updated_at":   ahora,
			}).Error; err != nil {
				return err
			}
		} else {
			siguiente := ahora.Add(time.Duration(1<<mensaje.Intentos) * time.Second)
			if err := tx.Model(&mensaje).Updates(map[string]any{
				"disponible_at": siguiente,
				"error":         motivo,
				"estado":        EstadoMensajePendiente,
				"procesado_at":  nil,
				"updated_at":    ahora,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
