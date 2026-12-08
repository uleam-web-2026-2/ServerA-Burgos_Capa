import { useState, type ReactNode } from 'react'
import type { SessionProfile } from '../services/api'
import { ClientWorkspace, type ClientSection } from '../features/client/ClientWorkspace'
import {
  CardIcon,
  ChartIcon,
  ClipboardIcon,
  DumbbellIcon,
  HomeIcon,
  LogoutIcon,
  SparklesIcon,
  UsersIcon,
} from '../components/icons'
import { TrainerWorkspace, type TrainerSection } from '../features/trainer/TrainerWorkspace'
import { ToastStack, type ToastMessage } from '../components/ui'

export interface LiveNotice {
  tipo: string
  id: number
  estado: string
}

interface WorkspaceProps {
  token: string
  profile: SessionProfile
  connected: boolean
  notices: LiveNotice[]
  toasts: ToastMessage[]
  liveRevision: number
  onDismissToast: (uid: string) => void
  onLogout: () => void
}

const trainerLinks: { id: TrainerSection; label: string; shortLabel: string; icon: ReactNode }[] = [
  { id: 'overview', label: 'Resumen', shortLabel: 'Inicio', icon: <HomeIcon size={18} /> },
  { id: 'clients', label: 'Clientes', shortLabel: 'Clientes', icon: <UsersIcon size={18} /> },
  { id: 'routines', label: 'Rutinas', shortLabel: 'Rutinas', icon: <ClipboardIcon size={18} /> },
  { id: 'templates', label: 'Plantillas', shortLabel: 'Plantillas', icon: <ClipboardIcon size={18} /> },
  { id: 'exercises', label: 'Ejercicios', shortLabel: 'Ejercicios', icon: <DumbbellIcon size={18} /> },
  { id: 'progress', label: 'Progreso', shortLabel: 'Progreso', icon: <ChartIcon size={18} /> },
  { id: 'assistant', label: 'Asistente IA', shortLabel: 'IA Gym', icon: <SparklesIcon size={18} /> },
]

const clientLinks: { id: ClientSection; label: string; shortLabel: string; icon: ReactNode }[] = [
  { id: 'overview', label: 'Mi espacio', shortLabel: 'Inicio', icon: <HomeIcon size={18} /> },
  { id: 'today', label: 'Entrenar hoy', shortLabel: 'Entrenar', icon: <DumbbellIcon size={18} /> },
  { id: 'routines', label: 'Mis rutinas', shortLabel: 'Rutinas', icon: <DumbbellIcon size={18} /> },
  { id: 'library', label: 'Biblioteca de ejercicios', shortLabel: 'Ejercicios', icon: <ClipboardIcon size={18} /> },
  { id: 'progress', label: 'Mi progreso', shortLabel: 'Progreso', icon: <ChartIcon size={18} /> },
  { id: 'wellness', label: 'Salud y nutrición', shortLabel: 'Salud', icon: <SparklesIcon size={18} /> },
  { id: 'payments', label: 'Pagos', shortLabel: 'Pagos', icon: <CardIcon size={18} /> },
  { id: 'assistant', label: 'Asistente IA', shortLabel: 'IA Gym', icon: <SparklesIcon size={18} /> },
]

function noticeTitle(tipo: string) {
  if (tipo === 'rutina_asignada') return 'Tu entrenador te asignó una rutina'
  if (tipo === 'plan_actualizado') return 'Tu entrenador actualizó un plan'
  if (tipo === 'comentario_entrenador') return 'Tu entrenador dejó un comentario'
  if (tipo === 'estado_cambiado') return 'Estado actualizado'
  if (tipo === 'pago_actualizado') return 'Pago actualizado'
  if (tipo === 'rutina_creada' || tipo === 'nueva_rutina') return 'Nueva rutina'
  return tipo.replace(/_/g, ' ')
}

