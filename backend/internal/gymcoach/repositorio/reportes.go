package repositorio

import (
	"context"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// Reportes consulta agregados de rutinas y progreso para GraphQL.
type Reportes struct {
	DB *gorm.DB
}

func (r *Reportes) ContarRutinasPorEstado(ctx context.Context, entrenadorID uint) ([]aplicacion.ConteoEstadoRutina, error) {
	type filaEstado struct {
		Estado   string
		Cantidad int
	}
	var filas []filaEstado
	err := r.DB.WithContext(ctx).
		Table("rutinas").
		Select("rutinas.estado AS estado, COUNT(*) AS cantidad").
		Joins("JOIN clientes ON clientes.id = rutinas.cliente_id AND clientes.deleted_at IS NULL").
		Where("rutinas.deleted_at IS NULL AND clientes.entrenador_id = ? AND clientes.modalidad_entrenamiento = ?", entrenadorID, dominio.ModalidadGuiada).
		Group("rutinas.estado").
		Order("rutinas.estado ASC").
		Scan(&filas).Error
	if err != nil {
		return nil, err
	}
	totales := map[string]int{
		"pendiente":   0,
		"en_progreso": 0,
		"completada":  0,
	}
	for _, f := range filas {
		totales[f.Estado] = f.Cantidad
	}
	orden := []string{"pendiente", "en_progreso", "completada"}
	salida := make([]aplicacion.ConteoEstadoRutina, 0, len(orden))
	for _, est := range orden {
		salida = append(salida, aplicacion.ConteoEstadoRutina{
			Estado:   est,
			Cantidad: totales[est],
		})
	}
	return salida, nil
}

func (r *Reportes) ResumirProgresoClientes(ctx context.Context, entrenadorID uint) ([]aplicacion.ResumenProgresoCliente, error) {
	var clientes []dominio.Cliente
	if err := r.DB.WithContext(ctx).
		Preload("Rutinas").
		Where("entrenador_id = ? AND modalidad_entrenamiento = ?", entrenadorID, dominio.ModalidadGuiada).
		Order("id ASC").
		Find(&clientes).Error; err != nil {
		return nil, err
	}

	type agregadoCliente struct {
		ClienteID       uint
		TotalResultados int
		PesoPromedioKg  float64
		RPEPromedio     float64
	}
	var agregados []agregadoCliente
	if err := r.DB.WithContext(ctx).
		Table("resultados_entrenamiento").
		Select("resultados_entrenamiento.cliente_id AS cliente_id, COUNT(*) AS total_resultados, COALESCE(AVG(peso_kg), 0) AS peso_promedio_kg, COALESCE(AVG(rpe), 0) AS rpe_promedio").
		Joins("JOIN clientes ON clientes.id = resultados_entrenamiento.cliente_id AND clientes.deleted_at IS NULL").
		Where("resultados_entrenamiento.deleted_at IS NULL AND clientes.entrenador_id = ? AND clientes.modalidad_entrenamiento = ?", entrenadorID, dominio.ModalidadGuiada).
		Group("resultados_entrenamiento.cliente_id").
		Scan(&agregados).Error; err != nil {
		return nil, err
	}

	porCliente := make(map[uint]agregadoCliente, len(agregados))
	for _, a := range agregados {
		porCliente[a.ClienteID] = a
	}

	salida := make([]aplicacion.ResumenProgresoCliente, 0, len(clientes))
	for _, c := range clientes {
		agg := porCliente[c.ID]
		rutinas := make([]aplicacion.RutinaResumenReporte, 0, len(c.Rutinas))
		for _, rt := range c.Rutinas {
			rutinas = append(rutinas, aplicacion.RutinaResumenReporte{
				ID:         rt.ID,
				Titulo:     rt.Titulo,
				Estado:     rt.Estado,
				DiasSemana: rt.DiasSemana,
				ClienteID:  c.ID,
			})
		}
		salida = append(salida, aplicacion.ResumenProgresoCliente{
			ClienteID:       c.ID,
			Nombre:          c.Nombre,
			Correo:          c.Correo,
			TotalResultados: agg.TotalResultados,
			PesoPromedioKg:  agg.PesoPromedioKg,
			RPEPromedio:     agg.RPEPromedio,
			Rutinas:         rutinas,
		})
	}
	return salida, nil
}
