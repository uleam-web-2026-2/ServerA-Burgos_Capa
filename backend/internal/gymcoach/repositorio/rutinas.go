package repositorio

import (
	"context"
	"errors"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"gorm.io/gorm"
)

type Rutinas struct {
	DB *gorm.DB
}

func (r *Rutinas) ListarRutinas(ctx context.Context, estado string, entrenadorID uint) ([]dominio.Rutina, error) {
	var rutinas []dominio.Rutina
	query := r.DB.WithContext(ctx).Preload("Cliente").Order("id ASC")
	if entrenadorID != 0 {
		query = query.Where("cliente_id IN (?)",
			r.DB.WithContext(ctx).Table("clientes").Select("id").Where("entrenador_id = ?", entrenadorID))
	}
	if estado != "" {
		query = query.Where("estado = ?", estado)
	}
	err := query.Find(&rutinas).Error
	return rutinas, err
}

func (r *Rutinas) CrearRutina(ctx context.Context, rutina *dominio.Rutina) error {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).First(&cliente, rutina.ClienteID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.ErrClienteInvalido
	}
	if err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Create(rutina).Error
}

func (r *Rutinas) ObtenerRutina(ctx context.Context, id uint) (dominio.Rutina, error) {
	var rutina dominio.Rutina
	err := r.DB.WithContext(ctx).First(&rutina, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.Rutina{}, dominio.ErrRutinaNoEncontrada
	}
	return rutina, err
}

func (r *Rutinas) ObtenerRutinaConCliente(ctx context.Context, id uint) (dominio.Rutina, error) {
	var rutina dominio.Rutina
	err := r.DB.WithContext(ctx).Preload("Cliente").First(&rutina, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.Rutina{}, dominio.ErrRutinaNoEncontrada
	}
	return rutina, err
}

func (r *Rutinas) ActualizarRutina(ctx context.Context, id uint, cambios dominio.Rutina) (dominio.Rutina, error) {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).First(&cliente, cambios.ClienteID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.Rutina{}, dominio.ErrClienteInvalido
	}
	if err != nil {
		return dominio.Rutina{}, err
	}

	resultado := r.DB.WithContext(ctx).Model(&dominio.Rutina{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"titulo":      cambios.Titulo,
			"descripcion": cambios.Descripcion,
			"dias_semana": cambios.DiasSemana,
			"cliente_id":  cambios.ClienteID,
		})
	if resultado.Error != nil {
		return dominio.Rutina{}, resultado.Error
	}
	if resultado.RowsAffected == 0 {
		return dominio.Rutina{}, dominio.ErrRutinaNoEncontrada
	}
	return r.ObtenerRutinaConCliente(ctx, id)
}

func (r *Rutinas) ActualizarEstado(ctx context.Context, id uint, estadoActual, nuevoEstado string) (int64, error) {
	resultado := r.DB.WithContext(ctx).Model(&dominio.Rutina{}).
		Where("id = ? AND estado = ?", id, estadoActual).
		Update("estado", nuevoEstado)
	return resultado.RowsAffected, resultado.Error
}

func (r *Rutinas) EliminarRutina(ctx context.Context, id uint) (int64, error) {
	resultado := r.DB.WithContext(ctx).Delete(&dominio.Rutina{}, id)
	return resultado.RowsAffected, resultado.Error
}

func (r *Rutinas) ListarRutinasPropias(ctx context.Context, actor dominio.Actor, estado string) ([]dominio.Rutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) && !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	var rutinas []dominio.Rutina
	query := r.rutinasDelActor(ctx, actor).Preload("Cliente").Order("id ASC")
	if estado != "" {
		query = query.Where("rutinas.estado = ?", estado)
	}
	err := query.Find(&rutinas).Error
	return rutinas, err
}

func (r *Rutinas) CrearRutinaPropia(ctx context.Context, actor dominio.Actor, rutina *dominio.Rutina) error {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ErrPermisoDenegado
	}
	if err := r.clienteDelEntrenador(ctx, actor.EntrenadorID, rutina.ClienteID); err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Create(rutina).Error
}