export function Workspace({
  token,
  profile,
  connected,
  notices,
  toasts,
  liveRevision,
  onDismissToast,
  onLogout,
}: WorkspaceProps) {
  const isTrainer = profile.rol === 'entrenador'
  const links = isTrainer ? trainerLinks : clientLinks
  const [invitedTrainer, setInvitedTrainer] = useState(() => {
    const value = new URLSearchParams(window.location.search).get('entrenador')
    return !isTrainer && value && /^[1-9]\d*$/.test(value) ? value : ''
  })
  const [section, setSection] = useState<TrainerSection | ClientSection>(invitedTrainer ? 'routines' : 'overview')
  const [focusedClientId, setFocusedClientId] = useState<number | null>(null)
  const [workoutRoutineId, setWorkoutRoutineId] = useState<number>()
  const currentLabel = links.find((link) => link.id === section)?.label ?? 'Resumen'

  function navigateTrainer(nextSection: TrainerSection, clientId?: number) {
    if (clientId !== undefined) setFocusedClientId(clientId)
    setSection(nextSection)
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <a className="brand sidebar-brand" href="#inicio" onClick={(event) => { event.preventDefault(); setSection('overview') }}>
          <span className="brand-mark">G</span>
          <span>gymcoach<span className="brand-dot">.</span></span>
        </a>
        <div className="sidebar-caption">{isTrainer ? 'Área de entrenador' : 'Área de cliente'}</div>
        <nav className="side-nav" aria-label="Navegación principal">
          {links.map((link) => (
            <button
              type="button"
              key={link.id}
              className={`nav-link ${section === link.id ? 'nav-active' : ''}`}
              aria-current={section === link.id ? 'page' : undefined}
              onClick={() => setSection(link.id)}
            >
              <span className="nav-icon">{link.icon}</span>
              <span>{link.label}</span>
            </button>
          ))}
        </nav>
        <div className="sidebar-bottom">
          <div className="profile-menu">
            <span className="avatar avatar-dark">{userInitials(profile.nombre)}</span>
            <div className="profile-meta">
              <strong>{profile.nombre}</strong>
              <small>{isTrainer ? 'Entrenador' : 'Cliente'}</small>
            </div>
            <button type="button" className="logout-button" onClick={onLogout} aria-label="Cerrar sesión" title="Cerrar sesión">
              <LogoutIcon size={17} />
            </button>
          </div>
        </div>
      </aside>

      <main className="main-shell">
        <header className="topbar">
          <a className="brand topbar-brand-mobile" href="#inicio" onClick={(event) => { event.preventDefault(); setSection('overview') }}>
            <span className="brand-mark">G</span>
            <span>gymcoach<span className="brand-dot">.</span></span>
          </a>
          <div className="topbar-title-group">
            <strong>{currentLabel}</strong>
          </div>
          <div className="topbar-actions">
            <span className={`connection-pill ${connected ? 'connection-online' : ''}`} title={connected ? 'Notificaciones en vivo activas' : 'Sin conexión en vivo'}>
              <i />{connected ? 'En vivo' : 'Sin conexión en vivo'}
            </span>
            <span className="role-pill">{isTrainer ? 'ENTRENADOR' : 'CLIENTE'}</span>
            <div className="mobile-logout-wrap">
              <span className="avatar avatar-dark" title={profile.nombre}>{userInitials(profile.nombre)}</span>
              <button type="button" className="logout-button" onClick={onLogout} aria-label="Cerrar sesión" title="Cerrar sesión">
                <LogoutIcon size={17} />
              </button>
            </div>
          </div>
        </header>

        {notices.length > 0 && (
          <section className="live-notices" aria-live="polite">
            <div className="notice-header">
              <span className="live-dot" /> Avisos recientes <span className="count-badge">{notices.length}</span>
            </div>
            {notices.slice(0, 3).map((notice, index) => (
              <p key={`${notice.tipo}-${notice.id}-${index}`}>
                <strong>{noticeTitle(notice.tipo)}</strong> · #{notice.id} · {notice.estado.replace(/_/g, ' ')}
              </p>
            ))}
          </section>
        )}

        <div className="workspace-content" key={`${profile.rol}-${section}`}>
          {isTrainer
            ? <TrainerWorkspace
              section={section as TrainerSection}
              token={token}
              profile={profile}
              liveRevision={liveRevision}
              focusedClientId={focusedClientId}
              onClearFocusedClient={() => setFocusedClientId(null)}
              onNavigate={navigateTrainer}
            />
            : <ClientWorkspace
              section={section as ClientSection}
              workoutRoutineId={workoutRoutineId}
              invitedTrainer={invitedTrainer}
              onInvitationUsed={() => {
                const url = new URL(window.location.href)
                url.searchParams.delete('entrenador')
                window.history.replaceState(null, '', url)
                setInvitedTrainer('')
              }}
              token={token}
              profile={profile}
              liveRevision={liveRevision}
              onNavigate={(next, routineId) => {
                if (next === 'today') setWorkoutRoutineId(routineId)
                setSection(next)
              }}
            />}
        </div>

        <footer className="workspace-footer">
          <span>GymCoach</span>
        </footer>
      </main>

      <nav className="mobile-bottom-nav" aria-label="Navegación móvil">
        {links.filter((link) => link.id !== 'library').map((link) => (
          <button
            type="button"
            key={link.id}
            className={`mobile-nav-item ${section === link.id || (section === 'library' && link.id === 'routines') ? 'mobile-nav-active' : ''}`}
            aria-current={section === link.id ? 'page' : undefined}
            onClick={() => setSection(link.id)}
          >
            {link.icon}
            <span>{link.shortLabel}</span>
          </button>
        ))}
      </nav>

      <ToastStack items={toasts} onDismiss={onDismissToast} />
    </div>
  )
}

function userInitials(name: string) {
  return name.trim().split(/\s+/).slice(0, 2).map((part) => part[0]?.toUpperCase() ?? '').join('')
}
