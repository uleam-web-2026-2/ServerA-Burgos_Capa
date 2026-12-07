package repositorio

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

// Usuarios persiste y consulta credenciales de sesión en PostgreSQL mediante GORM.
type Usuarios struct {
	DB *gorm.DB
}

func (r *Usuarios) BuscarPorNombre(ctx context.Context, nombre string) (sesion.Usuario, error) {
	var u sesion.Usuario
	err := r.DB.WithContext(ctx).Where("nombre = ?", nombre).Limit(1).Find(&u).Error
	return u, err
}

// Sembrar crea credenciales locales de demostración vinculadas a perfiles.
// No modifica contraseñas de cuentas existentes.
func Sembrar(db *gorm.DB) error {
	ejemplos := []struct {
		nombre, rol, clave, clienteCorreo, entrenadorCorreo string
	}{
		{"ana", sesion.RolCliente, "ana-2026", "daniela@example.test", ""},
		{"luis", sesion.RolEntrenador, "luis-2026", "", "entrenador@example.test"},
		{"Daniela Vera", sesion.RolCliente, "daniela-2026", "daniela@example.test", ""},
		{"Luis Mera", sesion.RolCliente, "luis-cliente-2026", "luis@example.test", ""},
	}
	for _, e := range ejemplos {
		var clienteID, entrenadorID *uint
		if e.clienteCorreo != "" {
			var perfil struct{ ID uint }
			if err := db.Table("clientes").Select("id").Where("correo = ?", e.clienteCorreo).Take(&perfil).Error; err != nil {
				return err
			}
			clienteID = &perfil.ID
		}
		if e.entrenadorCorreo != "" {
			var perfil struct{ ID uint }
			if err := db.Table("entrenadores").Select("id").Where("correo = ?", e.entrenadorCorreo).Take(&perfil).Error; err != nil {
				return err
			}
			entrenadorID = &perfil.ID
		}

		var u sesion.Usuario
		err := db.Where("nombre = ?", e.nombre).Take(&u).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resumen, hashErr := bcrypt.GenerateFromPassword([]byte(e.clave), bcrypt.DefaultCost)
			if hashErr != nil {
				return hashErr
			}
			u = sesion.Usuario{Nombre: e.nombre, Rol: e.rol, ClaveHash: string(resumen)}
		}
		u.Rol, u.ClienteID, u.EntrenadorID = e.rol, clienteID, entrenadorID
		if err := db.Save(&u).Error; err != nil {
			return err
		}
	}
	return nil
}
