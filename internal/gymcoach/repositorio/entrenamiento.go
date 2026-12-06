package repositorio

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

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
	if err := r.DB.WithContext(ctx).Create(ejercicio).Error; err != nil {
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
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).
		Order("created_at DESC").Find(&resultados).Error
	return resultados, err
}
