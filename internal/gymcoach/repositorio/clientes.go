package repositorio

import (
	"context"
	"errors"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"gorm.io/gorm"
)

type Clientes struct {
	DB *gorm.DB
}

func (r *Clientes) ListarClientesPropios(ctx context.Context, actor dominio.Actor, estado string) ([]dominio.Cliente, error) {
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
		return nil, dominio.ErrPermisoDenegado
	}
	entrenadores := r.DB.WithContext(ctx).Model(&dominio.Entrenador{}).
		Select("id").
		Where("usuario_id = ?", actor.UsuarioID)
	query := r.DB.WithContext(ctx).
		Preload("Entrenador").
		Preload("Rutinas").
		Where("entrenador_id IN (?)", entrenadores).
		Order("id ASC")
	if estado != "" {
		query = r.DB.WithContext(ctx).
			Preload("Entrenador").
			Preload("Rutinas", "estado = ?", estado).
			Where("entrenador_id IN (?)", entrenadores).
			Order("id ASC")
	}
	var clientes []dominio.Cliente
	err := query.Find(&clientes).Error
	return clientes, err
}

func (r *Clientes) CrearClientePropio(ctx context.Context, actor dominio.Actor, cliente *dominio.Cliente) error {
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
		return dominio.ErrPermisoDenegado
	}
	var entrenador dominio.Entrenador
	err := r.DB.WithContext(ctx).
		Where("id = ? AND usuario_id = ?", cliente.EntrenadorID, actor.UsuarioID).
		First(&entrenador).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.ErrEntrenadorInvalido
	}
	if err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Create(cliente).Error
}
