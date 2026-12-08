import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { apiRequest, type OrdenPago, useApiData } from '../../services/api'
import { CardIcon, ClockIcon, RefreshIcon } from '../../components/icons'
import { ConfirmDialog, EmptyState, ErrorState, LoadingState, PageHeading, StatusPill } from '../../components/ui'

interface PlanOption {
  id: string
  name: string
  subtitle: string
  centavos: number
}

const planOptions: PlanOption[] = [
  { id: 'mensual', name: 'Plan Mensual', subtitle: 'Seguimiento 1-a-1 y ajustes semanales', centavos: 2500 },
  { id: 'coaching', name: 'Coaching Pro', subtitle: 'Planificación avanzada + control RPE', centavos: 4500 },
  { id: 'trimestral', name: 'Plan Trimestral', subtitle: 'Bloque de 12 semanas con ahorro', centavos: 6500 },
  { id: 'personalizado', name: 'Otro monto', subtitle: 'Define el plan y monto de prueba', centavos: 1500 },
]

export function PaymentsPage({ token, liveRevision }: { token: string; liveRevision: number }) {
  const orders = useApiData<OrdenPago[]>('/ordenes-pago', token, liveRevision)
  const [selectedPlanId, setSelectedPlanId] = useState('mensual')
  const [customPlanName, setCustomPlanName] = useState('mensual-especial')
  const [customAmountUsd, setCustomAmountUsd] = useState('15.00')
  const [coupon, setCoupon] = useState(() => sessionStorage.getItem('gymcoach-coupon') ?? '')
  const [card, setCard] = useState('')
  const [method, setMethod] = useState<'tarjeta' | 'deuna' | 'efectivo'>('tarjeta')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [cancelTarget, setCancelTarget] = useState<OrdenPago | null>(null)
  const [canceling, setCanceling] = useState(false)
  const [nowMs, setNowMs] = useState(() => Date.now())

  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 30000)
    return () => window.clearInterval(id)
  }, [])

  const selectedPlan = useMemo(
    () => planOptions.find((item) => item.id === selectedPlanId) ?? planOptions[0],
    [selectedPlanId],
  )

  const subtotalCentavos = useMemo(() => {
    if (selectedPlanId !== 'personalizado') return selectedPlan.centavos
    const parsed = Number(customAmountUsd)
    if (!Number.isFinite(parsed) || parsed <= 0) return 0
    return Math.round(parsed * 100)
  }, [selectedPlanId, selectedPlan.centavos, customAmountUsd])

  const normalizedCoupon = coupon.trim().toUpperCase()
  const isValidCoupon = normalizedCoupon === 'GYM20'
  const discountCentavos = isValidCoupon ? Math.floor((subtotalCentavos * 20) / 100) : 0
  const finalCentavos = Math.max(0, subtotalCentavos - discountCentavos)

  async function createOrder(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (subtotalCentavos <= 0) {
      setError('Ingresa un monto mayor a $0.00 para generar la orden.')
      return
    }
    const planLabel = selectedPlanId === 'personalizado' ? customPlanName.trim() : selectedPlan.id
    if (!planLabel) {
      setError('Indica el nombre del plan.')
      return
    }

    setBusy(true)
    setError('')
    setNotice('')
    try {
      const order = await apiRequest<OrdenPago>('/ordenes-pago', {
        token,
        method: 'POST',
        body: {
          plan: planLabel,
          monto_centavos: subtotalCentavos,
          metodo_pago: method,
          cupon: normalizedCoupon,
          ...(method === 'tarjeta' ? { numero_tarjeta: card.replace(/\s/g, '') } : {}),
        },
      })
      setCard('')
      setNotice(method === 'tarjeta'
        ? `Orden #${order.id} enviada. Consulta el resultado del simulador en Tus órdenes.`
        : `Orden #${order.id} creada. Esta modalidad de prueba admite cancelación y vencimiento.`)
      orders.reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo crear la orden.')
    } finally {
      setBusy(false)
    }
  }

  async function confirmCancelOrder() {
    if (!cancelTarget) return
    setCanceling(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/ordenes-pago/${cancelTarget.id}/cancelar`, { token, method: 'POST' })
      setNotice(`La orden #${cancelTarget.id} se canceló correctamente.`)
      setCancelTarget(null)
      orders.reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo cancelar la orden.')
      setCancelTarget(null)
    } finally {
      setCanceling(false)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="CUENTA Y PLAN"
        title="Pagos y suscripción"
        description="Elige un plan, aplica tu cupón de bienvenida y consulta el estado en vivo de tus órdenes (entorno simulado)."
      />
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {notice && <div className="alert alert-success" role="status">{notice}</div>}

      <div className="split-layout payment-layout">
        <section className="panel form-panel">
          <div className="panel-heading">
            <div><span className="eyebrow">NUEVA ORDEN</span><h2>Elige tu plan</h2></div>
            <span className="panel-index">USD</span>
          </div>

          <div className="plan-grid" role="radiogroup" aria-label="Planes disponibles">
            {planOptions.map((plan) => (
              <button
                type="button"
                role="radio"
                aria-checked={selectedPlanId === plan.id}
                key={plan.id}
                className={`plan-option ${selectedPlanId === plan.id ? 'plan-option-active' : ''}`}
                onClick={() => setSelectedPlanId(plan.id)}
              >
                <div className="plan-option-top">
                  <strong>{plan.name}</strong>
                  <span>{plan.id === 'personalizado' ? 'Libre' : formatMoney(plan.centavos)}</span>
                </div>
                <small>{plan.subtitle}</small>
              </button>
            ))}
          </div>

          <form className="form-stack" onSubmit={createOrder}>
            {selectedPlanId === 'personalizado' && (
              <div className="form-grid">
                <label>
                  Nombre del plan
                  <input value={customPlanName} onChange={(event) => setCustomPlanName(event.target.value)} required maxLength={80} />
                </label>
                <label>
                  Monto (USD)
                  <input
                    type="number"
                    min="0.50"
                    step="0.01"
                    value={customAmountUsd}
                    onChange={(event) => setCustomAmountUsd(event.target.value)}
                    required
                  />
                </label>
              </div>
            )}

            <label>
              Método de pago
              <div className="method-pills" role="radiogroup" aria-label="Método de pago">
                <button type="button" className={`method-pill ${method === 'tarjeta' ? 'method-pill-active' : ''}`} onClick={() => setMethod('tarjeta')}>
                  <CardIcon size={15} /> Tarjeta
                </button>
                <button type="button" className={`method-pill ${method === 'deuna' ? 'method-pill-active' : ''}`} onClick={() => { setMethod('deuna'); setCard('') }}>
                  DeUna (24h)
                </button>
                <button type="button" className={`method-pill ${method === 'efectivo' ? 'method-pill-active' : ''}`} onClick={() => { setMethod('efectivo'); setCard('') }}>
                  Efectivo (2h)
                </button>
              </div>
            </label>

            {method === 'tarjeta' && (
              <div className="card-input-box">
                <label>
                  Número de tarjeta simulada
                  <input
                    value={card}
                    onChange={(event) => setCard(formatCardNumber(event.target.value))}
                    inputMode="numeric"
                    autoComplete="off"
                    placeholder="4242 4242 4242 4242"
                    pattern="[0-9 ]{16,19}"
                    required
                  />
                </label>
                <div className="mini-presets">
                  <button type="button" className="mini-chip" onClick={() => setCard('4242 4242 4242 4242')}>Usar aprobada</button>
                  <button type="button" className="mini-chip" onClick={() => setCard('4000 0000 0000 0002')}>Usar rechazada</button>
                </div>
              </div>
            )}

            {method === 'deuna' && (
              <div className="method-hint">
                <ClockIcon size={16} />
                <span>La orden de prueba vence en <strong>24 horas</strong>. La confirmación de transferencias DeUna aún no está habilitada.</span>
              </div>
            )}

            {method === 'efectivo' && (
              <div className="method-hint">
                <ClockIcon size={16} />
                <span>La orden de prueba vence en <strong>2 horas</strong>. La confirmación de recepción de efectivo aún no está habilitada.</span>
              </div>
            )}

            <label>
              Cupón promocional
              <input value={coupon} onChange={(event) => setCoupon(event.target.value.toUpperCase())} placeholder="GYM20" maxLength={32} />
              {normalizedCoupon && !isValidCoupon && (
                <small className="field-note field-note-warn">El cupón vigente reconocido es GYM20 (20% de descuento).</small>
              )}
            </label>

            <div className="price-summary" aria-label="Resumen de pago">
              <div><span>Subtotal</span><span>{formatMoney(subtotalCentavos)}</span></div>
              {discountCentavos > 0 && <div className="price-discount"><span>Descuento ({normalizedCoupon} · 20%)</span><span>−{formatMoney(discountCentavos)}</span></div>}
              <div className="price-total"><strong>Total estimado</strong><strong>{formatMoney(finalCentavos)}</strong></div>
            </div>

            <label className="check-label">
              <input type="checkbox" required />
              <span>Confirmo generar esta orden de prueba simulada (no se realiza un cobro real).</span>
            </label>

            <button type="submit" className="button button-primary" disabled={busy}>
              {busy ? 'Procesando…' : `Confirmar orden · ${formatMoney(finalCentavos)}`} →
            </button>
          </form>

          <p className="privacy-copy">
            La tarjeta se envía solo al backend para la simulación y nunca se conserva en esta interfaz. No ingreses tarjetas reales.
          </p>
        </section>

        <section className="panel">
          <div className="panel-heading">
            <div><span className="eyebrow">HISTORIAL</span><h2>Tus órdenes</h2></div>
            <button type="button" className="text-button" onClick={() => orders.reload()}><RefreshIcon size={13} /> Actualizar</button>
          </div>
          {orders.loading && <LoadingState />}
          {orders.error && <ErrorState error={orders.error} onRetry={() => orders.reload()} />}
          {orders.data?.length === 0 && !orders.loading && (
            <EmptyState title="No hay órdenes de pago" description="Cuando generes una orden, podrás revisar aquí su estado y fecha límite." />
          )}
          <div className="order-list">
            {orders.data?.map((order) => (
              <article className="order-card" key={order.id}>
                <div className="order-card-head">
                  <div>
                    <span className="eyebrow">ORDEN #{order.id}</span>
                    <strong>{order.plan}</strong>
                  </div>
                  <StatusPill value={order.estado} />
                </div>
                <div className="order-details">
                  <span>
                    {paymentLabel(order.metodo_pago)}
                    {order.ultimos_cuatro ? ` · •••• ${order.ultimos_cuatro}` : ''}
                  </span>
                  <strong>{formatMoney(order.monto_final_centavos)}</strong>
                </div>
                {order.descuento_centavos > 0 && (
                  <small>Original {formatMoney(order.monto_original_centavos)} · Cupón {order.cupon} (−{formatMoney(order.descuento_centavos)})</small>
                )}
                {order.vence_en && order.estado === 'pendiente' && (
                  <small className="expiry-note">
                    Vence: {new Date(order.vence_en).toLocaleString()} ({remainingLabel(order.vence_en, nowMs)})
                  </small>
                )}
                {order.detalle_estado && <small>{order.detalle_estado}</small>}
                {order.estado === 'pendiente' && (
                  <button
                    type="button"
                    className="button button-small button-quiet cancel-button"
                    onClick={() => setCancelTarget(order)}
                  >
                    Cancelar orden
                  </button>
                )}
              </article>
            ))}
          </div>
        </section>
      </div>

      <ConfirmDialog
        open={Boolean(cancelTarget)}
        title="Cancelar orden pendiente"
        description={cancelTarget ? `¿Seguro que deseas cancelar la orden #${cancelTarget.id} (${cancelTarget.plan})?` : ''}
        confirmLabel="Sí, cancelar orden"
        danger
        busy={canceling}
        onCancel={() => setCancelTarget(null)}
        onConfirm={() => void confirmCancelOrder()}
      />
    </>
  )
}

function formatCardNumber(raw: string) {
  const digits = raw.replace(/\D/g, '').slice(0, 16)
  return digits.replace(/(\d{4})(?=\d)/g, '$1 ')
}

function remainingLabel(isoDate: string, nowMs: number) {
  const diffMs = new Date(isoDate).getTime() - nowMs
  if (diffMs <= 0) return 'plazo cumplido'
  const totalMin = Math.floor(diffMs / 60000)
  const hours = Math.floor(totalMin / 60)
  const mins = totalMin % 60
  if (hours > 0) return `quedan ${hours}h ${mins}m`
  return `quedan ${mins}m`
}

function paymentLabel(method: string) {
  return method === 'deuna' ? 'DeUna' : method === 'efectivo' ? 'Efectivo' : 'Tarjeta'
}

function formatMoney(centavos: number) {
  return new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' }).format((centavos ?? 0) / 100)
}
