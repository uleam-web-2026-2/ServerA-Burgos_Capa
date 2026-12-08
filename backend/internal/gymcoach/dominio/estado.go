package dominio

import (
	"errors"
	"slices"
)

var (
	ErrRutinaNoEncontrada    = errors.New("rutina no encontrada")
	ErrClienteInvalido       = errors.New("cliente no encontrado")
	ErrEstadoModificado      = errors.New("el estado de la rutina fue modificado")
	ErrEntrenadorInvalido    = errors.New("entrenador no encontrado")
	ErrClienteNoGuardado     = errors.New("no se pudo guardar el cliente")
	ErrEjercicioInvalido     = errors.New("ejercicio no encontrado")
	ErrEjercicioNoGuardado   = errors.New("no se pudo guardar el ejercicio")
	ErrEjercicioYaAsignado   = errors.New("el ejercicio ya está asignado a este día")
	ErrAsignacionInvalida    = errors.New("asignación de ejercicio no válida")
	ErrPlantillaNoEncontrada = errors.New("plantilla no encontrada")
	ErrResultadoNoEncontrado = errors.New("resultado no encontrado")
	ErrPermisoDenegado       = errors.New("permiso denegado")
	ErrDiaRutinaInvalido     = errors.New("el día excede la duración de la rutina")
	ErrRutinaNoEditable      = errors.New("la rutina ya no se puede modificar")
)

var EstadosValidos = map[string]bool{
	"pendiente":   true,
	"en_progreso": true,
	"completada":  true,
}

var siguientes = map[string][]string{
	"pendiente":   {"en_progreso"},
	"en_progreso": {"completada"},
	"completada":  {},
}

func EstadoValido(estado string) bool {
	return EstadosValidos[estado]
}

func PuedeTransicionar(de, a string) bool {
	return slices.Contains(siguientes[de], a)
}
