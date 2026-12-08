import { useEffect, useRef, useState, type FormEvent } from 'react'
import { apiRequest, useApiData, type Ejercicio, type PerfilBienestar, type Rutina } from './api'
import { catalogOptions, exerciseEquipment, normalizeExerciseText, usesEquipment } from './exerciseCatalog'
import { ExerciseGuideContent } from './ExerciseGuide'
import { illustratedGuide, techniqueVideo } from './exerciseMedia'
import { CloseIcon, DumbbellIcon, PlusIcon } from './icons'
import { EmptyState, ErrorState, LoadingState, PageHeading } from './ui'

export function ExerciseLibrary({ token, userId, liveRevision }: {
  token: string
  userId: number
  liveRevision: number
}) {
  const catalog = useApiData<Ejercicio[]>('/mis/ejercicios', token, liveRevision)
  const storageKey = `gymcoach:favorite-exercises:${userId}`
  const [favorites, setFavorites] = useState<number[]>(() => {
    try {
      const stored: unknown = JSON.parse(localStorage.getItem(storageKey) ?? '[]')
      return Array.isArray(stored) ? stored.filter((id): id is number => Number.isInteger(id)) : []
    } catch {
      return []
    }
  })
  const [query, setQuery] = useState('')
  const [group, setGroup] = useState('')
  const [equipment, setEquipment] = useState('')
  const [visualOnly, setVisualOnly] = useState(false)
  const [favoritesOnly, setFavoritesOnly] = useState(false)
  const [selected, setSelected] = useState<Ejercicio | null>(null)
  const exercises = catalog.data ?? []
  const groups = catalogOptions(exercises.map((exercise) => exercise.categoria))
  const equipmentOptions = catalogOptions(exercises.flatMap(exerciseEquipment))
  const search = normalizeExerciseText(query)
  const visible = exercises.filter((exercise) =>
    normalizeExerciseText(`${exercise.nombre} ${exercise.categoria} ${exercise.equipo ?? ''}`).includes(search)
    && (!group || normalizeExerciseText(exercise.categoria) === normalizeExerciseText(group))
    && usesEquipment(exercise, equipment)
    && (!visualOnly || illustratedGuide(exercise) || techniqueVideo(exercise))
    && (!favoritesOnly || favorites.includes(exercise.id)),
  ).sort((first, second) => Number(Boolean(illustratedGuide(second))) - Number(Boolean(illustratedGuide(first))))

  function toggleFavorite(id: number) {
    const next = favorites.includes(id) ? favorites.filter((favorite) => favorite !== id) : [...favorites, id]
    setFavorites(next)
    try {
      localStorage.setItem(storageKey, JSON.stringify(next))
    } catch {
      // Favorites still work while this view is open if storage is unavailable.
    }
  }

  return <>
    <PageHeading eyebrow="TÉCNICA Y MOVIMIENTO" title="Biblioteca de ejercicios"
      description="Encuentra un movimiento, revisa su técnica y agrégalo a tu plan personal." />
    <div className="exercise-library-filters">
      <div className="filter-bar">
        <input type="search" aria-label="Buscar ejercicio" placeholder="Buscar ejercicio" value={query} onChange={(event) => setQuery(event.target.value)} />
        <select aria-label="Grupo muscular" value={group} onChange={(event) => setGroup(event.target.value)}>
          <option value="">Todos los grupos</option>
          {groups.map((value) => <option key={value}>{value}</option>)}
        </select>
        <select aria-label="Equipo" value={equipment} onChange={(event) => setEquipment(event.target.value)}>
          <option value="">Todo el equipo</option>
          {equipmentOptions.map((value) => <option key={value}>{value}</option>)}
        </select>
      </div>
      <div className="movement-phases">
        <button type="button" aria-pressed={visualOnly} onClick={() => setVisualOnly(!visualOnly)}>Con imágenes o vídeo</button>
        <button type="button" aria-pressed={favoritesOnly} onClick={() => setFavoritesOnly(!favoritesOnly)}>Favoritos</button>
      </div>
    </div>
    {catalog.loading && <LoadingState label="Cargando ejercicios…" />}
    {catalog.error && <ErrorState error={catalog.error} onRetry={catalog.reload} />}
    {catalog.data && visible.length === 0 && <EmptyState title="No hay ejercicios para mostrar"
      description={favoritesOnly ? 'Guarda un ejercicio con la estrella o ajusta los filtros.' : 'Prueba otro nombre o ajusta los filtros.'} />}
    {visible.length > 0 && <ul className="exercise-library-grid">
      {visible.map((exercise) => {
        const visual = illustratedGuide(exercise)
        const favorite = favorites.includes(exercise.id)
        return <li key={exercise.id} className="exercise-library-card">
          <button className="exercise-library-open" type="button" onClick={() => setSelected(exercise)}>
            <span className="exercise-library-thumbnail">
              {visual ? <img src={visual.image} alt="" loading="lazy" decoding="async" /> : <DumbbellIcon size={32} />}
            </span>
            <span className="exercise-library-card-copy">
              <small>{visual ? 'Guía ilustrada' : techniqueVideo(exercise) ? 'Guía con vídeo' : 'Guía escrita'}</small>
              <strong>{exercise.nombre}</strong>
              <span>{[exercise.categoria, exercise.equipo].filter(Boolean).join(' · ')}</span>
            </span>
          </button>
          <button type="button" className="exercise-favorite" aria-pressed={favorite}
            aria-label={`Favorito: ${exercise.nombre}`} onClick={() => toggleFavorite(exercise.id)}>{favorite ? '★' : '☆'}</button>
        </li>
      })}
    </ul>}
    {selected && <ExerciseDialog exercise={selected} token={token} onClose={() => setSelected(null)} />}
  </>
}

