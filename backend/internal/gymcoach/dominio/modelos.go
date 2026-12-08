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
	Nombre                 string     `json:"nombre" gorm:"not null"`
	Correo                 string     `json:"correo" gorm:"uniqueIndex;not null"`
	Objetivo               string     `json:"objetivo" gorm:"not null"`
	ModalidadEntrenamiento string     `json:"modalidad_entrenamiento" gorm:"not null;default:guiado;check:modalidad_entrenamiento IN ('guiado', 'autonomo')"`
	EntrenadorID           uint       `json:"entrenador_id" gorm:"not null"`
	Entrenador             Entrenador `json:"entrenador,omitempty" gorm:"foreignKey:EntrenadorID"`
	Rutinas                []Rutina   `json:"rutinas,omitempty" gorm:"foreignKey:ClienteID"`
}

const (
	ModalidadGuiada   = "guiado"
	ModalidadAutonoma = "autonomo"
)

type Rutina struct {
	BaseModel
	DiasConEjercicios []int       `json:"-" gorm:"-"`
	EntrenadorAutorID *uint       `json:"-" gorm:"index"`
	EntrenadorAutor   *Entrenador `json:"-" gorm:"foreignKey:EntrenadorAutorID"`
	Titulo            string      `json:"titulo" gorm:"not null"`
	Descripcion       string      `json:"descripcion" gorm:"not null"`
	DiasSemana        int         `json:"dias_semana" gorm:"not null"`
	Estado            string      `json:"estado" gorm:"not null;default:pendiente"`
	ClienteID         uint        `json:"cliente_id" gorm:"not null"`
	Cliente           Cliente     `json:"cliente,omitempty" gorm:"foreignKey:ClienteID"`
}

// Ejercicio es el catálogo que el entrenador utiliza para diseñar rutinas.
type Ejercicio struct {
	BaseModel
	Equipo               string   `json:"equipo,omitempty" gorm:"size:160"`
	ClientePropietarioID *uint    `json:"-" gorm:"index"`
	ClientePropietario   *Cliente `json:"-" gorm:"foreignKey:ClientePropietarioID"`
	Nombre               string   `json:"nombre" gorm:"not null"`
	Descripcion          string   `json:"descripcion" gorm:"not null"`
	Categoria            string   `json:"categoria" gorm:"not null"`
	Nivel                string   `json:"nivel" gorm:"not null;default:principiante;check:nivel IN ('principiante', 'intermedio', 'avanzado')"`
	VideoURL             string   `json:"video_url"`
	Guia                 string   `json:"guia" gorm:"not null"`
	Fuente               *string  `json:"fuente,omitempty" gorm:"uniqueIndex:idx_ejercicios_fuente_id"`
	FuenteID             *string  `json:"fuente_id,omitempty" gorm:"uniqueIndex:idx_ejercicios_fuente_id"`
	Licencia             string   `json:"licencia,omitempty"`
	AutorFuente          string   `json:"autor_fuente,omitempty"`
	URLLicencia          string   `json:"url_licencia,omitempty"`
	URLFuente            string   `json:"url_fuente,omitempty"`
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
	EjercicioRealizadoID *uint                     `json:"ejercicio_realizado_id,omitempty" gorm:"index"`
	EjercicioRealizado   *Ejercicio                `json:"-" gorm:"foreignKey:EjercicioRealizadoID"`
	EjercicioID          uint                      `json:"ejercicio_id,omitempty" gorm:"-"`
	EjercicioNombre      string                    `json:"ejercicio_nombre,omitempty" gorm:"-"`
	SesionID             *uint                     `json:"sesion_id,omitempty" gorm:"index"`
	NumeroSerie          *int                      `json:"numero_serie,omitempty" gorm:"check:numero_serie BETWEEN 1 AND 100"`
	RutinaEjercicioID    uint                      `json:"rutina_ejercicio_id" gorm:"not null"`
	RutinaEjercicio      RutinaEjercicio           `json:"-" gorm:"foreignKey:RutinaEjercicioID"`
	ClienteID            uint                      `json:"cliente_id" gorm:"not null"`
	Cliente              Cliente                   `json:"-" gorm:"foreignKey:ClienteID"`
	SeriesCompletadas    int                       `json:"series_completadas" gorm:"not null;check:series_completadas >= 0"`
	Repeticiones         int                       `json:"repeticiones" gorm:"not null;check:repeticiones >= 0"`
	PesoKg               float64                   `json:"peso_kg" gorm:"not null;check:peso_kg >= 0"`
	RPE                  int                       `json:"rpe" gorm:"not null;check:rpe BETWEEN 1 AND 10"`
	Sensacion            string                    `json:"sensacion"`
	Notas                string                    `json:"notas"`
	Comentarios          []ComentarioEntrenamiento `json:"comentarios,omitempty" gorm:"foreignKey:ResultadoEntrenamientoID"`
}

