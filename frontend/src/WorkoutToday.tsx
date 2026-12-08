import { useEffect, useState, type FormEvent } from 'react'
import { apiRequest, useApiData, type Ejercicio, type EjercicioRutina, type ResultadoEntrenamiento, type Rutina, type SesionEntrenamiento } from './api'
import { ExerciseGuide } from './ExerciseGuide'
import { catalogOptions, exerciseEquipment, normalizeExerciseText, usesEquipment } from './exerciseCatalog'
import { ConfirmDialog, EmptyState, ErrorState, LoadingState, PageHeading } from './ui'

interface SessionSet {
  rutina_ejercicio_id: number
  numero_serie: number
  repeticiones: number
  peso_kg: number
  rpe: number
  ejercicio_realizado_id?: number
}

interface WorkoutDraft {
  key: string
  routineId: number
  day: number
  startedAt: number
  activeId: number
  restUntil: number
  sets: SessionSet[]
  alternatives?: Record<number, Ejercicio>
}

function workoutTimestamp() {
  return Date.now()
}

function newWorkoutKey() {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
}

function readDraft(storageKey: string): WorkoutDraft | null {
  try {
    const value = JSON.parse(sessionStorage.getItem(storageKey) ?? 'null') as WorkoutDraft | null
    return value && typeof value.key === 'string' && Number.isInteger(value.routineId) &&
      Number.isFinite(value.startedAt) && Array.isArray(value.sets) ? value : null
  } catch {
    return null
  }
}

