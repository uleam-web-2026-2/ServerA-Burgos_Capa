import type { ReactNode } from 'react'
import { AlertIcon, BellIcon, CloseIcon } from './icons'

export interface ToastMessage {
  uid: string
  title: string
  detail: string
  tone?: 'info' | 'success' | 'warning'
}

export function PageHeading({ eyebrow, title, description, action }: {
  eyebrow: string
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <div className="page-heading">
      <div><span className="eyebrow">{eyebrow}</span><h1>{title}</h1><p>{description}</p></div>
      {action && <div className="heading-action">{action}</div>}
    </div>
  )
}

export function LoadingState({ label = 'Cargando información…' }: { label?: string }) {
  return (
    <div className="state-box" role="status" aria-live="polite">
      <span className="spinner" aria-hidden="true" />
      <span>{label}</span>
    </div>
  )
}

export function SkeletonCards({ count = 3 }: { count?: number }) {
  return (
    <div className="skeleton-grid" aria-hidden="true">
      {Array.from({ length: count }).map((_, index) => (
        <div className="skeleton-card" key={index}>
          <span className="skeleton-line skeleton-short" />
          <span className="skeleton-line skeleton-tall" />
          <span className="skeleton-line" />
        </div>
      ))}
    </div>
  )
}

export function ErrorState({ error, onRetry }: { error: string; onRetry?: () => void }) {
  return (
    <div className="state-box state-error" role="alert">
      <span className="state-symbol" aria-hidden="true"><AlertIcon size={16} /></span>
      <div><strong>No se pudo completar</strong><p>{error}</p></div>
      {onRetry && <button type="button" className="button button-small button-quiet" onClick={onRetry}>Reintentar</button>}
    </div>
  )
}

export function EmptyState({ title, description, action }: { title: string; description: string; action?: ReactNode }) {
  return (
    <div className="empty-state">
      <span className="empty-mark" aria-hidden="true">○</span>
      <strong>{title}</strong>
      <p>{description}</p>
      {action && <div className="empty-action">{action}</div>}
    </div>
  )
}

export function StatusPill({ value }: { value: string }) {
  const label = value.replace(/_/g, ' ')
  return <span className={`status-pill status-${value.replace(/[^a-z_]/g, '')}`}>{label}</span>
}

export function ConfirmDialog({ open, title, description, confirmLabel = 'Confirmar', cancelLabel = 'Cancelar', danger = false, busy = false, onConfirm, onCancel }: {
  open: boolean
  title: string
  description: string
  confirmLabel?: string
  cancelLabel?: string
  danger?: boolean
  busy?: boolean
  onConfirm: () => void
  onCancel: () => void
}) {
  if (!open) return null
  return (
    <div className="modal-backdrop" role="presentation" onClick={busy ? undefined : onCancel}>
      <div className="modal-card" role="dialog" aria-modal="true" aria-labelledby="confirm-dialog-title" onClick={(event) => event.stopPropagation()}>
        <div className="modal-head">
          <h3 id="confirm-dialog-title">{title}</h3>
          <button type="button" className="icon-button" onClick={onCancel} disabled={busy} aria-label="Cerrar diálogo">
            <CloseIcon size={16} />
          </button>
        </div>
        <p className="modal-description">{description}</p>
        <div className="modal-actions">
          <button type="button" className="button button-quiet" onClick={onCancel} disabled={busy}>{cancelLabel}</button>
          <button type="button" className={`button ${danger ? 'button-danger' : 'button-primary'}`} onClick={onConfirm} disabled={busy}>
            {busy ? 'Procesando…' : confirmLabel}
          </button>
        </div>
      </div>
    </div>
  )
}

export function ToastStack({ items, onDismiss }: { items: ToastMessage[]; onDismiss: (uid: string) => void }) {
  if (items.length === 0) return null
  return (
    <div className="toast-stack" aria-live="polite" aria-label="Notificaciones recientes">
      {items.map((item) => (
        <article className={`toast-card toast-${item.tone ?? 'info'}`} key={item.uid}>
          <span className="toast-icon" aria-hidden="true"><BellIcon size={16} /></span>
          <div className="toast-body">
            <strong>{item.title}</strong>
            <p>{item.detail}</p>
          </div>
          <button type="button" className="icon-button" onClick={() => onDismiss(item.uid)} aria-label="Descartar notificación">
            <CloseIcon size={14} />
          </button>
        </article>
      ))}
    </div>
  )
}
