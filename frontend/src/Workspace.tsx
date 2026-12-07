import { useState, type ReactNode } from 'react'
import type { SessionProfile } from './api'
import { ClientWorkspace, type ClientSection } from './ClientWorkspace'
import {
  CardIcon,
  ChartIcon,
  ClipboardIcon,
  DumbbellIcon,
  HelpIcon,
  HomeIcon,
  LogoutIcon,
  SparklesIcon,
  UsersIcon,
} from './icons'
import { TrainerWorkspace, type TrainerSection } from './TrainerWorkspace'
import { ToastStack, type ToastMessage } from './ui'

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
  { id: 'routines', label: 'Mis rutinas', shortLabel: 'Rutinas', icon: <DumbbellIcon size={18} /> },
  { id: 'progress', label: 'Mi progreso', shortLabel: 'Progreso', icon: <ChartIcon size={18} /> },
  { id: 'wellness', label: 'Salud y nutrición', shortLabel: 'Salud', icon: <SparklesIcon size={18} /> },
  { id: 'payments', label: 'Pagos', shortLabel: 'Pagos', icon: <CardIcon size={18} /> },
  { id: 'assistant', label: 'Asistente IA', shortLabel: 'IA Gym', icon: <SparklesIcon size={18} /> },
]

function noticeTitle(tipo: string) {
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
  const [section, setSection] = useState<TrainerSection | ClientSection>('overview')
  const [focusedClientId, setFocusedClientId] = useState<number | null>(null)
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
        <div className="sidebar-caption">ESPACIO DE TRABAJO</div>
        <nav className="side-nav" aria-label="Navegación principal">
          {links.map((link) => (
            <button
              type="button"
              key={link.id}
              className={`nav-link ${section === link.id ? 'nav-active' : ''}`}
              onClick={() => setSection(link.id)}
            >
              <span className="nav-icon">{link.icon}</span>
              <span>{link.label}</span>
              {section === link.id && <i />}
            </button>
          ))}
        </nav>
        <div className="sidebar-bottom">
          <div className="sidebar-help">
            <span className="help-mark" aria-hidden="true"><HelpIcon size={14} /></span>
            <div>
              <strong>¿Necesitas ayuda?</strong>
              <small>Usa el Asistente IA o mantén tus rutinas al día.</small>
            </div>
          </div>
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
            <span className="breadcrumbs">GYMCOACH <span>/</span> {currentLabel.toUpperCase()}</span>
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
              token={token}
              profile={profile}
              liveRevision={liveRevision}
              onNavigate={(next) => setSection(next)}
            />}
        </div>

        <footer className="workspace-footer">
          <span>GymCoach · Entrenamiento con intención</span>
          <span>La información de tu cuenta se muestra según tus permisos.</span>
        </footer>
      </main>

      <nav className="mobile-bottom-nav" aria-label="Navegación móvil">
        {links.map((link) => (
          <button
            type="button"
            key={link.id}
            className={`mobile-nav-item ${section === link.id ? 'mobile-nav-active' : ''}`}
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
