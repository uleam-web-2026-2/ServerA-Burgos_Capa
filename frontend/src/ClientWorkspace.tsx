import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { apiRequest, type Ejercicio, type EjercicioRutina, type OrdenPago, type PerfilBienestar, type PropuestaRutina, type RespuestaPropuestaRutina, type ResultadoEntrenamiento, type Rutina, type SesionEntrenamiento, type SessionProfile, useApiData } from './api'
import { PaymentsPage } from './ClientPayments'
import { ClientWellnessPage } from './ClientWellness'
import { GymAssistant } from './GymAssistant'
import {
  CheckCircleIcon,
  ChartIcon,
  ClipboardIcon,
  ClockIcon,
  DumbbellIcon,
  ExternalLinkIcon,
  PauseIcon,
  PlayIcon,
  RefreshIcon,
  SparklesIcon,
  TimerIcon,
  VideoIcon,
} from './icons'
import { ConfirmDialog, EmptyState, ErrorState, LoadingState, PageHeading, SkeletonCards, StatusPill } from './ui'

export type ClientSection = 'overview' | 'routines' | 'progress' | 'wellness' | 'payments' | 'assistant'

const rpeDescriptions: Record<number, string> = {
  1: 'Muy suave',
  2: 'Ligero',
  3: 'Cómodo',
  4: 'Moderado bajo',
  5: 'Moderado',
  6: 'Exigente (4 RIR)',
  7: 'Fuerte (3 RIR)',
  8: 'Muy fuerte (2 RIR)',
  9: 'Casi al límite (1 RIR)',
  10: 'Esfuerzo máximo',
}

export function ClientWorkspace({
  section,
  token,
  profile,
  liveRevision = 0,
  onNavigate,
}: {
  section: ClientSection
  token: string
  profile: SessionProfile
  liveRevision?: number
  onNavigate?: (section: ClientSection) => void
}) {
  switch (section) {
    case 'routines':
      return <ClientRoutinesPage token={token} liveRevision={liveRevision} />
    case 'progress':
      return <ClientProgressPage token={token} liveRevision={liveRevision} />
    case 'wellness':
      return <ClientWellnessPage token={token} liveRevision={liveRevision} />
    case 'payments':
      return <PaymentsPage token={token} liveRevision={liveRevision} />
    case 'assistant':
      return <GymAssistant token={token} role="cliente" />
    default:
      return <ClientOverview token={token} profile={profile} liveRevision={liveRevision} onNavigate={onNavigate} />
  }
}

