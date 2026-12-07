package aplicacion

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioRegistroStub struct {
	evento     dominio.EventoEmbudo
	fueLlamado bool
}

func (r *repositorioRegistroStub) RegistrarLlegada(_ context.Context, visitanteID, origen, cupon string, ahora time.Time) (dominio.EventoEmbudo, error) {
	return dominio.EventoEmbudo{
		VisitanteID:  visitanteID,
		Origen:       origen,
		Cupon:        cupon,
		FechaLlegada: ahora,
	}, nil
}

func (r *repositorioRegistroStub) RegistrarClienteYUsuario(_ context.Context, cliente *dominio.Cliente, _ *sesion.Usuario, evento dominio.EventoEmbudo) error {
	r.evento = evento
	r.fueLlamado = true
	cliente.ID = 1
	return nil
}

func (r *repositorioRegistroStub) MarcarEmbudoCompletado(context.Context, uint, time.Time) error {
	return nil
}

func TestServicioRegistroPreservaCuponDeBienvenida(t *testing.T) {
	repositorio := &repositorioRegistroStub{}
	servicio := NuevoServicioRegistro(repositorio)

	resultado, err := servicio.Registrar(context.Background(), RegistroEntrada{
		Nombre: "Cliente de prueba", Correo: "cliente@example.com",
		Usuario: "cliente", Clave: "clave-segura", Origen: "directo",
		VisitanteID: "visitante-1", Cupon: " gym20 ",
	})
	if err != nil {
		t.Fatalf("Registrar() error = %v", err)
	}
	if resultado.Cupon != dominio.CuponBienvenida || repositorio.evento.Cupon != dominio.CuponBienvenida {
		t.Fatalf("el cupón no se conservó: resultado=%q evento=%q", resultado.Cupon, repositorio.evento.Cupon)
	}
	if repositorio.evento.VisitanteID != "visitante-1" || !repositorio.fueLlamado {
		t.Fatalf("el registro no conservó la atribución: %+v", repositorio.evento)
	}
}

func TestServicioRegistroRechazaCuponDesconocido(t *testing.T) {
	repositorio := &repositorioRegistroStub{}
	servicio := NuevoServicioRegistro(repositorio)

	_, err := servicio.Registrar(context.Background(), RegistroEntrada{
		Nombre: "Cliente de prueba", Correo: "cliente@example.com",
		Usuario: "cliente", Clave: "clave-segura", Cupon: "NO-EXISTE",
	})
	if !errors.Is(err, dominio.ErrCuponInvalido) {
		t.Fatalf("Registrar() error = %v, se esperaba ErrCuponInvalido", err)
	}
	if repositorio.fueLlamado {
		t.Fatal("se persistió el registro con un cupón inválido")
	}
}
