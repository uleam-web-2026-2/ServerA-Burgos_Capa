package repositorio

import (
	"context"
	"errors"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Bienestar struct {
	DB *gorm.DB
}

func (r *Bienestar) ObtenerPerfil(ctx context.Context, clienteID uint) (dominio.PerfilBienestar, error) {
	var perfil dominio.PerfilBienestar
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).First(&perfil).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dominio.PerfilBienestar{}, nil
	}
	return perfil, err
}

func (r *Bienestar) GuardarPerfil(ctx context.Context, perfil dominio.PerfilBienestar) (dominio.PerfilBienestar, error) {
	err := r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "cliente_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"estatura_cm", "objetivo", "compartir_entrenador", "consentimiento_compartir_en", "updated_at",
		}),
	}).Create(&perfil).Error
	if err != nil {
		return dominio.PerfilBienestar{}, err
	}
	return r.ObtenerPerfil(ctx, perfil.ClienteID)
}

func (r *Bienestar) ListarMediciones(ctx context.Context, clienteID uint) ([]dominio.MedicionCorporal, error) {
	var mediciones []dominio.MedicionCorporal
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).
		Order("created_at DESC, id DESC").Limit(100).Find(&mediciones).Error
	return mediciones, err
}

func (r *Bienestar) RegistrarMedicion(ctx context.Context, medicion dominio.MedicionCorporal) (dominio.MedicionCorporal, error) {
	err := r.DB.WithContext(ctx).Create(&medicion).Error
	return medicion, err
}

func (r *Bienestar) ListarAlimentacion(ctx context.Context, clienteID uint) ([]dominio.RegistroAlimentacion, error) {
	var registros []dominio.RegistroAlimentacion
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).
		Order("consumido_en DESC, id DESC").Limit(100).Find(&registros).Error
	return registros, err
}

func (r *Bienestar) RegistrarAlimentacion(ctx context.Context, registro dominio.RegistroAlimentacion) (dominio.RegistroAlimentacion, error) {
	err := r.DB.WithContext(ctx).Create(&registro).Error
	return registro, err
}

func (r *Bienestar) ListarSesiones(ctx context.Context, clienteID uint) ([]dominio.SesionEntrenamiento, error) {
	var sesiones []dominio.SesionEntrenamiento
	err := r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).
		Order("completada_en DESC, id DESC").Limit(100).Find(&sesiones).Error
	return sesiones, err
}

func (r *Bienestar) RegistrarSesion(ctx context.Context, clienteID uint, sesion dominio.SesionEntrenamiento) (dominio.SesionEntrenamiento, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if sesion.RutinaID != nil {
			var rutina dominio.Rutina
			err := tx.Where("id = ? AND cliente_id = ?", *sesion.RutinaID, clienteID).
				First(&rutina).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return dominio.ErrRutinaNoEncontrada
			}
			if err != nil {
				return err
			}
		}

		var medicion dominio.MedicionCorporal
		err := tx.Where("cliente_id = ?", clienteID).Order("created_at DESC, id DESC").First(&medicion).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil {
			const esfuerzoModeradoMET = 5.0
			calorias := esfuerzoModeradoMET * 3.5 * medicion.PesoKg / 200 * float64(sesion.DuracionMinutos)
			sesion.CaloriasEstimadas = &calorias
		}
		sesion.CompletadaEn = time.Now().UTC()
		return tx.Create(&sesion).Error
	})
	return sesion, err
}

func (r *Bienestar) BienestarCompartido(ctx context.Context, entrenadorID, clienteID uint) (aplicacion.DatosBienestarCompartidos, error) {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).
		Where("id = ? AND entrenador_id = ?", clienteID, entrenadorID).
		First(&cliente).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return aplicacion.DatosBienestarCompartidos{}, dominio.ErrPermisoDenegado
	}
	if err != nil {
		return aplicacion.DatosBienestarCompartidos{}, err
	}

	var perfil dominio.PerfilBienestar
	err = r.DB.WithContext(ctx).
		Where("cliente_id = ? AND compartir_entrenador = ?", clienteID, true).
		First(&perfil).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return aplicacion.DatosBienestarCompartidos{}, dominio.ErrPermisoDenegado
	}
	if err != nil {
		return aplicacion.DatosBienestarCompartidos{}, err
	}

	var mediciones []dominio.MedicionCorporal
	err = r.DB.WithContext(ctx).Where("cliente_id = ?", clienteID).
		Order("created_at DESC, id DESC").Limit(100).Find(&mediciones).Error
	if err != nil {
		return aplicacion.DatosBienestarCompartidos{}, err
	}
	return aplicacion.DatosBienestarCompartidos{Perfil: perfil, Mediciones: mediciones}, nil
}

var _ aplicacion.RepositorioBienestar = (*Bienestar)(nil)
