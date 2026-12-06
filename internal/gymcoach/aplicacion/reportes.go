package aplicacion

import (
	"context"
	"math"
)

type ConteoEstadoRutina struct {
	Estado   string `json:"estado"`
	Cantidad int    `json:"cantidad"`
}

type RutinaResumenReporte struct {
	ID         uint                    `json:"id"`
	Titulo     string                  `json:"titulo"`
	Estado     string                  `json:"estado"`
	DiasSemana int                     `json:"diasSemana"`
	ClienteID  uint                    `json:"-"`
	Cliente    *ResumenProgresoCliente `json:"cliente,omitempty"`
}

type ResumenProgresoCliente struct {
	ClienteID       uint                   `json:"clienteId"`
	Nombre          string                 `json:"nombre"`
	Correo          string                 `json:"correo"`
	TotalResultados int                    `json:"totalResultados"`
	PesoPromedioKg  float64                `json:"pesoPromedioKg"`
	RPEPromedio     float64                `json:"rpePromedio"`
	Rutinas         []RutinaResumenReporte `json:"rutinas"`
}

type RepositorioReportes interface {
	ContarRutinasPorEstado(ctx context.Context, entrenadorID uint) ([]ConteoEstadoRutina, error)
	ResumirProgresoClientes(ctx context.Context, entrenadorID uint) ([]ResumenProgresoCliente, error)
}

type ServicioReportes struct {
	repo RepositorioReportes
}

func NuevoServicioReportes(repo RepositorioReportes) *ServicioReportes {
	return &ServicioReportes{repo: repo}
}

func (s *ServicioReportes) RutinasPorEstado(ctx context.Context, entrenadorID uint) ([]ConteoEstadoRutina, error) {
	return s.repo.ContarRutinasPorEstado(ctx, entrenadorID)
}

func (s *ServicioReportes) ProgresoClientes(ctx context.Context, entrenadorID uint) ([]ResumenProgresoCliente, error) {
	resumenes, err := s.repo.ResumirProgresoClientes(ctx, entrenadorID)
	if err != nil {
		return nil, err
	}
	for i := range resumenes {
		resumenes[i].PesoPromedioKg = math.Round(resumenes[i].PesoPromedioKg*100) / 100
		resumenes[i].RPEPromedio = math.Round(resumenes[i].RPEPromedio*100) / 100
	}
	return resumenes, nil
}