export function WorkoutToday({ token, userId, initialRoutineId, onRoutines, onProgress, onLibrary }: {
  token: string
  userId: number
  initialRoutineId?: number
  onRoutines: () => void
  onProgress: () => void
  onLibrary: () => void
}) {
  const storageKey = `gymcoach-active-workout:${userId}`
  const [draft, setDraft] = useState(() => readDraft(storageKey))
  const [routineId, setRoutineId] = useState(initialRoutineId ?? 0)
  const [day, setDay] = useState<number>()
  const [saved, setSaved] = useState<SesionEntrenamiento | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [confirmCancel, setConfirmCancel] = useState(false)
  const [now, setNow] = useState(() => Date.now())
  const routines = useApiData<Rutina[]>('/mis/rutinas', token)
  const previous = useApiData<ResultadoEntrenamiento[]>(draft ? '/mi/progreso' : null, token)
  const planList = routines.data ?? []
  const readyPlan = planList.find((routine) => routine.dias_con_ejercicios?.length && routine.estado === 'en_progreso')
    ?? planList.find((routine) => routine.dias_con_ejercicios?.length)
  const selected = planList.find((routine) => routine.id === (draft?.routineId ?? routineId))
    ?? (draft ? undefined : readyPlan ?? planList[0])
  const selectedId = draft?.routineId ?? selected?.id
  const catalog = useApiData<Ejercicio[]>(draft && selected ? selected.entrenador_autor_id ? '/ejercicios' : '/mis/ejercicios' : null, token)
  const exercises = useApiData<EjercicioRutina[]>(selectedId ? `/rutinas/${selectedId}/ejercicios` : null, token)
  const workoutDay = draft?.day ?? day ?? selected?.dias_con_ejercicios?.[0] ?? 1
  const dayExercises = (exercises.data ?? []).filter((item) => item.dia === workoutDay)
  const activeExercise = dayExercises.find((item) => item.id === draft?.activeId) ?? dayExercises[0]
  const alternative = activeExercise ? draft?.alternatives?.[activeExercise.id] : undefined
  const currentExercise = alternative ?? activeExercise?.ejercicio
  const restSeconds = draft ? Math.max(0, Math.ceil((draft.restUntil - now) / 1000)) : 0
  const elapsed = draft ? Math.max(0, Math.floor((now - draft.startedAt) / 1000)) : 0

  useEffect(() => {
    if (!draft) return
    const timer = window.setInterval(() => setNow(Date.now()), 500)
    return () => window.clearInterval(timer)
  }, [draft])

  function updateDraft(value: WorkoutDraft | null) {
    if (value) sessionStorage.setItem(storageKey, JSON.stringify(value))
    else sessionStorage.removeItem(storageKey)
    setDraft(value)
  }

  function start() {
    if (!selected || !dayExercises.length) return
    const time = workoutTimestamp()
    setNow(time)
    setError('')
    setSaved(null)
    updateDraft({
      key: newWorkoutKey(),
      routineId: selected.id, day: workoutDay, startedAt: time, activeId: dayExercises[0].id, restUntil: 0, sets: [],
    })
  }

  function recordSet(item: EjercicioRutina, details: Omit<SessionSet, 'rutina_ejercicio_id' | 'numero_serie'>) {
    if (!draft || busy) return
    const index = draft.sets.filter((set) => set.rutina_ejercicio_id === item.id).length + 1
    if (index > 100 || draft.sets.length >= 500) {
      setError('Llegaste al límite de series por sesión. Guarda el entrenamiento para continuar.')
      return
    }
    const sets = [...draft.sets, {
      ...details, rutina_ejercicio_id: item.id, numero_serie: index,
      ejercicio_realizado_id: draft.alternatives?.[item.id]?.id,
    }]
    const next = index >= item.series
      ? dayExercises.find((exercise) => sets.filter((set) => set.rutina_ejercicio_id === exercise.id).length < exercise.series)
      : undefined
    const time = workoutTimestamp()
    setNow(time)
    setError('')
    updateDraft({ ...draft, sets, restUntil: time + item.descanso_seg * 1000, activeId: next?.id ?? item.id })
  }

  async function finish() {
    if (!draft?.sets.length || busy) return
    setBusy(true)
    setError('')
    try {
      const result = await apiRequest<SesionEntrenamiento>('/mi/sesiones', {
        token, method: 'POST',
        body: {
          rutina_id: draft.routineId, dia: draft.day, clave_registro: draft.key,
          duracion_minutos: Math.min(600, Math.max(1, Math.ceil((workoutTimestamp() - draft.startedAt) / 60000))),
          series: draft.sets,
        },
      })
      setRoutineId(draft.routineId)
      setDay(draft.day)
      updateDraft(null)
      setSaved(result)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo guardar la sesión. Puedes reintentar.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <PageHeading eyebrow="SESIÓN DE GIMNASIO" title="Entrenar hoy" description="Elige una rutina, registra tus series y guarda el entrenamiento."
        action={<button type="button" className="button button-quiet" onClick={onLibrary}>Biblioteca de ejercicios</button>} />
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {saved && <section className="panel" role="status">
        <h2>Sesión guardada</h2>
        <p>{saved.rutina_titulo} · Día {saved.dia} · {saved.duracion_minutos} min · {saved.series_registradas?.length ?? 0} series</p>
        <button type="button" className="button button-quiet" onClick={onProgress}>Ver historial</button>
      </section>}
      {routines.loading && <LoadingState />}
      {routines.error && <ErrorState error={routines.error} onRetry={routines.reload} />}
      {exercises.error && <ErrorState error={exercises.error} onRetry={exercises.reload} />}
      {!draft && selected && (
        <section className="panel workout-launch">
          <div className="form-grid">
            <label>Rutina
              <select value={selected.id} onChange={(event) => { setRoutineId(Number(event.target.value)); setDay(undefined) }}>
                {planList.map((routine) => <option value={routine.id} key={routine.id}>{routine.titulo}{!routine.dias_con_ejercicios?.length ? ' · Sin ejercicios' : ''}</option>)}
              </select>
            </label>
            <label>Día del plan
              <select value={workoutDay} onChange={(event) => setDay(Number(event.target.value))}>
                {Array.from({ length: selected.dias_semana }, (_, i) => <option key={i + 1} value={i + 1}>Día {i + 1}{selected.dias_con_ejercicios?.includes(i + 1) ? '' : ' · Sin ejercicios'}</option>)}
              </select>
            </label>
          </div>
          {exercises.loading ? <LoadingState label="Cargando ejercicios…" /> : (
            <ul className="workout-preview">
              {dayExercises.map((item) => <li key={item.id}><strong>{item.ejercicio?.nombre ?? 'Ejercicio del plan'}</strong><span>{item.series} × {item.repeticiones}</span></li>)}
            </ul>
          )}
          {!exercises.loading && !exercises.error && !dayExercises.length && <p className="muted-copy">Este día todavía no tiene ejercicios. Puedes elegir otro día o abrir la rutina.</p>}
          <div className="card-actions">
            <button type="button" className="button button-primary" disabled={exercises.loading || !dayExercises.length} onClick={start}>Empezar entrenamiento</button>
            <button type="button" className="button button-quiet" onClick={onRoutines}>Abrir mis rutinas</button>
          </div>
        </section>
      )}
      {!draft && !selected && !routines.loading && !routines.error && (
        <EmptyState title="Necesitas una rutina para entrenar" description="Crea un plan, usa el asistente o abre un plan asignado por tu entrenador." action={<button type="button" className="button button-primary" onClick={onRoutines}>Ir a Mis rutinas</button>} />
      )}
      {draft && <section className="panel workout-active">
        <div className="workout-session-heading">
          <div><h2>{selected?.titulo ?? 'Entrenamiento en curso'}</h2><p>Día {draft.day} · {draft.sets.length} series registradas</p></div>
          <strong aria-label="Tiempo de entrenamiento">{workoutClock(elapsed)}</strong>
        </div>
        {restSeconds > 0 && <div className="workout-rest-status">
          <span>Descanso <strong>{workoutClock(restSeconds)}</strong></span>
          <button type="button" className="button button-quiet button-small" disabled={busy} onClick={() => updateDraft({ ...draft, restUntil: 0 })}>Saltar descanso</button>
        </div>}
        <div className="day-tabs" aria-label="Ejercicios de la sesión">
          {dayExercises.map((item) => {
            const count = draft.sets.filter((set) => set.rutina_ejercicio_id === item.id).length
            return <button type="button" key={item.id} className={`day-tab ${activeExercise?.id === item.id ? 'day-tab-active' : ''}`} aria-pressed={activeExercise?.id === item.id} disabled={busy} onClick={() => updateDraft({ ...draft, activeId: item.id })}>
              {item.ejercicio?.nombre ?? 'Ejercicio'} · {count}/{item.series}
            </button>
          })}
        </div>
        {activeExercise?.ejercicio && <WorkoutAlternatives key={activeExercise.id} planned={activeExercise.ejercicio}
          matches={catalog.data ?? []} busy={busy || catalog.loading} catalogError={catalog.error}
          chosen={alternative} onRetry={catalog.reload} onSelect={(exercise) => {
            const alternatives = { ...draft.alternatives }
            if (exercise) alternatives[activeExercise.id] = exercise
            else delete alternatives[activeExercise.id]
            updateDraft({ ...draft, alternatives })
          }} />}
        {activeExercise && <WorkoutSetForm
          key={`${activeExercise.id}:${alternative?.id ?? 'plan'}`}
          item={activeExercise}
          alternative={alternative}
          catalog={catalog.data ?? []}
          sets={draft.sets.filter((set) => set.rutina_ejercicio_id === activeExercise.id)}
          previous={previous.data?.find((result) => result.ejercicio_id === (currentExercise?.id ?? activeExercise.ejercicio_id))}
          busy={busy}
          onRecord={(details) => recordSet(activeExercise, details)}
        />}
        <div className="card-actions workout-finish-actions">
          <button type="button" className="button button-primary" disabled={busy || !draft.sets.length} onClick={() => void finish()}>{busy ? 'Guardando…' : 'Terminar y guardar'}</button>
          <button type="button" className="button button-quiet" disabled={busy || !draft.sets.length} onClick={() => {
            const last = draft.sets.at(-1)
            if (last) updateDraft({ ...draft, sets: draft.sets.slice(0, -1), activeId: last.rutina_ejercicio_id, restUntil: 0 })
          }}>Deshacer última serie</button>
          <button type="button" className="text-button" disabled={busy} onClick={() => setConfirmCancel(true)}>Descartar sesión</button>
        </div>
      </section>}
      <ConfirmDialog open={confirmCancel} title="Descartar entrenamiento" description="Se perderán las series de este borrador." confirmLabel="Descartar"
        onCancel={() => setConfirmCancel(false)} onConfirm={() => {
          setConfirmCancel(false)
          setError('')
          if (draft) { setRoutineId(draft.routineId); setDay(draft.day) }
          updateDraft(null)
        }}
      />
    </>
  )
}

function WorkoutSetForm({ item, alternative, catalog, sets, previous, busy, onRecord }: {
  item: EjercicioRutina
  alternative?: Ejercicio
  catalog: Ejercicio[]
  sets: SessionSet[]
  previous?: ResultadoEntrenamiento
  busy: boolean
  onRecord: (details: Omit<SessionSet, 'rutina_ejercicio_id' | 'numero_serie'>) => void
}) {
  const last = sets.findLast((set) => set.ejercicio_realizado_id === alternative?.id)
  const exercise = alternative ?? item.ejercicio
  const [weight, setWeight] = useState(String(last?.peso_kg ?? 0))
  const [reps, setReps] = useState(String(last?.repeticiones ?? item.repeticiones))
  const [rpe, setRpe] = useState(String(last?.rpe ?? 7))
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    onRecord({ repeticiones: Number(data.get('repeticiones')), peso_kg: Number(data.get('peso')), rpe: Number(data.get('rpe')) })
  }
  return <div className="workout-set-card">
    <h3>{alternative?.nombre ?? item.ejercicio?.nombre ?? 'Ejercicio del plan'}</h3>
    {alternative && <p className="muted-copy">Alternativa para esta sesión · En el plan: {item.ejercicio?.nombre}</p>}
    <p className="muted-copy">Plan · {item.series} series × {item.repeticiones} repeticiones · {item.descanso_seg} s de descanso</p>
    {exercise && <ExerciseGuide exercise={exercise} />}
    {previous && <div className="workout-rest-status">
      <span>Último registro · {previous.peso_kg} kg · {previous.repeticiones} reps · RPE {previous.rpe}</span>
      <button type="button" className="button button-quiet button-small" disabled={busy} onClick={() => {
        setWeight(String(previous.peso_kg))
        setReps(String(previous.repeticiones))
        setRpe(String(previous.rpe))
      }}>Usar datos anteriores</button>
    </div>}
    <form className="workout-set-grid" onSubmit={submit}>
      <label>Peso (kg)<input type="number" name="peso" inputMode="decimal" min="0" max="1000" step="any" value={weight} onChange={(event) => setWeight(event.target.value)} required /></label>
      <label>Repeticiones<input type="number" name="repeticiones" inputMode="numeric" min="1" max="1000" value={reps} onChange={(event) => setReps(event.target.value)} required /></label>
      <label>Esfuerzo (RPE)<input type="number" name="rpe" inputMode="numeric" min="1" max="10" value={rpe} onChange={(event) => setRpe(event.target.value)} required /></label>
      <button type="submit" className="button button-primary" disabled={busy}>Registrar serie {sets.length + 1}</button>
    </form>
    {sets.length > 0 && <ul className="workout-preview" aria-label="Series registradas del ejercicio">
      {sets.map((set) => <li key={set.numero_serie}><strong>Serie {set.numero_serie}{set.ejercicio_realizado_id ? ` · ${catalog.find((exercise) => exercise.id === set.ejercicio_realizado_id)?.nombre ?? 'Alternativa'}` : ''}</strong><span>{set.peso_kg} kg · {set.repeticiones} reps · RPE {set.rpe}</span></li>)}
    </ul>}
  </div>
}

