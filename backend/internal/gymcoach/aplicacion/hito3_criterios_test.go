package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repoPagosCriterios struct {
	ordenes   map[uint]dominio.OrdenPago
	siguiente uint
}

func nuevoRepoPagosCriterios() *repoPagosCriterios {
	return &repoPagosCriterios{ordenes: make(map[uint]dominio.OrdenPago), siguiente: 1}
}

func (r *repoPagosCriterios) CrearOrden(_ context.Context, orden *dominio.OrdenPago) error {
	orden.ID = r.siguiente
	r.siguiente++
	r.ordenes[orden.ID] = *orden
	return nil
}

func (r *repoPagosCriterios) ObtenerOrden(_ context.Context, id uint) (dominio.OrdenPago, error) {
	orden, ok := r.ordenes[id]
	if !ok {
		return dominio.OrdenPago{}, dominio.ErrOrdenPagoNoEncontrada
	}
	return orden, nil
}

func (r *repoPagosCriterios) ListarOrdenesCliente(_ context.Context, clienteID uint) ([]dominio.OrdenPago, error) {
	var resultado []dominio.OrdenPago
	for _, orden := range r.ordenes {
		if orden.ClienteID == clienteID {
			resultado = append(resultado, orden)
		}
	}
	return resultado, nil
}

func (r *repoPagosCriterios) ActualizarEstadoOrden(_ context.Context, id uint, actual, nuevo, detalle string) (int64, error) {
	orden, ok := r.ordenes[id]
	if !ok || orden.Estado != actual {
		return 0, nil
	}
	orden.Estado = nuevo
	orden.DetalleEstado = detalle
	r.ordenes[id] = orden
	return 1, nil
}

func (r *repoPagosCriterios) VencerOrdenesPago(_ context.Context, ahora time.Time) ([]dominio.OrdenPago, error) {
	var resultado []dominio.OrdenPago
	for id, orden := range r.ordenes {
		if orden.Estado == dominio.EstadoPagoPendiente &&
			orden.VenceEn != nil && !ahora.Before(*orden.VenceEn) {
			orden.Estado = dominio.EstadoPagoVencida
			orden.DetalleEstado = "El plazo para completar el pago venció"
			r.ordenes[id] = orden
			resultado = append(resultado, orden)
		}
	}
	return resultado, nil
}

type colaPagosCriterios struct {
	solicitudes []SolicitudCobro
}

func (c *colaPagosCriterios) PublicarCobro(_ context.Context, solicitud SolicitudCobro) error {
	c.solicitudes = append(c.solicitudes, solicitud)
	return nil
}

func nuevoServicioPagosCriterios() (*ServicioPagos, *repoPagosCriterios, *colaPagosCriterios) {
	repo := nuevoRepoPagosCriterios()
	cola := &colaPagosCriterios{}
	return NuevoServicioPagos(repo, cola, nil), repo, cola
}

