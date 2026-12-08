import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { apiRequest, type Ejercicio, type EjercicioRutina, type EntrenadorDisponible, type OrdenPago, type PerfilBienestar, type PropuestaRutina, type RespuestaPropuestaRutina, type ResultadoEntrenamiento, type Rutina, type SesionEntrenamiento, type SessionProfile, useApiData } from '../../services/api'
import { PaymentsPage } from './ClientPayments'
import { ClientWellnessPage } from './ClientWellness'
import { GymAssistant } from '../assistant/GymAssistant'
import { readDraft, startWorkout } from './workoutDraft'
import { WorkoutToday } from './WorkoutToday'
import { ExerciseLibrary } from '../exercises/ExerciseLibrary'
import { ExerciseGuide, ExerciseGuideContent } from '../exercises/ExerciseGuide'
import { techniqueVideo } from '../exercises/exerciseMedia'
import { catalogOptions, exerciseEquipment, usesEquipment } from '../exercises/exerciseCatalog'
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
  TimerIcon,
  VideoIcon,
} from '../../components/icons'
import { ConfirmDialog, EmptyState, ErrorState, LoadingState, PageHeading, SkeletonCards, StatusPill } from '../../components/ui'

export type ClientSection = 'overview' | 'today' | 'routines' | 'library' | 'progress' | 'wellness' | 'payments' | 'assistant'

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
  workoutRoutineId,
  invitedTrainer,
  onInvitationUsed,
}: {
  section: ClientSection
  token: string
  profile: SessionProfile
  liveRevision?: number
  onNavigate?: (section: ClientSection, routineId?: number) => void
  workoutRoutineId?: number
  invitedTrainer?: string
  onInvitationUsed?: () => void
}) {
  switch (section) {
    case 'today':
      return <WorkoutToday token={token} userId={profile.id} initialRoutineId={workoutRoutineId}
        onRoutines={() => onNavigate?.('routines')} onProgress={() => onNavigate?.('progress')} onLibrary={() => onNavigate?.('library')} />
    case 'routines':
      return <ClientRoutinesPage token={token} liveRevision={liveRevision} invitedTrainer={invitedTrainer} onInvitationUsed={onInvitationUsed}
        onTrain={(id) => onNavigate?.('today', id)} onLibrary={() => onNavigate?.('library')} />
    case 'library':
      return <ExerciseLibrary token={token} userId={profile.id} liveRevision={liveRevision} />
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
  onNavigate?: (section: ClientSection, routineId?: number) => void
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
    const ready = list.filter((r) => r.dias_con_ejercicios?.length)
    return ready.find((r) => r.estado === 'en_progreso') ?? ready.find((r) => r.estado === 'pendiente') ?? ready[0] ?? null
  }, [routines.data])

  const draft = readDraft(profile.id)
  const routine = draft ? routines.data?.find((item) => item.id === draft.routineId) : focusRoutine
  const day = draft?.day ?? routine?.dias_con_ejercicios?.[0]
  const wellness = useApiData<PerfilBienestar>(routines.data && !routine && !draft ? '/mi/perfil-bienestar' : null, token)
  const guided = wellness.data?.modalidad_entrenamiento === 'guiado'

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

      {(draft || routines.data) && <section className="panel welcome-panel client-welcome">
        <div>
          <span className="eyebrow">{draft ? 'Sesión en curso' : 'Siguiente entrenamiento'}</span>
          <h2>{routine?.titulo ?? (draft ? 'Tu entrenamiento' : 'Prepara tu próximo entrenamiento')}</h2>
          <p>{day ? `Día ${day} del plan${draft ? ` · Series registradas: ${draft.sets.length}` : ''}`
            : guided ? 'Revisa el plan asignado y tu vinculación con el entrenador.'
            : wellness.data ? 'Abre una rutina personal y agrega ejercicios al día que vas a entrenar.'
            : 'Revisa tus rutinas y sus días de entrenamiento.'}</p>
          {onNavigate && <button type="button" className="button button-primary" onClick={() => {
            if (draft) onNavigate('today', draft.routineId)
            else if (routine && day) {
              startWorkout(profile.id, routine.id, day)
              onNavigate('today', routine.id)
            } else onNavigate('routines')
          }}><DumbbellIcon size={18} /> {draft ? 'Continuar sesión' : day ? 'Empezar entrenamiento' : guided ? 'Revisar mi plan' : 'Abrir mis rutinas'}</button>}
        </div>
        <div className="welcome-symbol" aria-hidden="true"><DumbbellIcon size={74} /></div>
      </section>}

      <div className="metric-grid metric-grid-four">
        <MetricCard label="Rutinas asignadas" value={routines.data ? stats.total : '—'} icon={<ClipboardIcon size={17} />} detail="Tu plan personal" />
        <MetricCard label="En progreso" value={routines.data ? stats.inProgress : '—'} icon={<DumbbellIcon size={17} />} detail="Sesiones activas" />
        <MetricCard label="Completadas" value={routines.data ? stats.completed : '—'} icon={<CheckCircleIcon size={17} />} detail="Constancia acumulada" />
        <MetricCard label="Pagos pendientes" value={orders.data ? stats.pendingOrders : '—'} icon={<ClockIcon size={17} />} detail={`Cupón: ${activeCoupon}`} />
      </div>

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
          <EmptyState title="Aún no tienes una rutina" description="Aquí aparecerán tus planes personales y las rutinas asignadas." />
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

