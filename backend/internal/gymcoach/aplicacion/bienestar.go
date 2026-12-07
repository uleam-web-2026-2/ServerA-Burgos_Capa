package aplicacion

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

var ErrDatosBienestarInvalidos = errors.New("datos de bienestar inválidos")

type DatosBienestarCompartidos struct {
	Perfil     dominio.PerfilBienestar    `json:"perfil"`
	Mediciones []dominio.MedicionCorporal `json:"mediciones"`
}

type RepositorioBienestar interface {
	ObtenerPerfil(context.Context, uint) (dominio.PerfilBienestar, error)
	GuardarPerfil(context.Context, dominio.PerfilBienestar) (dominio.PerfilBienestar, error)
	ListarEntrenadores(context.Context) ([]dominio.Entrenador, error)
	ListarMediciones(context.Context, uint) ([]dominio.MedicionCorporal, error)
	RegistrarMedicion(context.Context, dominio.MedicionCorporal) (dominio.MedicionCorporal, error)
	ListarAlimentacion(context.Context, uint) ([]dominio.RegistroAlimentacion, error)
	RegistrarAlimentacion(context.Context, dominio.RegistroAlimentacion) (dominio.RegistroAlimentacion, error)
	ListarSesiones(context.Context, uint) ([]dominio.SesionEntrenamiento, error)
	RegistrarSesion(context.Context, uint, dominio.SesionEntrenamiento) (dominio.SesionEntrenamiento, error)
	BienestarCompartido(context.Context, uint, uint) (DatosBienestarCompartidos, error)
}

type ServicioBienestar struct {
	repositorio RepositorioBienestar
	ahora       func() time.Time
}

func NuevoServicioBienestar(repositorio RepositorioBienestar) *ServicioBienestar {
	return &ServicioBienestar{repositorio: repositorio, ahora: func() time.Time { return time.Now().UTC() }}
}

func (s *ServicioBienestar) PerfilPropio(ctx context.Context, actor dominio.Actor) (dominio.PerfilBienestar, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.PerfilBienestar{}, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ObtenerPerfil(ctx, actor.ClienteID)
}

func (s *ServicioBienestar) EntrenadoresDisponibles(ctx context.Context, actor dominio.Actor) ([]EntrenadorDisponible, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	entrenadores, err := s.repositorio.ListarEntrenadores(ctx)
	if err != nil {
		return nil, err
	}
	salida := make([]EntrenadorDisponible, 0, len(entrenadores))
	for _, entrenador := range entrenadores {
		salida = append(salida, EntrenadorDisponible{ID: entrenador.ID, Nombre: entrenador.Nombre})
	}
	return salida, nil
}

func (s *ServicioBienestar) GuardarPerfilPropio(ctx context.Context, actor dominio.Actor, entrada PerfilBienestarEntrada) (dominio.PerfilBienestar, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.PerfilBienestar{}, dominio.ErrPermisoDenegado
	}
	entrada.Objetivo = strings.TrimSpace(entrada.Objetivo)
	if entrada.EstaturaCm < 80 || entrada.EstaturaCm > 250 || entrada.Objetivo == "" || len([]rune(entrada.Objetivo)) > 300 ||
		(entrada.ModalidadEntrenamiento != dominio.ModalidadGuiada && entrada.ModalidadEntrenamiento != dominio.ModalidadAutonoma) ||
		(entrada.ModalidadEntrenamiento == dominio.ModalidadGuiada && entrada.EntrenadorID == 0) ||
		(entrada.ModalidadEntrenamiento == dominio.ModalidadAutonoma && entrada.CompartirEntrenador) {
		return dominio.PerfilBienestar{}, ErrDatosBienestarInvalidos
	}
	perfil := dominio.PerfilBienestar{
		ClienteID:              actor.ClienteID,
		ModalidadEntrenamiento: entrada.ModalidadEntrenamiento,
		EstaturaCm:             entrada.EstaturaCm,
		Objetivo:               entrada.Objetivo,
		CompartirEntrenador:    entrada.CompartirEntrenador,
	}
	if entrada.ModalidadEntrenamiento == dominio.ModalidadGuiada {
		entrenadorID := entrada.EntrenadorID
		perfil.EntrenadorID = &entrenadorID
	}
	if entrada.CompartirEntrenador {
		consentidoEn := s.ahora()
		perfil.ConsentimientoCompartirEn = &consentidoEn
	}
	return s.repositorio.GuardarPerfil(ctx, perfil)
}

func (s *ServicioBienestar) MedicionesPropias(ctx context.Context, actor dominio.Actor) ([]dominio.MedicionCorporal, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarMediciones(ctx, actor.ClienteID)
}

