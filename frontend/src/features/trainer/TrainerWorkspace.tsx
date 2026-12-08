import { useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { apiRequest, decodeProfile, useApiData } from '../../services/api'
import type { Cliente, Ejercicio, EjercicioRutina, PropuestaRutina, RespuestaPropuestaRutina, Rutina, SessionProfile } from '../../services/api'
import {
  ChartIcon,
  CheckCircleIcon,
  ChevronRightIcon,
  ClipboardIcon,
  ClockIcon,
  CloseIcon,
  DumbbellIcon,
  ExternalLinkIcon,
  PlusIcon,
  SearchIcon,
  TrashIcon,
  UsersIcon,
  VideoIcon,
} from '../../components/icons'
import { GymAssistant } from '../assistant/GymAssistant'
import { ExercisesPage } from './TrainerExercises'
import { ProgressPage } from './TrainerProgress'
import { TrainerTemplates } from './TrainerTemplates'
import { ConfirmDialog, EmptyState, ErrorState, LoadingState, PageHeading, SkeletonCards, StatusPill } from '../../components/ui'

export type TrainerSection = 'overview' | 'clients' | 'routines' | 'templates' | 'exercises' | 'progress' | 'assistant'

interface TrainerWorkspaceProps {
  section: TrainerSection
  token: string
  profile: SessionProfile
  liveRevision?: number
  focusedClientId?: number | null
  onClearFocusedClient?: () => void
  onNavigate?: (section: TrainerSection, clientId?: number) => void
}

const objectivePresets = [
  'Hipertrofia muscular',
  'Fuerza máxima',
  'Pérdida de grasa',
  'Movilidad y postura',
  'Resistencia general',
]

export function TrainerWorkspace({
  section,
  token,
  profile,
  liveRevision = 0,
  focusedClientId = null,
  onClearFocusedClient,
  onNavigate,
}: TrainerWorkspaceProps) {
  switch (section) {
    case 'clients':
      return <ClientsPage token={token} liveRevision={liveRevision} onNavigate={onNavigate} />
    case 'routines':
      return (
        <RoutinesPage
          token={token}
          liveRevision={liveRevision}
          initialClientId={focusedClientId}
          onClearInitialClient={onClearFocusedClient}
        />
      )
    case 'exercises':
      return <ExercisesPage token={token} />
    case 'templates':
      return <TrainerTemplates token={token} liveRevision={liveRevision} />
    case 'progress':
      return <ProgressPage token={token} liveRevision={liveRevision} initialClientId={focusedClientId} />
    case 'assistant':
      return <GymAssistant token={token} role="entrenador" />
    default:
      return <TrainerOverview token={token} profile={profile} liveRevision={liveRevision} onNavigate={onNavigate} />
  }
}

function TrainerOverview({
  token,
  profile,
  liveRevision,
  onNavigate,
}: {
  token: string
  profile: SessionProfile
  liveRevision: number
  onNavigate?: (section: TrainerSection, clientId?: number) => void
}) {
  const clients = useApiData<Cliente[]>('/clientes', token, liveRevision)
  const routines = useApiData<Rutina[]>('/rutinas', token, liveRevision)
  const busy = clients.loading || routines.loading

  const stats = useMemo(() => {
    const list = routines.data ?? []
    const pendiente = list.filter((item) => item.estado === 'pendiente').length
    const enProgreso = list.filter((item) => item.estado === 'en_progreso').length
    const completada = list.filter((item) => item.estado === 'completada').length
    const total = list.length || 1
    return {
      pendiente,
      enProgreso,
      completada,
      pctPendiente: Math.round((pendiente / total) * 100),
      pctProgreso: Math.round((enProgreso / total) * 100),
      pctCompletada: Math.round((completada / total) * 100),
    }
  }, [routines.data])

  return (
    <>
      <PageHeading
        eyebrow="VISTA GENERAL"
        title={`Hola, ${profile.nombre}`}
        description="Supervisa tu cartera, organiza planes diarios y revisa el avance de cada cliente."
      />
      {busy && !clients.data && !routines.data && <SkeletonCards count={3} />}
      {(clients.error || routines.error) && (
        <ErrorState
          error={clients.error || routines.error}
          onRetry={() => {
            clients.reload()
            routines.reload()
          }}
        />
      )}

      <div className="panel welcome-panel">
        <div>
          <h2>Gestiona tus entrenamientos</h2>
          {onNavigate && (
            <div className="quick-actions">
              <button type="button" className="button button-primary button-small" onClick={() => onNavigate('clients')}>
                <PlusIcon size={14} /> Gestionar clientes
              </button>
              <button type="button" className="button button-quiet button-small" onClick={() => onNavigate('routines')}>
                <ClipboardIcon size={14} /> Crear rutina
              </button>
              <button type="button" className="button button-quiet button-small" onClick={() => onNavigate('exercises')}>
                <DumbbellIcon size={14} /> Catálogo de ejercicios
              </button>
              <button type="button" className="button button-quiet button-small" onClick={() => onNavigate('progress')}>
                <ChartIcon size={14} /> Ver progreso
              </button>
            </div>
          )}
        </div>
        <div className="welcome-symbol" aria-hidden="true"><ClipboardIcon size={74} /></div>
      </div>

      <div className="metric-grid metric-grid-four">
        <MetricCard label="Clientes activos" value={clients.data?.length ?? '—'} icon={<UsersIcon size={17} />} detail="En tu cartera" />
        <MetricCard label="Rutinas totales" value={routines.data?.length ?? '—'} icon={<ClipboardIcon size={17} />} detail="Planes diseñados" />
        <MetricCard label="En seguimiento" value={stats.pendiente + stats.enProgreso} icon={<ClockIcon size={17} />} detail={`${stats.enProgreso} en progreso`} />
        <MetricCard label="Completadas" value={stats.completada} icon={<CheckCircleIcon size={17} />} detail="Ciclos finalizados" />
      </div>

      {routines.data && routines.data.length > 0 && (
        <section className="panel">
          <div className="panel-heading">
            <div><span className="eyebrow">DISTRIBUCIÓN</span><h2>Estado de tus rutinas</h2></div>
            <span className="count-badge">{routines.data.length}</span>
          </div>
          <div className="segmented-bar" role="img" aria-label="Distribución de estados de rutinas">
            {stats.pendiente > 0 && <span className="seg-pendiente" style={{ width: `${stats.pctPendiente}%` }} />}
            {stats.enProgreso > 0 && <span className="seg-en_progreso" style={{ width: `${stats.pctProgreso}%` }} />}
            {stats.completada > 0 && <span className="seg-completada" style={{ width: `${stats.pctCompletada}%` }} />}
          </div>
          <div className="segmented-legend">
            <span><i className="dot-pendiente" /> Pendientes: <strong>{stats.pendiente}</strong></span>
            <span><i className="dot-en_progreso" /> En progreso: <strong>{stats.enProgreso}</strong></span>
            <span><i className="dot-completada" /> Completadas: <strong>{stats.completada}</strong></span>
          </div>
        </section>
      )}

      <div className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">RECIENTES</span><h2>Últimas rutinas</h2></div>
          {onNavigate && <button type="button" className="text-button" onClick={() => onNavigate('routines')}>Gestionar todas →</button>}
        </div>
        {routines.data?.length ? (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Plan</th><th>Cliente</th><th>Frecuencia</th><th>Estado</th></tr></thead>
              <tbody>
                {routines.data.slice(0, 6).map((routine) => (
                  <tr key={routine.id}>
                    <td><strong>{routine.titulo}</strong></td>
                    <td>{routine.cliente?.nombre ?? `Cliente #${routine.cliente_id}`}</td>
                    <td>{routine.dias_semana} días/semana</td>
                    <td><StatusPill value={routine.estado} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : !busy && <EmptyState title="Aún no hay rutinas" description="Crea el primer plan y asígnalo a un cliente." />}
      </div>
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

function ClientsPage({
  token,
  liveRevision,
  onNavigate,
}: {
  token: string
  liveRevision: number
  onNavigate?: (section: TrainerSection, clientId?: number) => void
}) {
  const [statusFilter, setStatusFilter] = useState('')
  const [search, setSearch] = useState('')
  const path = statusFilter ? `/clientes?estado=${encodeURIComponent(statusFilter)}` : '/clientes'
  const clients = useApiData<Cliente[]>(path, token, liveRevision)

  const [objectiveInput, setObjectiveInput] = useState('')
  const [selectedClient, setSelectedClient] = useState<Cliente | null>(null)
  const [editingClient, setEditingClient] = useState(false)
  const [formError, setFormError] = useState('')
  const [success, setSuccess] = useState('')
  const [busy, setBusy] = useState(false)
  const [inviteMessage, setInviteMessage] = useState('')
  const trainerId = decodeProfile(token)?.entrenador_id
  const invitationURL = trainerId ? new URL(`/?entrenador=${trainerId}`, window.location.origin).href : ''

  async function copyInvitation() {
    try {
      await navigator.clipboard.writeText(invitationURL)
      setInviteMessage('Enlace copiado. Envíalo al cliente para que confirme la invitación desde su cuenta.')
    } catch {
      setInviteMessage('Selecciona y copia el enlace del campo.')
    }
  }

  const filteredClients = useMemo(() => {
    const term = search.trim().toLowerCase()
    if (!term) return clients.data ?? []
    return (clients.data ?? []).filter((client) =>
      client.nombre.toLowerCase().includes(term) ||
      client.correo.toLowerCase().includes(term) ||
      client.objetivo.toLowerCase().includes(term),
    )
  }, [clients.data, search])

  async function createClient(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const target = event.currentTarget
    const form = new FormData(target)
    setBusy(true)
    setFormError('')
    setSuccess('')
    try {
      await apiRequest('/clientes', {
        token,
        method: 'POST',
        body: {
          nombre: String(form.get('nombre')),
          correo: String(form.get('correo')),
          objetivo: objectiveInput.trim() || String(form.get('objetivo')),
          entrenador_id: decodeProfile(token)?.entrenador_id ?? 0,
        },
      })
      target.reset()
      setObjectiveInput('')
      setSuccess('El cliente se agregó correctamente.')
      clients.reload()
    } catch (reason) {
      setFormError(reason instanceof Error ? reason.message : 'No se pudo crear el cliente.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="TU COMUNIDAD"
        title="Clientes"
        description="Administra a las personas que entrenas, consulta sus rutinas y accede a su progreso."
      />
      {invitationURL && (
        <section className="panel wellness-panel">
          <h2>Invitar a un cliente con cuenta</h2>
          <p className="muted-copy">Comparte tu enlace. El cliente inicia sesión y confirma que quiere entrenar contigo. Entonces aparecerá en tu lista.</p>
          <div className="wellness-lookup">
            <label>Enlace de invitación<input type="url" value={invitationURL} readOnly onFocus={(event) => event.target.select()} /></label>
            <button type="button" className="button button-primary button-small" onClick={() => void copyInvitation()}>Copiar invitación</button>
          </div>
          {inviteMessage && <p role="status" className="muted-copy">{inviteMessage}</p>}
        </section>
      )}

      <div className="split-layout">
        <section className="panel form-panel">
          <div className="panel-heading"><div><h2>Agregar ficha sin cuenta</h2></div></div>
          <p className="muted-copy">Usa esta ficha para llevar un registro manual. Para que el cliente reciba y registre entrenamientos en la app, comparte la invitación.</p>
          {formError && <div className="alert alert-error" role="alert">{formError}</div>}
          {success && <div className="alert alert-success" role="status">{success}</div>}
          <form className="form-stack" onSubmit={createClient}>
            <label>Nombre completo<input name="nombre" required maxLength={120} placeholder="Ej. Camila Paredes" /></label>
            <label>Correo electrónico<input name="correo" type="email" required maxLength={254} placeholder="camila@ejemplo.com" /></label>
            <label>
              Objetivo principal
              <textarea
                name="objetivo"
                value={objectiveInput}
                onChange={(event) => setObjectiveInput(event.target.value)}
                required
                rows={3}
                maxLength={300}
                placeholder="Ej. mejorar fuerza en tren inferior y crear hábito 3 días/semana"
              />
            </label>
            <div className="chip-row" aria-label="Objetivos sugeridos">
              {objectivePresets.map((preset) => (
                <button
                  type="button"
                  key={preset}
                  className={`chip-button ${objectiveInput === preset ? 'chip-active' : ''}`}
                  onClick={() => setObjectiveInput(preset)}
                >
                  {preset}
                </button>
              ))}
            </div>
            <button type="submit" className="button button-primary" disabled={busy}>{busy ? 'Guardando…' : 'Agregar cliente'} →</button>
          </form>
        </section>

        <section className="panel list-panel">
          <div className="panel-heading">
            <div><span className="eyebrow">CARTERA</span><h2>Personas</h2></div>
            <span className="count-badge">{filteredClients.length}</span>
          </div>

          <div className="filter-bar">
            <div className="search-input-wrap">
              <SearchIcon size={16} />
              <input
                type="search"
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Buscar por nombre, correo u objetivo…"
                aria-label="Buscar cliente"
              />
            </div>
            <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)} aria-label="Filtrar clientes por estado de rutina">
              <option value="">Todos los estados</option>
              <option value="pendiente">Con rutina pendiente</option>
              <option value="en_progreso">Con rutina en progreso</option>
              <option value="completada">Con rutina completada</option>
            </select>
          </div>

          {clients.loading && <LoadingState />}
          {clients.error && <ErrorState error={clients.error} onRetry={() => clients.reload()} />}
          {filteredClients.length === 0 && !clients.loading && (
            <EmptyState
              title="No hay clientes que coincidan"
              description={statusFilter || search ? 'Prueba cambiando el filtro o el término de búsqueda.' : 'Agrega a tu primer cliente desde el formulario.'}
            />
          )}

          <div className="person-list">
            {filteredClients.map((client) => (
              <button
                type="button"
                className={`person-row person-row-button ${selectedClient?.id === client.id ? 'person-row-active' : ''}`}
                key={client.id}
                onClick={() => { setEditingClient(false); setSelectedClient(client) }}
              >
                <span className="avatar">{initials(client.nombre)}</span>
                <div className="person-info">
                  <strong>{client.nombre}</strong>
                  <span>{client.correo}</span>
                  <small>{client.objetivo}</small>
                </div>
                <div className="person-badges">
                  <span className="source-tag">{client.rutinas?.length ?? 0} rutinas</span>
                  <span className="row-arrow"><ChevronRightIcon size={16} /></span>
                </div>
              </button>
            ))}
          </div>
        </section>
      </div>

      {selectedClient && (
        <div className="modal-backdrop" role="presentation" onClick={() => setSelectedClient(null)}>
          <div className="modal-card modal-wide" role="dialog" aria-modal="true" aria-labelledby="client-drawer-title" onClick={(event) => event.stopPropagation()}>
            <div className="modal-head">
              <div className="drawer-title-wrap">
                <span className="avatar avatar-dark">{initials(selectedClient.nombre)}</span>
                <div>
                  <span className="eyebrow">FICHA DE CLIENTE #{selectedClient.id}</span>
                  <h3 id="client-drawer-title">{selectedClient.nombre}</h3>
                </div>
              </div>
              <button type="button" className="icon-button" onClick={() => setSelectedClient(null)} aria-label="Cerrar ficha">
                <CloseIcon size={18} />
              </button>
            </div>

            <div className="detail-stack">
              <div className="drawer-meta-grid">
                <div><span className="eyebrow">CORREO</span><p className="detail-copy">{selectedClient.correo}</p></div>
                <div><span className="eyebrow">OBJETIVO</span><p className="detail-copy">{selectedClient.objetivo}</p></div>
              </div>
              {editingClient ? (
                <EditClientForm
                  key={selectedClient.id}
                  client={selectedClient}
                  token={token}
                  onCancel={() => setEditingClient(false)}
                  onSaved={(updated) => {
                    setSelectedClient((current) => current?.id === updated.id ? { ...current, ...updated } : current)
                    setEditingClient(false)
                    setSuccess('Ficha del cliente actualizada.')
                    clients.reload()
                  }}
                />
              ) : (
                <div>
                  <button type="button" className="button button-quiet button-small" onClick={() => setEditingClient(true)}>Editar ficha</button>
                </div>
              )}

              <div>
                <div className="panel-heading">
                  <div><span className="eyebrow">PLANES ASIGNADOS</span><h4>Rutinas del cliente</h4></div>
                  <span className="count-badge">{selectedClient.rutinas?.length ?? 0}</span>
                </div>
                {!selectedClient.rutinas?.length ? (
                  <p className="muted-copy">Este cliente todavía no tiene rutinas asignadas.</p>
                ) : (
                  <div className="assignment-list">
                    {selectedClient.rutinas.map((rutina) => (
                      <div className="assignment-row" key={rutina.id}>
                        <div>
                          <strong>{rutina.titulo}</strong>
                          <small className="block-note">{rutina.dias_semana} días/semana · {rutina.descripcion}</small>
                        </div>
                        <StatusPill value={rutina.estado} />
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {onNavigate && (
                <div className="modal-actions modal-actions-spread">
                  <button
                    type="button"
                    className="button button-quiet"
                    onClick={() => {
                      const id = selectedClient.id
                      setSelectedClient(null)
                      onNavigate('progress', id)
                    }}
                  >
                    <ChartIcon size={15} /> Ver progreso
                  </button>
                  <button
                    type="button"
                    className="button button-primary"
                    onClick={() => {
                      const id = selectedClient.id
                      setSelectedClient(null)
                      onNavigate('routines', id)
                    }}
                  >
                    <PlusIcon size={15} /> Crear rutina para este cliente
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  )
}

function EditClientForm({ client, token, onCancel, onSaved }: {
  client: Cliente
  token: string
  onCancel: () => void
  onSaved: (client: Cliente) => void
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    setError('')
    setBusy(true)
    try {
      const updated = await apiRequest<Cliente>(`/clientes/${client.id}`, {
        token,
        method: 'PUT',
        body: {
          nombre: String(fields.get('nombre') ?? '').trim(),
          correo: String(fields.get('correo') ?? '').trim(),
          objetivo: String(fields.get('objetivo') ?? '').trim(),
        },
      })
      onSaved(updated)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo actualizar la ficha.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="form-stack" onSubmit={save}>
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      <label>Nombre completo<input name="nombre" defaultValue={client.nombre} maxLength={120} required disabled={busy} /></label>
      <label>Correo electrónico<input name="correo" type="email" defaultValue={client.correo} maxLength={254} required disabled={busy} /></label>
      <label>Objetivo<textarea name="objetivo" defaultValue={client.objetivo} maxLength={300} rows={3} required disabled={busy} /></label>
      <div className="card-actions">
        <button type="button" className="button button-quiet button-small" onClick={onCancel} disabled={busy}>Cancelar</button>
        <button type="submit" className="button button-primary button-small" disabled={busy}>{busy ? 'Guardando…' : 'Guardar cambios'}</button>
      </div>
    </form>
  )
}

function RoutinesPage({
  token,
  liveRevision,
  initialClientId,
  onClearInitialClient,
}: {
  token: string
  liveRevision: number
  initialClientId?: number | null
  onClearInitialClient?: () => void
}) {
  const [statusFilter, setStatusFilter] = useState('')
  const [clientFilter, setClientFilter] = useState('')
  const routinesPath = statusFilter ? `/rutinas?estado=${encodeURIComponent(statusFilter)}` : '/rutinas'
  const routines = useApiData<Rutina[]>(routinesPath, token, liveRevision)
  const clients = useApiData<Cliente[]>('/clientes', token, liveRevision)
  const exercises = useApiData<Ejercicio[]>('/ejercicios', token)

  const [selectedId, setSelectedId] = useState<number | null>(null)
  const [activeDay, setActiveDay] = useState<number | 'all'>('all')
  const [assignDay, setAssignDay] = useState('1')
  const [assignRpe, setAssignRpe] = useState('7-8')
  const [assignRest, setAssignRest] = useState('90')

  const assignments = useApiData<EjercicioRutina[]>(selectedId ? `/rutinas/${selectedId}/ejercicios` : null, token)
  const [editing, setEditing] = useState<Rutina | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Rutina | null>(null)
  const [deleting, setDeleting] = useState(false)
  const [formError, setFormError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [assignmentError, setAssignmentError] = useState('')
  const [assignmentNotice, setAssignmentNotice] = useState('')
  const [preselectedClient, setPreselectedClient] = useState(() => (initialClientId ? String(initialClientId) : ''))
  const [proposalClient, setProposalClient] = useState(() => (initialClientId ? String(initialClientId) : ''))
  const [proposalObjective, setProposalObjective] = useState('')
  const [proposalDays, setProposalDays] = useState('3')
  const [proposal, setProposal] = useState<PropuestaRutina | null>(null)
  const [proposalError, setProposalError] = useState('')
  const [proposalNotice, setProposalNotice] = useState('')
  const [generatingProposal, setGeneratingProposal] = useState(false)
  const [applyingProposal, setApplyingProposal] = useState(false)
  const selectedProposalClient = clients.data?.find((client) => String(client.id) === proposalClient)
  const proposalObjectiveValue = proposalObjective || selectedProposalClient?.objetivo || ''

  const filteredRoutines = useMemo(() => {
    const list = routines.data ?? []
    if (!clientFilter) return list
    return list.filter((item) => String(item.cliente_id) === clientFilter)
  }, [routines.data, clientFilter])

  const groupedAssignments = useMemo(() => {
    const items = assignments.data ?? []
    if (activeDay === 'all') return items
    return items.filter((item) => item.dia === activeDay)
  }, [assignments.data, activeDay])

  async function saveRoutine(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const target = event.currentTarget
    const form = new FormData(target)
    setBusy(true)
    setFormError('')
    setNotice('')
    const routineData = {
      titulo: String(form.get('titulo')),
      descripcion: String(form.get('descripcion')),
      dias_semana: Number(form.get('dias_semana')),
      cliente_id: Number(form.get('cliente_id')),
    }
    try {
      const saved = await apiRequest<Rutina>(editing ? `/rutinas/${editing.id}` : '/rutinas', {
        token,
        method: editing ? 'PUT' : 'POST',
        body: routineData,
      })
      setEditing(null)
      setPreselectedClient('')
      onClearInitialClient?.()
      target.reset()
      if (!editing) {
        setStatusFilter('')
        setClientFilter('')
        setSelectedId(saved.id)
        setActiveDay('all')
        setAssignDay('1')
      }
      setNotice(editing ? 'Los cambios de la rutina se guardaron.' : 'Rutina creada. Agrega los ejercicios en su plan por días.')
      routines.reload()
    } catch (reason) {
      setFormError(reason instanceof Error ? reason.message : 'No se pudo guardar la rutina.')
    } finally {
      setBusy(false)
    }
  }

  async function confirmDeleteRoutine() {
    if (!deleteTarget) return
    setDeleting(true)
    setFormError('')
    setNotice('')
    try {
      await apiRequest(`/rutinas/${deleteTarget.id}`, { token, method: 'DELETE' })
      if (selectedId === deleteTarget.id) setSelectedId(null)
      if (editing?.id === deleteTarget.id) setEditing(null)
      setNotice(`Se eliminó la rutina "${deleteTarget.titulo}".`)
      setDeleteTarget(null)
      routines.reload()
    } catch (reason) {
      setFormError(reason instanceof Error ? reason.message : 'No se pudo eliminar la rutina.')
      setDeleteTarget(null)
    } finally {
      setDeleting(false)
    }
  }

  async function assignExercise(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!selectedId) return
    const target = event.currentTarget
    const form = new FormData(target)
    setAssignmentError('')
    setAssignmentNotice('')
    try {
      await apiRequest(`/rutinas/${selectedId}/ejercicios`, {
        token,
        method: 'POST',
        body: {
          ejercicio_id: Number(form.get('ejercicio_id')),
          dia: Number(assignDay),
          series: Number(form.get('series')),
          repeticiones: Number(form.get('repeticiones')),
          rango_rpe: assignRpe.trim() || String(form.get('rango_rpe')),
          descanso_seg: Number(assignRest),
          notas: String(form.get('notas') ?? ''),
        },
      })
      target.reset()
      setAssignmentNotice('Ejercicio asignado al plan.')
      assignments.reload()
    } catch (reason) {
      setAssignmentError(reason instanceof Error ? reason.message : 'No se pudo asignar el ejercicio.')
    }
  }

  async function generateProposal(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!proposalClient) return
    setGeneratingProposal(true)
    setProposalError('')
    setProposalNotice('')
    setProposal(null)
    try {
      const result = await apiRequest<RespuestaPropuestaRutina>(`/clientes/${proposalClient}/rutinas/propuestas`, {
        token,
        method: 'POST',
        body: { objetivo: proposalObjectiveValue, dias_semana: Number(proposalDays) },
      })
      setProposal(result.propuesta)
      setProposalNotice('Borrador listo. La rutina solo se asignará cuando confirmes la aprobación.')
    } catch (reason) {
      setProposalError(reason instanceof Error ? reason.message : 'No se pudo generar la propuesta.')
    } finally {
      setGeneratingProposal(false)
    }
  }

  async function applyProposal() {
    if (!proposal || !proposalClient) return
    setApplyingProposal(true)
    setProposalError('')
    setProposalNotice('')
    try {
      const routine = await apiRequest<Rutina>(`/clientes/${proposalClient}/rutinas/propuestas/aplicar`, {
        token,
        method: 'POST',
        body: proposal,
      })
      setProposal(null)
      setSelectedId(routine.id)
      routines.reload()
      setProposalNotice(`Se aprobó y asignó la rutina "${routine.titulo}".`)
    } catch (reason) {
      setProposalError(reason instanceof Error ? reason.message : 'No se pudo aplicar la propuesta.')
    } finally {
      setApplyingProposal(false)
    }
  }

  function beginEdit(routine: Rutina) {
    setEditing(routine)
    setPreselectedClient(String(routine.cliente_id))
    setNotice('')
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  function toggleRoutinePlan(routine: Rutina) {
    const next = selectedId === routine.id ? null : routine.id
    setSelectedId(next)
    setActiveDay('all')
    setAssignDay('1')
    setAssignmentNotice('')
    setAssignmentError('')
  }

  return (
    <>
      <PageHeading
        eyebrow="PLANIFICACIÓN"
        title="Rutinas"
        description="Diseña bloques semanales, asigna ejercicios por día con RPE y descanso, o ajusta planes existentes."
      />

      <section className="panel wellness-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">ASISTENTE DE PLANIFICACIÓN</span><h2>Proponer rutina con IA</h2></div>
        </div>
        <p className="muted-copy">Genera un borrador para un cliente guiado de tu cartera. Revísalo y apruébalo antes de asignarlo.</p>
        {proposalError && <div className="alert alert-error" role="alert">{proposalError}</div>}
        {proposalNotice && <div className="alert alert-success" role="status">{proposalNotice}</div>}
        {clients.error && <ErrorState error={clients.error} onRetry={() => clients.reload()} />}
        <form className="form-grid wellness-form" onSubmit={(event) => void generateProposal(event)}>
          <label>
            Cliente guiado
            <select
              value={proposalClient}
              onChange={(event) => {
                const nextClient = event.target.value
                setProposalClient(nextClient)
                setProposalObjective(clients.data?.find((client) => String(client.id) === nextClient)?.objetivo ?? '')
                setProposal(null)
                setProposalError('')
                setProposalNotice('')
              }}
              required
            >
              <option value="">Selecciona un cliente</option>
              {clients.data?.map((client) => <option key={client.id} value={client.id}>{client.nombre}</option>)}
            </select>
          </label>
          <label>
            Días por semana
            <input type="number" min="1" max="7" value={proposalDays} onChange={(event) => setProposalDays(event.target.value)} required />
          </label>
          <label className="span-two">
            Objetivo del plan
            <input value={proposalObjectiveValue} onChange={(event) => setProposalObjective(event.target.value)} maxLength={300} required />
          </label>
          <div className="span-two">
            <button type="submit" className="button button-primary button-small" disabled={generatingProposal || clients.loading || !proposalClient}>
              {generatingProposal ? 'Generando propuesta…' : 'Generar borrador'}
            </button>
          </div>
        </form>
        {proposal && (
          <div className="proposal-preview">
            <div className="panel-heading">
              <div><span className="eyebrow">BORRADOR · PENDIENTE DE APROBACIÓN</span><h3>{proposal.titulo}</h3></div>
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
              <button type="button" className="button button-small button-quiet" onClick={() => { setProposal(null); setProposalNotice('') }} disabled={applyingProposal}>Descartar</button>
              <button type="button" className="button button-small button-primary" onClick={() => void applyProposal()} disabled={applyingProposal}>
                {applyingProposal ? 'Asignando…' : 'Aprobar y asignar rutina'}
              </button>
            </div>
          </div>
        )}
      </section>

      <section className="panel form-panel routine-form-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">{editing ? 'ACTUALIZAR PLAN' : 'NUEVO PLAN'}</span><h2>{editing ? 'Editar rutina' : 'Crear rutina'}</h2></div>
          {editing && <button type="button" className="text-button" onClick={() => { setEditing(null); setPreselectedClient('') }}>Cancelar edición</button>}
        </div>
        {formError && <div className="alert alert-error" role="alert">{formError}</div>}
        {notice && <div className="alert alert-success" role="status">{notice}</div>}
        {clients.error && <ErrorState error={clients.error} onRetry={() => clients.reload()} />}
        {!clients.loading && clients.data?.length === 0 && <div className="alert alert-warning">Agrega primero un cliente para crear una rutina.</div>}

        <form key={`${editing?.id ?? 'new'}-${preselectedClient}`} className="form-grid" onSubmit={saveRoutine}>
          <label>Título<input name="titulo" defaultValue={editing?.titulo ?? ''} required maxLength={120} placeholder="Ej. Fuerza Torso / Pierna" /></label>
          <label>
            Cliente
            <select name="cliente_id" defaultValue={editing?.cliente_id ?? preselectedClient} required>
              <option value="" disabled>Selecciona cliente</option>
              {clients.data?.map((client) => <option key={client.id} value={client.id}>{client.nombre}</option>)}
            </select>
          </label>
          <label>
            Días por semana
            <select name="dias_semana" defaultValue={editing?.dias_semana ?? 3}>
              {[1, 2, 3, 4, 5, 6, 7].map((days) => <option key={days} value={days}>{days} días</option>)}
            </select>
          </label>
          <label className="span-two">Descripción<textarea name="descripcion" defaultValue={editing?.descripcion ?? ''} required rows={2} maxLength={500} placeholder="Objetivo del bloque, progresión y recomendaciones" /></label>
          <div className="span-two">
            <button type="submit" className="button button-primary" disabled={busy || clients.data?.length === 0}>
              {busy ? 'Guardando…' : editing ? 'Guardar cambios' : 'Crear rutina'} →
            </button>
          </div>
        </form>
      </section>

      <div className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">PLANES ACTIVOS</span><h2>Tus rutinas</h2></div>
          <span className="count-badge">{filteredRoutines.length}</span>
        </div>

        <div className="filter-bar">
          <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)} aria-label="Filtrar rutinas por estado">
            <option value="">Todos los estados</option>
            <option value="pendiente">Pendiente</option>
            <option value="en_progreso">En progreso</option>
            <option value="completada">Completada</option>
          </select>
          <select value={clientFilter} onChange={(event) => setClientFilter(event.target.value)} aria-label="Filtrar rutinas por cliente">
            <option value="">Todos los clientes</option>
            {clients.data?.map((client) => <option key={client.id} value={client.id}>{client.nombre}</option>)}
          </select>
        </div>

        {routines.loading && <LoadingState />}
        {routines.error && <ErrorState error={routines.error} onRetry={() => routines.reload()} />}
        {filteredRoutines.length === 0 && !routines.loading && (
          <EmptyState title="No hay rutinas disponibles" description="Crea una rutina o ajusta los filtros seleccionados." />
        )}

        <div className="routine-grid">
          {filteredRoutines.map((routine) => {
            const clientName = routine.cliente?.nombre ?? clients.data?.find((c) => c.id === routine.cliente_id)?.nombre ?? `Cliente #${routine.cliente_id}`
            const dayTabs = Array.from({ length: routine.dias_semana }, (_, i) => i + 1)
            return (
              <article className={`routine-card ${selectedId === routine.id ? 'routine-selected' : ''}`} key={routine.id}>
                <div className="routine-card-head">
                  <span className="routine-symbol"><ClipboardIcon size={16} /></span>
                  <StatusPill value={routine.estado} />
                </div>
                <h3>{routine.titulo}</h3>
                <p>{routine.descripcion}</p>
                <div className="routine-meta">
                  <span>{clientName}</span>
                  <span>{routine.dias_semana} días/semana</span>
                </div>
                <div className="card-actions">
                  <button type="button" className="button button-small button-quiet" onClick={() => toggleRoutinePlan(routine)}>
                    {selectedId === routine.id ? 'Cerrar plan' : 'Plan por días'}
                  </button>
                  <button type="button" className="text-button" onClick={() => beginEdit(routine)}>Editar</button>
                  <button
                    type="button"
                    className="icon-button icon-button-danger"
                    onClick={() => setDeleteTarget(routine)}
                    aria-label={`Eliminar rutina ${routine.titulo}`}
                    title="Eliminar rutina"
                  >
                    <TrashIcon size={15} />
                  </button>
                </div>

                {selectedId === routine.id && (
                  <div className="assignment-panel">
                    <div className="day-tabs" role="tablist" aria-label="Días de la rutina">
                      <button
                        type="button"
                        role="tab"
                        aria-selected={activeDay === 'all'}
                        className={`day-tab ${activeDay === 'all' ? 'day-tab-active' : ''}`}
                        onClick={() => setActiveDay('all')}
                      >
                        Todos ({assignments.data?.length ?? 0})
                      </button>
                      {dayTabs.map((day) => {
                        const count = assignments.data?.filter((item) => item.dia === day).length ?? 0
                        return (
                          <button
                            type="button"
                            role="tab"
                            aria-selected={activeDay === day}
                            key={day}
                            className={`day-tab ${activeDay === day ? 'day-tab-active' : ''}`}
                            onClick={() => {
                              setActiveDay(day)
                              setAssignDay(String(day))
                            }}
                          >
                            Día {day} ({count})
                          </button>
                        )
                      })}
                    </div>

                    <h4>Ejercicios asignados</h4>
                    {assignments.loading && <LoadingState label="Cargando planificación…" />}
                    {assignments.error && <ErrorState error={assignments.error} onRetry={() => assignments.reload()} />}
                    {!assignments.loading && groupedAssignments.length === 0 && (
                      <p className="muted-copy">No hay ejercicios en {activeDay === 'all' ? 'esta rutina' : `el Día ${activeDay}`}.</p>
                    )}

                    <div className="assignment-list">
                      {groupedAssignments.map((item) => (
                        <div className="assignment-detail-card" key={item.id}>
                          <div className="assignment-detail-head">
                            <div>
                              <span className="eyebrow">DÍA {item.dia}{item.ejercicio ? ` · ${item.ejercicio.categoria}` : ''}</span>
                              <strong>{item.ejercicio?.nombre ?? `Ejercicio #${item.ejercicio_id}`}</strong>
                            </div>
                            <span className="exercise-prescription">{item.series} × {item.repeticiones}</span>
                          </div>
                          <div className="meta-pills">
                            <span className="meta-pill">RPE {item.rango_rpe}</span>
                            <span className="meta-pill">Descanso {item.descanso_seg} s</span>
                            {item.ejercicio?.nivel && <span className="meta-pill">{item.ejercicio.nivel}</span>}
                          </div>
                          {item.notas && <small className="block-note">Nota: {item.notas}</small>}
                          {item.ejercicio?.guia && <small className="block-note">Guía: {item.ejercicio.guia}</small>}
                          {item.ejercicio?.video_url && (
                            <a className="inline-video-link" href={item.ejercicio.video_url} target="_blank" rel="noreferrer">
                              <VideoIcon size={13} /> Ver video <ExternalLinkIcon size={11} />
                            </a>
                          )}
                        </div>
                      ))}
                    </div>

                    <form className="form-grid compact-form" onSubmit={assignExercise}>
                      <label className="span-two">
                        Ejercicio
                        <select name="ejercicio_id" required defaultValue="">
                          <option value="" disabled>Elige del catálogo</option>
                          {exercises.data?.map((exercise) => (
                            <option key={exercise.id} value={exercise.id}>
                              {exercise.nombre} ({exercise.categoria} · {exercise.nivel})
                            </option>
                          ))}
                        </select>
                      </label>
                      <label>
                        Día
                        <select name="dia" value={assignDay} onChange={(event) => setAssignDay(event.target.value)}>
                          {dayTabs.map((day) => <option key={day} value={day}>Día {day}</option>)}
                        </select>
                      </label>
                      <label>Series<input name="series" type="number" min="1" defaultValue="3" required /></label>
                      <label>Repeticiones<input name="repeticiones" type="number" min="1" defaultValue="10" required /></label>
                      <label>
                        Rango RPE
                        <input name="rango_rpe" value={assignRpe} onChange={(event) => setAssignRpe(event.target.value)} required maxLength={12} />
                        <div className="mini-presets">
                          {['6-7', '7-8', '8-9', '9-10'].map((rpe) => (
                            <button type="button" key={rpe} className={`mini-chip ${assignRpe === rpe ? 'chip-active' : ''}`} onClick={() => setAssignRpe(rpe)}>{rpe}</button>
                          ))}
                        </div>
                      </label>
                      <label>
                        Descanso (seg.)
                        <input name="descanso_seg" type="number" min="0" value={assignRest} onChange={(event) => setAssignRest(event.target.value)} required />
                        <div className="mini-presets">
                          {['60', '90', '120', '180'].map((sec) => (
                            <button type="button" key={sec} className={`mini-chip ${assignRest === sec ? 'chip-active' : ''}`} onClick={() => setAssignRest(sec)}>{sec}s</button>
                          ))}
                        </div>
                      </label>
                      <label className="span-two">Notas técnicas<input name="notas" maxLength={300} placeholder="Tempo, control excéntrico, agarre…" /></label>
                      {exercises.error && <div className="span-two"><ErrorState error={exercises.error} onRetry={() => exercises.reload()} /></div>}
                      {assignmentError && <div className="span-two"><div className="alert alert-error" role="alert">{assignmentError}</div></div>}
                      {assignmentNotice && <div className="span-two"><div className="alert alert-success" role="status">{assignmentNotice}</div></div>}
                      <div className="span-two"><button type="submit" className="button button-primary button-small" disabled={!exercises.data?.length}>Asignar ejercicio</button></div>
                    </form>
                  </div>
                )}
              </article>
            )
          })}
        </div>
      </div>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title="Eliminar rutina"
        description={deleteTarget ? `¿Seguro que deseas eliminar la rutina "${deleteTarget.titulo}"? Esta acción no se puede deshacer.` : ''}
        confirmLabel="Sí, eliminar"
        danger
        busy={deleting}
        onCancel={() => setDeleteTarget(null)}
        onConfirm={() => void confirmDeleteRoutine()}
      />
    </>
  )
}

function initials(name: string) {
  return name.trim().split(/\s+/).slice(0, 2).map((part) => part[0]?.toUpperCase() ?? '').join('')
}
