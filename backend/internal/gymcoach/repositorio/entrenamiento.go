package repositorio

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// Entrenamiento persiste catálogo de ejercicios, planificaciones y resultados mediante GORM.
type Entrenamiento struct {
	DB *gorm.DB
}

func (r *Entrenamiento) ListarEjercicios(ctx context.Context, categoria, nivel string) ([]dominio.Ejercicio, error) {
	var ejercicios []dominio.Ejercicio
	query := r.DB.WithContext(ctx).Order("categoria ASC, nombre ASC")
	if categoria != "" {
		query = query.Where("categoria = ?", categoria)
	}
	if nivel != "" {
		query = query.Where("nivel = ?", nivel)
	}
	err := query.Find(&ejercicios).Error
	return ejercicios, err
}

func (r *Entrenamiento) CrearEjercicio(ctx context.Context, ejercicio *dominio.Ejercicio) error {
	query := r.DB.WithContext(ctx)
	if ejercicio.Fuente != nil && ejercicio.FuenteID != nil {
		resultado := query.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "fuente"}, {Name: "fuente_id"}},
			DoNothing: true,
		}).Create(ejercicio)
		if resultado.Error != nil {
			return fmt.Errorf("%w: %w", dominio.ErrEjercicioNoGuardado, resultado.Error)
		}
		if resultado.RowsAffected == 0 {
			var existente dominio.Ejercicio
			if err := r.DB.WithContext(ctx).
				Where("fuente = ? AND fuente_id = ?", *ejercicio.Fuente, *ejercicio.FuenteID).
				First(&existente).Error; err != nil {
				return fmt.Errorf("%w: no se pudo recuperar el ejercicio ya importado: %w", dominio.ErrEjercicioNoGuardado, err)
			}
			*ejercicio = existente
		}
		return nil
	}
	if err := query.Create(ejercicio).Error; err != nil {
		return fmt.Errorf("%w: %w", dominio.ErrEjercicioNoGuardado, err)
	}
	return nil
}

func (r *Entrenamiento) ListarEjerciciosRutina(ctx context.Context, rutinaID uint) ([]dominio.RutinaEjercicio, error) {
	var asignaciones []dominio.RutinaEjercicio
	err := r.DB.WithContext(ctx).Preload("Ejercicio").
		Where("rutina_id = ?", rutinaID).Order("dia ASC, id ASC").Find(&asignaciones).Error
	return asignaciones, err
}

func (r *Entrenamiento) ExisteEjercicio(ctx context.Context, ejercicioID uint) (bool, error) {
	var ejercicio dominio.Ejercicio
	err := r.DB.WithContext(ctx).First(&ejercicio, ejercicioID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *Entrenamiento) AsignarEjercicioRutina(ctx context.Context, asignacion *dominio.RutinaEjercicio) error {
	return r.DB.WithContext(ctx).Create(asignacion).Error
}

func (r *Entrenamiento) AsignarEjercicioRutinaAutonoma(ctx context.Context, actor dominio.Actor, asignacion *dominio.RutinaEjercicio) error {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.ErrPermisoDenegado
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cliente dominio.Cliente
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND modalidad_entrenamiento = ?", actor.ClienteID, dominio.ModalidadAutonoma).
			First(&cliente).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrRutinaNoEncontrada
		}
		if err != nil {
			return err
		}
		var rutina dominio.Rutina
		err = tx.Where("id = ? AND cliente_id = ?", asignacion.RutinaID, actor.ClienteID).
			First(&rutina).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrRutinaNoEncontrada
		}
		if err != nil {
			return err
		}
		if asignacion.Dia > rutina.DiasSemana {
			return dominio.ErrDiaRutinaInvalido
		}
		if rutina.Estado != "pendiente" {
			return dominio.ErrRutinaNoEditable
		}
		return tx.Create(asignacion).Error
	})
}

func (r *Entrenamiento) ExisteRutinaDeCliente(ctx context.Context, rutinaID, clienteID uint) (bool, error) {
	var rutina dominio.Rutina
	err := r.DB.WithContext(ctx).Where("id = ? AND cliente_id = ?", rutinaID, clienteID).
		First(&rutina).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *Entrenamiento) ExisteAsignacionEnRutina(ctx context.Context, asignacionID, rutinaID uint) (bool, error) {
	var asignacion dominio.RutinaEjercicio
	err := r.DB.WithContext(ctx).Where("id = ? AND rutina_id = ?", asignacionID, rutinaID).
		First(&asignacion).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *Entrenamiento) RegistrarResultado(ctx context.Context, resultado *dominio.ResultadoEntrenamiento) error {
	return r.DB.WithContext(ctx).Create(resultado).Error
}

func (r *Entrenamiento) ListarProgresoCliente(ctx context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error) {
	var resultados []dominio.ResultadoEntrenamiento
	err := r.DB.WithContext(ctx).Preload("Comentarios.Entrenador").Where("cliente_id = ?", clienteID).
		Order("created_at DESC").Find(&resultados).Error
	return resultados, err
}

func (r *Entrenamiento) CrearComentarioEntrenador(ctx context.Context, actor dominio.Actor, clienteID, resultadoID uint, texto string) (dominio.ComentarioEntrenamiento, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ComentarioEntrenamiento{}, dominio.ErrPermisoDenegado
	}
	var comentario dominio.ComentarioEntrenamiento
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var resultado dominio.ResultadoEntrenamiento
		err := tx.Joins("JOIN clientes ON clientes.id = resultados_entrenamiento.cliente_id").
			Where("resultados_entrenamiento.id = ? AND resultados_entrenamiento.cliente_id = ? AND clientes.entrenador_id = ? AND clientes.modalidad_entrenamiento = ? AND clientes.deleted_at IS NULL",
				resultadoID, clienteID, actor.EntrenadorID, dominio.ModalidadGuiada).
			First(&resultado).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrResultadoNoEncontrado
		}
		if err != nil {
			return err
		}

		comentario = dominio.ComentarioEntrenamiento{
			ResultadoEntrenamientoID: resultado.ID,
			EntrenadorID:             actor.EntrenadorID,
			Texto:                    texto,
		}
		if err := tx.Omit("Entrenador").Create(&comentario).Error; err != nil {
			return err
		}
		return tx.Preload("Entrenador").First(&comentario, comentario.ID).Error
	})
	return comentario, err
}
