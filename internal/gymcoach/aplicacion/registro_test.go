package aplicacion

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type repositorioRegistroPrueba struct {
	cliente    *dominio.Cliente
	entrenador *dominio.Entrenador
	usuario    *sesion.Usuario
	evento     dominio.EventoEmbudo
}

func (*repositorioRegistroPrueba) RegistrarLlegada(_ context.Context, visitanteID, origen, cupon string, ahora time.Time) (dominio.EventoEmbudo, error) {
	return dominio.EventoEmbudo{
		VisitanteID:  visitanteID,
		Origen:       origen,
		Cupon:        cupon,
		FechaLlegada: ahora,
	}, nil
}

func (r *repositorioRegistroPrueba) RegistrarClienteYUsuario(_ context.Context, cliente *dominio.Cliente, usuario *sesion.Usuario, evento dominio.EventoEmbudo) error {
	cliente.ID = 7
	r.cliente, r.usuario, r.evento = cliente, usuario, evento
	return nil
}

func (r *repositorioRegistroPrueba) RegistrarEntrenadorYUsuario(_ context.Context, entrenador *dominio.Entrenador, usuario *sesion.Usuario, evento dominio.EventoEmbudo) error {
	entrenador.ID = 13
	entrenadorID := entrenador.ID
	usuario.EntrenadorID = &entrenadorID
	r.entrenador, r.usuario, r.evento = entrenador, usuario, evento
	return nil
}

func (*repositorioRegistroPrueba) MarcarEmbudoCompletado(context.Context, uint, time.Time) error {
	return nil
}

func TestServicioRegistroCreaPerfilDeEntrenador(t *testing.T) {
	repo := &repositorioRegistroPrueba{}
	servicio := NuevoServicioRegistro(repo)

	resultado, err := servicio.Registrar(context.Background(), RegistroEntrada{
		Nombre: "Alex Coach", Correo: "coach@example.test", Usuario: "alex",
		Clave: "clave-segura", Rol: " ENTRENADOR ", AceptaContacto: true,
	})
	if err != nil {
		t.Fatalf("error inesperado al registrar entrenador: %v", err)
	}
	if resultado.Usuario.Rol != sesion.RolEntrenador || resultado.Usuario.EntrenadorID == nil {
		t.Fatalf("usuario de entrenador no vinculado: %+v", resultado.Usuario)
	}
	if resultado.Cliente != nil || resultado.Entrenador == nil ||
		resultado.Entrenador.ID != 13 || resultado.Entrenador.Nombre != "Alex Coach" {
		t.Fatalf("perfil devuelto incorrectamente: %+v", resultado)
	}
	if repo.evento.CorreoContacto != "coach@example.test" {
		t.Fatalf("correo de contacto incorrecto: %q", repo.evento.CorreoContacto)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(resultado.Usuario.ClaveHash), []byte("clave-segura")); err != nil {
		t.Fatal("la contraseña no se guardó como hash bcrypt")
	}
}

func TestServicioRegistroConservaElRegistroDeClientePorDefecto(t *testing.T) {
	repo := &repositorioRegistroPrueba{}
	resultado, err := NuevoServicioRegistro(repo).Registrar(context.Background(), RegistroEntrada{
		Nombre: "Dana", Correo: "dana@example.test", Usuario: "dana", Clave: "clave-segura",
	})
	if err != nil {
		t.Fatalf("error inesperado al registrar cliente: %v", err)
	}
	if resultado.Usuario.Rol != sesion.RolCliente || resultado.Cliente == nil || resultado.Entrenador != nil {
		t.Fatalf("registro de cliente inesperado: %+v", resultado)
	}
	if resultado.Cliente.Objetivo != "Mejorar condición física" {
		t.Fatalf("objetivo predeterminado inesperado: %q", resultado.Cliente.Objetivo)
	}
}

func TestServicioRegistroRechazaRolDesconocido(t *testing.T) {
	repo := &repositorioRegistroPrueba{}
	_, err := NuevoServicioRegistro(repo).Registrar(context.Background(), RegistroEntrada{
		Nombre: "Dana", Correo: "dana@example.test", Usuario: "dana", Clave: "clave-segura", Rol: "admin",
	})
	if !errors.Is(err, ErrRolRegistroInvalido) {
		t.Fatalf("esperado ErrRolRegistroInvalido, obtenido %v", err)
	}
	if repo.usuario != nil {
		t.Fatal("un rol inválido no debe persistir un usuario")
	}
}
