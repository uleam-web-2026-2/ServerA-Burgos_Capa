import type { Ejercicio } from '../../services/api'

export function normalizeExerciseText(value: string) {
  return value.toLocaleLowerCase('es').normalize('NFD').replace(/\p{Diacritic}/gu, '').trim()
}

export function exerciseEquipment(exercise: Ejercicio) {
  return (exercise.equipo ?? '').split(/[,;]+/).map((item) => item.trim()).filter(Boolean)
}

export function catalogOptions(items: string[]) {
  return Array.from(new Map(items.filter(Boolean).map((item) => [normalizeExerciseText(item), item])).values())
    .sort((a, b) => a.localeCompare(b, 'es'))
}

export function usesEquipment(exercise: Ejercicio, equipment: string) {
  return !equipment || exerciseEquipment(exercise).some((item) => normalizeExerciseText(item) === normalizeExerciseText(equipment))
}