function ExerciseDialog({ exercise, token, onClose }: { exercise: Ejercicio; token: string; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [adding, setAdding] = useState(false)
  useEffect(() => {
    const element = dialog.current
    if (element && !element.open) element.showModal()
  }, [])

  return <dialog className="exercise-dialog" ref={dialog} aria-labelledby="exercise-dialog-title" onClose={onClose}>
    <header>
      <h2 id="exercise-dialog-title">{exercise.nombre}</h2>
      <button type="button" className="button button-quiet button-small" aria-label="Cerrar guía" onClick={() => dialog.current?.close()}><CloseIcon size={19} /></button>
    </header>
    <div className="exercise-dialog-content">
      <ExerciseGuideContent exercise={exercise} />
      <div className="exercise-dialog-plan">
        {adding
          ? <AddExercise exercise={exercise} token={token} />
          : <button className="button button-primary" type="button" onClick={() => setAdding(true)}><PlusIcon size={17} /> Agregar a mi rutina</button>}
      </div>
    </div>
  </dialog>
}

function AddExercise({ exercise, token }: { exercise: Ejercicio; token: string }) {
  const profile = useApiData<PerfilBienestar>('/mi/perfil-bienestar', token)
  const autonomous = profile.data?.modalidad_entrenamiento === 'autonomo'
  const routines = useApiData<Rutina[]>(autonomous ? '/mis/rutinas' : null, token)
  const [routineId, setRoutineId] = useState(0)
  const [day, setDay] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [saved, setSaved] = useState('')
  const eligible = (routines.data ?? []).filter((routine) => !routine.entrenador_autor_id && routine.estado !== 'completada')
  const routine = eligible.find((item) => item.id === routineId) ?? eligible[0]

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!routine || busy || saved) return
    const data = new FormData(event.currentTarget)
    setBusy(true)
    setError('')
    try {
      await apiRequest(`/mis/rutinas/${routine.id}/ejercicios`, {
        method: 'POST',
        token,
        body: {
          ejercicio_id: exercise.id,
          dia: day,
          series: Number(data.get('series')),
          repeticiones: Number(data.get('reps')),
          rango_rpe: String(data.get('rpe')),
          descanso_seg: Number(data.get('rest')),
        },
      })
      setSaved(`Ejercicio agregado a ${routine.titulo}, día ${day}.`)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo agregar el ejercicio.')
    } finally {
      setBusy(false)
    }
  }

  if (profile.loading || routines.loading) return <LoadingState label="Cargando tus rutinas…" />
  if (profile.error) return <ErrorState error={profile.error} onRetry={profile.reload} />
  if (routines.error) return <ErrorState error={routines.error} onRetry={routines.reload} />
  if (profile.data && !autonomous) return <p>En modo guiado, tu entrenador organiza el plan. Para armar un plan personal, puedes elegir entrenar por tu cuenta en Mis rutinas.</p>
  if (saved) return <p className="alert alert-success" role="status">{saved}</p>
  if (!routine) return <p>Crea primero una rutina personal en Mis rutinas.</p>

  return <form onSubmit={add}>
    <fieldset disabled={busy} className="exercise-assignment">
      <legend>Agregar a mi rutina</legend>
      <label className="exercise-assignment-routine">Rutina<select value={routine.id} onChange={(event) => { setRoutineId(Number(event.target.value)); setDay(1) }}>
        {eligible.map((item) => <option key={item.id} value={item.id}>{item.titulo}</option>)}
      </select></label>
      <label>Día<select value={day} onChange={(event) => setDay(Number(event.target.value))}>
        {Array.from({ length: routine.dias_semana }, (_, index) => <option key={index + 1} value={index + 1}>Día {index + 1}</option>)}
      </select></label>
      <label>Series<input name="series" type="number" min="1" max="20" defaultValue="3" required /></label>
      <label>Repeticiones<input name="reps" type="number" min="1" max="100" defaultValue="10" required /></label>
      <label>Descanso (seg.)<input name="rest" type="number" min="0" max="600" defaultValue="90" required /></label>
      <label>Esfuerzo (RPE)<input name="rpe" maxLength={30} defaultValue="6-8" required /></label>
      <button type="submit" className="button button-primary">{busy ? 'Agregando…' : 'Guardar ejercicio'}</button>
    </fieldset>
    {error && <p className="alert alert-error" role="alert">{error}</p>}
  </form>
}
