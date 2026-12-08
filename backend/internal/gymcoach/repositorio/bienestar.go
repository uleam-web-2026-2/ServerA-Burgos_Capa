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
		var cliente dominio.Cliente
		if err := r.DB.WithContext(ctx).First(&cliente, clienteID).Error; err != nil {
			return dominio.PerfilBienestar{}, err
		}
		perfil.ClienteID = clienteID
		perfil.ModalidadEntrenamiento = cliente.ModalidadEntrenamiento
		perfil.Objetivo = cliente.Objetivo
		if cliente.ModalidadEntrenamiento == dominio.ModalidadGuiada {
			entrenadorID := cliente.EntrenadorID
			perfil.EntrenadorID = &entrenadorID
		}
		return perfil, nil
	}
	if err != nil {
		return dominio.PerfilBienestar{}, err
	}
	var cliente dominio.Cliente
	if err := r.DB.WithContext(ctx).First(&cliente, clienteID).Error; err != nil {
		return dominio.PerfilBienestar{}, err
	}
	perfil.ModalidadEntrenamiento = cliente.ModalidadEntrenamiento
	perfil.EntrenadorID = nil
	if cliente.ModalidadEntrenamiento == dominio.ModalidadGuiada {
		entrenadorID := cliente.EntrenadorID
		perfil.EntrenadorID = &entrenadorID
	}
	return perfil, nil
}

func (r *Bienestar) GuardarPerfil(ctx context.Context, perfil dominio.PerfilBienestar) (dominio.PerfilBienestar, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cliente dominio.Cliente
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&cliente, perfil.ClienteID).Error; err != nil {
			return err
		}
		actualizaciones := map[string]any{
			"modalidad_entrenamiento": perfil.ModalidadEntrenamiento,
		}
		if perfil.ModalidadEntrenamiento == dominio.ModalidadGuiada {
			if perfil.EntrenadorID == nil {
				return dominio.ErrEntrenadorInvalido
			}
			var entrenador dominio.Entrenador
			if err := tx.First(&entrenador, *perfil.EntrenadorID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
				return dominio.ErrEntrenadorInvalido
			} else if err != nil {
				return err
			}
			actualizaciones["entrenador_id"] = *perfil.EntrenadorID
		}
		if err := tx.Model(&cliente).Updates(actualizaciones).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "cliente_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"modalidad_entrenamiento", "entrenador_id", "estatura_cm", "objetivo",
				"compartir_entrenador", "consentimiento_compartir_en", "updated_at",
			}),
		}).Create(&perfil).Error
	})
	if err != nil {
		return dominio.PerfilBienestar{}, err
	}
	return r.ObtenerPerfil(ctx, perfil.ClienteID)
}

func (r *Bienestar) CambiarModalidad(ctx context.Context, clienteID uint, entrada aplicacion.ModalidadEntrada) (dominio.PerfilBienestar, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cliente dominio.Cliente
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&cliente, clienteID).Error; err != nil {
			return err
		}
		cambios := map[string]any{"modalidad_entrenamiento": entrada.ModalidadEntrenamiento}
		var entrenadorID *uint
		if entrada.ModalidadEntrenamiento == dominio.ModalidadGuiada {
			var entrenador dominio.Entrenador
			if err := entrenadoresConCuenta(tx).First(&entrenador, entrada.EntrenadorID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return dominio.ErrEntrenadorInvalido
				}
				return err
			}
			entrenadorID = &entrenador.ID
			cambios["entrenador_id"] = entrenador.ID
		}
		if cliente.ModalidadEntrenamiento == entrada.ModalidadEntrenamiento &&
			(entrenadorID == nil || cliente.EntrenadorID == *entrenadorID) {
			return nil
		}
		if err := tx.Model(&cliente).Updates(cambios).Error; err != nil {
			return err
		}
		return tx.Model(&dominio.PerfilBienestar{}).Where("cliente_id = ?", clienteID).Updates(map[string]any{
			"modalidad_entrenamiento": entrada.ModalidadEntrenamiento,
			"entrenador_id":           entrenadorID, "compartir_entrenador": false, "consentimiento_compartir_en": nil,
		}).Error
	})
	if err != nil {
		return dominio.PerfilBienestar{}, err
	}
	return r.ObtenerPerfil(ctx, clienteID)
}

func (r *Bienestar) ListarEntrenadores(ctx context.Context) ([]dominio.Entrenador, error) {
	var entrenadores []dominio.Entrenador
	err := entrenadoresConCuenta(r.DB.WithContext(ctx)).Select("id", "nombre").Order("nombre ASC, id ASC").Find(&entrenadores).Error
	return entrenadores, err
}

