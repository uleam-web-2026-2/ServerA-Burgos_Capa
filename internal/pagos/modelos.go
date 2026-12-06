package pagos

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

const (
	EstadoPendiente         = "pendiente"
	EstadoProcesando        = "procesando"
	EstadoPagado            = "pagado"
	EstadoFallido           = "fallido"
	MensajeCobroPedido      = "cobro_pedido"
	MensajeCobroResuelto    = "cobro_resuelto"
	EstadoMensajePendiente  = "pendiente"
	EstadoMensajeProcesando = "procesando"
	EstadoMensajeResuelto   = "resuelto"
	EstadoMensajeFallido    = "fallido"
)

type Pago struct {
	ClaveIdempotente string         `json:"clave_idempotente" gorm:"primaryKey;size:128"`
	UsuarioID        uint           `json:"usuario_id" gorm:"not null;index"`
	MontoCents       int64          `json:"monto_cents" gorm:"not null"`
	Moneda           string         `json:"moneda" gorm:"size:3;not null"`
	Descripcion      string         `json:"descripcion" gorm:"not null"`
	Estado           string         `json:"estado" gorm:"size:20;not null;index"`
	Error            string         `json:"error,omitempty" gorm:"size:500"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Pago) TableName() string {
	return "pagos"
}

type MensajeCola struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	Tipo         string     `json:"tipo" gorm:"size:40;not null;index"`
	ClavePago    string     `json:"clave_pago" gorm:"size:128;not null;uniqueIndex:idx_cola_tipo_clave"`
	Payload      string     `json:"payload" gorm:"type:jsonb;not null"`
	Intentos     int        `json:"intentos" gorm:"not null;default:0"`
	Error        string     `json:"error,omitempty" gorm:"size:500"`
	Estado       string     `json:"estado" gorm:"size:20;not null;default:pendiente;index"`
	DisponibleAt time.Time  `json:"disponible_at" gorm:"not null;index"`
	ProcesadoAt  *time.Time `json:"procesado_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (MensajeCola) TableName() string {
	return "cola_mensajes"
}

func (m MensajeCola) DatosPago() (Pago, error) {
	var pago Pago
	err := json.Unmarshal([]byte(m.Payload), &pago)
	return pago, err
}
