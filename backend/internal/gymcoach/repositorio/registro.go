package repositorio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

// Registro persiste eventos del embudo y cuentas nuevas en PostgreSQL mediante GORM.
type Registro struct {
	DB *gorm.DB
}

func (r *Registro) RegistrarLlegada(ctx context.Context, visitanteID, origen, cupon string, ahora time.Time) (dominio.EventoEmbudo, error) {
	if visitanteID == "" {
		visitanteID = fmt.Sprintf("vis-%d", ahora.UnixNano())
	}
	var existente dominio.EventoEmbudo
	err := r.DB.WithContext(ctx).Where("visitante_id = ?", visitanteID).First(&existente).Error
	if err == nil {
		if cupon != "" && existente.Cupon == "" {
			existente.Cupon = cupon
			existente.Origen = origen
			_ = r.DB.WithContext(ctx).Save(&existente).Error
		}
		return existente, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.EventoEmbudo{}, err
	}
	evento := dominio.EventoEmbudo{
		VisitanteID:  visitanteID,
		Origen:       origen,
		Cupon:        cupon,
		FechaLlegada: ahora,
	}
	if err := r.DB.WithContext(ctx).Create(&evento).Error; err != nil {
		return dominio.EventoEmbudo{}, err
	}
	return evento, nil
}

func (r *Registro) RegistrarClienteYUsuario(ctx context.Context, cliente *dominio.Cliente, usuario *sesion.Usuario, evento dominio.EventoEmbudo) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validarRegistroDisponible(tx, usuario.Nombre, cliente.Correo); err != nil {
			return err
		}

		var entrenador dominio.Entrenador
		err := tx.Order("id ASC").First(&entrenador).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			entrenador = dominio.Entrenador{
				Nombre: "Entrenador principal",
				Correo: "entrenador@example.test",
			}
			if err := tx.Create(&entrenador).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		cliente.EntrenadorID = entrenador.ID
		cliente.ModalidadEntrenamiento = dominio.ModalidadAutonoma
		if err := tx.Create(cliente).Error; err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return dominio.ErrUsuarioDuplicado
			}
			return err
		}

		clienteID := cliente.ID
		usuario.ClienteID = &clienteID
		if err := tx.Create(usuario).Error; err != nil {
			return errorDeRegistro(err)
		}

		return vincularEventoRegistro(tx, usuario.ID, &clienteID, evento)
	})
}

func (r *Registro) RegistrarEntrenadorYUsuario(ctx context.Context, entrenador *dominio.Entrenador, usuario *sesion.Usuario, evento dominio.EventoEmbudo) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validarRegistroDisponible(tx, usuario.Nombre, entrenador.Correo); err != nil {
			return err
		}
		if err := tx.Create(entrenador).Error; err != nil {
			return errorDeRegistro(err)
		}

		entrenadorID := entrenador.ID
		usuario.EntrenadorID = &entrenadorID
		if err := tx.Create(usuario).Error; err != nil {
			return errorDeRegistro(err)
		}
		return vincularEventoRegistro(tx, usuario.ID, nil, evento)
	})
}

func validarRegistroDisponible(tx *gorm.DB, nombreUsuario, correo string) error {
	var usuario sesion.Usuario
	if err := tx.Where("nombre = ?", nombreUsuario).First(&usuario).Error; err == nil {
		return dominio.ErrUsuarioDuplicado
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	var cliente dominio.Cliente
	if err := tx.Where("correo = ?", correo).First(&cliente).Error; err == nil {
		return dominio.ErrUsuarioDuplicado
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	var entrenador dominio.Entrenador
	if err := tx.Where("correo = ?", correo).First(&entrenador).Error; err == nil {
		return dominio.ErrUsuarioDuplicado
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func errorDeRegistro(err error) error {
	if strings.Contains(strings.ToLower(err.Error()), "unique") {
		return dominio.ErrUsuarioDuplicado
	}
	return err
}

func vincularEventoRegistro(tx *gorm.DB, usuarioID uint, clienteID *uint, evento dominio.EventoEmbudo) error {
	if evento.VisitanteID != "" {
		var previo dominio.EventoEmbudo
		err := tx.Where("visitante_id = ?", evento.VisitanteID).First(&previo).Error
		if err == nil {
			previo.UsuarioID = &usuarioID
			previo.ClienteID = clienteID
			previo.AceptaContacto = evento.AceptaContacto
			previo.CorreoContacto = evento.CorreoContacto
			previo.FechaRegistro = evento.FechaRegistro
			if previo.Cupon == "" && evento.Cupon != "" {
				previo.Cupon = evento.Cupon
				previo.Origen = evento.Origen
			}
			return tx.Save(&previo).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}

	if evento.VisitanteID == "" {
		evento.VisitanteID = fmt.Sprintf("reg-%d-%d", usuarioID, time.Now().UnixNano())
	}
	evento.UsuarioID = &usuarioID
	evento.ClienteID = clienteID
	return tx.Create(&evento).Error
}

func (r *Registro) MarcarEmbudoCompletado(ctx context.Context, clienteID uint, ahora time.Time) error {
	return r.DB.WithContext(ctx).Model(&dominio.EventoEmbudo{}).
		Where("cliente_id = ? AND cupon <> '' AND fecha_completado IS NULL", clienteID).
		Update("fecha_completado", ahora).Error
}
