package repositorio

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type Plantillas struct {
	DB *gorm.DB
}

func (r *Plantillas) ListarPlantillasPropias(ctx context.Context, actor dominio.Actor) ([]dominio.PlantillaRutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	var plantillas []dominio.PlantillaRutina
	err := r.DB.WithContext(ctx).
		Where("entrenador_id = ?", actor.EntrenadorID).
		Preload("Ejercicios.Ejercicio").
		Order("id ASC").
		Find(&plantillas).Error
	return plantillas, err
}

func (r *Plantillas) CrearPlantillaPropia(ctx context.Context, actor dominio.Actor, plantilla *dominio.PlantillaRutina) error {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ErrPermisoDenegado
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		idsUnicos := make(map[uint]struct{}, len(plantilla.Ejercicios))
		for i := range plantilla.Ejercicios {
			idsUnicos[plantilla.Ejercicios[i].EjercicioID] = struct{}{}
		}
		ids := make([]uint, 0, len(idsUnicos))
		for id := range idsUnicos {
			ids = append(ids, id)
		}
		var ejerciciosEncontrados int64
		if err := tx.Model(&dominio.Ejercicio{}).Where("id IN ? AND cliente_propietario_id IS NULL", ids).Count(&ejerciciosEncontrados).Error; err != nil {
			return err
		}
		if ejerciciosEncontrados != int64(len(ids)) {
			return dominio.ErrEjercicioInvalido
		}

		plantilla.EntrenadorID = actor.EntrenadorID
		if err := tx.Omit("Ejercicios").Create(plantilla).Error; err != nil {
			return err
		}
		for i := range plantilla.Ejercicios {
			plantilla.Ejercicios[i].PlantillaID = plantilla.ID
			if err := tx.Omit("Ejercicio").Create(&plantilla.Ejercicios[i]).Error; err != nil {
				return err
			}
		}
		return tx.Preload("Ejercicios.Ejercicio").First(plantilla, plantilla.ID).Error
	})
}

func (r *Plantillas) AsignarPlantillaPropia(ctx context.Context, actor dominio.Actor, plantillaID, clienteID uint) (dominio.Rutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	var rutina dominio.Rutina
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var plantilla dominio.PlantillaRutina
		err := tx.Preload("Ejercicios").
			Where("id = ? AND entrenador_id = ?", plantillaID, actor.EntrenadorID).
			First(&plantilla).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrPlantillaNoEncontrada
		}
		if err != nil {
			return err
		}

		var cliente dominio.Cliente
		err = tx.Where("id = ? AND entrenador_id = ? AND modalidad_entrenamiento = ?", clienteID, actor.EntrenadorID, dominio.ModalidadGuiada).First(&cliente).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrClienteInvalido
		}
		if err != nil {
			return err
		}

		rutina = dominio.Rutina{
			EntrenadorAutorID: &actor.EntrenadorID,
			Titulo:            plantilla.Titulo,
			Descripcion:       plantilla.Descripcion,
			DiasSemana:        plantilla.DiasSemana,
			Estado:            "pendiente",
			ClienteID:         cliente.ID,
			Cliente:           cliente,
		}
		if err := tx.Create(&rutina).Error; err != nil {
			return err
		}
		asignaciones := make([]dominio.RutinaEjercicio, 0, len(plantilla.Ejercicios))
		for _, ejercicio := range plantilla.Ejercicios {
			asignaciones = append(asignaciones, dominio.RutinaEjercicio{
				RutinaID:     rutina.ID,
				EjercicioID:  ejercicio.EjercicioID,
				Dia:          ejercicio.Dia,
				Series:       ejercicio.Series,
				Repeticiones: ejercicio.Repeticiones,
				RangoRPE:     ejercicio.RangoRPE,
				DescansoSeg:  ejercicio.DescansoSeg,
				Notas:        ejercicio.Notas,
			})
		}
		if len(asignaciones) > 0 {
			if err := tx.Create(&asignaciones).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return rutina, err
}