func TestCriterio8EfectivoTieneVencimientoDeDosHoras(t *testing.T) {
	servicio, repo, cola := nuevoServicioPagosCriterios()
	antes := time.Now().UTC()
	orden, err := servicio.IniciarPago(context.Background(), 7, OrdenPagoEntrada{
		MetodoPago: dominio.MetodoPagoEfectivo, Plan: "mensual", MontoCentavos: 2500,
	})
	despues := time.Now().UTC()
	if err != nil {
		t.Fatal(err)
	}
	if orden.Estado != dominio.EstadoPagoPendiente || orden.MetodoPago != dominio.MetodoPagoEfectivo {
		t.Fatalf("orden de efectivo inesperada: %+v", orden)
	}
	if orden.VenceEn == nil || orden.VenceEn.Before(antes.Add(dominio.DuracionPagoEfectivo)) ||
		orden.VenceEn.After(despues.Add(dominio.DuracionPagoEfectivo)) {
		t.Fatalf("vencimiento de efectivo incorrecto: %v", orden.VenceEn)
	}
	if len(cola.solicitudes) != 0 {
		t.Fatalf("efectivo no debe publicar una solicitud de tarjeta: %+v", cola.solicitudes)
	}

	if err := servicio.ProcesarVencimientos(context.Background(), orden.VenceEn.Add(time.Nanosecond)); err != nil {
		t.Fatal(err)
	}
	guardada, err := repo.ObtenerOrden(context.Background(), orden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if guardada.Estado != dominio.EstadoPagoVencida {
		t.Fatalf("una orden de efectivo vencida debe quedar vencida, quedó %q", guardada.Estado)
	}
}

func TestCriterio8DeUnaTieneVencimientoDeVeinticuatroHoras(t *testing.T) {
	servicio, _, cola := nuevoServicioPagosCriterios()
	antes := time.Now().UTC()
	orden, err := servicio.IniciarPago(context.Background(), 7, OrdenPagoEntrada{
		MetodoPago: dominio.MetodoPagoDeUna, Plan: "mensual", MontoCentavos: 2500,
	})
	despues := time.Now().UTC()
	if err != nil {
		t.Fatal(err)
	}
	if orden.VenceEn == nil || orden.VenceEn.Before(antes.Add(dominio.DuracionPagoDeUna)) ||
		orden.VenceEn.After(despues.Add(dominio.DuracionPagoDeUna)) {
		t.Fatalf("vencimiento de DeUna incorrecto: %v", orden.VenceEn)
	}
	if len(cola.solicitudes) != 0 {
		t.Fatalf("DeUna no debe publicar una solicitud de tarjeta: %+v", cola.solicitudes)
	}
}

func TestCriterio9CancelarPagoPendienteImpideResultadoTardio(t *testing.T) {
	servicio, repo, cola := nuevoServicioPagosCriterios()
	orden, err := servicio.IniciarPago(context.Background(), 7, OrdenPagoEntrada{
		MetodoPago: dominio.MetodoPagoTarjeta, Plan: "mensual", MontoCentavos: 2500,
		NumeroTarjeta: "4242424242424242",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cola.solicitudes) != 1 {
		t.Fatalf("se esperaba publicar la solicitud de tarjeta; hubo %d", len(cola.solicitudes))
	}
	cancelada, err := servicio.Cancelar(context.Background(), 7, orden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelada.Estado != dominio.EstadoPagoCancelada {
		t.Fatalf("se esperaba estado cancelada, llegó %q", cancelada.Estado)
	}
	if err := servicio.ProcesarResultado(context.Background(), ResultadoCobro{
		OrdenID: orden.ID, ClienteID: 7, Estado: "aprobado", Detalle: "confirmación tardía",
	}); err != nil {
		t.Fatal(err)
	}
	guardada, err := repo.ObtenerOrden(context.Background(), orden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if guardada.Estado != dominio.EstadoPagoCancelada {
		t.Fatalf("el resultado tardío no debe reactivar la orden: %q", guardada.Estado)
	}
}

func TestSolicitudCobroNoIncluyeNumeroCompletoDeTarjeta(t *testing.T) {
	servicio, _, cola := nuevoServicioPagosCriterios()
	_, err := servicio.IniciarPago(context.Background(), 7, OrdenPagoEntrada{
		MetodoPago:    dominio.MetodoPagoTarjeta,
		Plan:          "mensual",
		MontoCentavos: 2500,
		NumeroTarjeta: "4242424242424242",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cola.solicitudes) != 1 {
		t.Fatalf("se esperaba una solicitud de cobro, hubo %d", len(cola.solicitudes))
	}

	solicitud := cola.solicitudes[0]
	if solicitud.UltimosCuatro != "4242" || solicitud.ResultadoSimulado != "aprobado" {
		t.Fatalf("metadatos simulados inesperados: %+v", solicitud)
	}
	cuerpo, err := json.Marshal(solicitud)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cuerpo), "4242424242424242") || strings.Contains(string(cuerpo), "numero_tarjeta") {
		t.Fatalf("el mensaje Redis no debe contener el número completo de tarjeta: %s", cuerpo)
	}
}

func TestCriterio9NoPermiteCancelarOrdenDeOtroCliente(t *testing.T) {
	servicio, _, _ := nuevoServicioPagosCriterios()
	orden, err := servicio.IniciarPago(context.Background(), 7, OrdenPagoEntrada{
		MetodoPago: dominio.MetodoPagoEfectivo, Plan: "mensual", MontoCentavos: 2500,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Cancelar(context.Background(), 8, orden.ID); !errors.Is(err, dominio.ErrOrdenPagoNoEncontrada) {
		t.Fatalf("se esperaba ocultar la orden de otro cliente, llegó %v", err)
	}
}
