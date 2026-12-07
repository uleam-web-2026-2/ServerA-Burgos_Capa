package main

import (
	"context"
	"errors"
	"strings"
	"time"
)

const (
	CuponBienvenida     = "GYM20"
	DescuentoPorcentaje = 20

	EstadoAprobado  = "aprobado"
	EstadoRechazado = "rechazado"
)

// SolicitudCobro es el mensaje que publica la API principal en cola:cobros.
type SolicitudCobro struct {
	OrdenID               uint   `json:"orden_id"`
	ClienteID             uint   `json:"cliente_id"`
	MontoOriginalCentavos int64  `json:"monto_original_centavos"`
	Cupon                 string `json:"cupon"`
	UltimosCuatro         string `json:"ultimos_cuatro"`
	ResultadoSimulado     string `json:"resultado_simulado"`
	// NumeroTarjetaLegada solo permite drenar mensajes Redis creados antes del cambio.
	NumeroTarjetaLegada string `json:"numero_tarjeta,omitempty"`
	ClaveIdempotencia   string `json:"clave_idempotencia"`
}

// ResultadoCobro es el mensaje que publica pagos/ en cola:resultados_pago.
type ResultadoCobro struct {
	OrdenID               uint   `json:"orden_id"`
	ClienteID             uint   `json:"cliente_id"`
	ClaveIdempotencia     string `json:"clave_idempotencia"`
	Estado                string `json:"estado"`
	MontoOriginalCentavos int64  `json:"monto_original_centavos"`
	DescuentoCentavos     int64  `json:"descuento_centavos"`
	MontoFinalCentavos    int64  `json:"monto_final_centavos"`
	Cupon                 string `json:"cupon"`
	Detalle               string `json:"detalle"`
}

// TransaccionPago vive exclusivamente en la base/esquema del microservicio de pagos.
type TransaccionPago struct {
	ID                    uint      `json:"id" gorm:"primaryKey"`
	OrdenID               uint      `json:"orden_id" gorm:"not null;index"`
	ClienteID             uint      `json:"cliente_id" gorm:"not null;index"`
	ClaveIdempotencia     string    `json:"clave_idempotencia" gorm:"uniqueIndex;not null"`
	MontoOriginalCentavos int64     `json:"monto_original_centavos" gorm:"not null"`
	DescuentoCentavos     int64     `json:"descuento_centavos" gorm:"not null;default:0"`
	MontoFinalCentavos    int64     `json:"monto_final_centavos" gorm:"not null"`
	Cupon                 string    `json:"cupon"`
	UltimosCuatro         string    `json:"ultimos_cuatro" gorm:"not null"`
	Estado                string    `json:"estado" gorm:"not null"`
	Detalle               string    `json:"detalle"`
	CreatedAt             time.Time `json:"created_at"`
}

func (TransaccionPago) TableName() string {
	return "pagos_transacciones"
}

var ErrIdempotenciaDuplicada = errors.New("la clave de idempotencia ya fue procesada")

type RepositorioPagos interface {
	BuscarPorIdempotencia(ctx context.Context, clave string) (TransaccionPago, bool, error)
	RegistrarTransaccion(ctx context.Context, tx *TransaccionPago) (creada bool, err error)
}

type ProcesadorPagos struct {
	repo RepositorioPagos
}

func NuevoProcesadorPagos(repo RepositorioPagos) *ProcesadorPagos {
	return &ProcesadorPagos{repo: repo}
}

