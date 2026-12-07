package dominio

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Entrenador struct {
	BaseModel
	Nombre   string    `json:"nombre" gorm:"not null"`
	Correo   string    `json:"correo" gorm:"uniqueIndex;not null"`
	Clientes []Cliente `json:"clientes,omitempty" gorm:"foreignKey:EntrenadorID"`
}

func (Entrenador) TableName() string {
	return "entrenadores"
}

type Cliente struct {
	BaseModel
	Nombre       string     `json:"nombre" gorm:"not null"`
	Correo       string     `json:"correo" gorm:"uniqueIndex;not null"`
	Objetivo     string     `json:"objetivo" gorm:"not null"`
	EntrenadorID uint       `json:"entrenador_id" gorm:"not null"`
	Entrenador   Entrenador `json:"entrenador,omitempty" gorm:"foreignKey:EntrenadorID"`
	Rutinas      []Rutina   `json:"rutinas,omitempty" gorm:"foreignKey:ClienteID"`
}

type Rutina struct {
	BaseModel
	Titulo      string  `json:"titulo" gorm:"not null"`
	Descripcion string  `json:"descripcion" gorm:"not null"`
	DiasSemana  int     `json:"dias_semana" gorm:"not null"`
	Estado      string  `json:"estado" gorm:"not null;default:pendiente"`
	ClienteID   uint    `json:"cliente_id" gorm:"not null"`
	Cliente     Cliente `json:"cliente,omitempty" gorm:"foreignKey:ClienteID"`
}

// Ejercicio es el catálogo que el entrenador utiliza para diseñar rutinas.
type Ejercicio struct {
	BaseModel
	Nombre      string  `json:"nombre" gorm:"not null"`
	Descripcion string  `json:"descripcion" gorm:"not null"`
	Categoria   string  `json:"categoria" gorm:"not null"`
	Nivel       string  `json:"nivel" gorm:"not null;default:principiante;check:nivel IN ('principiante', 'intermedio', 'avanzado')"`
	VideoURL    string  `json:"video_url"`
	Guia        string  `json:"guia" gorm:"not null"`
	Fuente      *string `json:"fuente,omitempty" gorm:"uniqueIndex:idx_ejercicios_fuente_id"`
	FuenteID    *string `json:"fuente_id,omitempty" gorm:"uniqueIndex:idx_ejercicios_fuente_id"`
	Licencia    string  `json:"licencia,omitempty"`
	AutorFuente string  `json:"autor_fuente,omitempty"`
	URLLicencia string  `json:"url_licencia,omitempty"`
	URLFuente   string  `json:"url_fuente,omitempty"`
}

// RutinaEjercicio relaciona un ejercicio con una rutina y sus parámetros prescritos.
type RutinaEjercicio struct {
	BaseModel
	RutinaID     uint      `json:"rutina_id" gorm:"not null;uniqueIndex:idx_rutina_ejercicio_dia"`
	Rutina       Rutina    `json:"-" gorm:"foreignKey:RutinaID"`
	EjercicioID  uint      `json:"ejercicio_id" gorm:"not null;uniqueIndex:idx_rutina_ejercicio_dia"`
	Ejercicio    Ejercicio `json:"ejercicio,omitempty" gorm:"foreignKey:EjercicioID"`
	Dia          int       `json:"dia" gorm:"not null;uniqueIndex:idx_rutina_ejercicio_dia;check:dia BETWEEN 1 AND 7"`
	Series       int       `json:"series" gorm:"not null;check:series > 0"`
	Repeticiones int       `json:"repeticiones" gorm:"not null;check:repeticiones > 0"`
	RangoRPE     string    `json:"rango_rpe" gorm:"not null"`
	DescansoSeg  int       `json:"descanso_seg" gorm:"not null;check:descanso_seg >= 0"`
	Notas        string    `json:"notas"`
}

