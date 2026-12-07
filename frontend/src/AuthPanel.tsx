import { useState } from 'react'
import type { FormEvent } from 'react'
import { apiRequest, visitorId, visitorSource } from './api'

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
          <button className="button button-quiet" onClick={() => onModeChange('login')}>Iniciar sesión</button>
        </header>
        <section className="hero-section">
          <div className="hero-copy">
            <span className="eyebrow"><span className="status-dot" /> TU ENTRENAMIENTO, CON DIRECCIÓN</span>
            <h1>Más constancia.<br /><span>Mejores resultados.</span></h1>
            <p className="hero-description">
              Organiza tus rutinas, acompaña tu progreso y mantén todo tu entrenamiento en un solo lugar.
            </p>
            <div className="hero-actions">
              <button className="button button-primary" onClick={() => onModeChange('register')}>
                Crear mi cuenta <span aria-hidden="true">→</span>
              </button>
              <button className="button button-quiet" onClick={() => onModeChange('login')}>Ya tengo cuenta</button>
            </div>
            <p className="privacy-hint">Sin datos médicos innecesarios. Tú decides si aceptas recibir contacto.</p>
          </div>
          <div className="hero-art" aria-label="Resumen de entrenamiento">
            <div className="art-glow" />
            <div className="art-ring art-ring-one" />
            <div className="art-ring art-ring-two" />
            <div className="art-card art-card-main">
              <div className="art-card-top"><span>PROGRESO SEMANAL</span><span className="trend">↗ 12%</span></div>
              <div className="art-number">04<span> / 05</span></div>
              <div className="art-bars" aria-hidden="true">
                {[42, 63, 48, 82, 57, 91, 69].map((height, index) => (
                  <i key={index} style={{ height: `${height}%` }} className={index === 5 ? 'bar-active' : ''} />
                ))}
              </div>
              <div className="art-days"><span>L</span><span>M</span><span>X</span><span>J</span><span>V</span><span>S</span><span>D</span></div>
            </div>
            <div className="art-card art-card-float"><span className="mini-icon">✦</span><span>Tu próxima sesión<br /><strong>Fuerza · Día 2</strong></span></div>
            <div className="art-orbit orbit-a" /><div className="art-orbit orbit-b" />
          </div>
        </section>
        <section className="feature-strip">
          <article><span className="feature-number">01</span><div><h2>Rutinas claras</h2><p>Un plan que puedes seguir y revisar en cada sesión.</p></div></article>
          <article><span className="feature-number">02</span><div><h2>Progreso visible</h2><p>Registra tus entrenamientos y observa tu evolución.</p></div></article>
          <article><span className="feature-number">03</span><div><h2>En equipo</h2><p>Entrenadores y clientes conectados en un solo espacio.</p></div></article>
        </section>
        <section className="coupon-band">
          <div><span className="eyebrow">BIENVENIDA GYMCOACH</span><h2>Empieza con un impulso extra.</h2><p>Regístrate desde esta página para activar tu beneficio de bienvenida.</p></div>
          <button className="coupon-code" data-cupon="GYM20" onClick={() => onModeChange('register')}>
            <span>Tu código</span><strong>GYM20</strong><small>20% de descuento*</small>
          </button>
        </section>
        <footer className="public-footer">
          <span>© 2026 GymCoach</span>
          <span>*Beneficio aplicable a órdenes que acepten el cupón. Los pagos mostrados son simulados.</span>
          <button className="text-button" onClick={() => onModeChange('register')}>Comenzar →</button>
        </footer>
      </main>
    )
  }

  const isRegister = mode === 'register'
  return (
    <main className="auth-page">
      <button className="back-link" onClick={() => onModeChange('home')}>← Volver al inicio</button>
      <section className="auth-card">
        <a className="brand auth-brand" href="/" onClick={(event) => { event.preventDefault(); onModeChange('home') }}>
          <span className="brand-mark">G</span><span>gymcoach<span className="brand-dot">.</span></span>
        </a>
        <span className="eyebrow">{isRegister ? 'UN BUEN PLAN EMPIEZA AQUÍ' : 'QUÉ BUENO VERTE'}</span>
        <h1>{isRegister ? 'Crea tu cuenta' : 'Inicia sesión'}</h1>
        <p className="auth-intro">{isRegister ? 'Prepara tu espacio de entrenamiento en unos pasos.' : 'Continúa donde dejaste tu entrenamiento.'}</p>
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
            <label>
              Tipo de cuenta
              <select value={role} onChange={(event) => setRole(event.target.value === 'entrenador' ? 'entrenador' : 'cliente')}>
                <option value="cliente">Cliente</option>
                <option value="entrenador">Entrenador</option>
              </select>
            </label>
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
      <div className="auth-side-note"><span className="feature-number">GYMCOACH / 2026</span><p>Entrena con intención.<br />Avanza a tu ritmo.</p></div>
    </main>
  )
}
