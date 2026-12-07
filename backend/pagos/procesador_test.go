package main

import (
	"context"
	"sync"
	"testing"
)

type repositorioPagosMemoria struct {
	mu          sync.Mutex
	registros   map[string]TransaccionPago
	cobrosTotal int
}

func nuevoRepositorioPagosMemoria() *repositorioPagosMemoria {
	return &repositorioPagosMemoria{
		registros: make(map[string]TransaccionPago),
	}
}

func (r *repositorioPagosMemoria) BuscarPorIdempotencia(_ context.Context, clave string) (TransaccionPago, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, ok := r.registros[clave]
	return tx, ok, nil
}

func (r *repositorioPagosMemoria) RegistrarTransaccion(_ context.Context, tx *TransaccionPago) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, existe := r.registros[tx.ClaveIdempotencia]; existe {
		return false, nil
	}
	r.cobrosTotal++
	tx.ID = uint(r.cobrosTotal)
	r.registros[tx.ClaveIdempotencia] = *tx
	return true, nil
}

func TestIdempotenciaCobroUnico(t *testing.T) {
	repo := nuevoRepositorioPagosMemoria()
	procesador := NuevoProcesadorPagos(repo)

	solicitud := SolicitudCobro{
		OrdenID:               42,
		ClienteID:             7,
		MontoOriginalCentavos: 3000,
		Cupon:                 "GYM20",
		UltimosCuatro:         "4242",
		ResultadoSimulado:     "aprobado",
		ClaveIdempotencia:     "orden-42-unico",
	}

	res1, cobrado1, err := procesador.ProcesarCobro(context.Background(), solicitud)
	if err != nil {
		t.Fatalf("primer cobro falló: %v", err)
	}
	if !cobrado1 {
		t.Fatal("el primer intento debía ejecutar el cobro")
	}
	if res1.Estado != EstadoAprobado || res1.MontoFinalCentavos != 2400 || res1.DescuentoCentavos != 600 {
		t.Fatalf("resultado inesperado en primer cobro: %+v", res1)
	}

	// Reenvío duplicado del mismo mensaje desde la cola.
	res2, cobrado2, err := procesador.ProcesarCobro(context.Background(), solicitud)
	if err != nil {
		t.Fatalf("segundo cobro falló: %v", err)
	}
	if cobrado2 {
		t.Fatal("el mensaje duplicado no debía cobrar por segunda vez")
	}
	if repo.cobrosTotal != 1 {
		t.Fatalf("se esperaba exactamente 1 cobro registrado y hubo %d", repo.cobrosTotal)
	}
	if res2.MontoFinalCentavos != res1.MontoFinalCentavos || res2.Estado != res1.Estado {
		t.Fatalf("el reenvío devolvió un resultado distinto: %+v vs %+v", res2, res1)
	}
}

func TestPasarelaSimuladaRechazaTarjetaDePrueba(t *testing.T) {
	repo := nuevoRepositorioPagosMemoria()
	procesador := NuevoProcesadorPagos(repo)

	res, cobrado, err := procesador.ProcesarCobro(context.Background(), SolicitudCobro{
		OrdenID:               99,
		ClienteID:             7,
		MontoOriginalCentavos: 2000,
		UltimosCuatro:         "0002",
		ResultadoSimulado:     "rechazado",
		ClaveIdempotencia:     "orden-99-rechazo",
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !cobrado || res.Estado != EstadoRechazado {
		t.Fatalf("se esperaba estado rechazado, obtenido %+v (cobrado=%v)", res, cobrado)
	}
}

func TestSolicitudLegadaDeColaSeProcesaSinPersistirElNumero(t *testing.T) {
	repo := nuevoRepositorioPagosMemoria()
	procesador := NuevoProcesadorPagos(repo)
	solicitud := SolicitudCobro{
		OrdenID:               103,
		ClienteID:             7,
		MontoOriginalCentavos: 2000,
		NumeroTarjetaLegada:   "4242424242424242",
		ClaveIdempotencia:     "orden-103-legada",
	}

	resultado, cobrado, err := procesador.ProcesarCobro(context.Background(), solicitud)
	if err != nil {
		t.Fatal(err)
	}
	if !cobrado || resultado.Estado != EstadoAprobado {
		t.Fatalf("el mensaje legado debía conservar su resultado: %+v", resultado)
	}
	transaccion := repo.registros[solicitud.ClaveIdempotencia]
	if transaccion.UltimosCuatro != "4242" {
		t.Fatalf("se debían conservar solo los últimos cuatro dígitos: %+v", transaccion)
	}
}
