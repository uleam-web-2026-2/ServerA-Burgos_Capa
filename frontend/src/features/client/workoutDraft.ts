import type { Ejercicio } from '../../services/api'

export interface SessionSet {
  rutina_ejercicio_id: number
  numero_serie: number
  repeticiones: number
  peso_kg: number
  rpe: number
  ejercicio_realizado_id?: number
}

export interface WorkoutDraft {
  key: string
  routineId: number
  day: number
  startedAt: number
  activeId: number
  restUntil: number
  sets: SessionSet[]
  alternatives?: Record<number, Ejercicio>
}

export function workoutKey(userId: number) {
  return `gymcoach-active-workout:${userId}`
}

function newWorkoutKey() {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
}

export function readDraft(userId: number): WorkoutDraft | null {
  try {
    const value = JSON.parse(sessionStorage.getItem(workoutKey(userId)) ?? 'null') as WorkoutDraft | null
    return value && typeof value.key === 'string' && Number.isInteger(value.routineId) &&
      Number.isFinite(value.startedAt) && Array.isArray(value.sets) ? value : null
  } catch {
    return null
  }
}

export function startWorkout(userId: number, routineId: number, day: number, activeId = 0): WorkoutDraft {
  const existing = readDraft(userId)
  if (existing) return existing
  const draft: WorkoutDraft = {
    key: newWorkoutKey(), routineId, day, activeId, startedAt: Date.now(), restUntil: 0, sets: [],
  }
  sessionStorage.setItem(workoutKey(userId), JSON.stringify(draft))
  return draft
}
