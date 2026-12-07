package aplicacion

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

const (
	ColaCobros                 = "cola:cobros"
	ColaResultadosPago         = "cola:resultados_pago"
	tarjetaPruebaAprobada      = "4242424242424242"
	resultadoSimuladoAprobado  = "aprobado"
	resultadoSimuladoRechazado = "rechazado"
)

// SolicitudCobro coincide exactamente con el contrato consumido por pagos/.
type SolicitudCobro struct {
	OrdenID               uint   `json:"orden_id"`
	ClienteID             uint   `json:"cliente_id"`
	MontoOriginalCentavos int64  `json:"monto_original_centavos"`
	Cupon                 string `json:"cupon"`
	UltimosCuatro         string `json:"ultimos_cuatro"`
	ResultadoSimulado     string `json:"resultado_simulado"`
	ClaveIdempotencia     string `json:"clave_idempotencia"`
}

// ResultadoCobro coincide exactamente con el contrato publicado por pagos/.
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

type OrdenPagoEntrada struct {
	MetodoPago    string `json:"metodo_pago"`
	Plan          string `json:"plan"`
	MontoCentavos int64  `json:"monto_centavos"`
	Cupon         string `json:"cupon"`
	NumeroTarjeta string `json:"numero_tarjeta"`
}

type OrdenPagoSalida struct {
	ID                    uint       `json:"id"`
	ClienteID             uint       `json:"cliente_id"`
	Plan                  string     `json:"plan"`
	MetodoPago            string     `json:"metodo_pago"`
	MontoOriginalCentavos int64      `json:"monto_original_centavos"`
	DescuentoCentavos     int64      `json:"descuento_centavos"`
	MontoFinalCentavos    int64      `json:"monto_final_centavos"`
	Cupon                 string     `json:"cupon,omitempty"`
	UltimosCuatro         string     `json:"ultimos_cuatro"`
	ClaveIdempotencia     string     `json:"clave_idempotencia"`
	Estado                string     `json:"estado"`
	DetalleEstado         string     `json:"detalle_estado,omitempty"`
	VenceEn               *time.Time `json:"vence_en,omitempty"`
}

type RepositorioOrdenesPago interface {
	CrearOrden(ctx context.Context, orden *dominio.OrdenPago) error
	ObtenerOrden(ctx context.Context, id uint) (dominio.OrdenPago, error)
	ListarOrdenesCliente(ctx context.Context, clienteID uint) ([]dominio.OrdenPago, error)
	ActualizarEstadoOrden(ctx context.Context, id uint, actual, nuevo, detalle string) (int64, error)
	VencerOrdenesPago(ctx context.Context, ahora time.Time) ([]dominio.OrdenPago, error)
}

type ColaCobrosPublicador interface {
	PublicarCobro(ctx context.Context, solicitud SolicitudCobro) error
}

type ServicioPagos struct {
	repo     RepositorioOrdenesPago
	cola     ColaCobrosPublicador
	embudo   RepositorioRegistro
	avisador Avisador
}

func NuevoServicioPagos(repo RepositorioOrdenesPago, cola ColaCobrosPublicador, embudo RepositorioRegistro) *ServicioPagos {
	return &ServicioPagos{repo: repo, cola: cola, embudo: embudo}
}

func (s *ServicioPagos) AvisarCon(avisador Avisador) {
	s.avisador = avisador
}

func ordenPagoASalida(o dominio.OrdenPago) OrdenPagoSalida {
	return OrdenPagoSalida{
		ID:                    o.ID,
		ClienteID:             o.ClienteID,
		Plan:                  o.Plan,
		MetodoPago:            o.MetodoPago,
		MontoOriginalCentavos: o.MontoOriginalCentavos,
		DescuentoCentavos:     o.DescuentoCentavos,
		MontoFinalCentavos:    o.MontoFinalCentavos,
		Cupon:                 o.Cupon,
		UltimosCuatro:         o.UltimosCuatro,
		ClaveIdempotencia:     o.ClaveIdempotencia,
		Estado:                o.Estado,
		DetalleEstado:         o.DetalleEstado,
		VenceEn:               o.VenceEn,
	}
}

