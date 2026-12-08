package aplicacion

import "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"

type ClienteEntrada struct {
	Nombre       string `json:"nombre"`
	Correo       string `json:"correo"`
	Objetivo     string `json:"objetivo"`
	EntrenadorID uint   `json:"entrenador_id"`
}

type ClienteActualizacion struct {
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Objetivo string `json:"objetivo"`
}

type ClienteSalida struct {
	ID                     uint   `json:"id"`
	Nombre                 string `json:"nombre"`
	Correo                 string `json:"correo"`
	Objetivo               string `json:"objetivo"`
	ModalidadEntrenamiento string `json:"modalidad_entrenamiento"`
	EntrenadorID           uint   `json:"entrenador_id"`
}

type EntrenadorSalida struct {
	ID     uint   `json:"id"`
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
}

type RutinaDeClienteSalida struct {
	ID          uint   `json:"id"`
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	DiasSemana  int    `json:"dias_semana"`
	Estado      string `json:"estado"`
	ClienteID   uint   `json:"cliente_id"`
}

type ClienteListaSalida struct {
	ClienteSalida
	Entrenador *EntrenadorSalida       `json:"entrenador,omitempty"`
	Rutinas    []RutinaDeClienteSalida `json:"rutinas"`
}

func ClienteSalidaDesdeDominio(cliente dominio.Cliente) ClienteSalida {
	return ClienteSalida{
		ID:                     cliente.ID,
		Nombre:                 cliente.Nombre,
		Correo:                 cliente.Correo,
		Objetivo:               cliente.Objetivo,
		ModalidadEntrenamiento: cliente.ModalidadEntrenamiento,
		EntrenadorID:           cliente.EntrenadorID,
	}
}

func ClienteListaSalidaDesdeDominio(cliente dominio.Cliente) ClienteListaSalida {
	salida := ClienteListaSalida{
		ClienteSalida: ClienteSalidaDesdeDominio(cliente),
		Rutinas:       make([]RutinaDeClienteSalida, 0, len(cliente.Rutinas)),
	}
	if cliente.Entrenador.ID != 0 {
		salida.Entrenador = &EntrenadorSalida{
			ID:     cliente.Entrenador.ID,
			Nombre: cliente.Entrenador.Nombre,
			Correo: cliente.Entrenador.Correo,
		}
	}
	for _, rutina := range cliente.Rutinas {
		salida.Rutinas = append(salida.Rutinas, RutinaDeClienteSalida{
			ID:          rutina.ID,
			Titulo:      rutina.Titulo,
			Descripcion: rutina.Descripcion,
			DiasSemana:  rutina.DiasSemana,
			Estado:      rutina.Estado,
			ClienteID:   rutina.ClienteID,
		})
	}
	return salida
}

func (c ClienteEntrada) AModelo() dominio.Cliente {
	return dominio.Cliente{
		Nombre:                 c.Nombre,
		Correo:                 c.Correo,
		Objetivo:               c.Objetivo,
		ModalidadEntrenamiento: dominio.ModalidadGuiada,
		EntrenadorID:           c.EntrenadorID,
	}
}

type RutinaEntrada struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	DiasSemana  int    `json:"dias_semana"`
	ClienteID   uint   `json:"cliente_id"`
}

type RutinaAutonomaEntrada struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	DiasSemana  int    `json:"dias_semana"`
}

type RutinaActualizacion struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	DiasSemana  int    `json:"dias_semana"`
	ClienteID   uint   `json:"cliente_id"`
}

type EjercicioEntrada struct {
	Equipo      string `json:"equipo"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Categoria   string `json:"categoria"`
	Nivel       string `json:"nivel"`
	VideoURL    string `json:"video_url"`
	Guia        string `json:"guia"`
}

type RutinaEjercicioEntrada struct {
	EjercicioID  uint   `json:"ejercicio_id"`
	Dia          int    `json:"dia"`
	Series       int    `json:"series"`
	Repeticiones int    `json:"repeticiones"`
	RangoRPE     string `json:"rango_rpe"`
	DescansoSeg  int    `json:"descanso_seg"`
	Notas        string `json:"notas"`
}

type ResultadoEntrenamientoEntrada struct {
	RutinaEjercicioID uint    `json:"rutina_ejercicio_id"`
	SeriesCompletadas int     `json:"series_completadas"`
	Repeticiones      int     `json:"repeticiones"`
	PesoKg            float64 `json:"peso_kg"`
	RPE               int     `json:"rpe"`
	Sensacion         string  `json:"sensacion"`
	Notas             string  `json:"notas"`
}

type RutinaSalida struct {
	DiasConEjercicios []int          `json:"dias_con_ejercicios,omitempty"`
	EntrenadorAutorID *uint          `json:"entrenador_autor_id,omitempty"`
	ID                uint           `json:"id"`
	Titulo            string         `json:"titulo"`
	Descripcion       string         `json:"descripcion"`
	DiasSemana        int            `json:"dias_semana"`
	Estado            string         `json:"estado"`
	ClienteID         uint           `json:"cliente_id"`
	Cliente           *ClienteSalida `json:"cliente,omitempty"`
}

func RutinaSalidaDesdeDominio(rutina dominio.Rutina) RutinaSalida {
	salida := RutinaSalida{
		DiasConEjercicios: rutina.DiasConEjercicios,
		EntrenadorAutorID: rutina.EntrenadorAutorID,
		ID:                rutina.ID,
		Titulo:            rutina.Titulo,
		Descripcion:       rutina.Descripcion,
		DiasSemana:        rutina.DiasSemana,
		Estado:            rutina.Estado,
		ClienteID:         rutina.ClienteID,
	}
	if rutina.Cliente.ID != 0 || rutina.Cliente.Nombre != "" || rutina.Cliente.Correo != "" || rutina.Cliente.Objetivo != "" {
		cliente := ClienteSalidaDesdeDominio(rutina.Cliente)
		salida.Cliente = &cliente
	}
	return salida
}

func (r RutinaEntrada) AModelo() dominio.Rutina {
	return dominio.Rutina{
		Titulo:      r.Titulo,
		Descripcion: r.Descripcion,
		DiasSemana:  r.DiasSemana,
		ClienteID:   r.ClienteID,
	}
}

func (r RutinaActualizacion) AModelo() dominio.Rutina {
	return dominio.Rutina{
		Titulo:      r.Titulo,
		Descripcion: r.Descripcion,
		DiasSemana:  r.DiasSemana,
		ClienteID:   r.ClienteID,
	}
}
