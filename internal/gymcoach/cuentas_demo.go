package gymcoach

import (
	"fmt"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
	"gorm.io/gorm"
)

func VincularCuentasDemo(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		entrenador := Entrenador{
			Nombre: "Entrenador de ejemplo",
			Correo: "entrenador@example.test",
		}
		if err := tx.Where("correo = ?", entrenador.Correo).FirstOrCreate(&entrenador).Error; err != nil {
			return fmt.Errorf("no se pudo preparar el entrenador demo: %w", err)
		}

		clientes := []Cliente{
			{Nombre: "Ana", Correo: "ana@example.test", Objetivo: "Mejorar fuerza general", EntrenadorID: entrenador.ID},
			{Nombre: "Daniela Vera", Correo: "daniela@example.test", Objetivo: "Mejorar fuerza general", EntrenadorID: entrenador.ID},
			{Nombre: "Luis Mera", Correo: "luis@example.test", Objetivo: "Aumentar resistencia", EntrenadorID: entrenador.ID},
		}
		for i := range clientes {
			cliente := &clientes[i]
			if err := tx.Where("correo = ?", cliente.Correo).FirstOrCreate(cliente).Error; err != nil {
				return fmt.Errorf("no se pudo preparar el cliente demo %q: %w", cliente.Nombre, err)
			}
			if cliente.EntrenadorID != entrenador.ID {
				return fmt.Errorf("el cliente demo %q ya pertenece a otro entrenador", cliente.Nombre)
			}
		}
		rutinaAna := Rutina{
			Titulo:      "Movilidad inicial",
			Descripcion: "Rutina de movilidad para la cuenta demo Ana.",
			DiasSemana:  2,
			Estado:      "pendiente",
			ClienteID:   clientes[0].ID,
		}
		if err := tx.Where("titulo = ? AND cliente_id = ?", rutinaAna.Titulo, rutinaAna.ClienteID).
			FirstOrCreate(&rutinaAna).Error; err != nil {
			return fmt.Errorf("no se pudo preparar la rutina demo de Ana: %w", err)
		}

		if err := asociarCuentaDemo(tx, sesion.RolEntrenador, "luis", "entrenadores", entrenador.ID, entrenador.UsuarioID); err != nil {
			return err
		}
		asociaciones := []struct {
			usuario string
			cliente Cliente
		}{
			{usuario: "ana", cliente: clientes[0]},
			{usuario: "Daniela Vera", cliente: clientes[1]},
			{usuario: "Luis Mera", cliente: clientes[2]},
		}
		for _, asociacion := range asociaciones {
			if err := asociarCuentaDemo(tx, sesion.RolCliente, asociacion.usuario, "clientes", asociacion.cliente.ID, asociacion.cliente.UsuarioID); err != nil {
				return err
			}
		}

		if err := asegurarFKUsuario(tx, "entrenadores", "fk_entrenadores_usuario"); err != nil {
			return err
		}
		if err := asegurarFKUsuario(tx, "clientes", "fk_clientes_usuario"); err != nil {
			return err
		}
		return nil
	})
}

func asociarCuentaDemo(db *gorm.DB, rol, nombre, tabla string, perfilID uint, usuarioVinculado *uint) error {
	var usuario sesion.Usuario
	err := db.Where("nombre = ? AND rol = ?", nombre, rol).First(&usuario).Error
	if err != nil {
		return fmt.Errorf("no se encontró la cuenta demo %q con rol %q: %w", nombre, rol, err)
	}
	if usuarioVinculado != nil && *usuarioVinculado != usuario.ID {
		return fmt.Errorf("el perfil demo %q ya está asociado a otra cuenta", nombre)
	}
	if err := db.Table(tabla).Where("id = ?", perfilID).
		Update("usuario_id", usuario.ID).Error; err != nil {
		return fmt.Errorf("no se pudo asociar la cuenta demo %q: %w", nombre, err)
	}
	return nil
}

func asegurarFKUsuario(db *gorm.DB, tabla, nombreConstraint string) error {
	var existe bool
	if err := db.Raw(
		"SELECT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = ? AND conrelid = ?::regclass)",
		nombreConstraint, tabla,
	).Scan(&existe).Error; err != nil {
		return fmt.Errorf("no se pudo verificar la relación de usuarios en %s: %w", tabla, err)
	}
	if existe {
		return nil
	}
	sql := fmt.Sprintf(
		"ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (usuario_id) REFERENCES usuarios(id) ON DELETE SET NULL",
		tabla, nombreConstraint,
	)
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("no se pudo crear la relación de usuarios en %s: %w", tabla, err)
	}
	return nil
}
