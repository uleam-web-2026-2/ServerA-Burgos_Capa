package aplicacion

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioBienestarPrueba struct {
	perfil   dominio.PerfilBienestar
	medicion dominio.MedicionCorporal
	sesion   dominio.SesionEntrenamiento
}

func (r *repositorioBienestarPrueba) ObtenerPerfil(_ context.Context, _ uint) (dominio.PerfilBienestar, error) {
	return r.perfil, nil
}

func (r *repositorioBienestarPrueba) GuardarPerfil(_ context.Context, perfil dominio.PerfilBienestar) (dominio.PerfilBienestar, error) {
	r.perfil = perfil
	return perfil, nil
}

func (*repositorioBienestarPrueba) ListarEntrenadores(context.Context) ([]dominio.Entrenador, error) {
	return []dominio.Entrenador{{BaseModel: dominio.BaseModel{ID: 8}, Nombre: "Entrenadora"}}, nil
}

func (*repositorioBienestarPrueba) ListarMediciones(context.Context, uint) ([]dominio.MedicionCorporal, error) {
	return nil, nil
}

func (r *repositorioBienestarPrueba) RegistrarMedicion(_ context.Context, medicion dominio.MedicionCorporal) (dominio.MedicionCorporal, error) {
	r.medicion = medicion
	return medicion, nil
}

func (*repositorioBienestarPrueba) ListarAlimentacion(context.Context, uint) ([]dominio.RegistroAlimentacion, error) {
	return nil, nil
}

func (*repositorioBienestarPrueba) RegistrarAlimentacion(_ context.Context, registro dominio.RegistroAlimentacion) (dominio.RegistroAlimentacion, error) {
	return registro, nil
}

func (*repositorioBienestarPrueba) ListarSesiones(context.Context, uint) ([]dominio.SesionEntrenamiento, error) {
	return nil, nil
}

func (r *repositorioBienestarPrueba) RegistrarSesion(_ context.Context, _ uint, sesion dominio.SesionEntrenamiento) (dominio.SesionEntrenamiento, error) {
	r.sesion = sesion
	return sesion, nil
}

func (*repositorioBienestarPrueba) BienestarCompartido(context.Context, uint, uint) (DatosBienestarCompartidos, error) {
	return DatosBienestarCompartidos{}, nil
}

func TestGuardarPerfilRegistraYRetiraConsentimiento(t *testing.T) {
	repo := &repositorioBienestarPrueba{}
	servicio := NuevoServicioBienestar(repo)
	ahora := time.Date(2026, 12, 7, 17, 0, 0, 0, time.UTC)
	servicio.ahora = func() time.Time { return ahora }
	actor := dominio.Actor{UsuarioID: 1, Rol: dominio.RolCliente, ClienteID: 23}

	perfil, err := servicio.GuardarPerfilPropio(context.Background(), actor, PerfilBienestarEntrada{
		EstaturaCm: 170, Objetivo: "  Mejorar fuerza  ",
		ModalidadEntrenamiento: dominio.ModalidadGuiada, EntrenadorID: 8, CompartirEntrenador: true,
	})
	if err != nil {
		t.Fatalf("no se pudo guardar el perfil: %v", err)
	}
	if perfil.ClienteID != actor.ClienteID || perfil.Objetivo != "Mejorar fuerza" ||
		perfil.ConsentimientoCompartirEn == nil || !perfil.ConsentimientoCompartirEn.Equal(ahora) {
		t.Fatalf("perfil o consentimiento incorrecto: %+v", perfil)
	}

	perfil, err = servicio.GuardarPerfilPropio(context.Background(), actor, PerfilBienestarEntrada{
		EstaturaCm: 170, Objetivo: "Mejorar fuerza",
		ModalidadEntrenamiento: dominio.ModalidadGuiada, EntrenadorID: 8, CompartirEntrenador: false,
	})
	if err != nil {
		t.Fatalf("no se pudo retirar el consentimiento: %v", err)
	}
	if perfil.CompartirEntrenador || perfil.ConsentimientoCompartirEn != nil {
		t.Fatalf("el permiso retirado debe quedar sin fecha de consentimiento: %+v", perfil)
	}
}

