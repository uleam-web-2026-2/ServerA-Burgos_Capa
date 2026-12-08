import { useCallback, useEffect, useRef, useState } from 'react'
import { AuthPanel } from '../features/auth/AuthPanel'
import { API_URL, apiRequest, decodeProfile, visitorId, visitorSource } from '../services/api'
import type { SessionProfile } from '../services/api'
import { type ToastMessage } from '../components/ui'
import { Workspace, type LiveNotice } from './Workspace'
import '../styles/App.css'

type AuthMode = 'home' | 'login' | 'register'
interface Session { token: string; profile: SessionProfile }
interface FunnelResponse { cupon?: string }

function initialSession(): Session | null {
  const token = sessionStorage.getItem('gymcoach-session')
  if (!token) return null
  const profile = decodeProfile(token)
  if (!profile || (profile.exp && profile.exp * 1000 <= Date.now())) {
    sessionStorage.removeItem('gymcoach-session')
    return null
  }
  return { token, profile }
}

function noticeToToast(notice: LiveNotice): ToastMessage {
  const estado = notice.estado.replace(/_/g, ' ')
  if (notice.tipo === 'pago_actualizado') {
    return {
      uid: `${Date.now()}-${Math.random()}`,
      title: `Pago #${notice.id} actualizado`,
      detail: `Estado actual: ${estado}.`,
      tone: notice.estado === 'pagada' ? 'success' : notice.estado === 'rechazada' || notice.estado === 'vencida' ? 'warning' : 'info',
    }
  }
  if (notice.tipo === 'estado_cambiado') {
    return {
      uid: `${Date.now()}-${Math.random()}`,
      title: `Rutina #${notice.id} actualizada`,
      detail: `Nuevo estado: ${estado}.`,
      tone: notice.estado === 'completada' ? 'success' : 'info',
    }
  }
  return {
    uid: `${Date.now()}-${Math.random()}`,
    title: 'Nueva actividad en GymCoach',
    detail: `${notice.tipo.replace(/_/g, ' ')} · #${notice.id} · ${estado}`,
    tone: 'info',
  }
}

function App() {
  const [session, setSession] = useState<Session | null>(initialSession)
  const [authMode, setAuthMode] = useState<AuthMode>('home')
  const [coupon, setCoupon] = useState(() => sessionStorage.getItem('gymcoach-coupon') ?? '')
  const [arrivalError, setArrivalError] = useState('')
  const [connected, setConnected] = useState(false)
  const [notices, setNotices] = useState<LiveNotice[]>([])
  const [toasts, setToasts] = useState<ToastMessage[]>([])
  const [liveRevision, setLiveRevision] = useState(0)
  const arrivalRequest = useRef<Promise<FunnelResponse> | null>(null)
  const toastTimers = useRef<Map<string, number>>(new Map())

  const dismissToast = useCallback((uid: string) => {
    const timer = toastTimers.current.get(uid)
    if (timer) {
      window.clearTimeout(timer)
      toastTimers.current.delete(uid)
    }
    setToasts((current) => current.filter((item) => item.uid !== uid))
  }, [])

  const pushToast = useCallback((toast: ToastMessage) => {
    setToasts((current) => [toast, ...current].slice(0, 4))
    const timer = window.setTimeout(() => {
      toastTimers.current.delete(toast.uid)
      setToasts((current) => current.filter((item) => item.uid !== toast.uid))
    }, 6000)
    toastTimers.current.set(toast.uid, timer)
  }, [])

  useEffect(() => {
    const timers = toastTimers.current
    return () => {
      timers.forEach((timer) => window.clearTimeout(timer))
      timers.clear()
    }
  }, [])

  useEffect(() => {
    const visitor = visitorId()
    const arrivalKey = `gymcoach-arrival-sent:${visitor}`
    if (sessionStorage.getItem(arrivalKey)) return

    if (!arrivalRequest.current) {
      arrivalRequest.current = apiRequest<FunnelResponse>('/embudo/llegada', {
        method: 'POST',
        body: { visitante_id: visitor, origen: visitorSource() },
      })
    }
    let active = true
    void arrivalRequest.current.then((result) => {
      if (!active) return
      sessionStorage.setItem(arrivalKey, 'true')
      if (result.cupon) {
        sessionStorage.setItem('gymcoach-coupon', result.cupon)
        setCoupon(result.cupon)
      }
      setArrivalError('')
    }).catch((reason: unknown) => {
      if (active) setArrivalError(reason instanceof Error ? reason.message : 'No se pudo registrar la visita.')
    })
    return () => { active = false }
  }, [])

  useEffect(() => {
    if (!session) return
    let active = true
    let socket: WebSocket | null = null
    const controller = new AbortController()

    void apiRequest<{ ticket: string }>('/ws/ticket', {
      method: 'POST',
      token: session.token,
      signal: controller.signal,
    }).then(({ ticket }) => {
      if (!active) return
      const socketURL = new URL('/ws', API_URL)
      socketURL.protocol = socketURL.protocol === 'https:' ? 'wss:' : 'ws:'
      socketURL.searchParams.set('ticket', ticket)
      socket = new WebSocket(socketURL)
      socket.onopen = () => { if (active) setConnected(true) }
      socket.onclose = () => { if (active) setConnected(false) }
      socket.onerror = () => { if (active) setConnected(false) }
      socket.onmessage = (event) => {
        try {
          const notice = JSON.parse(String(event.data)) as LiveNotice
          if (!active) return
          setNotices((current) => [notice, ...current].slice(0, 5))
          setLiveRevision((current) => current + 1)
          pushToast(noticeToToast(notice))
        } catch (reason) {
          console.warn('Se recibió un aviso WebSocket inválido.', reason)
        }
      }
    }).catch((reason: unknown) => {
      if (active && !(reason instanceof DOMException && reason.name === 'AbortError')) {
        setConnected(false)
        console.warn('No se pudo iniciar la conexión de notificaciones.', reason)
      }
    })

    return () => {
      active = false
      controller.abort()
      socket?.close()
      setConnected(false)
    }
  }, [session, pushToast])

  function authenticated(token: string, newCoupon?: string) {
    const profile = decodeProfile(token)
    if (!profile) {
      setArrivalError('La API no devolvió una sesión válida. Intenta iniciar sesión de nuevo.')
      return
    }
    if (profile.exp && profile.exp * 1000 <= Date.now()) {
      setArrivalError('La sesión recibida ya venció. Intenta iniciar sesión de nuevo.')
      return
    }
    sessionStorage.setItem('gymcoach-session', token)
    if (newCoupon) {
      sessionStorage.setItem('gymcoach-coupon', newCoupon)
      setCoupon(newCoupon)
    }
    setNotices([])
    setToasts([])
    setSession({ token, profile })
  }

  function logout() {
    sessionStorage.removeItem('gymcoach-session')
    setConnected(false)
    setSession(null)
    setAuthMode('home')
    setNotices([])
    setToasts([])
  }

  return session
    ? <Workspace
      token={session.token}
      profile={session.profile}
      connected={connected}
      notices={notices}
      toasts={toasts}
      liveRevision={liveRevision}
      onDismissToast={dismissToast}
      onLogout={logout}
    />
    : <div className="public-shell">
      {arrivalError && <div className="arrival-warning" role="alert">{arrivalError}</div>}
      <AuthPanel mode={authMode} coupon={coupon} onModeChange={setAuthMode} onAuthenticated={authenticated} />
    </div>
}

export default App
