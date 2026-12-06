package dominio

import (
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	CuponBienvenida     = "GYM20"
	DescuentoPorcentaje = 20

	MetodoPagoTarjeta  = "tarjeta"
	MetodoPagoDeUna    = "deuna"
	MetodoPagoEfectivo = "efectivo"

	DuracionPagoDeUna    = 24 * time.Hour
	DuracionPagoEfectivo = 2 * time.Hour

	EstadoPagoPendiente = "pendiente"
	EstadoPagoPagada    = "pagada"
	EstadoPagoRechazada = "rechazada"
	EstadoPagoCancelada = "cancelada"
	EstadoPagoVencida   = "vencida"
)

var (
	ErrCuponInvalido         = errors.New("el cupón indicado no es válido")
	ErrUsuarioDuplicado      = errors.New("el nombre de usuario o correo ya está registrado")
	ErrOrdenPagoNoEncontrada = errors.New("orden de pago no encontrada")
	ErrOrdenPagoNoCancelable = errors.New("la orden de pago ya no se puede cancelar")
	ErrEstadoPagoInvalido    = errors.New("estado de pago no permitido")
	ErrMetodoPagoInvalido    = errors.New("el medio de pago indicado no es válido")
	ErrDatosPagoInvalidos    = errors.New("los datos del pago no son válidos")
)

var transicionesPago = map[string][]string{
	EstadoPagoPendiente: {EstadoPagoPagada, EstadoPagoRechazada, EstadoPagoCancelada, EstadoPagoVencida},
	EstadoPagoPagada:    {},
	EstadoPagoRechazada: {},
	EstadoPagoCancelada: {},
	EstadoPagoVencida:   {},
}

// PuedeTransicionarPago valida las transiciones permitidas de una orden de pago.
func PuedeTransicionarPago(de, a string) bool {
	return slices.Contains(transicionesPago[de], a)
}

// CalcularMontoConCupon aplica el descuento del cupón si corresponde.
func CalcularMontoConCupon(montoCentavos int64, cupon string) (descuento int64, final int64, cuponNorm string, err error) {
	limpio := strings.ToUpper(strings.TrimSpace(cupon))
	if limpio == "" {
		return 0, montoCentavos, "", nil
	}
	if limpio != CuponBienvenida {
		return 0, 0, "", ErrCuponInvalido
	}
	descuento = (montoCentavos * DescuentoPorcentaje) / 100
	return descuento, montoCentavos - descuento, CuponBienvenida, nil
}

// EventoEmbudo registra el recorrido de un visitante desde la red social hasta el pago con cupón.
type EventoEmbudo struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	VisitanteID     string     `json:"visitante_id" gorm:"uniqueIndex;not null"`
	UsuarioID       *uint      `json:"usuario_id,omitempty" gorm:"index"`
	ClienteID       *uint      `json:"cliente_id,omitempty" gorm:"index"`
	Origen          string     `json:"origen" gorm:"not null"`
	Cupon           string     `json:"cupon"`
	AceptaContacto  bool       `json:"acepta_contacto" gorm:"not null;default:false"`
	CorreoContacto  string     `json:"correo_contacto,omitempty"`
	FechaLlegada    time.Time  `json:"fecha_llegada" gorm:"not null"`
	FechaRegistro   *time.Time `json:"fecha_registro,omitempty"`
	FechaCompletado *time.Time `json:"fecha_completado,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (EventoEmbudo) TableName() string {
	return "eventos_embudo"
}

// OrdenPago representa una orden de cobro del lado de la API principal (nunca toca tablas de pagos/).
type OrdenPago struct {
	BaseModel
	ClienteID             uint       `json:"cliente_id" gorm:"not null;index"`
	Plan                  string     `json:"plan" gorm:"not null"`
	MetodoPago            string     `json:"metodo_pago" gorm:"not null;default:tarjeta"`
	MontoOriginalCentavos int64      `json:"monto_original_centavos" gorm:"not null;check:monto_original_centavos > 0"`
	DescuentoCentavos     int64      `json:"descuento_centavos" gorm:"not null;default:0;check:descuento_centavos >= 0"`
	MontoFinalCentavos    int64      `json:"monto_final_centavos" gorm:"not null;check:monto_final_centavos > 0"`
	Cupon                 string     `json:"cupon"`
	UltimosCuatro         string     `json:"ultimos_cuatro"`
	ClaveIdempotencia     string     `json:"clave_idempotencia" gorm:"uniqueIndex;not null"`
	Estado                string     `json:"estado" gorm:"not null;default:pendiente"`
	DetalleEstado         string     `json:"detalle_estado"`
	VenceEn               *time.Time `json:"vence_en,omitempty"`
}

func (OrdenPago) TableName() string {
	return "ordenes_pago"
}