func (s *ServicioPagos) IniciarPago(ctx context.Context, clienteID uint, entrada OrdenPagoEntrada) (OrdenPagoSalida, error) {
	entrada.Plan = strings.TrimSpace(entrada.Plan)
	entrada.MetodoPago = strings.ToLower(strings.TrimSpace(entrada.MetodoPago))
	if entrada.MetodoPago == "" {
		entrada.MetodoPago = dominio.MetodoPagoTarjeta
	}
	if clienteID == 0 || entrada.Plan == "" || entrada.MontoCentavos <= 0 {
		return OrdenPagoSalida{}, dominio.ErrDatosPagoInvalidos
	}
	descuento, montoFinal, cuponNorm, err := dominio.CalcularMontoConCupon(entrada.MontoCentavos, entrada.Cupon)
	if err != nil {
		return OrdenPagoSalida{}, err
	}
	tarjetaLimpia := strings.ReplaceAll(strings.TrimSpace(entrada.NumeroTarjeta), " ", "")
	ultimosCuatro := ""
	resultadoSimulado := ""
	var venceEn *time.Time
	detalle := "En cola esperando confirmación de pagos"
	switch entrada.MetodoPago {
	case dominio.MetodoPagoTarjeta:
		if !numeroTarjetaValido(tarjetaLimpia) {
			return OrdenPagoSalida{}, dominio.ErrDatosPagoInvalidos
		}
		ultimosCuatro = tarjetaLimpia[len(tarjetaLimpia)-4:]
		resultadoSimulado = resultadoSimuladoRechazado
		if tarjetaLimpia == tarjetaPruebaAprobada {
			resultadoSimulado = resultadoSimuladoAprobado
		}
	case dominio.MetodoPagoDeUna:
		if tarjetaLimpia != "" {
			return OrdenPagoSalida{}, dominio.ErrDatosPagoInvalidos
		}
		vence := time.Now().UTC().Add(dominio.DuracionPagoDeUna)
		venceEn = &vence
		detalle = "Pago DeUna pendiente de confirmación"
	case dominio.MetodoPagoEfectivo:
		if tarjetaLimpia != "" {
			return OrdenPagoSalida{}, dominio.ErrDatosPagoInvalidos
		}
		vence := time.Now().UTC().Add(dominio.DuracionPagoEfectivo)
		venceEn = &vence
		detalle = "Pago en efectivo pendiente de confirmación"
	default:
		return OrdenPagoSalida{}, dominio.ErrMetodoPagoInvalido
	}
	clave := fmt.Sprintf("pago-%d-%d", clienteID, time.Now().UTC().UnixNano())

	orden := dominio.OrdenPago{
		ClienteID:             clienteID,
		Plan:                  entrada.Plan,
		MetodoPago:            entrada.MetodoPago,
		MontoOriginalCentavos: entrada.MontoCentavos,
		DescuentoCentavos:     descuento,
		MontoFinalCentavos:    montoFinal,
		Cupon:                 cuponNorm,
		UltimosCuatro:         ultimosCuatro,
		ClaveIdempotencia:     clave,
		Estado:                dominio.EstadoPagoPendiente,
		DetalleEstado:         detalle,
		VenceEn:               venceEn,
	}
	if err := s.repo.CrearOrden(ctx, &orden); err != nil {
		return OrdenPagoSalida{}, err
	}

	if entrada.MetodoPago == dominio.MetodoPagoTarjeta && s.cola != nil {
		err := s.cola.PublicarCobro(ctx, SolicitudCobro{
			OrdenID:               orden.ID,
			ClienteID:             clienteID,
			MontoOriginalCentavos: orden.MontoOriginalCentavos,
			Cupon:                 orden.Cupon,
			UltimosCuatro:         ultimosCuatro,
			ResultadoSimulado:     resultadoSimulado,
			ClaveIdempotencia:     orden.ClaveIdempotencia,
		})
		if err != nil {
			return OrdenPagoSalida{}, err
		}
	}
	return ordenPagoASalida(orden), nil
}

func numeroTarjetaValido(numero string) bool {
	if len(numero) != 16 {
		return false
	}
	for _, digito := range numero {
		if digito < '0' || digito > '9' {
			return false
		}
	}
	return true
}

func (s *ServicioPagos) ListarCliente(ctx context.Context, clienteID uint) ([]OrdenPagoSalida, error) {
	if err := s.ProcesarVencimientos(ctx, time.Now().UTC()); err != nil {
		return nil, err
	}
	ordenes, err := s.repo.ListarOrdenesCliente(ctx, clienteID)
	if err != nil {
		return nil, err
	}
	salida := make([]OrdenPagoSalida, 0, len(ordenes))
	for _, o := range ordenes {
		salida = append(salida, ordenPagoASalida(o))
	}
	return salida, nil
}