type PerfilBienestar struct {
	BaseModel
	ClienteID                 uint        `json:"cliente_id" gorm:"not null;uniqueIndex"`
	Cliente                   Cliente     `json:"-" gorm:"foreignKey:ClienteID"`
	ModalidadEntrenamiento    string      `json:"modalidad_entrenamiento" gorm:"not null;default:guiado;check:modalidad_entrenamiento IN ('guiado', 'autonomo')"`
	EntrenadorID              *uint       `json:"entrenador_id,omitempty"`
	Entrenador                *Entrenador `json:"-" gorm:"foreignKey:EntrenadorID"`
	EstaturaCm                float64     `json:"estatura_cm" gorm:"not null;check:estatura_cm > 0 AND estatura_cm <= 250"`
	Objetivo                  string      `json:"objetivo" gorm:"not null;size:300"`
	CompartirEntrenador       bool        `json:"compartir_entrenador" gorm:"not null;default:false"`
	ConsentimientoCompartirEn *time.Time  `json:"consentimiento_compartir_en,omitempty"`
}

type MedicionCorporal struct {
	BaseModel
	ClienteID      uint     `json:"cliente_id" gorm:"not null;index"`
	Cliente        Cliente  `json:"-" gorm:"foreignKey:ClienteID"`
	PesoKg         float64  `json:"peso_kg" gorm:"not null;check:peso_kg > 0 AND peso_kg <= 500"`
	GrasaCorporal  *float64 `json:"grasa_corporal_pct,omitempty" gorm:"column:grasa_corporal_pct;check:grasa_corporal_pct IS NULL OR (grasa_corporal_pct >= 0 AND grasa_corporal_pct <= 100)"`
	MasaMuscularKg *float64 `json:"masa_muscular_kg,omitempty" gorm:"check:masa_muscular_kg IS NULL OR (masa_muscular_kg >= 0 AND masa_muscular_kg <= 300)"`
	CinturaCm      *float64 `json:"cintura_cm,omitempty" gorm:"check:cintura_cm IS NULL OR (cintura_cm > 0 AND cintura_cm <= 300)"`
}

type RegistroAlimentacion struct {
	BaseModel
	ClienteID      uint      `json:"cliente_id" gorm:"not null;index"`
	Cliente        Cliente   `json:"-" gorm:"foreignKey:ClienteID"`
	Nombre         string    `json:"nombre" gorm:"not null;size:200"`
	Marca          string    `json:"marca,omitempty" gorm:"size:200"`
	CodigoProducto string    `json:"codigo_producto,omitempty" gorm:"size:32"`
	CantidadGramos float64   `json:"cantidad_gramos" gorm:"not null;check:cantidad_gramos > 0 AND cantidad_gramos <= 5000"`
	CaloriasKcal   float64   `json:"calorias_kcal" gorm:"not null;check:calorias_kcal >= 0 AND calorias_kcal <= 10000"`
	ProteinaG      float64   `json:"proteina_g" gorm:"not null;check:proteina_g >= 0 AND proteina_g <= 1000"`
	CarbohidratosG float64   `json:"carbohidratos_g" gorm:"not null;check:carbohidratos_g >= 0 AND carbohidratos_g <= 1000"`
	GrasaG         float64   `json:"grasa_g" gorm:"not null;check:grasa_g >= 0 AND grasa_g <= 1000"`
	ConsumidoEn    time.Time `json:"consumido_en" gorm:"not null;index"`
	Fuente         string    `json:"fuente" gorm:"not null;default:manual"`
}

type SesionEntrenamiento struct {
	BaseModel
	ClienteID         uint                     `json:"cliente_id" gorm:"not null;index;uniqueIndex:idx_sesiones_cliente_clave"`
	Cliente           Cliente                  `json:"-" gorm:"foreignKey:ClienteID"`
	RutinaID          *uint                    `json:"rutina_id,omitempty" gorm:"index"`
	Rutina            *Rutina                  `json:"-" gorm:"foreignKey:RutinaID"`
	RutinaTitulo      string                   `json:"rutina_titulo,omitempty"`
	Dia               *int                     `json:"dia,omitempty" gorm:"check:dia BETWEEN 1 AND 7"`
	ClaveRegistro     *string                  `json:"-" gorm:"size:80;uniqueIndex:idx_sesiones_cliente_clave"`
	DuracionMinutos   int                      `json:"duracion_minutos" gorm:"not null;check:duracion_minutos BETWEEN 1 AND 600"`
	CaloriasEstimadas *float64                 `json:"calorias_estimadas,omitempty" gorm:"check:calorias_estimadas IS NULL OR calorias_estimadas >= 0"`
	CompletadaEn      time.Time                `json:"completada_en" gorm:"not null;index"`
	SeriesRegistradas []ResultadoEntrenamiento `json:"series_registradas,omitempty" gorm:"foreignKey:SesionID"`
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

func (PerfilBienestar) TableName() string {
	return "perfiles_bienestar"
}

func (MedicionCorporal) TableName() string {
	return "mediciones_corporales"
}

func (RegistroAlimentacion) TableName() string {
	return "registros_alimentacion"
}

func (SesionEntrenamiento) TableName() string {
	return "sesiones_entrenamiento"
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