function ClientRoutinesPage({ token, liveRevision, invitedTrainer, onInvitationUsed, onTrain, onLibrary }: {
  token: string
  liveRevision: number
  invitedTrainer?: string
  onInvitationUsed?: () => void
  onTrain: (routineId: number) => void
  onLibrary: () => void
}) {
  const routines = useApiData<Rutina[]>('/mis/rutinas', token, liveRevision)
  const profile = useApiData<PerfilBienestar>('/mi/perfil-bienestar', token, liveRevision)
  const [statusFilter, setStatusFilter] = useState('')
  const [routineSearch, setRoutineSearch] = useState('')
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
  const [changingMode, setChangingMode] = useState(Boolean(invitedTrainer))
  const proposalObjectiveValue = proposalObjective || profile.data?.objetivo || ''
  const autonomous = profile.data?.modalidad_entrenamiento === 'autonomo'

  const filteredRoutines = useMemo(() => {
    const query = routineSearch.trim().toLocaleLowerCase('es')
    return (routines.data ?? []).filter((item) =>
      (!statusFilter || item.estado === statusFilter) &&
      (!query || [item.titulo, item.descripcion].some((value) => value.toLocaleLowerCase('es').includes(query))),
    )
  }, [routines.data, statusFilter, routineSearch])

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
        action={<button type="button" className="button button-quiet" onClick={onLibrary}>Biblioteca de ejercicios</button>}
        description="Organiza tu entrenamiento por día, controla el descanso con el cronómetro integrado y registra tus cargas."
      />
      {actionError && <div className="alert alert-error" role="alert">{actionError}</div>}
      {notice && <div className="alert alert-success" role="status">{notice}</div>}

      <div className="filter-bar">
        <input
          type="search"
          aria-label="Buscar mis rutinas"
          placeholder="Buscar por título o descripción"
          value={routineSearch}
          onChange={(event) => setRoutineSearch(event.target.value)}
        />
        <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)} aria-label="Filtrar mis rutinas por estado">
          <option value="">Todas las rutinas</option>
          <option value="pendiente">Pendientes</option>
          <option value="en_progreso">En progreso</option>
          <option value="completada">Completadas</option>
        </select>
      </div>

      {profile.data && (
        <section className="panel wellness-panel">
          <div className="panel-heading">
            <div>
              <h2>{autonomous ? 'Por mi cuenta' : 'Con entrenador'}</h2>
              <p className="muted-copy">{autonomous
                ? 'Crea tu rutina desde cero o revisa un borrador del asistente. Puedes elegir y agregar tus propios ejercicios.'
                : 'Tu entrenador prepara las rutinas. Tú puedes seguir el plan y registrar tus resultados. Para armar tus propias rutinas, elige entrenar por tu cuenta.'}</p>
            </div>
          </div>
          <div className="card-actions">
            {autonomous && <a className="button button-primary button-small" href="#crear-rutina-personal">Crear mi rutina</a>}
            {autonomous && <a className="button button-quiet button-small" href="#propuesta-rutina-personal">Pedir un plan a la IA</a>}
            {!changingMode && <button type="button" className="button button-quiet button-small" onClick={() => setChangingMode(true)}>Cambiar modalidad</button>}
          </div>
          {changingMode && <TrainingModeForm
            token={token}
            profile={profile.data}
            invitedTrainer={invitedTrainer}
            onCancel={() => { setChangingMode(false); onInvitationUsed?.() }}
            onSaved={() => {
              setChangingMode(false)
              onInvitationUsed?.()
              setProposal(null)
              setNotice('Modalidad actualizada.')
              profile.reload()
              routines.reload()
            }}
          />}
        </section>
      )}

      {autonomous && (
        <section className="panel wellness-panel" id="propuesta-rutina-personal">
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

      {autonomous && (
        <section className="panel wellness-panel" id="crear-rutina-personal">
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
      {filteredRoutines.length === 0 && !routines.loading && !routines.error && (
        <EmptyState
          title={statusFilter || routineSearch.trim() ? 'No se encontraron rutinas' : 'Todavía no hay rutinas asignadas'}
          description={statusFilter || routineSearch.trim()
            ? 'Prueba cambiando la búsqueda o el filtro de estado.'
            : autonomous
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
              <span>{routine.entrenador_autor_id ? 'Plan de entrenador' : 'Rutina personal'}</span>
            </div>
            <div className="card-actions">
              <button type="button" className="button button-small button-primary" onClick={() => onTrain(routine.id)}>
                {routine.estado === 'completada' ? 'Repetir rutina' : 'Entrenar hoy'}
              </button>
              <button
                type="button"
                className="button button-small button-quiet"
                onClick={() => setSelectedId(selectedId === routine.id ? null : routine.id)}
              >
                {selectedId === routine.id ? 'Cerrar plan' : autonomous && !routine.entrenador_autor_id && routine.estado !== 'completada' ? 'Ver plan y agregar ejercicios' : 'Ver plan'}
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
                editable={autonomous && !routine.entrenador_autor_id && routine.estado !== 'completada'}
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

function TrainingModeForm({ token, profile, invitedTrainer, onCancel, onSaved }: {
  token: string
  profile: PerfilBienestar
  invitedTrainer?: string
  onCancel: () => void
  onSaved: () => void
}) {
  const [mode, setMode] = useState<PerfilBienestar['modalidad_entrenamiento']>(invitedTrainer ? 'guiado' : profile.modalidad_entrenamiento)
  const [trainer, setTrainer] = useState(invitedTrainer || String(profile.entrenador_id ?? ''))
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const trainers = useApiData<EntrenadorDisponible[]>(mode === 'guiado' ? '/entrenadores/disponibles' : null, token)
  const availableTrainer = trainers.data?.some((item) => String(item.id) === trainer) ?? false

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      await apiRequest('/mi/modalidad', {
        token,
        method: 'PATCH',
        body: { modalidad_entrenamiento: mode, entrenador_id: mode === 'guiado' ? Number(trainer) : 0 },
      })
      onSaved()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo cambiar la modalidad.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="form-grid wellness-form" onSubmit={save}>
      {error && <div className="alert alert-error span-two" role="alert">{error}</div>}
      {invitedTrainer && <p className="muted-copy span-two">Invitación pendiente. Tu modalidad actual es {profile.modalidad_entrenamiento === 'guiado' ? 'con entrenador' : 'por mi cuenta'}. Revisa el entrenador y pulsa Guardar modalidad para confirmar el cambio.</p>}
      <label>¿Cómo quieres entrenar?
        <select value={mode} disabled={busy} onChange={(event) => setMode(event.target.value as PerfilBienestar['modalidad_entrenamiento'])}>
          <option value="autonomo">Por mi cuenta, con opción de usar IA</option>
          <option value="guiado">Con un entrenador</option>
        </select>
      </label>
      {mode === 'guiado' && (
        <label>Entrenador
          <select value={availableTrainer ? trainer : ''} disabled={busy || trainers.loading} onChange={(event) => setTrainer(event.target.value)} required>
            <option value="">{trainers.loading ? 'Cargando…' : 'Escoge un entrenador'}</option>
            {(trainers.data ?? []).map((item) => <option key={item.id} value={item.id}>{item.nombre}</option>)}
          </select>
        </label>
      )}
      {mode === 'guiado' && trainers.error && <div className="span-two"><ErrorState error={trainers.error} onRetry={trainers.reload} /></div>}
      <div className="card-actions span-two">
        <button type="button" className="button button-small button-quiet" disabled={busy} onClick={onCancel}>Cancelar</button>
        <button type="submit" className="button button-small button-primary" disabled={busy || (mode === 'guiado' && (trainers.loading || !availableTrainer || !!trainers.error))}>
          {busy ? 'Guardando…' : 'Guardar modalidad'}
        </button>
      </div>
    </form>
  )
}

function RoutineDetails({ routine, token, editable }: { routine: Rutina; token: string; editable: boolean }) {
  const exercises = useApiData<EjercicioRutina[]>(`/rutinas/${routine.id}/ejercicios`, token)
  const catalog = useApiData<Ejercicio[]>(editable ? '/mis/ejercicios' : null, token)
  const [activeDay, setActiveDay] = useState<number | 'all'>('all')
  const [exerciseId, setExerciseId] = useState('')
  const [catalogSearch, setCatalogSearch] = useState('')
  const [categoryFilter, setCategoryFilter] = useState('')
  const [equipmentFilter, setEquipmentFilter] = useState('')
  const [creatingExercise, setCreatingExercise] = useState(false)
  const [createdExercise, setCreatedExercise] = useState<Ejercicio | null>(null)
  const [creationBusy, setCreationBusy] = useState(false)
  const [creationError, setCreationError] = useState('')
  const [exerciseDay, setExerciseDay] = useState('1')
  const [sets, setSets] = useState('3')
  const [repetitions, setRepetitions] = useState('10')
  const [rpe, setRpe] = useState('6-8')
  const [restSeconds, setRestSeconds] = useState('90')
  const [assignmentBusy, setAssignmentBusy] = useState(false)
  const [assignmentError, setAssignmentError] = useState('')
  const [assignmentNotice, setAssignmentNotice] = useState('')
  const dayTabs = useMemo(() => Array.from({ length: routine.dias_semana }, (_, i) => i + 1), [routine.dias_semana])
  const catalogEntries = catalog.data ?? []
  const options = createdExercise && !catalogEntries.some((item) => item.id === createdExercise.id)
    ? [...catalogEntries, createdExercise]
    : catalogEntries
  const search = searchableText(catalogSearch.trim())
  const matches = options.filter((item) =>
    searchableText(`${item.nombre} ${item.categoria} ${item.equipo ?? ''}`).includes(search) &&
    (!categoryFilter || searchableText(item.categoria) === searchableText(categoryFilter)) &&
    usesEquipment(item, equipmentFilter),
  )
  const selectedExercise = options.find((item) => String(item.id) === exerciseId)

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
      setActiveDay(Number(exerciseDay))
      setExerciseId('')
      exercises.reload()
      setAssignmentNotice('Ejercicio agregado a tu rutina.')
    } catch (reason) {
      setAssignmentError(reason instanceof Error ? reason.message : 'No se pudo agregar el ejercicio.')
    } finally {
      setAssignmentBusy(false)
    }
  }

  async function createExercise(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    setCreationBusy(true)
    setCreationError('')
    setAssignmentNotice('')
    try {
      const exercise = await apiRequest<Ejercicio>('/mis/ejercicios', {
        token,
        method: 'POST',
        body: {
          nombre: fields.get('nombre'),
          categoria: fields.get('categoria'),
          descripcion: fields.get('descripcion'),
          guia: fields.get('guia'),
          nivel: fields.get('nivel'),
          equipo: String(fields.get('equipo') ?? ''),
          video_url: String(fields.get('video_url') ?? ''),
        },
      })
      setCreatedExercise(exercise)
      setExerciseId(String(exercise.id))
      setCatalogSearch('')
      setCategoryFilter('')
      setEquipmentFilter('')
      setCreatingExercise(false)
      setAssignmentNotice('Ejercicio guardado en tu catálogo. Elige las series y pulsa Agregar a la rutina.')
      catalog.reload()
    } catch (reason) {
      setCreationError(reason instanceof Error ? reason.message : 'No se pudo crear el ejercicio.')
    } finally {
      setCreationBusy(false)
    }
  }

  return (
    <div className="assignment-panel client-plan">
      <WorkoutSessionTimer routineId={routine.id} token={token} />
      {editable && (
        <section className="wellness-panel">
          <div className="panel-heading">
            <h4>Agregar ejercicio a tu rutina</h4>
            {!creatingExercise && (
              <button type="button" className="button button-small button-quiet" disabled={assignmentBusy} onClick={() => {
                setCreationError('')
                setAssignmentError('')
                setCreatingExercise(true)
              }}>Crear ejercicio personal</button>
            )}
          </div>
          {assignmentError && <div className="alert alert-error" role="alert">{assignmentError}</div>}
          {assignmentNotice && <div className="alert alert-success" role="status">{assignmentNotice}</div>}
          {catalog.error && <ErrorState error={catalog.error} onRetry={() => catalog.reload()} />}
          {creatingExercise ? (
            <form className="form-grid wellness-form" onSubmit={createExercise}>
              {creationError && <div className="alert alert-error span-two" role="alert">{creationError}</div>}
              <label>Nombre<input name="nombre" maxLength={120} placeholder="Ej. Remo en mi máquina" required /></label>
              <label>Grupo muscular o categoría<input name="categoria" maxLength={80} placeholder="Ej. Espalda" required /></label>
              <label>Equipo<input name="equipo" maxLength={160} placeholder="Ej. Mancuernas, Banco" /></label>
              <label>Vídeo de técnica (opcional)<input name="video_url" type="url" placeholder="https://…" /></label>
              <label className="span-two">Descripción<input name="descripcion" maxLength={2000} required /></label>
              <label className="span-two">Cómo se realiza<textarea name="guia" rows={2} maxLength={2000} required /></label>
              <label>Nivel<select name="nivel"><option value="principiante">Principiante</option><option value="intermedio">Intermedio</option><option value="avanzado">Avanzado</option></select></label>
              <div className="card-actions span-two">
                <button type="button" className="button button-small button-quiet" disabled={creationBusy} onClick={() => setCreatingExercise(false)}>Volver al catálogo</button>
                <button type="submit" className="button button-small button-primary" disabled={creationBusy}>{creationBusy ? 'Guardando…' : 'Guardar y seleccionar'}</button>
              </div>
            </form>
          ) : (
          <form className="form-grid wellness-form" onSubmit={(event) => void addExercise(event)}>
            <label className="span-two">
              Buscar en el catálogo
              <input type="search" value={catalogSearch} onChange={(event) => setCatalogSearch(event.target.value)} placeholder="Nombre, músculo o equipo" />
            </label>
            <label>Grupo muscular
              <select value={categoryFilter} onChange={(event) => setCategoryFilter(event.target.value)}>
                <option value="">Todos los grupos</option>
                {catalogOptions(options.map((item) => item.categoria)).map((item) => <option key={item}>{item}</option>)}
              </select>
            </label>
            <label>Equipo
              <select value={equipmentFilter} onChange={(event) => setEquipmentFilter(event.target.value)}>
                <option value="">Cualquier equipo</option>
                {catalogOptions(options.flatMap(exerciseEquipment)).map((item) => <option key={item}>{item}</option>)}
              </select>
            </label>
            <label className="span-two">
              Ejercicio
              <select value={exerciseId} onChange={(event) => setExerciseId(event.target.value)} required>
                <option value="">{catalog.loading ? 'Cargando catálogo…' : 'Selecciona un ejercicio'}</option>
                {selectedExercise && !matches.includes(selectedExercise) && (
                  <option value={selectedExercise.id}>{selectedExercise.nombre} · {selectedExercise.categoria}</option>
                )}
                {matches.map((exercise) => (
                  <option key={exercise.id} value={exercise.id}>{exercise.nombre} · {exercise.categoria}</option>
                ))}
              </select>
            </label>
            {selectedExercise && <div className="span-two"><ExerciseGuide exercise={selectedExercise} /></div>}
            {!catalog.loading && !catalog.error && matches.length === 0 && (
              <p className="muted-copy span-two">{search || categoryFilter || equipmentFilter ? 'No hay ejercicios que coincidan con los filtros.' : 'Todavía no hay ejercicios en el catálogo. Puedes crear uno personal.'}</p>
            )}
            <label>Día<input type="number" min="1" max={routine.dias_semana} value={exerciseDay} onChange={(event) => setExerciseDay(event.target.value)} required /></label>
            <label>Series<input type="number" min="1" max="20" value={sets} onChange={(event) => setSets(event.target.value)} required /></label>
            <label>Repeticiones<input type="number" min="1" max="100" value={repetitions} onChange={(event) => setRepetitions(event.target.value)} required /></label>
            <label>Rango RPE<input value={rpe} onChange={(event) => setRpe(event.target.value)} maxLength={20} required /></label>
            <label>Descanso (segundos)<input type="number" min="0" max="600" value={restSeconds} onChange={(event) => setRestSeconds(event.target.value)} required /></label>
            <div className="span-two">
              <button type="submit" className="button button-primary button-small" disabled={assignmentBusy || !selectedExercise}>
                {assignmentBusy ? 'Agregando…' : 'Agregar a la rutina'}
              </button>
            </div>
          </form>
          )}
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
            ? editable ? 'Agrega ejercicios para armar tu rutina.' : 'Esta rutina todavía no tiene ejercicios.'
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

function searchableText(value: string) {
  return value.toLocaleLowerCase('es').normalize('NFD').replace(/\p{Diacritic}/gu, '')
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
        body: {
          rutina_id: routineId,
          duracion_minutos: durationMinutes,
          clave_registro: `cronometro-${routineId}-${startedAt}`,
        },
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
        <small>Cada sesión se guarda por separado. Puedes volver a usar esta rutina.</small>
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
            <PlayIcon size={13} /> Iniciar otra sesión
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
  const video = item.ejercicio ? techniqueVideo(item.ejercicio) : null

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
          <button type="button" className="text-button" aria-expanded={showGuide} onClick={() => setShowGuide(!showGuide)}>
            {showGuide ? 'Ocultar técnica' : 'Ver guía técnica'}
          </button>
        )}
        {video && !showGuide && (
          <a className="inline-video-link" href={video} target="_blank" rel="noreferrer">
            <VideoIcon size={13} /> Ver video <ExternalLinkIcon size={11} />
          </a>
        )}
        <button type="button" className="text-button record-inline-btn" onClick={() => setShowForm(!showForm)}>
          {showForm ? 'Cerrar registro' : 'Registrar serie →'}
        </button>
      </div>

      {showGuide && item.ejercicio && (
        <div className="guide-drawer">
          <ExerciseGuideContent key={item.ejercicio.id} exercise={item.ejercicio} showImage />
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
  const [exerciseFilter, setExerciseFilter] = useState('')
  const exerciseOptions = Array.from(new Map((progress.data ?? []).flatMap((result) =>
    result.ejercicio_id && result.ejercicio_nombre ? [[String(result.ejercicio_id), result.ejercicio_nombre] as const] : [],
  )).entries()).sort((a, b) => a[1].localeCompare(b[1], 'es'))
  const visibleResults = (progress.data ?? []).filter((result) => !exerciseFilter || String(result.ejercicio_id) === exerciseFilter)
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
          <button type="button" className="button button-dark" onClick={() => { sessions.reload(); progress.reload() }} disabled={progress.loading || sessions.loading}>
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
        {sessions.data && sessions.data.length > 0 && (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Rutina</th><th>Fecha</th><th>Duración</th></tr></thead>
              <tbody>
                {sessions.data.map((session) => (
                  <tr key={session.id}>
                    <td><strong>{session.rutina_titulo || 'Sesión libre'}</strong>{session.dia && <small className="block-note">Día {session.dia}</small>}</td>
                    <td>{session.completada_en ? new Date(session.completada_en).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) : '—'}</td>
                    <td>{session.duracion_minutos} min</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {progress.loading && <LoadingState label="Cargando tu progreso…" />}
        {progress.error && <ErrorState error={progress.error} onRetry={() => progress.reload()} />}
        {exerciseOptions.length > 0 && (
          <div className="filter-bar">
            <label className="workout-history-filter">Historial por ejercicio
              <select value={exerciseFilter} onChange={(event) => setExerciseFilter(event.target.value)}>
                <option value="">Todos los ejercicios</option>
                {exerciseOptions.map(([id, name]) => <option key={id} value={id}>{name}</option>)}
              </select>
            </label>
          </div>
        )}
        {!progress.loading && !progress.error && progress.data?.length === 0 && (
          <EmptyState title="Aún no tienes registros" description="Cuando registres una sesión, aparecerá aquí junto con los comentarios de tu entrenador." />
        )}
        <div className="report-grid">
          {visibleResults.map((result) => (
            <article className="report-client-block" key={result.id}>
              <div className="report-row">
                <div>
                  <strong>{result.ejercicio_nombre || 'Ejercicio archivado'}</strong>
                  <small>{result.created_at ? new Date(result.created_at).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }) : 'Sesión registrada'}</small>
                  <small>{result.numero_serie ? `Serie ${result.numero_serie}` : `${result.series_completadas} series`} · {result.repeticiones} reps · {result.peso_kg} kg · RPE {result.rpe}/10</small>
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