function ClientOverview({
  token,
  profile,
  liveRevision,
  onNavigate,
}: {
  token: string
  profile: SessionProfile
  liveRevision: number
  onNavigate?: (section: ClientSection) => void
}) {
  const routines = useApiData<Rutina[]>('/mis/rutinas', token, liveRevision)
  const orders = useApiData<OrdenPago[]>('/ordenes-pago', token, liveRevision)
  const activeCoupon = sessionStorage.getItem('gymcoach-coupon') || 'GYM20'

  const stats = useMemo(() => {
    const list = routines.data ?? []
    return {
      total: list.length,
      inProgress: list.filter((r) => r.estado === 'en_progreso').length,
      completed: list.filter((r) => r.estado === 'completada').length,
      pendingOrders: orders.data?.filter((o) => o.estado === 'pendiente').length ?? 0,
    }
  }, [routines.data, orders.data])

  const focusRoutine = useMemo(() => {
    const list = routines.data ?? []
    return list.find((r) => r.estado === 'en_progreso') ?? list.find((r) => r.estado === 'pendiente') ?? list[0] ?? null
  }, [routines.data])

  return (
    <>
      <PageHeading
        eyebrow="TU ENTRENAMIENTO"
        title={`¡Hola, ${profile.nombre}!`}
        description="Revisa tu rutina activa, controla tus descansos en sala y registra cada serie realizada."
      />
      {(routines.loading || orders.loading) && !routines.data && <SkeletonCards count={3} />}
      {(routines.error || orders.error) && (
        <ErrorState
          error={routines.error || orders.error}
          onRetry={() => {
            routines.reload()
            orders.reload()
          }}
        />
      )}

      <div className="metric-grid metric-grid-four">
        <MetricCard label="Rutinas asignadas" value={routines.data ? stats.total : '—'} icon={<ClipboardIcon size={17} />} detail="Tu plan personal" />
        <MetricCard label="En progreso" value={routines.data ? stats.inProgress : '—'} icon={<DumbbellIcon size={17} />} detail="Sesiones activas" />
        <MetricCard label="Completadas" value={routines.data ? stats.completed : '—'} icon={<CheckCircleIcon size={17} />} detail="Constancia acumulada" />
        <MetricCard label="Pagos pendientes" value={orders.data ? stats.pendingOrders : '—'} icon={<ClockIcon size={17} />} detail={`Cupón: ${activeCoupon}`} />
      </div>

      <section className="panel welcome-panel client-welcome">
        <div>
          <span className="eyebrow">{focusRoutine ? 'TU SIGUIENTE SESIÓN' : 'UN PASO A LA VEZ'}</span>
          <h2>{focusRoutine ? focusRoutine.titulo : 'Tu progreso se construye sesión a sesión.'}</h2>
          <p>
            {focusRoutine
              ? `${focusRoutine.dias_semana} días/semana · ${focusRoutine.descripcion}`
              : 'Consulta tu rutina, registra cómo te fue y mantén tu información al día.'}
          </p>
          {onNavigate && (
            <div className="quick-actions">
              <button type="button" className="button button-primary button-small" onClick={() => onNavigate('routines')}>
                <DumbbellIcon size={14} /> {focusRoutine ? 'Ir a entrenar' : 'Ver mis rutinas'}
              </button>
              <button type="button" className="button button-quiet button-small" onClick={() => onNavigate('payments')}>
                Revisar pagos
              </button>
              <button type="button" className="button button-quiet button-small" onClick={() => onNavigate('assistant')}>
                <SparklesIcon size={14} /> Preguntar al Asistente IA
              </button>
            </div>
          )}
        </div>
        <div className="welcome-stamp">GC<span>+</span></div>
      </section>

      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">TU PLAN</span><h2>Rutinas recientes</h2></div>
          {onNavigate && routines.data && routines.data.length > 0 && (
            <button type="button" className="text-button" onClick={() => onNavigate('routines')}>Abrir todas →</button>
          )}
        </div>
        {routines.data?.length ? (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Rutina</th><th>Frecuencia</th><th>Estado</th></tr></thead>
              <tbody>
                {routines.data.slice(0, 5).map((routine) => (
                  <tr key={routine.id}>
                    <td><strong>{routine.titulo}</strong></td>
                    <td>{routine.dias_semana} días/semana</td>
                    <td><StatusPill value={routine.estado} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : !routines.loading && (
          <EmptyState title="Aún no tienes una rutina" description="Cuando tu entrenador asigne un plan, lo encontrarás aquí." />
        )}
      </section>
    </>
  )
}

function MetricCard({ label, value, icon, detail }: { label: string; value: string | number; icon: ReactNode; detail: string }) {
  return (
    <article className="metric-card">
      <div className="metric-top"><span>{label}</span><span className="metric-icon">{icon}</span></div>
      <strong>{value}</strong>
      <small>{detail}</small>
    </article>
  )
}

function ClientRoutinesPage({ token, liveRevision }: { token: string; liveRevision: number }) {
  const routines = useApiData<Rutina[]>('/mis/rutinas', token, liveRevision)
  const profile = useApiData<PerfilBienestar>('/mi/perfil-bienestar', token, liveRevision)
  const [statusFilter, setStatusFilter] = useState('')
  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [completeTarget, setCompleteTarget] = useState<Rutina | null>(null)
  const [actionError, setActionError] = useState('')
  const [notice, setNotice] = useState('')
  const [busyId, setBusyId] = useState<number | null>(null)
  const [routineTitle, setRoutineTitle] = useState('')
  const [routineDescription, setRoutineDescription] = useState('')
  const [routineDays, setRoutineDays] = useState('3')
  const [creatingRoutine, setCreatingRoutine] = useState(false)
  const [proposalObjective, setProposalObjective] = useState('')
  const [proposalDays, setProposalDays] = useState('3')
  const [proposal, setProposal] = useState<PropuestaRutina | null>(null)
  const [generatingProposal, setGeneratingProposal] = useState(false)
  const [applyingProposal, setApplyingProposal] = useState(false)
  const proposalObjectiveValue = proposalObjective || profile.data?.objetivo || ''

  const filteredRoutines = useMemo(() => {
    const list = routines.data ?? []
    if (!statusFilter) return list
    return list.filter((item) => item.estado === statusFilter)
  }, [routines.data, statusFilter])

  async function applyStateChange(routine: Rutina, next: 'en_progreso' | 'completada') {
    setBusyId(routine.id)
    setActionError('')
    setNotice('')
    try {
      await apiRequest(`/rutinas/${routine.id}`, { token, method: 'PATCH', body: { estado: next } })
      setNotice(`La rutina "${routine.titulo}" ahora está ${next.replace(/_/g, ' ')}.`)
      setCompleteTarget(null)
      routines.reload()
    } catch (reason) {
      setActionError(reason instanceof Error ? reason.message : 'No se pudo actualizar el estado.')
      setCompleteTarget(null)
    } finally {
      setBusyId(null)
    }
  }

  function handleStateButton(routine: Rutina) {
    if (routine.estado === 'pendiente') {
      void applyStateChange(routine, 'en_progreso')
    } else if (routine.estado === 'en_progreso') {
      setCompleteTarget(routine)
    }
  }

  async function createRoutine(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setCreatingRoutine(true)
    setActionError('')
    setNotice('')
    try {
      const routine = await apiRequest<Rutina>('/mis/rutinas', {
        token,
        method: 'POST',
        body: {
          titulo: routineTitle,
          descripcion: routineDescription,
          dias_semana: Number(routineDays),
        },
      })
      setRoutineTitle('')
      setRoutineDescription('')
      routines.reload()
      setSelectedId(routine.id)
      setNotice(`Se creó la rutina "${routine.titulo}". Ahora puedes agregarle ejercicios.`)
    } catch (reason) {
      setActionError(reason instanceof Error ? reason.message : 'No se pudo crear la rutina.')
    } finally {
      setCreatingRoutine(false)
    }
  }

  async function generateProposal(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setGeneratingProposal(true)
    setActionError('')
    setNotice('')
    setProposal(null)
    try {
      const result = await apiRequest<RespuestaPropuestaRutina>('/mis/rutinas/propuestas', {
        token,
        method: 'POST',
        body: { objetivo: proposalObjectiveValue, dias_semana: Number(proposalDays) },
      })
      setProposal(result.propuesta)
      setNotice('La propuesta está lista para revisar. No se guardará hasta que la aceptes.')
    } catch (reason) {
      setActionError(reason instanceof Error ? reason.message : 'No se pudo generar la propuesta.')
    } finally {
      setGeneratingProposal(false)
    }
  }

  async function applyProposal() {
    if (!proposal) return
    setApplyingProposal(true)
    setActionError('')
    setNotice('')
    try {
      const routine = await apiRequest<Rutina>('/mis/rutinas/propuestas/aplicar', {
        token,
        method: 'POST',
        body: proposal,
      })
      setProposal(null)
      routines.reload()
      setSelectedId(routine.id)
      setNotice(`Se creó la rutina "${routine.titulo}". Puedes revisar y ajustar sus ejercicios.`)
    } catch (reason) {
      setActionError(reason instanceof Error ? reason.message : 'No se pudo aplicar la propuesta.')
    } finally {
      setApplyingProposal(false)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="PLAN PERSONAL"
        title="Mis rutinas"
        description="Organiza tu entrenamiento por día, controla el descanso con el cronómetro integrado y registra tus cargas."
      />
      {actionError && <div className="alert alert-error" role="alert">{actionError}</div>}
      {notice && <div className="alert alert-success" role="status">{notice}</div>}

      <div className="filter-bar">
        <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)} aria-label="Filtrar mis rutinas por estado">
          <option value="">Todas las rutinas</option>
          <option value="pendiente">Pendientes</option>
          <option value="en_progreso">En progreso</option>
          <option value="completada">Completadas</option>
        </select>
      </div>

      {profile.data?.modalidad_entrenamiento === 'autonomo' && (
        <section className="panel wellness-panel">
          <div className="panel-heading">
            <div><span className="eyebrow">ASISTENTE DE PLANIFICACIÓN</span><h2>Proponer rutina con IA</h2></div>
          </div>
          <p className="muted-copy">La propuesta se basa en tu objetivo y en el catálogo disponible. Revísala antes de crearla.</p>
          <form className="form-grid wellness-form" onSubmit={(event) => void generateProposal(event)}>
            <label className="span-two">
              Objetivo del plan
              <input value={proposalObjectiveValue} onChange={(event) => setProposalObjective(event.target.value)} maxLength={300} required />
            </label>
            <label>
              Días por semana
              <input type="number" min="1" max="7" value={proposalDays} onChange={(event) => setProposalDays(event.target.value)} required />
            </label>
            <div className="span-two">
              <button type="submit" className="button button-primary button-small" disabled={generatingProposal}>
                {generatingProposal ? 'Generando propuesta…' : 'Generar propuesta'}
              </button>
            </div>
          </form>
          {proposal && (
            <div className="proposal-preview">
              <div className="panel-heading">
                <div><span className="eyebrow">BORRADOR · AÚN NO GUARDADO</span><h3>{proposal.titulo}</h3></div>
              </div>
              <p>{proposal.descripcion}</p>
              {Array.from({ length: proposal.dias_semana }, (_, index) => index + 1).map((day) => (
                <div className="proposal-day" key={day}>
                  <strong>Día {day}</strong>
                  <ul>
                    {proposal.ejercicios.filter((exercise) => exercise.dia === day).map((exercise, index) => (
                      <li key={`${exercise.ejercicio_id}-${day}-${index}`}>
                        {exercise.ejercicio_nombre} · {exercise.series} × {exercise.repeticiones} · RPE {exercise.rango_rpe} · descanso {exercise.descanso_seg} s
                        {exercise.notas ? ` · ${exercise.notas}` : ''}
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
              <div className="card-actions">
                <button type="button" className="button button-small button-quiet" onClick={() => { setProposal(null); setNotice('') }} disabled={applyingProposal}>Descartar</button>
                <button type="button" className="button button-small button-primary" onClick={() => void applyProposal()} disabled={applyingProposal}>
                  {applyingProposal ? 'Creando rutina…' : 'Aceptar y crear rutina'}
                </button>
              </div>
            </div>
          )}
        </section>
      )}

      {profile.data?.modalidad_entrenamiento === 'autonomo' && (
        <section className="panel wellness-panel">
          <div className="panel-heading">
            <div><span className="eyebrow">PLAN AUTÓNOMO</span><h2>Crear una rutina</h2></div>
          </div>
          <form className="form-grid wellness-form" onSubmit={(event) => void createRoutine(event)}>
            <label>
              Título
              <input value={routineTitle} onChange={(event) => setRoutineTitle(event.target.value)} maxLength={200} required />
            </label>
            <label>
              Días por semana
              <input type="number" min="1" max="7" value={routineDays} onChange={(event) => setRoutineDays(event.target.value)} required />
            </label>
            <label className="span-two">
              Descripción
              <textarea value={routineDescription} onChange={(event) => setRoutineDescription(event.target.value)} maxLength={1000} rows={3} required />
            </label>
            <div className="span-two">
              <button type="submit" className="button button-primary button-small" disabled={creatingRoutine}>
                {creatingRoutine ? 'Creando…' : 'Crear rutina'}
              </button>
            </div>
          </form>
        </section>
      )}

      {routines.loading && <LoadingState />}
      {profile.error && <ErrorState error={profile.error} onRetry={() => profile.reload()} />}
      {routines.error && <ErrorState error={routines.error} onRetry={() => routines.reload()} />}
      {filteredRoutines.length === 0 && !routines.loading && (
        <EmptyState
          title={statusFilter ? 'Sin rutinas en ese estado' : 'Todavía no hay rutinas asignadas'}
          description={statusFilter
            ? 'Prueba cambiando el filtro seleccionado.'
            : profile.data?.modalidad_entrenamiento === 'autonomo'
              ? 'Crea tu rutina autónoma en el formulario de arriba.'
              : 'Tu entrenador aparecerá aquí cuando prepare tu plan.'}
        />
      )}

      <div className="routine-grid client-routine-grid">
        {filteredRoutines.map((routine) => (
          <article className={`routine-card ${selectedId === routine.id ? 'routine-selected' : ''}`} key={routine.id}>
            <div className="routine-card-head">
              <span className="routine-symbol"><ClipboardIcon size={16} /></span>
              <StatusPill value={routine.estado} />
            </div>
            <h3>{routine.titulo}</h3>
            <p>{routine.descripcion}</p>
            <div className="routine-meta">
              <span>{routine.dias_semana} días/semana</span>
              {routine.cliente?.nombre && <span>{routine.cliente.nombre}</span>}
            </div>
            <div className="card-actions">
              <button
                type="button"
                className="button button-small button-quiet"
                onClick={() => setSelectedId(selectedId === routine.id ? null : routine.id)}
              >
                {selectedId === routine.id ? 'Cerrar entrenamiento' : 'Entrenar / Ver plan'}
              </button>
              {routine.estado !== 'completada' && (
                <button
                  type="button"
                  className="button button-small button-primary"
                  disabled={busyId === routine.id}
                  onClick={() => handleStateButton(routine)}
                >
                  {busyId === routine.id ? 'Actualizando…' : routine.estado === 'pendiente' ? 'Iniciar rutina' : 'Completar rutina'}
                </button>
              )}
            </div>
            {selectedId === routine.id && (
              <RoutineDetails
                routine={routine}
                token={token}
                editable={profile.data?.modalidad_entrenamiento === 'autonomo' && routine.estado === 'pendiente'}
              />
            )}
          </article>
        ))}
      </div>

      <ConfirmDialog
        open={Boolean(completeTarget)}
        title="Completar rutina"
        description={completeTarget ? `¿Ya terminaste la rutina "${completeTarget.titulo}"? Pasará a Completada y no podrá volver a iniciarse.` : ''}
        confirmLabel="Sí, completar rutina"
        busy={Boolean(completeTarget && busyId === completeTarget.id)}
        onCancel={() => setCompleteTarget(null)}
        onConfirm={() => {
          if (completeTarget) void applyStateChange(completeTarget, 'completada')
        }}
      />
    </>
  )
}

function RoutineDetails({ routine, token, editable }: { routine: Rutina; token: string; editable: boolean }) {
  const exercises = useApiData<EjercicioRutina[]>(`/rutinas/${routine.id}/ejercicios`, token)
  const catalog = useApiData<Ejercicio[]>(editable ? '/ejercicios' : null, token)
  const [activeDay, setActiveDay] = useState<number | 'all'>('all')
  const [exerciseId, setExerciseId] = useState('')
  const [exerciseDay, setExerciseDay] = useState('1')
  const [sets, setSets] = useState('3')
  const [repetitions, setRepetitions] = useState('10')
  const [rpe, setRpe] = useState('6-8')
  const [restSeconds, setRestSeconds] = useState('90')
  const [assignmentBusy, setAssignmentBusy] = useState(false)
  const [assignmentError, setAssignmentError] = useState('')
  const [assignmentNotice, setAssignmentNotice] = useState('')
  const dayTabs = useMemo(() => Array.from({ length: routine.dias_semana }, (_, i) => i + 1), [routine.dias_semana])

  const visibleExercises = useMemo(() => {
    const list = exercises.data ?? []
    if (activeDay === 'all') return list
    return list.filter((item) => item.dia === activeDay)
  }, [exercises.data, activeDay])

  async function addExercise(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setAssignmentBusy(true)
    setAssignmentError('')
    setAssignmentNotice('')
    try {
      await apiRequest(`/mis/rutinas/${routine.id}/ejercicios`, {
        token,
        method: 'POST',
        body: {
          ejercicio_id: Number(exerciseId),
          dia: Number(exerciseDay),
          series: Number(sets),
          repeticiones: Number(repetitions),
          rango_rpe: rpe,
          descanso_seg: Number(restSeconds),
        },
      })
      exercises.reload()
      setAssignmentNotice('Ejercicio agregado a tu rutina.')
    } catch (reason) {
      setAssignmentError(reason instanceof Error ? reason.message : 'No se pudo agregar el ejercicio.')
    } finally {
      setAssignmentBusy(false)
    }
  }

  return (
    <div className="assignment-panel client-plan">
      <WorkoutSessionTimer routineId={routine.id} token={token} />
      {editable && (
        <section className="wellness-panel">
          <h4>Agregar ejercicio a tu rutina</h4>
          {assignmentError && <div className="alert alert-error" role="alert">{assignmentError}</div>}
          {assignmentNotice && <div className="alert alert-success" role="status">{assignmentNotice}</div>}
          {catalog.error && <ErrorState error={catalog.error} onRetry={() => catalog.reload()} />}
          <form className="form-grid wellness-form" onSubmit={(event) => void addExercise(event)}>
            <label className="span-two">
              Ejercicio
              <select value={exerciseId} onChange={(event) => setExerciseId(event.target.value)} required>
                <option value="">Selecciona un ejercicio</option>
                {(catalog.data ?? []).map((exercise) => (
                  <option key={exercise.id} value={exercise.id}>{exercise.nombre} · {exercise.categoria}</option>
                ))}
              </select>
            </label>
            <label>Día<input type="number" min="1" max={routine.dias_semana} value={exerciseDay} onChange={(event) => setExerciseDay(event.target.value)} required /></label>
            <label>Series<input type="number" min="1" max="20" value={sets} onChange={(event) => setSets(event.target.value)} required /></label>
            <label>Repeticiones<input type="number" min="1" max="100" value={repetitions} onChange={(event) => setRepetitions(event.target.value)} required /></label>
            <label>Rango RPE<input value={rpe} onChange={(event) => setRpe(event.target.value)} maxLength={20} required /></label>
            <label>Descanso (segundos)<input type="number" min="0" max="600" value={restSeconds} onChange={(event) => setRestSeconds(event.target.value)} required /></label>
            <div className="span-two">
              <button type="submit" className="button button-primary button-small" disabled={assignmentBusy || catalog.loading || (catalog.data?.length ?? 0) === 0}>
                {assignmentBusy ? 'Agregando…' : 'Agregar ejercicio'}
              </button>
            </div>
          </form>
        </section>
      )}
      <div className="day-tabs" role="tablist" aria-label="Días de entrenamiento">
        <button
          type="button"
          role="tab"
          aria-selected={activeDay === 'all'}
          className={`day-tab ${activeDay === 'all' ? 'day-tab-active' : ''}`}
          onClick={() => setActiveDay('all')}
        >
          Todos ({exercises.data?.length ?? 0})
        </button>
        {dayTabs.map((day) => {
          const count = exercises.data?.filter((item) => item.dia === day).length ?? 0
          return (
            <button
              type="button"
              role="tab"
              aria-selected={activeDay === day}
              key={day}
              className={`day-tab ${activeDay === day ? 'day-tab-active' : ''}`}
              onClick={() => setActiveDay(day)}
            >
              Día {day} ({count})
            </button>
          )
        })}
      </div>

      <h4>Plan de ejercicios</h4>
      {exercises.loading && <LoadingState label="Cargando rutina…" />}
      {exercises.error && <ErrorState error={exercises.error} onRetry={() => exercises.reload()} />}
      {visibleExercises.length === 0 && !exercises.loading && (
        <p className="muted-copy">
          {activeDay === 'all'
            ? editable ? 'Agrega ejercicios para comenzar tu rutina.' : 'Tu entrenador todavía no agregó ejercicios.'
            : `No hay ejercicios asignados para el Día ${activeDay}.`}
        </p>
      )}
      <div className="client-exercise-list">
        {visibleExercises.map((item) => (
          <ClientExercise key={item.id} item={item} routineId={routine.id} token={token} />
        ))}
      </div>
    </div>
  )
}

function WorkoutSessionTimer({ routineId, token }: { routineId: number; token: string }) {
  const storageKey = `gymcoach-workout-start:${routineId}`
  const [startedAt, setStartedAt] = useState<number | null>(() => {
    const stored = Number(sessionStorage.getItem(storageKey))
    return Number.isFinite(stored) && stored > 0 ? stored : null
  })
  const [now, setNow] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  useEffect(() => {
    if (startedAt === null) return
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [startedAt])

  const elapsedSeconds = startedAt === null ? 0 : Math.max(0, Math.floor(((now || startedAt) - startedAt) / 1000))
  const elapsedMinutes = Math.floor(elapsedSeconds / 60)
  const elapsedDisplay = `${String(elapsedMinutes).padStart(2, '0')}:${String(elapsedSeconds % 60).padStart(2, '0')}`

  async function completeSession() {
    if (startedAt === null) return
    const durationMinutes = Math.min(600, Math.max(1, Math.ceil((Date.now() - startedAt) / 60000)))
    setBusy(true)
    setError('')
    setNotice('')
    try {
      const session = await apiRequest<SesionEntrenamiento>('/mi/sesiones', {
        token,
        method: 'POST',
        body: { rutina_id: routineId, duracion_minutos: durationMinutes },
      })
      sessionStorage.removeItem(storageKey)
      setStartedAt(null)
      setNotice(`Sesión guardada: ${session.duracion_minutos} min${session.calorias_estimadas === undefined ? '.' : ` · aproximadamente ${Math.round(session.calorias_estimadas)} kcal estimadas.`}`)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo guardar la sesión.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="workout-session-timer">
      <div>
        <span className="eyebrow">SESIÓN COMPLETA</span>
        <strong className="workout-clock">{elapsedDisplay}</strong>
        <small>El tiempo se guarda cuando terminas la sesión.</small>
      </div>
      <div className="workout-session-actions">
        {startedAt === null ? (
          <button
            type="button"
            className="button button-dark button-small"
            onClick={() => {
              const start = Date.now()
              sessionStorage.setItem(storageKey, String(start))
              setNow(start)
              setStartedAt(start)
              setNotice('')
              setError('')
            }}
          >
            <PlayIcon size={13} /> Iniciar cronómetro
          </button>
        ) : (
          <button type="button" className="button button-primary button-small" disabled={busy || elapsedSeconds < 1} onClick={() => void completeSession()}>
            {busy ? 'Guardando…' : 'Terminar y guardar'}
          </button>
        )}
        {error && <span className="alert alert-error" role="alert">{error}</span>}
        {notice && <span className="alert alert-success" role="status">{notice}</span>}
      </div>
    </div>
  )
}

function ClientExercise({ item, routineId, token }: { item: EjercicioRutina; routineId: number; token: string }) {
  const [showForm, setShowForm] = useState(false)
  const [showGuide, setShowGuide] = useState(false)
  const [seriesDone, setSeriesDone] = useState(item.series)
  const [repsDone, setRepsDone] = useState(item.repeticiones)
  const [weightKg, setWeightKg] = useState(0)
  const [rpe, setRpe] = useState(7)
  const [feeling, setFeeling] = useState<'bien' | 'regular' | 'dificil'>('bien')
  const [notes, setNotes] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [autoTimerTrigger, setAutoTimerTrigger] = useState(0)

  async function saveResult(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setSuccess('')
    try {
      await apiRequest(`/rutinas/${routineId}/resultados`, {
        token,
        method: 'POST',
        body: {
          rutina_ejercicio_id: item.id,
          series_completadas: seriesDone,
          repeticiones: repsDone,
          peso_kg: weightKg,
          rpe,
          sensacion: feeling,
          notas: notes.trim(),
        },
      })
      setNotes('')
      setSuccess('Sesión registrada. ¡Buen trabajo!')
      if (item.descanso_seg > 0) setAutoTimerTrigger((c) => c + 1)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo registrar la sesión.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <article className="client-exercise">
      <div className="client-exercise-top">
        <div>
          <span className="eyebrow">DÍA {item.dia}{item.ejercicio ? ` · ${item.ejercicio.categoria}` : ''}</span>
          <h5>{item.ejercicio?.nombre ?? `Ejercicio #${item.ejercicio_id}`}</h5>
        </div>
        <span className="exercise-prescription">{item.series} × {item.repeticiones}</span>
      </div>

      <div className="meta-pills">
        <span className="meta-pill">RPE objetivo {item.rango_rpe}</span>
        <span className="meta-pill">Descanso {item.descanso_seg} s</span>
        {item.ejercicio?.nivel && <span className="meta-pill">{item.ejercicio.nivel}</span>}
      </div>

      {item.notas && <small className="block-note">Indicaciones: {item.notas}</small>}

      <div className="exercise-inline-tools">
        {item.ejercicio && (
          <button type="button" className="text-button" onClick={() => setShowGuide(!showGuide)}>
            {showGuide ? 'Ocultar técnica' : 'Ver guía técnica'}
          </button>
        )}
        {item.ejercicio?.video_url && (
          <a className="inline-video-link" href={item.ejercicio.video_url} target="_blank" rel="noreferrer">
            <VideoIcon size={13} /> Ver video <ExternalLinkIcon size={11} />
          </a>
        )}
        <button type="button" className="text-button record-inline-btn" onClick={() => setShowForm(!showForm)}>
          {showForm ? 'Cerrar registro' : 'Registrar serie →'}
        </button>
      </div>

      {showGuide && item.ejercicio && (
        <div className="guide-drawer">
          <strong>Guía de ejecución</strong>
          <p>{item.ejercicio.guia || item.ejercicio.descripcion}</p>
        </div>
      )}

      {item.descanso_seg > 0 && (
        <RestTimer defaultSeconds={item.descanso_seg} autoStartSignal={autoTimerTrigger} />
      )}

      {showForm && (
        <form className="form-grid compact-form result-form" onSubmit={saveResult}>
          <label>
            Series completadas
            <div className="stepper-input">
              <button type="button" className="stepper-btn" onClick={() => setSeriesDone((v) => Math.max(0, v - 1))} aria-label="Restar serie">−</button>
              <input type="number" min="0" value={seriesDone} onChange={(e) => setSeriesDone(Math.max(0, Number(e.target.value)))} required />
              <button type="button" className="stepper-btn" onClick={() => setSeriesDone((v) => v + 1)} aria-label="Sumar serie">+</button>
            </div>
          </label>

          <label>
            Repeticiones
            <div className="stepper-input">
              <button type="button" className="stepper-btn" onClick={() => setRepsDone((v) => Math.max(0, v - 1))} aria-label="Restar repetición">−</button>
              <input type="number" min="0" value={repsDone} onChange={(e) => setRepsDone(Math.max(0, Number(e.target.value)))} required />
              <button type="button" className="stepper-btn" onClick={() => setRepsDone((v) => v + 1)} aria-label="Sumar repetición">+</button>
            </div>
          </label>

          <label className="span-two">
            Peso (kg)
            <div className="stepper-input">
              <button type="button" className="stepper-btn" onClick={() => setWeightKg((v) => Math.max(0, Number((v - 2.5).toFixed(1))))}>−2.5</button>
              <input type="number" min="0" step="0.1" value={weightKg} onChange={(e) => setWeightKg(Math.max(0, Number(e.target.value)))} required />
              <button type="button" className="stepper-btn" onClick={() => setWeightKg((v) => Number((v + 2.5).toFixed(1)))}>+2.5</button>
            </div>
          </label>

          <div className="span-two">
            <span className="field-label-inline">RPE percibido: <strong>{rpe}/10 · {rpeDescriptions[rpe]}</strong></span>
            <div className="rpe-grid" role="radiogroup" aria-label="Escala RPE">
              {[1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((level) => (
                <button
                  type="button"
                  key={level}
                  className={`rpe-pill ${rpe === level ? 'rpe-pill-active' : ''}`}
                  onClick={() => setRpe(level)}
                >
                  {level}
                </button>
              ))}
            </div>
          </div>

          <div className="span-two">
            <span className="field-label-inline">Sensación general</span>
            <div className="feeling-selector" role="radiogroup" aria-label="Sensación del ejercicio">
              {([
                { id: 'bien', label: 'Bien' },
                { id: 'regular', label: 'Regular' },
                { id: 'dificil', label: 'Difícil' },
              ] as const).map((option) => (
                <button
                  type="button"
                  key={option.id}
                  className={`feeling-choice ${feeling === option.id ? `feeling-choice-${option.id}` : ''}`}
                  onClick={() => setFeeling(option.id)}
                >
                  {option.label}
                </button>
              ))}
            </div>
          </div>

          <label className="span-two">
            Notas <span className="optional">(opcional)</span>
            <input value={notes} onChange={(e) => setNotes(e.target.value)} maxLength={500} placeholder="Ej. última serie sólida, subir 2.5 kg próxima sesión" />
          </label>

          {error && <div className="span-two"><div className="alert alert-error" role="alert">{error}</div></div>}
          {success && <div className="span-two"><div className="alert alert-success" role="status">{success}</div></div>}

          <div className="span-two">
            <button type="submit" className="button button-primary button-small" disabled={busy}>
              {busy ? 'Guardando…' : 'Guardar resultado'}
            </button>
          </div>
        </form>
      )}
    </article>
  )
}

function RestTimer({ defaultSeconds, autoStartSignal }: { defaultSeconds: number; autoStartSignal: number }) {
  const [secondsLeft, setSecondsLeft] = useState(defaultSeconds)
  const [running, setRunning] = useState(false)
  const [lastTrigger, setLastTrigger] = useState(0)

  if (autoStartSignal !== lastTrigger) {
    setLastTrigger(autoStartSignal)
    setSecondsLeft(defaultSeconds)
    setRunning(true)
  }

  useEffect(() => {
    if (!running) return
    const timer = window.setInterval(() => {
      setSecondsLeft((prev) => {
        if (prev <= 1) {
          setRunning(false)
          return 0
        }
        return prev - 1
      })
    }, 1000)
    return () => window.clearInterval(timer)
  }, [running])

  const mins = Math.floor(secondsLeft / 60)
  const secs = String(secondsLeft % 60).padStart(2, '0')
  const finished = secondsLeft === 0

  return (
    <div className={`rest-timer ${running ? 'rest-timer-active' : ''} ${finished ? 'rest-timer-done' : ''}`}>
      <div className="rest-timer-info">
        <TimerIcon size={15} />
        <span>Descanso: <strong>{mins}:{secs}</strong></span>
        {finished && <small>¡Listo para la siguiente serie!</small>}
      </div>
      <div className="rest-timer-actions">
        <button
          type="button"
          className="mini-chip"
          onClick={() => {
            if (secondsLeft === 0) setSecondsLeft(defaultSeconds)
            setRunning((r) => !r)
          }}
        >
          {running ? <><PauseIcon size={11} /> Pausar</> : <><PlayIcon size={11} /> Iniciar</>}
        </button>
        <button type="button" className="mini-chip" onClick={() => setSecondsLeft((s) => s + 15)}>+15s</button>
        <button
          type="button"
          className="mini-chip"
          onClick={() => {
            setRunning(false)
            setSecondsLeft(defaultSeconds)
          }}
          title="Reiniciar descanso"
        >
          <RefreshIcon size={11} />
        </button>
      </div>
    </div>
  )
}

function ClientProgressPage({ token, liveRevision }: { token: string; liveRevision: number }) {
  const progress = useApiData<ResultadoEntrenamiento[]>('/mi/progreso', token, liveRevision)
  const sessions = useApiData<SesionEntrenamiento[]>('/mi/sesiones', token, liveRevision)
  const sessionSummary = useMemo(() => {
    const rows = sessions.data ?? []
    return {
      count: rows.length,
      minutes: rows.reduce((total, item) => total + item.duracion_minutos, 0),
      calories: rows.reduce((total, item) => total + (item.calorias_estimadas ?? 0), 0),
      estimatedCount: rows.filter((item) => item.calorias_estimadas !== undefined).length,
    }
  }, [sessions.data])

  return (
    <>
      <PageHeading
        eyebrow="TU HISTORIAL"
        title="Progreso"
        description="Revisa tus sesiones y las observaciones que te deja tu entrenador."
      />
      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">ENTRENAMIENTOS</span><h2>Historial de sesiones</h2></div>
          <button type="button" className="button button-dark" onClick={() => progress.reload()} disabled={progress.loading}>
            <ChartIcon size={15} /> Actualizar
          </button>
        </div>
        {sessions.error && <ErrorState error={sessions.error} onRetry={() => sessions.reload()} />}
        <div className="mini-kpi-grid">
          <div className="mini-kpi"><span>Sesiones completadas</span><strong>{sessions.loading ? '…' : sessionSummary.count}</strong></div>
          <div className="mini-kpi"><span>Tiempo de entrenamiento</span><strong>{sessions.loading ? '…' : `${Math.floor(sessionSummary.minutes / 60)} h ${sessionSummary.minutes % 60} min`}</strong></div>
          <div className="mini-kpi"><span>Energía estimada</span><strong>{sessions.loading ? '…' : sessionSummary.estimatedCount > 0 ? `${Math.round(sessionSummary.calories)} kcal` : 'Sin datos'}</strong></div>
        </div>
        {sessionSummary.estimatedCount > 0 && (
          <p className="muted-copy">Las calorías son una estimación aproximada para sesiones de fuerza, no una medición ni una indicación médica.</p>
        )}
        {progress.loading && <LoadingState label="Cargando tu progreso…" />}
        {progress.error && <ErrorState error={progress.error} onRetry={() => progress.reload()} />}
        {!progress.loading && !progress.error && progress.data?.length === 0 && (
          <EmptyState title="Aún no tienes registros" description="Cuando registres una sesión, aparecerá aquí junto con los comentarios de tu entrenador." />
        )}
        <div className="report-grid">
          {progress.data?.map((result) => (
            <article className="report-client-block" key={result.id}>
              <div className="report-row">
                <div>
                  <strong>{result.created_at ? new Date(result.created_at).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) : 'Sesión registrada'}</strong>
                  <small>Ejercicio #{result.rutina_ejercicio_id} · {result.series_completadas} series × {result.repeticiones} reps · {result.peso_kg} kg · RPE {result.rpe}/10</small>
                </div>
              </div>
              {result.notas && <p className="muted-copy">{result.notas}</p>}
              {result.comentarios && result.comentarios.length > 0 && (
                <div className="report-subroutines" aria-label="Comentarios del entrenador">
                  {result.comentarios.map((comment) => (
                    <p className="report-subroutine-row" key={comment.id}>
                      <span><strong>{comment.entrenador?.nombre ?? 'Entrenador'}:</strong> {comment.texto}</span>
                      {comment.created_at && <small>{new Date(comment.created_at).toLocaleDateString()}</small>}
                    </p>
                  ))}
                </div>
              )}
            </article>
          ))}
        </div>
      </section>
    </>
  )
}