type PlantillaRutina struct {
	BaseModel
	EntrenadorID uint                       `json:"entrenador_id" gorm:"not null;index"`
	Entrenador   Entrenador                 `json:"-" gorm:"foreignKey:EntrenadorID"`
	Titulo       string                     `json:"titulo" gorm:"not null"`
	Descripcion  string                     `json:"descripcion" gorm:"not null"`
	DiasSemana   int                        `json:"dias_semana" gorm:"not null"`
	Ejercicios   []PlantillaRutinaEjercicio `json:"ejercicios,omitempty" gorm:"foreignKey:PlantillaID"`
}

type PlantillaRutinaEjercicio struct {
	BaseModel
	PlantillaID  uint      `json:"plantilla_id" gorm:"not null;uniqueIndex:idx_plantilla_ejercicio_dia"`
	EjercicioID  uint      `json:"ejercicio_id" gorm:"not null;uniqueIndex:idx_plantilla_ejercicio_dia"`
	Ejercicio    Ejercicio `json:"ejercicio,omitempty" gorm:"foreignKey:EjercicioID"`
	Dia          int       `json:"dia" gorm:"not null;uniqueIndex:idx_plantilla_ejercicio_dia;check:dia BETWEEN 1 AND 7"`
	Series       int       `json:"series" gorm:"not null;check:series > 0"`
	Repeticiones int       `json:"repeticiones" gorm:"not null;check:repeticiones > 0"`
	RangoRPE     string    `json:"rango_rpe" gorm:"not null"`
	DescansoSeg  int       `json:"descanso_seg" gorm:"not null;check:descanso_seg >= 0"`
	Notas        string    `json:"notas"`
}

// ResultadoEntrenamiento registra el trabajo real realizado por el cliente.
type ResultadoEntrenamiento struct {
	BaseModel
	RutinaEjercicioID uint                      `json:"rutina_ejercicio_id" gorm:"not null"`
	RutinaEjercicio   RutinaEjercicio           `json:"-" gorm:"foreignKey:RutinaEjercicioID"`
	ClienteID         uint                      `json:"cliente_id" gorm:"not null"`
	Cliente           Cliente                   `json:"-" gorm:"foreignKey:ClienteID"`
	SeriesCompletadas int                       `json:"series_completadas" gorm:"not null;check:series_completadas >= 0"`
	Repeticiones      int                       `json:"repeticiones" gorm:"not null;check:repeticiones >= 0"`
	PesoKg            float64                   `json:"peso_kg" gorm:"not null;check:peso_kg >= 0"`
	RPE               int                       `json:"rpe" gorm:"not null;check:rpe BETWEEN 1 AND 10"`
	Sensacion         string                    `json:"sensacion"`
	Notas             string                    `json:"notas"`
	Comentarios       []ComentarioEntrenamiento `json:"comentarios,omitempty" gorm:"foreignKey:ResultadoEntrenamientoID"`
}

type ComentarioEntrenamiento struct {
	BaseModel
	ResultadoEntrenamientoID uint       `json:"resultado_entrenamiento_id" gorm:"not null;index"`
	EntrenadorID             uint       `json:"entrenador_id" gorm:"not null;index"`
	Entrenador               Entrenador `json:"entrenador,omitempty" gorm:"foreignKey:EntrenadorID"`
	Texto                    string     `json:"texto" gorm:"not null;size:2000"`
}

func (Ejercicio) TableName() string {
	return "ejercicios"
}

func (RutinaEjercicio) TableName() string {
	return "rutina_ejercicios"
}

func (ResultadoEntrenamiento) TableName() string {
	return "resultados_entrenamiento"
}

func (PlantillaRutina) TableName() string {
	return "plantillas_rutina"
}

func (PlantillaRutinaEjercicio) TableName() string {
	return "plantillas_rutina_ejercicios"
}

func (ComentarioEntrenamiento) TableName() string {
	return "comentarios_entrenamiento"
}
