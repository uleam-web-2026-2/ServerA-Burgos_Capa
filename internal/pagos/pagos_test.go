package pagos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

type repositorioPrueba struct {
	pagos    map[string]Pago
	mensajes []MensajeCola
}

func nuevoRepositorioPrueba() *repositorioPrueba {
	return &repositorioPrueba{pagos: make(map[string]Pago)}
}

func (r *repositorioPrueba) Solicitar(_ context.Context, pago Pago) (Pago, bool, error) {
	if existente, ok := r.pagos[pago.ClaveIdempotente]; ok {
		if existente.UsuarioID != pago.UsuarioID || existente.MontoCents != pago.MontoCents ||
			existente.Moneda != pago.Moneda || existente.Descripcion != pago.Descripcion {
			return Pago{}, false, ErrClaveConflictiva
		}
		return existente, false, nil
	}
	pago.Estado = EstadoPendiente
	r.pagos[pago.ClaveIdempotente] = pago
	r.mensajes = append(r.mensajes, MensajeCola{ID: uint(len(r.mensajes) + 1), Tipo: MensajeCobroPedido, ClavePago: pago.ClaveIdempotente, ProcesadoAt: nil})
	return pago, true, nil
}

func (r *repositorioPrueba) Listar(_ context.Context, usuarioID uint) ([]Pago, error) {
	resultado := make([]Pago, 0)
	for _, pago := range r.pagos {
		if pago.UsuarioID == usuarioID {
			resultado = append(resultado, pago)
		}
	}
	return resultado, nil
}

func (r *repositorioPrueba) Obtener(_ context.Context, usuarioID uint, clave string) (Pago, error) {
	pago, ok := r.pagos[clave]
	if !ok || pago.UsuarioID != usuarioID {
		return Pago{}, errors.New("no encontrado")
	}
	return pago, nil
}

func (r *repositorioPrueba) TomarPendiente(_ context.Context) (MensajeCola, bool, error) {
	for i := range r.mensajes {
		mensaje := &r.mensajes[i]
		if mensaje.Tipo == MensajeCobroPedido && mensaje.ProcesadoAt == nil {
			mensaje.Intentos++
			pago, ok := r.pagos[mensaje.ClavePago]
			if ok {
				payload, _ := jsonMarshal(pago)
				mensaje.Payload = payload
			}
			return *mensaje, true, nil
		}
	}
	return MensajeCola{}, false, nil
}

func jsonMarshal(pago Pago) (string, error) {
	datos, err := json.Marshal(pago)
	return string(datos), err
}

func fmtUint(v uint) string {
	return fmt.Sprintf("%d", v)
}

func fmtInt(v int64) string {
	return fmt.Sprintf("%d", v)
}

func (r *repositorioPrueba) MarcarProcesado(_ context.Context, mensajeID uint, pago Pago) error {
	pago.Estado = EstadoPagado
	r.pagos[pago.ClaveIdempotente] = pago
	for i := range r.mensajes {
		if r.mensajes[i].ID == mensajeID {
			ahora := timeNow()
			r.mensajes[i].ProcesadoAt = &ahora
		}
	}
	r.mensajes = append(r.mensajes, MensajeCola{Tipo: MensajeCobroResuelto, ClavePago: pago.ClaveIdempotente})
	return nil
}

func (r *repositorioPrueba) MarcarFallido(_ context.Context, mensajeID uint, pago Pago, motivo string) error {
	pago.Estado = EstadoFallido
	pago.Error = motivo
	r.pagos[pago.ClaveIdempotente] = pago
	for i := range r.mensajes {
		if r.mensajes[i].ID == mensajeID {
			r.mensajes[i].Error = motivo
		}
	}
	return nil
}

func timeNow() time.Time {
	return time.Now()
}

var _ Repositorio = (*repositorioPrueba)(nil)

func TestServicioMismoPagoDosVecesNoDuplicaCobro(t *testing.T) {
	repo := nuevoRepositorioPrueba()
	servicio := NuevoServicio(repo)
	cobros := 0
	consumidor := NuevoConsumidor(repo, ProveedorSimulado{Funcionar: func(Pago) error {
		cobros++
		return nil
	}})

	solicitud := Solicitud{
		ClaveIdempotente: "pago-unico",
		MontoCents:       2500,
		Moneda:           "USD",
		Descripcion:      "Plan mensual",
	}
	primero, creado, err := servicio.Solicitar(context.Background(), 42, solicitud)
	if err != nil || !creado {
		t.Fatalf("la primera solicitud debe crear el pago: pago=%+v creado=%v err=%v", primero, creado, err)
	}
	segundo, creado, err := servicio.Solicitar(context.Background(), 42, solicitud)
	if err != nil || creado {
		t.Fatalf("la segunda solicitud debe reutilizar el pago: pago=%+v creado=%v err=%v", segundo, creado, err)
	}

	procesado, err := consumidor.ProcesarUno(context.Background())
	if err != nil || !procesado {
		t.Fatalf("el consumidor debe procesar el pago: procesado=%v err=%v", procesado, err)
	}
	procesado, err = consumidor.ProcesarUno(context.Background())
	if err != nil || procesado {
		t.Fatalf("el cobro resuelto no debe procesarse otra vez: procesado=%v err=%v", procesado, err)
	}
	if cobros != 1 {
		t.Fatalf("el mismo pago se cobró %d veces; se esperaba 1", cobros)
	}
}

func TestSolicitudRechazaDatosInvalidos(t *testing.T) {
	repo := nuevoRepositorioPrueba()
	servicio := NuevoServicio(repo)
	if _, _, err := servicio.Solicitar(context.Background(), 42, Solicitud{
		ClaveIdempotente: "sin-monto",
		Moneda:           "USD",
		Descripcion:      "Plan",
	}); !errors.Is(err, ErrMontoInvalido) {
		t.Fatalf("se esperaba ErrMontoInvalido; llegó %v", err)
	}
	if _, _, err := servicio.Solicitar(context.Background(), 42, Solicitud{
		ClaveIdempotente: "monto-valido",
		MontoCents:       100,
		Moneda:           "EUR",
		Descripcion:      "Plan",
	}); !errors.Is(err, ErrMonedaInvalida) {
		t.Fatalf("se esperaba ErrMonedaInvalida; llegó %v", err)
	}
}
