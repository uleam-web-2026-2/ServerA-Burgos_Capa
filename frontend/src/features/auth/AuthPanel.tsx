import { useState } from 'react'
import type { FormEvent } from 'react'
import { apiRequest, visitorId, visitorSource } from '../../services/api'
import { DumbbellIcon, SparklesIcon, UsersIcon } from '../../components/icons'

type AuthMode = 'home' | 'login' | 'register'

interface AuthPanelProps {
  mode: AuthMode
  coupon: string
  onModeChange: (mode: AuthMode) => void
  onAuthenticated: (token: string, coupon?: string) => void
}

interface AuthResponse {
  token: string
  cupon?: string
}

export function AuthPanel({ mode, coupon, onModeChange, onAuthenticated }: AuthPanelProps) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [role, setRole] = useState<'cliente' | 'entrenador'>('cliente')
  const activeCoupon = coupon || sessionStorage.getItem('gymcoach-coupon') || 'GYM20'

  function openRegistration(accountRole: typeof role = 'cliente') {
    setRole(accountRole)
    onModeChange('register')
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setBusy(true)
    setError('')
    try {
      if (mode === 'login') {
        const result = await apiRequest<AuthResponse>('/login', {
          method: 'POST',
          body: {
            usuario: String(form.get('usuario') ?? ''),
            clave: String(form.get('clave') ?? ''),
          },
        })
        onAuthenticated(result.token)
      } else {
        const result = await apiRequest<AuthResponse>('/registro', {
          method: 'POST',
          body: {
            nombre: String(form.get('nombre') ?? ''),
            correo: String(form.get('correo') ?? ''),
            usuario: String(form.get('usuario') ?? ''),
            clave: String(form.get('clave') ?? ''),
            rol: role,
            objetivo: String(form.get('objetivo') ?? ''),
            origen: visitorSource(),
            visitante_id: visitorId(),
            cupon: activeCoupon,
            acepta_contacto: form.get('acepta_contacto') === 'on',
          },
        })
        if (result.cupon) sessionStorage.setItem('gymcoach-coupon', result.cupon)
        onAuthenticated(result.token, result.cupon)
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo completar la solicitud.')
    } finally {
      setBusy(false)
    }
  }

  if (mode === 'home') {
    return (
      <main className="public-page">
        <header className="public-header">
          <a className="brand" href="/" aria-label="GymCoach inicio">
            <span className="brand-mark">G</span>
            <span>gymcoach<span className="brand-dot">.</span></span>
          </a>
          <nav className="public-nav" aria-label="Navegación de portada">
            <a href="#modalidades">Cómo entrenar</a>
            <a href="#beneficio">Beneficio de bienvenida</a>
          </nav>
          <button className="button button-quiet" onClick={() => onModeChange('login')}>Iniciar sesión</button>
        </header>
        <section className="hero-section">
          <div className="hero-copy">
            <h1>Tu entrenamiento,<br /><span>a tu ritmo.</span></h1>
            <p className="hero-description">
              Crea tus rutinas, pide ayuda al asistente o sigue el plan de tu entrenador. Registra cada sesión y consulta tu progreso en un solo lugar.
            </p>
            <div className="hero-actions">
              <button className="button button-primary" onClick={() => openRegistration()}>
                Crear mi cuenta <span aria-hidden="true">→</span>
              </button>
              <button className="button button-quiet" onClick={() => openRegistration('entrenador')}>Soy entrenador</button>
            </div>
          </div>
          <div className="hero-photo" aria-hidden="true" />
        </section>
        <section className="feature-strip" id="modalidades" aria-label="Formas de entrenar">
          <article><span className="feature-icon"><DumbbellIcon size={22} /></span><div><h2>Por tu cuenta</h2><p>Elige ejercicios, arma tu rutina y lleva un registro de tus sesiones.</p></div></article>
          <article><span className="feature-icon"><SparklesIcon size={22} /></span><div><h2>Con ayuda de la IA</h2><p>Pide un borrador según tu objetivo y revísalo antes de guardarlo.</p></div></article>
          <article><span className="feature-icon"><UsersIcon size={22} /></span><div><h2>Con entrenador</h2><p>Recibe un plan de tu entrenador y revisa sus comentarios sobre tu progreso.</p></div></article>
        </section>
        <section className="coupon-band" id="beneficio">
          <div><h2>Beneficio de bienvenida</h2><p>Crea tu cuenta para aplicar el cupón en las órdenes de prueba que lo admitan.</p></div>
          <button className="coupon-code" data-cupon="GYM20" onClick={() => openRegistration()}>
            <span>Tu código</span><strong>GYM20</strong><small>20% de descuento*</small>
          </button>
        </section>
        <footer className="public-footer">
          <span>© 2026 GymCoach</span>
          <span>*Beneficio aplicable a órdenes que acepten el cupón. Los pagos mostrados son simulados.</span>
          <button className="text-button" onClick={() => openRegistration()}>Crear cuenta →</button>
        </footer>
      </main>
    )
  }

  const isRegister = mode === 'register'
  return (
    <main className="auth-page">
      <div className="auth-image" aria-hidden="true" />
      <div className="auth-content">
        <button className="back-link" onClick={() => onModeChange('home')}>← Volver al inicio</button>
        <section className="auth-card">
        <a className="brand auth-brand" href="/" onClick={(event) => { event.preventDefault(); onModeChange('home') }}>
          <span className="brand-mark">G</span><span>gymcoach<span className="brand-dot">.</span></span>
        </a>
        <h1>{isRegister ? 'Crea tu cuenta' : 'Inicia sesión'}</h1>
        <p className="auth-intro">{isRegister ? 'Elige cómo quieres usar GymCoach.' : 'Accede a tu espacio de entrenamiento.'}</p>
        {isRegister && (
          <div className="coupon-note"><span>Beneficio de bienvenida</span><strong>{activeCoupon}</strong></div>
        )}
        {error && <div className="alert alert-error" role="alert">{error}</div>}
        <form className="form-stack" onSubmit={submit}>
          {isRegister && <>
            <label>Nombre completo<input name="nombre" autoComplete="name" required maxLength={120} /></label>
            <label>Correo electrónico<input name="correo" type="email" autoComplete="email" required maxLength={254} /></label>
          </>}
          <label>Usuario<input name="usuario" autoComplete="username" required maxLength={80} /></label>
          <label>Contraseña<input name="clave" type="password" autoComplete={isRegister ? 'new-password' : 'current-password'} minLength={isRegister ? 6 : undefined} required /></label>
          {isRegister && <>
            <fieldset className="auth-roles">
              <legend>Tipo de cuenta</legend>
              <label><input type="radio" name="tipo_cuenta" checked={role === 'cliente'} onChange={() => setRole('cliente')} /><span>Cliente</span></label>
              <label><input type="radio" name="tipo_cuenta" checked={role === 'entrenador'} onChange={() => setRole('entrenador')} /><span>Entrenador</span></label>
            </fieldset>
            <label>¿Qué te gustaría mejorar? <span className="optional">(opcional)</span><textarea name="objetivo" rows={2} maxLength={300} placeholder="Ej. ganar fuerza y crear un hábito" /></label>
            <label className="check-label"><input type="checkbox" name="acepta_contacto" /><span>Acepto que GymCoach me contacte sobre mi cuenta. Es opcional.</span></label>
            <p className="privacy-copy">Usamos tus datos para gestionar la cuenta y el entrenamiento. No incluyas información médica o sensible. Puedes retirar tu aceptación de contacto cuando quieras.</p>
          </>}
          <button className="button button-primary button-wide" disabled={busy}>
            {busy ? 'Un momento…' : isRegister ? 'Crear cuenta' : 'Entrar'} <span aria-hidden="true">→</span>
          </button>
        </form>
        <p className="auth-switch">
          {isRegister ? '¿Ya tienes una cuenta?' : '¿Aún no tienes cuenta?'}{' '}
          <button className="text-button" onClick={() => onModeChange(isRegister ? 'login' : 'register')}>
            {isRegister ? 'Inicia sesión' : 'Regístrate'}
          </button>
        </p>
        </section>
      </div>
    </main>
  )
}
