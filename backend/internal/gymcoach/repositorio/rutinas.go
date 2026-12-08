package repositorio

import (
	"context"
	"errors"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Rutinas struct {
	DB *gorm.DB
}

func (r *Rutinas) ListarRutinas(ctx context.Context, estado string, entrenadorID uint) ([]dominio.Rutina, error) {
	var rutinas []dominio.Rutina
	query := r.DB.WithContext(ctx).Preload("Cliente").Order("id ASC")
	if entrenadorID != 0 {
		query = query.Where("entrenador_autor_id = ?", entrenadorID).Where("cliente_id IN (?)",
			r.DB.WithContext(ctx).Table("clientes").Select("id").
				Where("entrenador_id = ? AND modalidad_entrenamiento = ?", entrenadorID, dominio.ModalidadGuiada))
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
	if err := query.Find(&rutinas).Error; err != nil {
		return nil, err
	}
	if actor.Rol == dominio.RolCliente && len(rutinas) > 0 {
		ids := make([]uint, 0, len(rutinas))
		for _, rutina := range rutinas {
			ids = append(ids, rutina.ID)
		}
		var filas []struct {
			RutinaID uint
			Dia      int
		}
		err := r.DB.WithContext(ctx).Model(&dominio.RutinaEjercicio{}).
			Distinct("rutina_id", "dia").Where("rutina_id IN ?", ids).Order("dia ASC").Scan(&filas).Error
		if err != nil {
			return nil, err
		}
		dias := make(map[uint][]int, len(rutinas))
		for _, fila := range filas {
			dias[fila.RutinaID] = append(dias[fila.RutinaID], fila.Dia)
		}
		for i := range rutinas {
			for _, dia := range dias[rutinas[i].ID] {
				if dia <= rutinas[i].DiasSemana {
					rutinas[i].DiasConEjercicios = append(rutinas[i].DiasConEjercicios, dia)
				}
			}
		}
	}
	return rutinas, nil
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

func (r *Rutinas) AplicarPropuestaRutina(ctx context.Context, actor dominio.Actor, clienteID uint, rutina *dominio.Rutina, asignaciones []dominio.RutinaEjercicio) error {
	if clienteID == 0 || (!actorValido(actor, dominio.RolEntrenador) && !actorValido(actor, dominio.RolCliente)) {
		return dominio.ErrPermisoDenegado
	}
	if actor.Rol == dominio.RolCliente && actor.ClienteID != clienteID {
		return dominio.ErrPermisoDenegado
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cliente dominio.Cliente
		consultaCliente := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", clienteID)
		switch actor.Rol {
		case dominio.RolCliente:
			consultaCliente = consultaCliente.Where("modalidad_entrenamiento = ?", dominio.ModalidadAutonoma)
		case dominio.RolEntrenador:
			consultaCliente = consultaCliente.Where(
				"entrenador_id = ? AND modalidad_entrenamiento = ?",
				actor.EntrenadorID, dominio.ModalidadGuiada,
			)
		default:
			return dominio.ErrPermisoDenegado
		}
		err := consultaCliente.First(&cliente).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrPermisoDenegado
		}
		if err != nil {
			return err
		}

		idsUnicos := make(map[uint]struct{}, len(asignaciones))
		for i := range asignaciones {
			idsUnicos[asignaciones[i].EjercicioID] = struct{}{}
		}
		ids := make([]uint, 0, len(idsUnicos))
		for id := range idsUnicos {
			ids = append(ids, id)
		}
		var cantidad int64
		if err := tx.Model(&dominio.Ejercicio{}).Where("id IN ? AND cliente_propietario_id IS NULL", ids).Count(&cantidad).Error; err != nil {
			return err
		}
		if cantidad != int64(len(ids)) {
			return dominio.ErrEjercicioInvalido
		}

		rutina.ClienteID = cliente.ID
		if actor.Rol == dominio.RolEntrenador {
			rutina.EntrenadorAutorID = &actor.EntrenadorID
		}
		if err := tx.Create(rutina).Error; err != nil {
			return err
		}
		for i := range asignaciones {
			asignaciones[i].RutinaID = rutina.ID
			if err := tx.Omit("Ejercicio").Create(&asignaciones[i]).Error; err != nil {
				return err
			}
		}
		return tx.Preload("Cliente").First(rutina, rutina.ID).Error
	})
}

func (r *Rutinas) CrearRutinaAutonoma(ctx context.Context, actor dominio.Actor, rutina *dominio.Rutina) error {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.ErrPermisoDenegado
	}
	if rutina.ClienteID != actor.ClienteID {
		return dominio.ErrPermisoDenegado
	}
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cliente dominio.Cliente
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND modalidad_entrenamiento = ?", actor.ClienteID, dominio.ModalidadAutonoma).
			First(&cliente).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dominio.ErrPermisoDenegado
		}
		if err != nil {
			return err
		}
		return tx.Create(rutina).Error
	})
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
		Where("EXISTS (SELECT 1 FROM clientes WHERE clientes.id = ? AND clientes.entrenador_id = ? AND clientes.modalidad_entrenamiento = ? AND clientes.deleted_at IS NULL)",
			cambios.ClienteID, actor.EntrenadorID, dominio.ModalidadGuiada).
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
			Where("entrenador_id = ? AND modalidad_entrenamiento = ?", actor.EntrenadorID, dominio.ModalidadGuiada)
		return query.Where("rutinas.cliente_id IN (?) AND rutinas.entrenador_autor_id = ?", clientes, actor.EntrenadorID)
	default:
		return query.Where("1 = 0")
	}
}

func (r *Rutinas) clienteDelEntrenador(ctx context.Context, entrenadorID, clienteID uint) error {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).
		Where("id = ? AND entrenador_id = ? AND modalidad_entrenamiento = ?", clienteID, entrenadorID, dominio.ModalidadGuiada).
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
