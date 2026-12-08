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
	return listarEjercicios(r.DB.WithContext(ctx).Where("cliente_propietario_id IS NULL"), categoria, nivel)
}

func (r *Entrenamiento) ListarEjerciciosDeCliente(ctx context.Context, clienteID uint, categoria, nivel string) ([]dominio.Ejercicio, error) {
	return listarEjercicios(r.DB.WithContext(ctx).Where("(cliente_propietario_id IS NULL OR cliente_propietario_id = ?)", clienteID), categoria, nivel)
}

func listarEjercicios(query *gorm.DB, categoria, nivel string) ([]dominio.Ejercicio, error) {
	var ejercicios []dominio.Ejercicio
	query = query.Order("categoria ASC, nombre ASC, id ASC")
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
	return existeEjercicio(r.DB.WithContext(ctx).Where("cliente_propietario_id IS NULL"), ejercicioID)
}

func (r *Entrenamiento) ExisteEjercicioDeCliente(ctx context.Context, clienteID, ejercicioID uint) (bool, error) {
	return existeEjercicio(r.DB.WithContext(ctx).Where("(cliente_propietario_id IS NULL OR cliente_propietario_id = ?)", clienteID), ejercicioID)
}

func existeEjercicio(query *gorm.DB, ejercicioID uint) (bool, error) {
	var ejercicio dominio.Ejercicio
	err := query.First(&ejercicio, ejercicioID).Error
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
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND cliente_id = ?", asignacion.RutinaID, actor.ClienteID).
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
		if rutina.EntrenadorAutorID != nil || (rutina.Estado != "pendiente" && rutina.Estado != "en_progreso") {
			return dominio.ErrRutinaNoEditable
		}
		err = tx.Create(asignacion).Error
		var errorSQL interface{ SQLState() string }
		if errors.As(err, &errorSQL) && errorSQL.SQLState() == "23505" {
			return dominio.ErrEjercicioYaAsignado
		}
		return err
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
	return listarResultados(r.DB.WithContext(ctx).Where("resultados_entrenamiento.cliente_id = ?", clienteID))
}

func resultadosGuiados(query *gorm.DB, entrenadorID uint) *gorm.DB {
	return query.
		Joins("JOIN clientes ON clientes.id = resultados_entrenamiento.cliente_id AND clientes.deleted_at IS NULL").
		Joins("JOIN rutina_ejercicios ON rutina_ejercicios.id = resultados_entrenamiento.rutina_ejercicio_id").
		Joins("JOIN rutinas ON rutinas.id = rutina_ejercicios.rutina_id AND rutinas.cliente_id = clientes.id").
		Where("clientes.modalidad_entrenamiento = ? AND clientes.entrenador_id = ? AND rutinas.entrenador_autor_id = ?",
			dominio.ModalidadGuiada, entrenadorID, entrenadorID)
}

func (r *Entrenamiento) ListarProgresoGuiado(ctx context.Context, clienteID, entrenadorID uint) ([]dominio.ResultadoEntrenamiento, error) {
	return listarResultados(resultadosGuiados(r.DB.WithContext(ctx), entrenadorID).
		Where("resultados_entrenamiento.cliente_id = ?", clienteID))
}

func listarResultados(query *gorm.DB) ([]dominio.ResultadoEntrenamiento, error) {
	resultados := make([]dominio.ResultadoEntrenamiento, 0)
	incluirArchivados := func(tx *gorm.DB) *gorm.DB { return tx.Unscoped() }
	err := query.Preload("Comentarios.Entrenador").
		Preload("RutinaEjercicio", incluirArchivados).
		Preload("RutinaEjercicio.Ejercicio", incluirArchivados).
		Preload("EjercicioRealizado", incluirArchivados).
		Order("resultados_entrenamiento.created_at DESC, resultados_entrenamiento.id DESC").
		Find(&resultados).Error
	for i := range resultados {
		resultados[i].EjercicioID = resultados[i].RutinaEjercicio.EjercicioID
		resultados[i].EjercicioNombre = resultados[i].RutinaEjercicio.Ejercicio.Nombre
		if realizado := resultados[i].EjercicioRealizado; realizado != nil {
			resultados[i].EjercicioID = realizado.ID
			resultados[i].EjercicioNombre = realizado.Nombre
		}
	}
	return resultados, err
}

func (r *Entrenamiento) CrearComentarioEntrenador(ctx context.Context, actor dominio.Actor, clienteID, resultadoID uint, texto string) (dominio.ComentarioEntrenamiento, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ComentarioEntrenamiento{}, dominio.ErrPermisoDenegado
	}
	var comentario dominio.ComentarioEntrenamiento
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var resultado dominio.ResultadoEntrenamiento
		err := resultadosGuiados(tx, actor.EntrenadorID).
			Where("resultados_entrenamiento.id = ? AND resultados_entrenamiento.cliente_id = ?", resultadoID, clienteID).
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
