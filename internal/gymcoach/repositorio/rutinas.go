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

func (r *Rutinas) ListarRutinas(ctx context.Context, estado string) ([]dominio.Rutina, error) {
	var rutinas []dominio.Rutina
	query := r.DB.WithContext(ctx).Preload("Cliente").Order("id ASC")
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
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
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
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
		return dominio.ErrPermisoDenegado
	}
	if err := r.clienteDelEntrenador(ctx, actor.UsuarioID, rutina.ClienteID); err != nil {
		return err
	}
	return r.DB.WithContext(ctx).Create(rutina).Error
}

func (r *Rutinas) ObtenerRutinaPropia(ctx context.Context, actor dominio.Actor, id uint) (dominio.Rutina, error) {
	if actor.UsuarioID == 0 || (actor.Rol != dominio.RolEntrenador && actor.Rol != dominio.RolCliente) {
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
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
		return dominio.Rutina{}, dominio.ErrPermisoDenegado
	}
	if err := r.clienteDelEntrenador(ctx, actor.UsuarioID, cambios.ClienteID); err != nil {
		return dominio.Rutina{}, err
	}

	entrenadores := r.DB.WithContext(ctx).Model(&dominio.Entrenador{}).
		Select("id").
		Where("usuario_id = ?", actor.UsuarioID)
	resultado := r.rutinasDelActor(ctx, actor).
		Where("rutinas.id = ?", id).
		Where("EXISTS (SELECT 1 FROM clientes WHERE clientes.id = ? AND clientes.entrenador_id IN (?) AND clientes.deleted_at IS NULL)", cambios.ClienteID, entrenadores).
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
	if actor.Rol != dominio.RolEntrenador || actor.UsuarioID == 0 {
		return 0, dominio.ErrPermisoDenegado
	}
	resultado := r.rutinasDelActor(ctx, actor).Where("rutinas.id = ?", id).Delete(&dominio.Rutina{})
	return resultado.RowsAffected, resultado.Error
}

func (r *Rutinas) ActualizarEstadoPropia(ctx context.Context, actor dominio.Actor, id uint, estadoActual, nuevoEstado string) (int64, error) {
	if actor.Rol != dominio.RolCliente || actor.UsuarioID == 0 {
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
		clientes := r.DB.WithContext(ctx).Model(&dominio.Cliente{}).
			Select("id").
			Where("usuario_id = ?", actor.UsuarioID)
		return query.Where("rutinas.cliente_id IN (?)", clientes)
	case dominio.RolEntrenador:
		entrenadores := r.DB.WithContext(ctx).Model(&dominio.Entrenador{}).
			Select("id").
			Where("usuario_id = ?", actor.UsuarioID)
		clientes := r.DB.WithContext(ctx).Model(&dominio.Cliente{}).
			Select("id").
			Where("entrenador_id IN (?)", entrenadores)
		return query.Where("rutinas.cliente_id IN (?)", clientes)
	default:
		return query.Where("1 = 0")
	}
}

func (r *Rutinas) clienteDelEntrenador(ctx context.Context, usuarioID, clienteID uint) error {
	entrenadores := r.DB.WithContext(ctx).Model(&dominio.Entrenador{}).
		Select("id").
		Where("usuario_id = ?", usuarioID)
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).
		Where("id = ? AND entrenador_id IN (?)", clienteID, entrenadores).
		First(&cliente).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.ErrClienteInvalido
	}
	return err
}
