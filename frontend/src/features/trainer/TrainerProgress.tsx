import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { apiRequest, type Cliente, type EjercicioRutina, type MedicionCorporal, type PerfilBienestar, type ResultadoEntrenamiento, useApiData } from '../../services/api'
import { RefreshIcon } from '../../components/icons'
import { EmptyState, ErrorState, LoadingState, PageHeading, StatusPill } from '../../components/ui'

interface GraphQLReport {
  data?: {
    reporteRutinasPorEstado?: { estado: string; cantidad: number }[]
    reporteProgresoClientes?: {
      clienteId: number
      nombre: string
      correo: string
      totalResultados: number
      pesoPromedioKg: number
      rpePromedio: number
      rutinas: { id: number; titulo: string; estado: string; diasSemana: number }[]
    }[]
  }
  errors?: { message: string }[]
}

export function ProgressPage({
  token,
  liveRevision,
  initialClientId,
}: {
  token: string
  liveRevision: number
  initialClientId?: number | null
}) {
  const clients = useApiData<Cliente[]>('/clientes', token, liveRevision)
  const [clientId, setClientId] = useState(() => (initialClientId ? String(initialClientId) : ''))
  const progress = useApiData<ResultadoEntrenamiento[]>(clientId ? `/clientes/${clientId}/progreso` : null, token, liveRevision)
  const wellness = useApiData<{ perfil: PerfilBienestar; mediciones: MedicionCorporal[] }>(
    clientId ? `/clientes/${clientId}/bienestar` : null,
    token,
    liveRevision,
  )

  const [exerciseMaps, setExerciseMaps] = useState<Record<string, Record<number, string>>>({})
  const [report, setReport] = useState<GraphQLReport | null>(null)
  const [reportError, setReportError] = useState('')
  const [reportLoading, setReportLoading] = useState(false)
  const [reportRevision, setReportRevision] = useState(0)
  const [expandedClientReport, setExpandedClientReport] = useState<number | null>(null)
  const [commentDrafts, setCommentDrafts] = useState<Record<number, string>>({})
  const [savingCommentId, setSavingCommentId] = useState<number | null>(null)
  const [commentError, setCommentError] = useState('')
  const [commentNotice, setCommentNotice] = useState('')

  const selectedClient = useMemo(
    () => clients.data?.find((item) => String(item.id) === clientId) ?? null,
    [clients.data, clientId],
  )

  const exerciseMap = useMemo(
    () => (clientId ? exerciseMaps[clientId] ?? {} : {}),
    [clientId, exerciseMaps],
  )

  useEffect(() => {
    if (!selectedClient?.rutinas?.length) return
    const targetClientId = String(selectedClient.id)
    const controller = new AbortController()
    void Promise.all(
      selectedClient.rutinas.map((rutina) =>
        apiRequest<EjercicioRutina[]>(`/rutinas/${rutina.id}/ejercicios`, { token, signal: controller.signal }).catch(() => []),
      ),
    ).then((lists) => {
      if (controller.signal.aborted) return
      const next: Record<number, string> = {}
      for (const items of lists) {
        for (const item of items) {
          if (item.ejercicio?.nombre) next[item.id] = item.ejercicio.nombre
        }
      }
      setExerciseMaps((current) => ({ ...current, [targetClientId]: next }))
    })
    return () => controller.abort()
  }, [selectedClient, token])

  useEffect(() => {
    const controller = new AbortController()
    void apiRequest<GraphQLReport>('/graphql', {
      token,
      method: 'POST',
      signal: controller.signal,
      body: {
        query: `query ResumenGymCoach {
          reporteRutinasPorEstado { estado cantidad }
          reporteProgresoClientes {
            clienteId
            nombre
            correo
            totalResultados
            pesoPromedioKg
            rpePromedio
            rutinas { id titulo estado diasSemana }
          }
        }`,
      },
    }).then((result) => {
      if (controller.signal.aborted) return
      setReport(result)
      setReportError(result.errors?.length ? result.errors.map((item) => item.message).join(' · ') : '')
      setReportLoading(false)
    }).catch((reason: unknown) => {
      if (controller.signal.aborted) return
      setReportError(reason instanceof Error ? reason.message : 'No se pudo consultar el reporte.')
      setReportLoading(false)
    })
    return () => controller.abort()
  }, [token, liveRevision, reportRevision])

  const loadReport = useCallback(() => {
    setReportLoading(true)
    setReportError('')
    setReportRevision((current) => current + 1)
  }, [])

  const summary = useMemo(() => {
    const rows = progress.data ?? []
    if (rows.length === 0) return null
    let maxWeight = 0
    let totalWeight = 0
    let totalRpe = 0
    let totalVolume = 0
    for (const row of rows) {
      if (row.peso_kg > maxWeight) maxWeight = row.peso_kg
      totalWeight += row.peso_kg
      totalRpe += row.rpe
      totalVolume += row.series_completadas * row.repeticiones * row.peso_kg
    }
    return {
      count: rows.length,
      maxWeight,
      avgWeight: totalWeight / rows.length,
      avgRpe: totalRpe / rows.length,
      totalVolume,
    }
  }, [progress.data])

  const chartPoints = useMemo(() => {
    const rows = [...(progress.data ?? [])].slice(0, 12).reverse()
    return rows
  }, [progress.data])

  const totalGraphRoutines = useMemo(
    () => (report?.data?.reporteRutinasPorEstado ?? []).reduce((sum, item) => sum + item.cantidad, 0),
    [report],
  )

  async function saveComment(event: FormEvent<HTMLFormElement>, resultId: number) {
    event.preventDefault()
    const texto = commentDrafts[resultId]?.trim()
    if (!clientId || !texto) return
    setSavingCommentId(resultId)
    setCommentError('')
    setCommentNotice('')
    try {
      await apiRequest(`/clientes/${clientId}/progreso/${resultId}/comentarios`, {
        token,
        method: 'POST',
        body: { texto },
      })
      setCommentDrafts((current) => ({ ...current, [resultId]: '' }))
      setCommentNotice('Comentario enviado al cliente.')
      progress.reload()
    } catch (reason) {
      setCommentError(reason instanceof Error ? reason.message : 'No se pudo guardar el comentario.')
    } finally {
      setSavingCommentId(null)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="DATOS Y SEGUIMIENTO"
        title="Progreso"
        description="Analiza cargas, RPE, sensaciones y reportes agregados en tiempo real."
        action={
          <button type="button" className="button button-dark" onClick={() => void loadReport()} disabled={reportLoading}>
            <RefreshIcon size={15} /> {reportLoading ? 'Actualizando…' : 'Actualizar reportes'}
          </button>
        }
      />

      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">POR CLIENTE</span><h2>Historial de resultados</h2></div>
          {selectedClient && <span className="source-tag">{selectedClient.nombre}</span>}
        </div>
        <label className="select-inline">
          Selecciona un cliente
          <select value={clientId} onChange={(event) => setClientId(event.target.value)}>
            <option value="">Elige una persona</option>
            {clients.data?.map((client) => <option key={client.id} value={client.id}>{client.nombre}</option>)}
          </select>
        </label>

        {clients.loading && <LoadingState />}
        {clients.error && <ErrorState error={clients.error} onRetry={() => clients.reload()} />}
        {progress.loading && <LoadingState label="Cargando historial del cliente…" />}
        {progress.error && <ErrorState error={progress.error} onRetry={() => progress.reload()} />}
        {commentError && <div className="alert alert-error" role="alert">{commentError}</div>}
        {commentNotice && <div className="alert alert-success" role="status">{commentNotice}</div>}
        {selectedClient && (
          <section className="shared-wellness">
            <div className="panel-heading">
              <div><span className="eyebrow">DATOS CON CONSENTIMIENTO</span><h2>Perfil corporal compartido</h2></div>
            </div>
            {wellness.loading && <LoadingState label="Comprobando permisos…" />}
            {wellness.error && (
              <div className="alert alert-warning" role="status">
                El perfil y las mediciones no están disponibles. El cliente debe autorizar expresamente compartirlos.
              </div>
            )}
            {wellness.data && (
              <>
                <p><strong>Objetivo:</strong> {wellness.data.perfil.objetivo} · <strong>Estatura:</strong> {wellness.data.perfil.estatura_cm} cm</p>
                <p className="muted-copy">Consentimiento registrado: {wellness.data.perfil.consentimiento_compartir_en
                  ? new Date(wellness.data.perfil.consentimiento_compartir_en).toLocaleString()
                  : '—'}</p>
                {wellness.data.mediciones.length > 0 ? (
                  <div className="table-wrap">
                    <table>
                      <thead><tr><th>Fecha</th><th>Peso</th><th>Grasa medida</th><th>Masa muscular medida</th><th>Cintura</th></tr></thead>
                      <tbody>
                        {wellness.data.mediciones.map((item) => (
                          <tr key={item.id}>
                            <td>{item.created_at ? new Date(item.created_at).toLocaleDateString() : '—'}</td>
                            <td>{item.peso_kg} kg</td>
                            <td>{item.grasa_corporal_pct === undefined ? '—' : `${item.grasa_corporal_pct}%`}</td>
                            <td>{item.masa_muscular_kg === undefined ? '—' : `${item.masa_muscular_kg} kg`}</td>
                            <td>{item.cintura_cm === undefined ? '—' : `${item.cintura_cm} cm`}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : <p className="muted-copy">El cliente aún no registra mediciones.</p>}
              </>
            )}
          </section>
        )}
        {clientId && progress.data?.length === 0 && !progress.loading && (
          <EmptyState title="Aún no hay registros" description="Los resultados aparecerán cuando el cliente registre una sesión." />
        )}

        {summary && (
          <div className="mini-kpi-grid">
            <div className="mini-kpi"><span>Registros</span><strong>{summary.count}</strong></div>
            <div className="mini-kpi"><span>Peso máx.</span><strong>{summary.maxWeight.toFixed(1)} kg</strong></div>
            <div className="mini-kpi"><span>Peso prom.</span><strong>{summary.avgWeight.toFixed(1)} kg</strong></div>
            <div className="mini-kpi"><span>RPE prom.</span><strong>{summary.avgRpe.toFixed(1)}</strong></div>
            <div className="mini-kpi"><span>Volumen acum.</span><strong>{Math.round(summary.totalVolume).toLocaleString()} kg</strong></div>
          </div>
        )}

        {chartPoints.length > 1 && <WeightRpeChart points={chartPoints} exerciseMap={exerciseMap} />}

        {progress.data && progress.data.length > 0 && (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Fecha</th>
                  <th>Ejercicio</th>
                  <th>Series × Reps</th>
                  <th>Peso</th>
                  <th>Volumen</th>
                  <th>RPE</th>
                  <th>Sensación</th>
                  <th>Notas</th>
                  <th>Comentarios</th>
                </tr>
              </thead>
              <tbody>
                {progress.data.map((result) => (
                  <tr key={result.id}>
                    <td>{result.created_at ? new Date(result.created_at).toLocaleString([], { dateStyle: 'short', timeStyle: 'short' }) : '—'}</td>
                    <td><strong>{result.ejercicio_nombre || exerciseMap[result.rutina_ejercicio_id] || 'Ejercicio archivado'}</strong></td>
                    <td>{result.series_completadas} × {result.repeticiones}</td>
                    <td><strong>{result.peso_kg} kg</strong></td>
                    <td>{Math.round(result.series_completadas * result.repeticiones * result.peso_kg)} kg</td>
                    <td>{result.rpe}/10</td>
                    <td>{result.sensacion ? <span className={`feeling-pill feeling-${result.sensacion}`}>{result.sensacion}</span> : '—'}</td>
                    <td className="notes-cell">{result.notas || '—'}</td>
                    <td className="notes-cell">
                      {result.comentarios?.map((comment) => (
                        <p key={comment.id}>
                          <strong>{comment.entrenador?.nombre ?? 'Entrenador'}:</strong> {comment.texto}
                        </p>
                      ))}
                      <form className="compact-form" onSubmit={(event) => void saveComment(event, result.id)}>
                        <textarea
                          value={commentDrafts[result.id] ?? ''}
                          onChange={(event) => setCommentDrafts((current) => ({ ...current, [result.id]: event.target.value }))}
                          rows={2}
                          maxLength={2000}
                          required
                          aria-label={`Comentario para el resultado ${result.id}`}
                          placeholder="Deja una observación al cliente…"
                        />
                        <button type="submit" className="button button-small button-quiet" disabled={savingCommentId === result.id}>
                          {savingCommentId === result.id ? 'Enviando…' : 'Comentar'}
                        </button>
                      </form>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">GRAPHQL</span><h2>Resumen del equipo</h2></div>
          <span className="source-tag">Solo lectura</span>
        </div>
        {reportError && <div className="alert alert-error" role="alert">{reportError}</div>}
        {reportLoading && !report && <LoadingState label="Consultando reportes GraphQL…" />}
        {report?.data && (
          <div className="report-grid">
            <div>
              <h3>Rutinas por estado</h3>
              <div className="report-bars">
                {report.data.reporteRutinasPorEstado?.map((row) => {
                  const pct = totalGraphRoutines > 0 ? Math.round((row.cantidad / totalGraphRoutines) * 100) : 0
                  return (
                    <div className="report-bar-item" key={row.estado}>
                      <div className="report-bar-head">
                        <span>{row.estado.replace(/_/g, ' ')}</span>
                        <strong>{row.cantidad} ({pct}%)</strong>
                      </div>
                      <div className="progress-track"><div className={`progress-fill fill-${row.estado}`} style={{ width: `${pct}%` }} /></div>
                    </div>
                  )
                })}
              </div>
            </div>
            <div>
              <h3>Progreso por cliente</h3>
              {report.data.reporteProgresoClientes?.length === 0 && <p className="muted-copy">Sin clientes registrados en el reporte.</p>}
              {report.data.reporteProgresoClientes?.map((row) => {
                const isOpen = expandedClientReport === row.clienteId
                return (
                  <div className="report-client-block" key={row.clienteId}>
                    <div className="report-row">
                      <div>
                        <strong>{row.nombre}</strong>
                        <small>{row.correo} · {row.totalResultados} registros · RPE prom. {row.rpePromedio.toFixed(1)}</small>
                      </div>
                      <div className="report-right">
                        <strong>{row.pesoPromedioKg.toFixed(1)} kg</strong>
                        {row.rutinas.length > 0 && (
                          <button
                            type="button"
                            className="text-button"
                            onClick={() => setExpandedClientReport(isOpen ? null : row.clienteId)}
                          >
                            {isOpen ? 'Ocultar rutinas' : `Ver ${row.rutinas.length} rutina(s)`}
                          </button>
                        )}
                      </div>
                    </div>
                    {isOpen && (
                      <div className="report-subroutines">
                        {row.rutinas.map((rt) => (
                          <div className="report-subroutine-row" key={rt.id}>
                            <span>{rt.titulo} · {rt.diasSemana} días/sem</span>
                            <StatusPill value={rt.estado} />
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )
              })}
            </div>
          </div>
        )}
      </section>
    </>
  )
}

function WeightRpeChart({ points, exerciseMap }: { points: ResultadoEntrenamiento[]; exerciseMap: Record<number, string> }) {
  const maxWeight = Math.max(...points.map((p) => p.peso_kg), 1)
  const width = 620
  const height = 160
  const padX = 24
  const padY = 20
  const usableW = width - padX * 2
  const usableH = height - padY * 2

  const weightCoords = points.map((pt, index) => {
    const x = points.length === 1 ? width / 2 : padX + (index / (points.length - 1)) * usableW
    const y = padY + usableH - (pt.peso_kg / maxWeight) * usableH
    return { x, y, pt }
  })

  const rpeCoords = points.map((pt, index) => {
    const x = points.length === 1 ? width / 2 : padX + (index / (points.length - 1)) * usableW
    const y = padY + usableH - (pt.rpe / 10) * usableH
    return { x, y, pt }
  })

  const weightPath = weightCoords.map((c, i) => `${i === 0 ? 'M' : 'L'} ${c.x.toFixed(1)} ${c.y.toFixed(1)}`).join(' ')
  const rpePath = rpeCoords.map((c, i) => `${i === 0 ? 'M' : 'L'} ${c.x.toFixed(1)} ${c.y.toFixed(1)}`).join(' ')

  return (
    <div className="chart-box">
      <div className="chart-header">
        <strong>Tendencia reciente (últimas {points.length} sesiones)</strong>
        <div className="chart-legend">
          <span><i className="legend-dot legend-weight" /> Peso (kg)</span>
          <span><i className="legend-dot legend-rpe" /> RPE (1–10)</span>
        </div>
      </div>
      <svg viewBox={`0 0 ${width} ${height}`} className="progress-svg" role="img" aria-label="Gráfica de evolución de peso y RPE">
        <line x1={padX} y1={padY + usableH} x2={width - padX} y2={padY + usableH} stroke="#e2e7e1" strokeWidth="1" />
        <line x1={padX} y1={padY + usableH / 2} x2={width - padX} y2={padY + usableH / 2} stroke="#eef2ee" strokeDasharray="4 4" strokeWidth="1" />
        <path d={weightPath} fill="none" stroke="#2e7158" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" />
        <path d={rpePath} fill="none" stroke="#e98d5d" strokeWidth="2" strokeDasharray="5 4" strokeLinecap="round" strokeLinejoin="round" />
        {weightCoords.map((c) => (
          <circle key={`w-${c.pt.id}`} cx={c.x} cy={c.y} r="4.5" fill="#2e7158" stroke="#fff" strokeWidth="1.5">
            <title>{`${c.pt.ejercicio_nombre || exerciseMap[c.pt.rutina_ejercicio_id] || 'Ejercicio'}: ${c.pt.peso_kg} kg (RPE ${c.pt.rpe})`}</title>
          </circle>
        ))}
        {rpeCoords.map((c) => (
          <circle key={`r-${c.pt.id}`} cx={c.x} cy={c.y} r="3.5" fill="#e98d5d" stroke="#fff" strokeWidth="1.2">
            <title>{`RPE ${c.pt.rpe}/10`}</title>
          </circle>
        ))}
      </svg>
    </div>
  )
}
