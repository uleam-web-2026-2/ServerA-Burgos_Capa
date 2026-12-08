import { useState, type FormEvent } from 'react'
import { apiRequest, type Cliente, type Ejercicio, type PlantillaRutina, useApiData } from '../../services/api'
import { EmptyState, ErrorState, LoadingState, PageHeading } from '../../components/ui'

interface EjercicioPlantillaEntrada {
  ejercicio_id: number
  dia: number
  series: number
  repeticiones: number
  rango_rpe: string
  descanso_seg: number
  notas: string
}

export function TrainerTemplates({ token, liveRevision }: { token: string; liveRevision: number }) {
  const templates = useApiData<PlantillaRutina[]>('/plantillas', token, liveRevision)
  const exercises = useApiData<Ejercicio[]>('/ejercicios', token)
  const clients = useApiData<Cliente[]>('/clientes', token, liveRevision)
  const [selectedExercise, setSelectedExercise] = useState('')
  const [day, setDay] = useState('1')
  const [series, setSeries] = useState('3')
  const [repetitions, setRepetitions] = useState('10')
  const [rpe, setRpe] = useState('7-8')
  const [rest, setRest] = useState('90')
  const [exerciseNotes, setExerciseNotes] = useState('')
  const [templateExercises, setTemplateExercises] = useState<EjercicioPlantillaEntrada[]>([])
  const [clientId, setClientId] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  function addExercise() {
    const exerciseId = Number(selectedExercise)
    const numericDay = Number(day)
    const numericSeries = Number(series)
    const numericRepetitions = Number(repetitions)
    const numericRest = Number(rest)
    if (!exerciseId || !Number.isInteger(numericDay) || numericDay < 1 || numericDay > 7 ||
      !Number.isInteger(numericSeries) || numericSeries < 1 ||
      !Number.isInteger(numericRepetitions) || numericRepetitions < 1 ||
      !Number.isInteger(numericRest) || numericRest < 0 || !rpe.trim()) {
      setError('Completa el ejercicio, día, series, repeticiones, RPE y descanso con valores válidos.')
      return
    }
    const next: EjercicioPlantillaEntrada = {
      ejercicio_id: exerciseId,
      dia: numericDay,
      series: numericSeries,
      repeticiones: numericRepetitions,
      rango_rpe: rpe.trim(),
      descanso_seg: numericRest,
      notas: exerciseNotes.trim(),
    }
    if (templateExercises.some((item) => item.ejercicio_id === next.ejercicio_id && item.dia === next.dia)) {
      setError('Ese ejercicio ya está agregado para el día seleccionado.')
      return
    }
    setError('')
    setTemplateExercises((current) => [...current, next])
  }

  async function createTemplate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const target = event.currentTarget
    if (templateExercises.length === 0) {
      setError('Agrega al menos un ejercicio antes de guardar la plantilla.')
      return
    }
    const form = new FormData(target)
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await apiRequest<PlantillaRutina>('/plantillas', {
        token,
        method: 'POST',
        body: {
          titulo: String(form.get('titulo') ?? ''),
          descripcion: String(form.get('descripcion') ?? ''),
          dias_semana: Number(form.get('dias_semana')),
          ejercicios: templateExercises,
        },
      })
      target.reset()
      setTemplateExercises([])
      setNotice('La plantilla quedó guardada y ya puedes asignarla.')
      templates.reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo guardar la plantilla.')
    } finally {
      setBusy(false)
    }
  }

  async function assignTemplate(template: PlantillaRutina) {
    if (!clientId) {
      setError('Selecciona el cliente al que quieres asignar la plantilla.')
      return
    }
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await apiRequest(`/plantillas/${template.id}/asignar`, {
        token,
        method: 'POST',
        body: { cliente_id: Number(clientId) },
      })
      const clientName = clients.data?.find((client) => String(client.id) === clientId)?.nombre ?? 'el cliente'
      setNotice(`Se asignó "${template.titulo}" a ${clientName}.`)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo asignar la plantilla.')
    } finally {
      setBusy(false)
    }
  }

  const exerciseName = (id: number) => exercises.data?.find((exercise) => exercise.id === id)?.nombre ?? `Ejercicio #${id}`

  return (
    <>
      <PageHeading
        eyebrow="PLANES REUTILIZABLES"
        title="Plantillas"
        description="Crea rutinas reutilizables con ejercicios y asígnalas a tus clientes."
      />

      <section className="panel form-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">NUEVA PLANTILLA</span><h2>Diseña un plan</h2></div>
        </div>
        {error && <div className="alert alert-error" role="alert">{error}</div>}
        {notice && <div className="alert alert-success" role="status">{notice}</div>}
        {exercises.error && <ErrorState error={exercises.error} onRetry={() => exercises.reload()} />}
        <form className="form-grid" onSubmit={createTemplate}>
          <label>Título<input name="titulo" required maxLength={120} placeholder="Ej. Fuerza inicial" /></label>
          <label>
            Días por semana
            <select name="dias_semana" defaultValue="3">
              {[1, 2, 3, 4, 5, 6, 7].map((count) => <option key={count} value={count}>{count} días</option>)}
            </select>
          </label>
          <label className="span-two">Descripción<textarea name="descripcion" required rows={2} maxLength={500} placeholder="Objetivo y recomendaciones del plan" /></label>
          <div className="span-two panel">
            <div className="panel-heading"><h3>Ejercicios de la plantilla</h3><span className="source-tag">{templateExercises.length}</span></div>
            <div className="form-grid">
              <label className="span-two">
                Ejercicio
                <select value={selectedExercise} onChange={(event) => setSelectedExercise(event.target.value)} disabled={exercises.loading}>
                  <option value="">Selecciona un ejercicio</option>
                  {exercises.data?.map((exercise) => <option key={exercise.id} value={exercise.id}>{exercise.nombre}</option>)}
                </select>
              </label>
              <label>Día<select value={day} onChange={(event) => setDay(event.target.value)}>{[1, 2, 3, 4, 5, 6, 7].map((item) => <option key={item} value={item}>Día {item}</option>)}</select></label>
              <label>Series<input type="number" min="1" max="30" value={series} onChange={(event) => setSeries(event.target.value)} /></label>
              <label>Repeticiones<input type="number" min="1" max="100" value={repetitions} onChange={(event) => setRepetitions(event.target.value)} /></label>
              <label>Rango RPE<input value={rpe} onChange={(event) => setRpe(event.target.value)} required maxLength={20} /></label>
              <label>Descanso (segundos)<input type="number" min="0" max="3600" value={rest} onChange={(event) => setRest(event.target.value)} /></label>
              <label className="span-two">Notas del ejercicio<input value={exerciseNotes} onChange={(event) => setExerciseNotes(event.target.value)} maxLength={300} /></label>
              <div className="span-two">
                <button type="button" className="button button-quiet" onClick={addExercise} disabled={!selectedExercise}>Agregar ejercicio</button>
              </div>
            </div>
            {templateExercises.length > 0 && (
              <div className="report-subroutines">
                {templateExercises.map((item, index) => (
                  <div className="report-subroutine-row" key={`${item.ejercicio_id}-${item.dia}`}>
                    <span>Día {item.dia} · {exerciseName(item.ejercicio_id)} · {item.series} × {item.repeticiones} · RPE {item.rango_rpe}</span>
                    <button type="button" className="text-button" onClick={() => setTemplateExercises((current) => current.filter((_, position) => position !== index))}>Quitar</button>
                  </div>
                ))}
              </div>
            )}
          </div>
          <div className="span-two">
            <button type="submit" className="button button-primary" disabled={busy || exercises.loading}>
              {busy ? 'Guardando…' : 'Guardar plantilla'} →
            </button>
          </div>
        </form>
      </section>

      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">BIBLIOTECA PROPIA</span><h2>Plantillas guardadas</h2></div>
          <span className="count-badge">{templates.data?.length ?? 0}</span>
        </div>
        <label className="select-inline">
          Asignar al cliente
          <select value={clientId} onChange={(event) => setClientId(event.target.value)}>
            <option value="">Selecciona un cliente</option>
            {clients.data?.map((client) => <option key={client.id} value={client.id}>{client.nombre}</option>)}
          </select>
        </label>
        {templates.loading && <LoadingState />}
        {templates.error && <ErrorState error={templates.error} onRetry={() => templates.reload()} />}
        {clients.error && <ErrorState error={clients.error} onRetry={() => clients.reload()} />}
        {!templates.loading && templates.data?.length === 0 && (
          <EmptyState title="Aún no tienes plantillas" description="Crea una arriba y podrás reutilizarla con tus clientes." />
        )}
        <div className="report-grid">
          {templates.data?.map((template) => (
            <article className="report-client-block" key={template.id}>
              <div className="report-row">
                <div>
                  <strong>{template.titulo}</strong>
                  <small>{template.descripcion} · {template.dias_semana} días por semana · {template.ejercicios?.length ?? 0} ejercicios</small>
                </div>
                <button type="button" className="button button-small button-primary" disabled={busy || !clientId} onClick={() => void assignTemplate(template)}>
                  Asignar
                </button>
              </div>
              {template.ejercicios?.map((item) => (
                <div className="report-subroutine-row" key={item.id}>
                  <span>Día {item.dia} · {item.ejercicio?.nombre ?? exerciseName(item.ejercicio_id)}</span>
                  <span>{item.series} × {item.repeticiones} · descanso {item.descanso_seg}s</span>
                </div>
              ))}
            </article>
          ))}
        </div>
      </section>
    </>
  )
}
