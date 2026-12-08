package repositorio

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// Clientes persiste y consulta clientes y entrenadores en PostgreSQL mediante GORM.
type Clientes struct {
	DB *gorm.DB
}

func (r *Clientes) ExisteEntrenador(ctx context.Context, entrenadorID uint) (bool, error) {
	var entrenador dominio.Entrenador
	err := r.DB.WithContext(ctx).First(&entrenador, entrenadorID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *Clientes) CrearCliente(ctx context.Context, cliente *dominio.Cliente) error {
	if err := r.DB.WithContext(ctx).Create(cliente).Error; err != nil {
		return fmt.Errorf("%w: %w", dominio.ErrClienteNoGuardado, err)
	}
	return nil
}

func (r *Clientes) ListarClientesPorEntrenador(ctx context.Context, entrenadorID uint, estado string) ([]dominio.Cliente, error) {
	var clientes []dominio.Cliente
	query := r.DB.WithContext(ctx).Where("entrenador_id = ? AND modalidad_entrenamiento = ?", entrenadorID, dominio.ModalidadGuiada).
		Preload("Entrenador")
	if estado != "" {
		conRutina := r.DB.WithContext(ctx).Model(&dominio.Rutina{}).Select("1").
			Where("rutinas.cliente_id = clientes.id AND rutinas.estado = ? AND rutinas.entrenador_autor_id = ?", estado, entrenadorID)
		query = query.Where("EXISTS (?)", conRutina).Preload("Rutinas", "estado = ? AND entrenador_autor_id = ?", estado, entrenadorID)
	} else {
		query = query.Preload("Rutinas", "entrenador_autor_id = ?", entrenadorID)
	}
	err := query.Order("id ASC").Find(&clientes).Error
	return clientes, err
}

func (r *Clientes) PerteneceAEntrenador(ctx context.Context, clienteID, entrenadorID uint) (bool, error) {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).Where("id = ? AND entrenador_id = ? AND modalidad_entrenamiento = ?", clienteID, entrenadorID, dominio.ModalidadGuiada).
		First(&cliente).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *Clientes) ActualizarClientePropio(ctx context.Context, actor dominio.Actor, clienteID uint, cambios dominio.Cliente) (dominio.Cliente, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.Cliente{}, dominio.ErrPermisoDenegado
	}
	var cliente dominio.Cliente
	resultado := r.DB.WithContext(ctx).Model(&cliente).Clauses(clause.Returning{}).
		Where("id = ? AND entrenador_id = ? AND modalidad_entrenamiento = ?", clienteID, actor.EntrenadorID, dominio.ModalidadGuiada).
		Updates(map[string]any{
			"nombre":   cambios.Nombre,
			"correo":   cambios.Correo,
			"objetivo": cambios.Objetivo,
		})
	if resultado.Error != nil {
		var errorSQL interface{ SQLState() string }
		if errors.As(resultado.Error, &errorSQL) && errorSQL.SQLState() == "23505" {
			return dominio.Cliente{}, aplicacion.ErrCorreoClienteDuplicado
		}
		return dominio.Cliente{}, fmt.Errorf("%w: %w", dominio.ErrClienteNoGuardado, resultado.Error)
	}
	if resultado.RowsAffected == 0 {
		return dominio.Cliente{}, dominio.ErrClienteInvalido
	}

	return cliente, nil
}
