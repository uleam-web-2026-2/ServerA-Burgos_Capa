package repositorio

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// SembrarCatalogoBase agrega movimientos de inicio sin crear cuentas ni rutinas de demostración.
func SembrarCatalogoBase(db *gorm.DB) error {
	movimientos := []struct {
		id, nombre, categoria, equipo, descripcion, guia string
	}{
		{"sentadilla-peso-corporal", "Sentadilla con peso corporal", "Piernas", "Sin equipo", "Sentadilla sin equipo.", "Flexiona rodillas y caderas con control y vuelve a ponerte de pie."},
		{"flexion", "Flexión de brazos", "Pecho", "Sin equipo", "Empuje con peso corporal.", "Mantén el cuerpo alineado y baja el pecho hacia el suelo de forma controlada."},
		{"remo-mancuerna", "Remo con mancuerna", "Espalda", "Mancuernas, Banco", "Tirón horizontal con mancuerna.", "Apoya una mano, mantén firme el tronco y lleva el codo hacia la cadera."},
		{"puente-gluteos", "Puente de glúteos", "Glúteos", "Sin equipo", "Extensión de cadera en el suelo.", "Con las plantas apoyadas, eleva la cadera y vuelve a bajar con control."},
		{"press-mancuernas", "Press de hombros con mancuernas", "Hombros", "Mancuernas", "Empuje vertical con mancuernas.", "Eleva las mancuernas desde los hombros manteniendo el tronco estable."},
		{"dead-bug", "Dead bug", "Core", "Sin equipo", "Ejercicio de estabilidad con peso corporal.", "Desde el suelo, extiende un brazo y la pierna contraria sin arquear la espalda."},
		{"zancada-inversa", "Zancada inversa", "Piernas", "Sin equipo", "Trabajo unilateral sin equipo.", "Da un paso hacia atrás, baja con control y regresa apoyándote en la pierna delantera."},
		{"curl-mancuernas", "Curl de bíceps con mancuernas", "Brazos", "Mancuernas", "Flexión de codo con mancuernas.", "Mantén los codos cerca del cuerpo y flexiónalos sin balancear el torso."},
		{"press-suelo", "Press con mancuernas en el suelo", "Pecho", "Mancuernas", "Empuje horizontal con mancuernas.", "Acuéstate con las rodillas dobladas. Baja los brazos hasta tocar suavemente el suelo y vuelve a empujar."},
		{"remo-banda", "Remo sentado con banda", "Espalda", "Banda elástica", "Tirón horizontal con resistencia elástica.", "Mantén la espalda erguida. Tira de la banda hacia el torso y regresa lentamente."},
		{"curl-banda", "Curl de bíceps con banda", "Brazos", "Banda elástica", "Flexión de codo con banda elástica.", "Pisa el centro de la banda y flexiona los codos manteniéndolos al lado del cuerpo."},
		{"plancha-alternada", "Plancha con toques de hombro", "Core", "Sin equipo", "Ejercicio de estabilidad central.", "Desde una plancha alta, alterna toques en el hombro contrario con la cadera estable."},
		{"sentadilla-goblet", "Sentadilla goblet", "Piernas", "Mancuernas", "Sentadilla con carga delante del cuerpo.", "Sostén la mancuerna cerca del pecho. Baja con control y vuelve a elevarte."},
		{"press-banda", "Press de hombros con banda", "Hombros", "Banda elástica", "Empuje vertical con banda.", "Pisa el centro de la banda. Eleva las manos desde los hombros sin arquear la espalda."},
		{"puente-unilateral", "Puente de glúteos a una pierna", "Glúteos", "Sin equipo", "Extensión unilateral de cadera.", "Apoya una planta en el suelo. Eleva la cadera manteniendo la pelvis nivelada y baja con control."},
	}
	fuente := "gymcoach"
	ejercicios := make([]dominio.Ejercicio, 0, len(movimientos))
	for _, movimiento := range movimientos {
		id := movimiento.id
		ejercicios = append(ejercicios, dominio.Ejercicio{
			Nombre: movimiento.nombre, Categoria: movimiento.categoria, Descripcion: movimiento.descripcion,
			Equipo: movimiento.equipo,
			Guia:   movimiento.guia, Nivel: "principiante", Fuente: &fuente, FuenteID: &id,
		})
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "fuente"}, {Name: "fuente_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"equipo"}),
	}).Create(&ejercicios).Error
}