func TestGuardarPerfilRequiereEntrenadorSoloEnModoGuiado(t *testing.T) {
	servicio := NuevoServicioBienestar(&repositorioBienestarPrueba{})
	actor := dominio.Actor{UsuarioID: 1, Rol: dominio.RolCliente, ClienteID: 23}

	_, err := servicio.GuardarPerfilPropio(context.Background(), actor, PerfilBienestarEntrada{
		EstaturaCm: 170, Objetivo: "Mejorar fuerza", ModalidadEntrenamiento: dominio.ModalidadGuiada,
	})
	if !errors.Is(err, ErrDatosBienestarInvalidos) {
		t.Fatalf("el modo guiado debe requerir un entrenador: %v", err)
	}

	_, err = servicio.GuardarPerfilPropio(context.Background(), actor, PerfilBienestarEntrada{
		EstaturaCm: 170, Objetivo: "Mejorar fuerza", ModalidadEntrenamiento: dominio.ModalidadAutonoma,
		CompartirEntrenador: true,
	})
	if !errors.Is(err, ErrDatosBienestarInvalidos) {
		t.Fatalf("el modo autónomo no debe compartir datos con un entrenador: %v", err)
	}

	_, err = servicio.GuardarPerfilPropio(context.Background(), actor, PerfilBienestarEntrada{
		EstaturaCm: 170, Objetivo: "Mejorar fuerza", ModalidadEntrenamiento: dominio.ModalidadAutonoma,
	})
	if err != nil {
		t.Fatalf("el modo autónomo debe permitir guardar el perfil: %v", err)
	}
}

func TestEntrenadoresDisponiblesDevuelveSoloNombreEIdentificador(t *testing.T) {
	servicio := NuevoServicioBienestar(&repositorioBienestarPrueba{})
	actor := dominio.Actor{UsuarioID: 1, Rol: dominio.RolCliente, ClienteID: 23}

	entrenadores, err := servicio.EntrenadoresDisponibles(context.Background(), actor)
	if err != nil {
		t.Fatalf("no se pudo listar entrenadores: %v", err)
	}
	if len(entrenadores) != 1 || entrenadores[0].ID != 8 || entrenadores[0].Nombre != "Entrenadora" {
		t.Fatalf("respuesta de entrenadores inesperada: %+v", entrenadores)
	}
}

func TestRegistrarMedicionValidaDatosYVinculaClienteAutenticado(t *testing.T) {
	repo := &repositorioBienestarPrueba{}
	servicio := NuevoServicioBienestar(repo)
	actor := dominio.Actor{UsuarioID: 2, Rol: dominio.RolCliente, ClienteID: 47}
	grasa := 18.5

	medicion, err := servicio.RegistrarMedicionPropia(context.Background(), actor, dominio.MedicionCorporal{
		PesoKg: 72.4, GrasaCorporal: &grasa,
	})
	if err != nil {
		t.Fatalf("no se pudo guardar la medición: %v", err)
	}
	if medicion.ClienteID != actor.ClienteID || repo.medicion.ClienteID != actor.ClienteID {
		t.Fatalf("la medición no quedó asociada al cliente autenticado: %+v", medicion)
	}

	_, err = servicio.RegistrarMedicionPropia(context.Background(), actor, dominio.MedicionCorporal{PesoKg: math.NaN()})
	if !errors.Is(err, ErrDatosBienestarInvalidos) {
		t.Fatalf("se esperaba rechazar el peso no finito; error: %v", err)
	}
	cinturaCero := 0.0
	_, err = servicio.RegistrarMedicionPropia(context.Background(), actor, dominio.MedicionCorporal{
		PesoKg: 72, CinturaCm: &cinturaCero,
	})
	if !errors.Is(err, ErrDatosBienestarInvalidos) {
		t.Fatalf("se esperaba rechazar una medida de cintura igual a cero; error: %v", err)
	}
}

func TestClienteNoPuedeLeerBienestarDeOtroUsuario(t *testing.T) {
	servicio := NuevoServicioBienestar(&repositorioBienestarPrueba{})
	actor := dominio.Actor{UsuarioID: 5, Rol: dominio.RolCliente, ClienteID: 9}

	_, err := servicio.CompartidoConEntrenador(context.Background(), actor, 10)
	if !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba denegar acceso de cliente a datos compartidos: %v", err)
	}
}