func (s *ServicioPagos) Cancelar(ctx context.Context, clienteID, ordenID uint) (OrdenPagoSalida, error) {
	actual, err := s.repo.ObtenerOrden(ctx, ordenID)
	if err != nil {
		return OrdenPagoSalida{}, err
	}
	if actual.ClienteID != clienteID {
		return OrdenPagoSalida{}, dominio.ErrOrdenPagoNoEncontrada
	}
	if vencio(actual, time.Now().UTC()) {
		if err := s.marcarVencida(ctx, actual); err != nil {
			return OrdenPagoSalida{}, err
		}
		return OrdenPagoSalida{}, dominio.ErrOrdenPagoNoCancelable
	}
	if !dominio.PuedeTransicionarPago(actual.Estado, dominio.EstadoPagoCancelada) {
		return OrdenPagoSalida{}, dominio.ErrOrdenPagoNoCancelable
	}
	filas, err := s.repo.ActualizarEstadoOrden(
		ctx, actual.ID, actual.Estado, dominio.EstadoPagoCancelada, "Pago cancelado por el cliente",
	)
	if err != nil {
		return OrdenPagoSalida{}, err
	}
	if filas == 0 {
		return OrdenPagoSalida{}, dominio.ErrOrdenPagoNoCancelable
	}
	actual.Estado = dominio.EstadoPagoCancelada
	actual.DetalleEstado = "Pago cancelado por el cliente"
	s.avisar(actual)
	return ordenPagoASalida(actual), nil
}

func (s *ServicioPagos) ProcesarVencimientos(ctx context.Context, ahora time.Time) error {
	ordenes, err := s.repo.VencerOrdenesPago(ctx, ahora.UTC())
	if err != nil {
		return err
	}
	for _, orden := range ordenes {
		s.avisar(orden)
	}
	return nil
}

func (s *ServicioPagos) ProcesarResultado(ctx context.Context, res ResultadoCobro) error {
	actual, err := s.repo.ObtenerOrden(ctx, res.OrdenID)
	if err != nil {
		return err
	}
	if vencio(actual, time.Now().UTC()) {
		return s.marcarVencida(ctx, actual)
	}
	nuevoEstado := dominio.EstadoPagoRechazada
	if res.Estado == "aprobado" {
		nuevoEstado = dominio.EstadoPagoPagada
	}
	if !dominio.PuedeTransicionarPago(actual.Estado, nuevoEstado) {
		return nil
	}
	filas, err := s.repo.ActualizarEstadoOrden(ctx, actual.ID, actual.Estado, nuevoEstado, res.Detalle)
	if err != nil || filas == 0 {
		return err
	}
	actual.Estado = nuevoEstado
	actual.DetalleEstado = res.Detalle
	if nuevoEstado == dominio.EstadoPagoPagada && s.embudo != nil {
		_ = s.embudo.MarcarEmbudoCompletado(ctx, actual.ClienteID, time.Now().UTC())
	}
	s.avisar(actual)
	return nil
}

func vencio(orden dominio.OrdenPago, ahora time.Time) bool {
	return orden.Estado == dominio.EstadoPagoPendiente &&
		orden.VenceEn != nil && !ahora.Before(*orden.VenceEn)
}

func (s *ServicioPagos) marcarVencida(ctx context.Context, orden dominio.OrdenPago) error {
	if !dominio.PuedeTransicionarPago(orden.Estado, dominio.EstadoPagoVencida) {
		return nil
	}
	detalle := "El plazo para completar el pago venció"
	filas, err := s.repo.ActualizarEstadoOrden(ctx, orden.ID, orden.Estado, dominio.EstadoPagoVencida, detalle)
	if err != nil || filas == 0 {
		return err
	}
	orden.Estado = dominio.EstadoPagoVencida
	orden.DetalleEstado = detalle
	s.avisar(orden)
	return nil
}

func (s *ServicioPagos) avisar(orden dominio.OrdenPago) {
	if s.avisador != nil {
		s.avisador.Enviar(orden.ClienteID, Aviso{
			Tipo:   "pago_actualizado",
			ID:     orden.ID,
			Estado: orden.Estado,
		})
	}
}