function WorkoutAlternatives({ planned, matches, chosen, busy, catalogError, onRetry, onSelect }: {
  planned: Ejercicio
  matches: Ejercicio[]
  chosen?: Ejercicio
  busy: boolean
  catalogError: string
  onRetry: () => void
  onSelect: (exercise?: Ejercicio) => void
}) {
  const [equipment, setEquipment] = useState('')
  const sameGroup = matches.filter((item) => item.id !== planned.id && normalizeExerciseText(item.categoria) === normalizeExerciseText(planned.categoria))
  const visible = sameGroup.filter((item) => usesEquipment(item, equipment))
  return <details className="exercise-technique workout-alternatives">
    <summary>{chosen ? 'Cambiar alternativa' : 'Buscar alternativa por equipo'}</summary>
    <div className="exercise-technique-body">
      <div className="form-grid">
        {catalogError && <div className="span-two"><ErrorState error={catalogError} onRetry={onRetry} /></div>}
        <p className="muted-copy span-two">Opciones del mismo grupo muscular. Elige una adecuada a tu objetivo y al equipo disponible.</p>
        <label>Equipo
          <select value={equipment} onChange={(event) => setEquipment(event.target.value)} disabled={busy}>
            <option value="">Cualquier equipo</option>
            {catalogOptions(sameGroup.flatMap(exerciseEquipment)).map((item) => <option key={item}>{item}</option>)}
          </select>
        </label>
        <label>Ejercicio para esta sesión
          <select value={chosen?.id ?? ''} onChange={(event) => onSelect(sameGroup.find((item) => item.id === Number(event.target.value)))} disabled={busy}>
            <option value="">Mantener {planned.nombre}</option>
            {chosen && !visible.some((item) => item.id === chosen.id) && <option value={chosen.id}>{chosen.nombre}</option>}
            {visible.map((item) => <option key={item.id} value={item.id}>{item.nombre}{item.equipo ? ` · ${item.equipo}` : ''}</option>)}
          </select>
        </label>
        {!busy && !catalogError && !visible.length && <p className="muted-copy span-two">No hay alternativas para este grupo con el equipo seleccionado.</p>}
      </div>
    </div>
  </details>
}

function workoutClock(seconds: number) {
  return `${Math.floor(seconds / 60).toString().padStart(2, '0')}:${(seconds % 60).toString().padStart(2, '0')}`
}