func entrenadoresConCuenta(query *gorm.DB) *gorm.DB {
	return query.Where("EXISTS (SELECT 1 FROM usuarios u WHERE u.entrenador_id = entrenadores.id AND u.rol = ?)", dominio.RolEntrenador)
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
	sesiones := make([]dominio.SesionEntrenamiento, 0)
	err := r.DB.WithContext(ctx).
		Preload("Rutina", func(q *gorm.DB) *gorm.DB { return q.Unscoped().Select("id", "titulo") }).
		Where("cliente_id = ?", clienteID).
		Order("completada_en DESC, id DESC").Limit(100).Find(&sesiones).Error
	for i := range sesiones {
		if sesiones[i].RutinaTitulo == "" && sesiones[i].Rutina != nil {
			sesiones[i].RutinaTitulo = sesiones[i].Rutina.Titulo
		}
	}
	return sesiones, err
}

func (r *Bienestar) RegistrarSesion(ctx context.Context, clienteID uint, sesion dominio.SesionEntrenamiento) (dominio.SesionEntrenamiento, error) {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if sesion.ClaveRegistro != nil {
			var cliente dominio.Cliente
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&cliente, clienteID).Error; err != nil {
				return err
			}
			var anterior dominio.SesionEntrenamiento
			err := tx.Preload("SeriesRegistradas").Where("cliente_id = ? AND clave_registro = ?", clienteID, *sesion.ClaveRegistro).First(&anterior).Error
			if err == nil {
				sesion = anterior
				return nil
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		var rutina dominio.Rutina
		if sesion.RutinaID != nil {
			err := tx.Where("id = ? AND cliente_id = ?", *sesion.RutinaID, clienteID).
				First(&rutina).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return dominio.ErrRutinaNoEncontrada
			}
			if err != nil {
				return err
			}
			if sesion.Dia != nil && *sesion.Dia > rutina.DiasSemana {
				return dominio.ErrDiaRutinaInvalido
			}
			sesion.RutinaTitulo = rutina.Titulo
		}
		if len(sesion.SeriesRegistradas) > 0 {
			ids := make([]uint, 0, len(sesion.SeriesRegistradas))
			esperados := make(map[uint]bool)
			for _, serie := range sesion.SeriesRegistradas {
				if !esperados[serie.RutinaEjercicioID] {
					esperados[serie.RutinaEjercicioID] = true
					ids = append(ids, serie.RutinaEjercicioID)
				}
			}
			var disponibles int64
			err := tx.Model(&dominio.RutinaEjercicio{}).
				Where("rutina_id = ? AND dia = ? AND id IN ?", *sesion.RutinaID, *sesion.Dia, ids).
				Count(&disponibles).Error
			if err != nil {
				return err
			}
			if int64(len(ids)) != disponibles {
				return dominio.ErrAsignacionInvalida
			}
			alternativas := make(map[uint]bool)
			for _, serie := range sesion.SeriesRegistradas {
				if serie.EjercicioRealizadoID != nil {
					alternativas[*serie.EjercicioRealizadoID] = true
				}
			}
			if len(alternativas) > 0 {
				idsAlternativos := make([]uint, 0, len(alternativas))
				for id := range alternativas {
					idsAlternativos = append(idsAlternativos, id)
				}
				catalogo := tx.Model(&dominio.Ejercicio{}).Where("id IN ?", idsAlternativos)
				if rutina.EntrenadorAutorID == nil {
					catalogo = catalogo.Where("(cliente_propietario_id IS NULL OR cliente_propietario_id = ?)", clienteID)
				} else {
					catalogo = catalogo.Where("cliente_propietario_id IS NULL")
				}
				if err := catalogo.Count(&disponibles).Error; err != nil {
					return err
				}
				if int64(len(idsAlternativos)) != disponibles {
					return dominio.ErrEjercicioInvalido
				}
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
		if err := tx.Omit("SeriesRegistradas").Create(&sesion).Error; err != nil {
			return err
		}
		if len(sesion.SeriesRegistradas) == 0 {
			return nil
		}
		for i := range sesion.SeriesRegistradas {
			sesion.SeriesRegistradas[i].SesionID = &sesion.ID
		}
		return tx.Create(&sesion.SeriesRegistradas).Error
	})
	return sesion, err
}

func (r *Bienestar) BienestarCompartido(ctx context.Context, entrenadorID, clienteID uint) (aplicacion.DatosBienestarCompartidos, error) {
	var cliente dominio.Cliente
	err := r.DB.WithContext(ctx).
		Where("id = ? AND entrenador_id = ? AND modalidad_entrenamiento = ?", clienteID, entrenadorID, dominio.ModalidadGuiada).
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