func (s *ServicioBienestar) RegistrarMedicionPropia(ctx context.Context, actor dominio.Actor, medicion dominio.MedicionCorporal) (dominio.MedicionCorporal, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.MedicionCorporal{}, dominio.ErrPermisoDenegado
	}
	if !numeroEnRango(medicion.PesoKg, 0, 500) || medicion.PesoKg == 0 ||
		!valorOpcionalValido(medicion.GrasaCorporal, 0, 100) ||
		!valorOpcionalValido(medicion.MasaMuscularKg, 0, 300) ||
		!valorOpcionalPositivo(medicion.CinturaCm, 300) {
		return dominio.MedicionCorporal{}, ErrDatosBienestarInvalidos
	}
	medicion.ClienteID = actor.ClienteID
	return s.repositorio.RegistrarMedicion(ctx, medicion)
}

func (s *ServicioBienestar) AlimentacionPropia(ctx context.Context, actor dominio.Actor) ([]dominio.RegistroAlimentacion, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarAlimentacion(ctx, actor.ClienteID)
}

func (s *ServicioBienestar) RegistrarAlimentacionPropia(ctx context.Context, actor dominio.Actor, registro dominio.RegistroAlimentacion) (dominio.RegistroAlimentacion, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.RegistroAlimentacion{}, dominio.ErrPermisoDenegado
	}
	registro.Nombre = strings.TrimSpace(registro.Nombre)
	registro.Marca = strings.TrimSpace(registro.Marca)
	if registro.Nombre == "" || len([]rune(registro.Nombre)) > 200 ||
		len([]rune(registro.Marca)) > 200 ||
		registro.CantidadGramos <= 0 || registro.CantidadGramos > 5000 ||
		!numeroEnRango(registro.CaloriasKcal, 0, 10000) ||
		!numeroEnRango(registro.ProteinaG, 0, 1000) ||
		!numeroEnRango(registro.CarbohidratosG, 0, 1000) ||
		!numeroEnRango(registro.GrasaG, 0, 1000) {
		return dominio.RegistroAlimentacion{}, ErrDatosBienestarInvalidos
	}
	if registro.ConsumidoEn.IsZero() {
		registro.ConsumidoEn = s.ahora()
	}
	if registro.ConsumidoEn.After(s.ahora().Add(24 * time.Hour)) {
		return dominio.RegistroAlimentacion{}, ErrDatosBienestarInvalidos
	}
	if registro.Fuente == "" {
		registro.Fuente = "manual"
	}
	if registro.Fuente != "manual" && registro.Fuente != "open_food_facts" {
		return dominio.RegistroAlimentacion{}, ErrDatosBienestarInvalidos
	}
	registro.ClienteID = actor.ClienteID
	return s.repositorio.RegistrarAlimentacion(ctx, registro)
}

func (s *ServicioBienestar) SesionesPropias(ctx context.Context, actor dominio.Actor) ([]dominio.SesionEntrenamiento, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarSesiones(ctx, actor.ClienteID)
}

func (s *ServicioBienestar) RegistrarSesionPropia(ctx context.Context, actor dominio.Actor, sesion dominio.SesionEntrenamiento) (dominio.SesionEntrenamiento, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.SesionEntrenamiento{}, dominio.ErrPermisoDenegado
	}
	if sesion.DuracionMinutos < 1 || sesion.DuracionMinutos > 600 {
		return dominio.SesionEntrenamiento{}, ErrDatosBienestarInvalidos
	}
	sesion.ClienteID = actor.ClienteID
	sesion.CompletadaEn = s.ahora()
	return s.repositorio.RegistrarSesion(ctx, actor.ClienteID, sesion)
}

func (s *ServicioBienestar) CompartidoConEntrenador(ctx context.Context, actor dominio.Actor, clienteID uint) (DatosBienestarCompartidos, error) {
	if !actorValido(actor, dominio.RolEntrenador) || clienteID == 0 {
		return DatosBienestarCompartidos{}, dominio.ErrPermisoDenegado
	}
	return s.repositorio.BienestarCompartido(ctx, actor.EntrenadorID, clienteID)
}

func valorOpcionalValido(valor *float64, minimo, maximo float64) bool {
	return valor == nil || numeroEnRango(*valor, minimo, maximo)
}

func valorOpcionalPositivo(valor *float64, maximo float64) bool {
	return valor == nil || (numeroEnRango(*valor, 0, maximo) && *valor > 0)
}

func numeroEnRango(valor, minimo, maximo float64) bool {
	return !math.IsNaN(valor) && !math.IsInf(valor, 0) && valor >= minimo && valor <= maximo
}

type PerfilBienestarEntrada struct {
	EstaturaCm             float64 `json:"estatura_cm"`
	Objetivo               string  `json:"objetivo"`
	ModalidadEntrenamiento string  `json:"modalidad_entrenamiento"`
	EntrenadorID           uint    `json:"entrenador_id"`
	CompartirEntrenador    bool    `json:"compartir_entrenador"`
}

type EntrenadorDisponible struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
}