func (r *Rutinas) ObtenerRutinaPropia(ctx context.Context, actor dominio.Actor, id uint) (dominio.Rutina, error) {
	if actor.UsuarioID == 0 ||
		(actor.Rol == dominio.RolEntrenador && actor.EntrenadorID == 0) ||
		(actor.Rol == dominio.RolCliente && actor.ClienteID == 0) ||
		(actor.Rol != dominio.RolEntrenador && actor.Rol != dominio.RolCliente) {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	var rutina dominio.Rutina
	err := r.rutinasDelActor(ctx, actor).
		Preload("Cliente").
		Where("rutinas.id = ?", id).
		First(&rutina).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.Rutina{}, dominio.ErrRutinaNoEncontrada
	}
	return rutina, err
}

func (r *Rutinas) ActualizarRutinaPropia(ctx context.Context, actor dominio.Actor, id uint, cambios dominio.Rutina) (dominio.Rutina, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	if err := r.clienteDelEntrenador(ctx, actor.EntrenadorID, cambios.ClienteID); err != nil {
		return dominio.Rutina{}, err
	}

	resultado := r.rutinasDelActor(ctx, actor).
		Where("rutinas.id = ?", id).
		Where("EXISTS (SELECT 1 FROM clientes WHERE clientes.id = ? AND clientes.entrenador_id = ? AND clientes.deleted_at IS NULL)", cambios.ClienteID, actor.EntrenadorID).
		Updates(map[string]any{
			"titulo":      cambios.Titulo,
			"descripcion": cambios.Descripcion,
			"dias_semana": cambios.DiasSemana,
			"cliente_id":  cambios.ClienteID,
		})
	if resultado.Error != nil {
		return dominio.Rutina{}, resultado.Error
	}
	if resultado.RowsAffected == 0 {
		return dominio.Rutina{}, dominio.ErrRutinaNoEncontrada
	}
	return r.ObtenerRutinaPropia(ctx, actor, id)
}

func (r *Rutinas) EliminarRutinaPropia(ctx context.Context, actor dominio.Actor, id uint) (int64, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return 0, dominio.ErrPermisoDenegado
	}
	resultado := r.rutinasDelActor(ctx, actor).Where("rutinas.id = ?", id).Delete(&dominio.Rutina{})
	return resultado.RowsAffected, resultado.Error
}

func (r *Rutinas) ActualizarEstadoPropia(ctx context.Context, actor dominio.Actor, id uint, estadoActual, nuevoEstado string) (int64, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return 0, dominio.ErrPermisoDenegado
	}
	resultado := r.rutinasDelActor(ctx, actor).
		Where("rutinas.id = ? AND rutinas.estado = ?", id, estadoActual).
		Update("estado", nuevoEstado)
	return resultado.RowsAffected, resultado.Error
}

func (r *Rutinas) rutinasDelActor(ctx context.Context, actor dominio.Actor) *gorm.DB {
	query := r.DB.WithContext(ctx).Model(&dominio.Rutina{})
	switch actor.Rol {
	case dominio.RolCliente:
		return query.Where("rutinas.cliente_id = ?", actor.ClienteID)
	case dominio.RolEntrenador:
		clientes := r.DB.WithContext(ctx).Model(&dominio.Cliente{}).
			Select("id").
			Where("entrenador_id = ?", actor.EntrenadorID)
		return query.Where("rutinas.cliente_id IN (?)", clientes)
	default:
		return query.Where("1 = 0")
	}
}

func (r *Rutinas) clienteDelEntrenador(ctx context.Context, entrenadorID, clienteID uint) error {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).
		Where("id = ? AND entrenador_id = ?", clienteID, entrenadorID).
		First(&cliente).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.ErrClienteInvalido
	}
	return err
}

func actorValido(actor dominio.Actor, rol string) bool {
	if actor.UsuarioID == 0 || actor.Rol != rol {
		return false
	}
	switch rol {
	case dominio.RolEntrenador:
		return actor.EntrenadorID != 0
	case dominio.RolCliente:
		return actor.ClienteID != 0
	default:
		return false
	}
}
