package aplicacion

import (
	"context"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type LlegadaEntrada struct {
	VisitanteID string `json:"visitante_id"`
	Origen      string `json:"origen"`
}

type LlegadaSalida struct {
	VisitanteID         string `json:"visitante_id"`
	Origen              string `json:"origen"`
	Cupon               string `json:"cupon"`
	DescuentoPorcentaje int    `json:"descuento_porcentaje"`
}

type RegistroEntrada struct {
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Usuario        string `json:"usuario"`
	Clave          string `json:"clave"`
	Objetivo       string `json:"objetivo"`
	Origen         string `json:"origen"`
	VisitanteID    string `json:"visitante_id"`
	Cupon          string `json:"cupon"`
	AceptaContacto bool   `json:"acepta_contacto"`
}

type RegistroResultado struct {
	Usuario sesion.Usuario `json:"-"`
	Cliente ClienteSalida  `json:"cliente"`
	Cupon   string         `json:"cupon,omitempty"`
}

// RepositorioRegistro persiste llegadas del embudo y altas de nuevos clientes.
type RepositorioRegistro interface {
	RegistrarLlegada(ctx context.Context, visitanteID, origen, cupon string, ahora time.Time) (dominio.EventoEmbudo, error)
	RegistrarClienteYUsuario(ctx context.Context, cliente *dominio.Cliente, usuario *sesion.Usuario, evento dominio.EventoEmbudo) error
	MarcarEmbudoCompletado(ctx context.Context, clienteID uint, ahora time.Time) error
}

type ServicioRegistro struct {
	repositorio RepositorioRegistro
}

func NuevoServicioRegistro(repositorio RepositorioRegistro) *ServicioRegistro {
	return &ServicioRegistro{repositorio: repositorio}
}

func (s *ServicioRegistro) RegistrarLlegada(ctx context.Context, entrada LlegadaEntrada) (LlegadaSalida, error) {
	visitanteID := strings.TrimSpace(entrada.VisitanteID)
	origen := strings.ToLower(strings.TrimSpace(entrada.Origen))
	if origen == "" {
		origen = "directo"
	}
	cupon := ""
	descuento := 0
	if origen != "directo" {
		cupon = dominio.CuponBienvenida
		descuento = dominio.DescuentoPorcentaje
	}
	evento, err := s.repositorio.RegistrarLlegada(ctx, visitanteID, origen, cupon, time.Now().UTC())
	if err != nil {
		return LlegadaSalida{}, err
	}
	return LlegadaSalida{
		VisitanteID:         evento.VisitanteID,
		Origen:              evento.Origen,
		Cupon:               evento.Cupon,
		DescuentoPorcentaje: descuento,
	}, nil
}

func (s *ServicioRegistro) Registrar(ctx context.Context, entrada RegistroEntrada) (RegistroResultado, error) {
	origen := strings.ToLower(strings.TrimSpace(entrada.Origen))
	if origen == "" {
		origen = "directo"
	}
	cupon := ""
	if origen != "directo" {
		cupon = dominio.CuponBienvenida
	}
	cuponSolicitado := strings.ToUpper(strings.TrimSpace(entrada.Cupon))
	if cuponSolicitado != "" {
		if cuponSolicitado != dominio.CuponBienvenida {
			return RegistroResultado{}, dominio.ErrCuponInvalido
		}
		cupon = cuponSolicitado
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(entrada.Clave), bcrypt.DefaultCost)
	if err != nil {
		return RegistroResultado{}, err
	}

	ahora := time.Now().UTC()
	objetivo := strings.TrimSpace(entrada.Objetivo)
	if objetivo == "" {
		objetivo = "Mejorar condición física"
	}

	cliente := dominio.Cliente{
		Nombre:   strings.TrimSpace(entrada.Nombre),
		Correo:   strings.TrimSpace(entrada.Correo),
		Objetivo: objetivo,
	}
	usuario := sesion.Usuario{
		Nombre:    strings.TrimSpace(entrada.Usuario),
		Rol:       sesion.RolCliente,
		ClaveHash: string(hash),
	}
	correoContacto := ""
	if entrada.AceptaContacto {
		correoContacto = cliente.Correo
	}
	evento := dominio.EventoEmbudo{
		VisitanteID:    strings.TrimSpace(entrada.VisitanteID),
		Origen:         origen,
		Cupon:          cupon,
		AceptaContacto: entrada.AceptaContacto,
		CorreoContacto: correoContacto,
		FechaLlegada:   ahora,
		FechaRegistro:  &ahora,
	}

	if err := s.repositorio.RegistrarClienteYUsuario(ctx, &cliente, &usuario, evento); err != nil {
		return RegistroResultado{}, err
	}
	return RegistroResultado{
		Usuario: usuario,
		Cliente: ClienteSalidaDesdeDominio(cliente),
		Cupon:   cupon,
	}, nil
}