// ProcesarCobro garantiza que un mismo mensaje (misma clave_idempotencia) se cobre
// una sola vez aunque llegue repetido desde la cola.
func (p *ProcesadorPagos) ProcesarCobro(ctx context.Context, sol SolicitudCobro) (ResultadoCobro, bool, error) {
	if strings.TrimSpace(sol.ClaveIdempotencia) == "" || sol.OrdenID == 0 || sol.MontoOriginalCentavos <= 0 {
		return ResultadoCobro{}, false, errors.New("solicitud de cobro incompleta")
	}

	if previo, ok, err := p.repo.BuscarPorIdempotencia(ctx, sol.ClaveIdempotencia); err != nil {
		return ResultadoCobro{}, false, err
	} else if ok {
		return resultadoDesdeTransaccion(previo), false, nil
	}

	descuento, montoFinal, cuponNorm := calcularDescuento(sol.MontoOriginalCentavos, sol.Cupon)
	ultimosCuatro := strings.TrimSpace(sol.UltimosCuatro)
	resultadoSimulado := strings.TrimSpace(sol.ResultadoSimulado)
	tarjetaLegada := strings.ReplaceAll(strings.TrimSpace(sol.NumeroTarjetaLegada), " ", "")
	if ultimosCuatro == "" && len(tarjetaLegada) >= 4 {
		ultimosCuatro = tarjetaLegada[len(tarjetaLegada)-4:]
	}
	if resultadoSimulado == "" && tarjetaLegada != "" {
		resultadoSimulado = evaluarTarjetaLegada(tarjetaLegada)
	}
	if !ultimosCuatroValido(ultimosCuatro) {
		return ResultadoCobro{}, false, errors.New("solicitud de cobro sin últimos cuatro dígitos válidos")
	}

	estado, detalle := evaluarPasarelaSimulada(resultadoSimulado)
	tx := TransaccionPago{
		OrdenID:               sol.OrdenID,
		ClienteID:             sol.ClienteID,
		ClaveIdempotencia:     sol.ClaveIdempotencia,
		MontoOriginalCentavos: sol.MontoOriginalCentavos,
		DescuentoCentavos:     descuento,
		MontoFinalCentavos:    montoFinal,
		Cupon:                 cuponNorm,
		UltimosCuatro:         ultimosCuatro,
		Estado:                estado,
		Detalle:               detalle,
	}

	creada, err := p.repo.RegistrarTransaccion(ctx, &tx)
	if err != nil {
		return ResultadoCobro{}, false, err
	}
	if !creada {
		// Otra corrida concurrente registró primero esta clave_idempotencia.
		if previo, ok, errBuscar := p.repo.BuscarPorIdempotencia(ctx, sol.ClaveIdempotencia); errBuscar == nil && ok {
			return resultadoDesdeTransaccion(previo), false, nil
		}
		return resultadoDesdeTransaccion(tx), false, nil
	}

	return resultadoDesdeTransaccion(tx), true, nil
}

func calcularDescuento(montoCentavos int64, cupon string) (descuento int64, final int64, norm string) {
	limpio := strings.ToUpper(strings.TrimSpace(cupon))
	if limpio == CuponBienvenida {
		descuento = (montoCentavos * DescuentoPorcentaje) / 100
		return descuento, montoCentavos - descuento, CuponBienvenida
	}
	return 0, montoCentavos, ""
}

func evaluarPasarelaSimulada(resultado string) (estado, detalle string) {
	switch resultado {
	case "aprobado":
		return EstadoAprobado, "Pago aprobado en pasarela de prueba"
	case "rechazado":
		return EstadoRechazado, "Pago rechazado por la tarjeta de prueba"
	default:
		return EstadoRechazado, "Resultado de tarjeta no válido; pago rechazado"
	}
}

func evaluarTarjetaLegada(tarjeta string) string {
	switch tarjeta {
	case "4242424242424242":
		return "aprobado"
	default:
		return "rechazado"
	}
}

func ultimosCuatroValido(valor string) bool {
	if len(valor) != 4 {
		return false
	}
	for _, digito := range valor {
		if digito < '0' || digito > '9' {
			return false
		}
	}
	return true
}

func resultadoDesdeTransaccion(tx TransaccionPago) ResultadoCobro {
	return ResultadoCobro{
		OrdenID:               tx.OrdenID,
		ClienteID:             tx.ClienteID,
		ClaveIdempotencia:     tx.ClaveIdempotencia,
		Estado:                tx.Estado,
		MontoOriginalCentavos: tx.MontoOriginalCentavos,
		DescuentoCentavos:     tx.DescuentoCentavos,
		MontoFinalCentavos:    tx.MontoFinalCentavos,
		Cupon:                 tx.Cupon,
		Detalle:               tx.Detalle,
	}
}
