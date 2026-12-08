import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { apiRequest, type EjercicioRutina, type Rutina, useApiData } from '../../services/api'
import { ClipboardIcon, RefreshIcon, SparklesIcon, TrashIcon } from '../../components/icons'
import { generateOfflineGymResponse } from './offlineGymAI'
import { PageHeading } from '../../components/ui'

interface ChatMessage {
  id: string
  sender: 'user' | 'assistant'
  text: string
  provider?: string
  contextLabel?: string
  createdAt: string
}

type AssistantMode = 'auto' | 'offline'

const trainerPrompts = [
  'Diseña un bloque torso/pierna de 4 días enfocado en hipertrofia con rangos RPE y descansos.',
  'Mi cliente reportó RPE 9.5 y sensación difícil en el último bloque, ¿cómo ajusto volumen y carga?',
  'Dame 3 sustituciones equivalentes a sentadilla con barra para reducir fatiga lumbar.',
  'Estructura una progresión de 4 semanas para un cliente principiante en básicos.',
]

const clientPrompts = [
  'Explícame la técnica correcta y los errores más comunes de la sentadilla y press.',
  'La máquina está ocupada en el gimnasio, ¿qué alternativa equivalente con mancuernas puedo hacer?',
  '¿Qué significa trabajar a RPE 8 y cuánto tiempo debo descansar entre series?',
  'Dame una rutina de movilidad y calentamiento de 10 minutos antes de entrenar fuerza.',
]

function readStoredJSON<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key)
    return raw ? (JSON.parse(raw) as T) : fallback
  } catch {
    return fallback
  }
}

function writeStoredJSON(key: string, value: unknown) {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Ignorar errores de cuota de almacenamiento local
  }
}

function buildAnonymousContext(routine: Rutina, exercises: EjercicioRutina[]): string {
  const lines = [
    `[Contexto técnico de rutina (sin datos personales): ${routine.titulo} | ${routine.dias_semana} días/semana | Estado: ${routine.estado}]`,
  ]
  if (exercises.length > 0) {
    const sample = exercises.slice(0, 12).map((item) => {
      const name = item.ejercicio?.nombre ?? `Ejercicio #${item.ejercicio_id}`
      return `- Día ${item.dia}: ${name} (${item.series}×${item.repeticiones}, RPE ${item.rango_rpe}, descanso ${item.descanso_seg}s)`
    })
    lines.push(...sample)
  }
  return lines.join('\n')
}

function providerLabel(provider?: string) {
  if (!provider || provider === 'simulado') return 'API Simulada'
  if (provider === 'gemini') return 'Gemini (En línea)'
  if (provider === 'groq') return 'Groq (En línea)'
  if (provider === 'offline') return 'Motor Offline (Local)'
  if (provider === 'offline-fallback') return 'Motor Offline (Respaldo)'
  return provider
}

export function GymAssistant({ token, role }: { token: string; role: 'entrenador' | 'cliente' }) {
  const isTrainer = role === 'entrenador'
  const chatStorageKey = `gymcoach-chat-history-${role}`
  const routinesCacheKey = `gymcoach-offline-routines-${role}`

  const [isOnline, setIsOnline] = useState(() => (typeof navigator !== 'undefined' ? navigator.onLine : true))
  const [mode, setMode] = useState<AssistantMode>('auto')
  const [apiReachable, setApiReachable] = useState(true)

  const routines = useApiData<Rutina[]>(isTrainer ? '/rutinas' : '/mis/rutinas', token)
  const [selectedRoutineId, setSelectedRoutineId] = useState('')
  const contextExercises = useApiData<EjercicioRutina[]>(
    selectedRoutineId ? `/rutinas/${selectedRoutineId}/ejercicios` : null,
    token,
  )

  const cachedRoutines = useMemo(() => readStoredJSON<Rutina[]>(routinesCacheKey, []), [routinesCacheKey])
  const availableRoutines = routines.data ?? cachedRoutines

  useEffect(() => {
    if (routines.data) {
      writeStoredJSON(routinesCacheKey, routines.data)
    }
  }, [routines.data, routinesCacheKey])

  useEffect(() => {
    if (selectedRoutineId && contextExercises.data) {
      writeStoredJSON(`gymcoach-offline-ex-${selectedRoutineId}`, contextExercises.data)
    }
  }, [selectedRoutineId, contextExercises.data])

  const availableExercises = useMemo(() => {
    if (!selectedRoutineId) return []
    if (contextExercises.data) return contextExercises.data
    return readStoredJSON<EjercicioRutina[]>(`gymcoach-offline-ex-${selectedRoutineId}`, [])
  }, [selectedRoutineId, contextExercises.data])

  const [messages, setMessages] = useState<ChatMessage[]>(() =>
    readStoredJSON<ChatMessage[]>(chatStorageKey, []).filter(
      (msg) => !(msg.sender === 'assistant' && msg.text.toLowerCase().startsWith('interpretación simulada:')),
    ),
  )
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [copiedId, setCopiedId] = useState<string | null>(null)

  const [streamingState, setStreamingState] = useState<{ id: string; fullText: string; visibleWords: number } | null>(null)
  const threadRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    const goOnline = () => {
      setIsOnline(true)
      setApiReachable(true)
    }
    const goOffline = () => setIsOnline(false)
    window.addEventListener('online', goOnline)
    window.addEventListener('offline', goOffline)
    return () => {
      window.removeEventListener('online', goOnline)
      window.removeEventListener('offline', goOffline)
    }
  }, [])

  useEffect(() => {
    writeStoredJSON(chatStorageKey, messages.slice(-24))
  }, [messages, chatStorageKey])

  useEffect(() => {
    if (!streamingState) return
    const words = streamingState.fullText.split(/(\s+)/)
    const timer = window.setInterval(() => {
      setStreamingState((curr) => {
        if (!curr) return null
        const nextCount = curr.visibleWords + 3
        if (nextCount >= words.length) return null
        return { ...curr, visibleWords: nextCount }
      })
    }, 20)
    return () => window.clearInterval(timer)
  }, [streamingState])

  useEffect(() => {
    if (threadRef.current) {
      threadRef.current.scrollTop = threadRef.current.scrollHeight
    }
  }, [messages, streamingState?.visibleWords, busy])

  const selectedRoutine = useMemo(
    () => availableRoutines.find((item) => String(item.id) === selectedRoutineId) ?? null,
    [availableRoutines, selectedRoutineId],
  )

  const contextBlock = useMemo(() => {
    if (!selectedRoutine) return ''
    return buildAnonymousContext(selectedRoutine, availableExercises)
  }, [selectedRoutine, availableExercises])

  const combinedLength = contextBlock ? contextBlock.length + 2 + text.length : text.length
  const overLimit = combinedLength > 4000
  const prompts = isTrainer ? trainerPrompts : clientPrompts

  function appendStreamedAnswer(answerText: string, provider: string) {
    const id = `a-${Date.now()}`
    const botMsg: ChatMessage = {
      id,
      sender: 'assistant',
      text: answerText,
      provider,
      createdAt: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
    }
    setMessages((prev) => [...prev, botMsg])
    setStreamingState({ id, fullText: answerText, visibleWords: 2 })
  }

  async function sendQuery(display: string, payload: string, contextLabel?: string) {
    setBusy(true)
    setNotice('')

    const userMsg: ChatMessage = {
      id: `u-${Date.now()}`,
      sender: 'user',
      text: display,
      contextLabel,
      createdAt: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
    }
    setMessages((prev) => [...prev, userMsg])
    setText('')

    const shouldUseOfflineDirectly = mode === 'offline' || !isOnline
    if (shouldUseOfflineDirectly) {
      const localAnswer = generateOfflineGymResponse(display, {
        role,
        routine: selectedRoutine,
        exercises: availableExercises,
      })
      appendStreamedAnswer(localAnswer, 'offline')
      setBusy(false)
      return
    }

    try {
      const result = await apiRequest<{ interpretacion: string; proveedor: string }>('/reservas/interpretar', {
        token,
        method: 'POST',
        body: { texto: payload },
      })
      setApiReachable(true)
      const rawAnswer = (result.interpretacion ?? '').trim()
      const isLegacyEcho =
        rawAnswer.toLowerCase().startsWith('interpretación simulada:') ||
        rawAnswer.toLowerCase() === display.trim().toLowerCase()

      if (!rawAnswer || isLegacyEcho) {
        const smartAnswer = generateOfflineGymResponse(display, {
          role,
          routine: selectedRoutine,
          exercises: availableExercises,
        })
        appendStreamedAnswer(smartAnswer, 'offline')
      } else {
        appendStreamedAnswer(rawAnswer, result.proveedor || 'simulado')
      }
    } catch (reason) {
      const msg = reason instanceof Error ? reason.message : ''
      const isNetworkOrUnavailable =
        msg.includes('No se pudo conectar') ||
        msg.includes('503') ||
        msg.includes('no está disponible') ||
        msg.includes('Failed to fetch')

      if (isNetworkOrUnavailable || !navigator.onLine) {
        setApiReachable(false)
        setNotice('Sin conexión con el servidor IA: respondido en tiempo real con el motor local offline.')
      } else {
        setNotice(`La API devolvió "${msg}". Se respondió con el motor local offline para no interrumpir tu sesión.`)
      }

      const fallbackAnswer = generateOfflineGymResponse(display, {
        role,
        routine: selectedRoutine,
        exercises: availableExercises,
      })
      appendStreamedAnswer(fallbackAnswer, 'offline-fallback')
    } finally {
      setBusy(false)
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const clean = text.trim()
    if (!clean || overLimit || busy) return
    const payload = contextBlock ? `${contextBlock}\n\nConsulta: ${clean}` : clean
    void sendQuery(clean, payload, selectedRoutine ? selectedRoutine.titulo : undefined)
  }

  function copyAnswer(msg: ChatMessage) {
    if (!navigator.clipboard) return
    void navigator.clipboard.writeText(msg.text).then(() => {
      setCopiedId(msg.id)
      window.setTimeout(() => setCopiedId((curr) => (curr === msg.id ? null : curr)), 2000)
    })
  }

  function clearHistory() {
    setMessages([])
    setStreamingState(null)
    setNotice('')
    try {
      localStorage.removeItem(chatStorageKey)
    } catch {
      // Ignorar
    }
  }

  const effectiveOnline = mode === 'auto' && isOnline && apiReachable

  return (
    <>
      <PageHeading
        eyebrow="ASISTENTE EN TIEMPO REAL · ONLINE Y OFFLINE"
        title={isTrainer ? 'GymCoach AI · Coaching y Programación' : 'GymCoach AI · Tu guía en sala'}
        description={
          isTrainer
            ? 'Respuestas en tiempo real con IA en línea o motor local offline para diseñar bloques, ajustar RPE y sustituir ejercicios.'
            : 'Respuestas al instante con o sin internet sobre técnica, alternativas de máquinas, RPE, descansos y movilidad.'
        }
        action={
          messages.length > 0 ? (
            <button type="button" className="button button-quiet button-small" onClick={clearHistory}>
              <TrashIcon size={14} /> Limpiar chat
            </button>
          ) : undefined
        }
      />

      <div className="chat-workspace">
        <section className="panel chat-main-panel">
          <div className="chat-header-bar">
            <div className="chat-identity">
              <span className="assistant-icon"><SparklesIcon size={19} /></span>
              <div>
                <strong>GymCoach AI</strong>
                <small>Fuerza, hipertrofia, técnica y RPE · {isTrainer ? 'Modo Entrenador' : 'Modo Cliente'}</small>
              </div>
            </div>
            <div className="chat-status-controls">
              <span className={`connection-pill ${effectiveOnline ? 'connection-online' : 'connection-offline'}`}>
                <i />{effectiveOnline ? 'En línea' : 'Motor Offline'}
              </span>
              <div className="mode-switch" role="group" aria-label="Modo de respuesta del asistente">
                <button
                  type="button"
                  className={`mini-chip ${mode === 'auto' ? 'chip-active' : ''}`}
                  onClick={() => {
                    setMode('auto')
                    setApiReachable(true)
                  }}
                >
                  Auto
                </button>
                <button
                  type="button"
                  className={`mini-chip ${mode === 'offline' ? 'chip-active' : ''}`}
                  onClick={() => setMode('offline')}
                >
                  Offline
                </button>
              </div>
            </div>
          </div>

          <div className="chat-thread" ref={threadRef} aria-live="polite">
            {messages.length === 0 ? (
              <div className="chat-welcome">
                <h3>¿En qué te ayudo hoy en el gimnasio?</h3>
                <p>
                  Funciona en tiempo real tanto <strong>online</strong> (API Gemini/Groq) como <strong>offline</strong> (motor local integrado). Selecciona una idea rápida o escribe tu pregunta.
                </p>
                <div className="prompt-chips">
                  {prompts.map((prompt) => (
                    <button
                      type="button"
                      key={prompt}
                      className="prompt-chip"
                      onClick={() => void sendQuery(prompt, contextBlock ? `${contextBlock}\n\nConsulta: ${prompt}` : prompt, selectedRoutine?.titulo)}
                    >
                      {prompt}
                    </button>
                  ))}
                </div>
              </div>
            ) : (
              messages.map((msg) => {
                const isStreaming = streamingState?.id === msg.id
                const displayText = isStreaming
                  ? msg.text.split(/(\s+)/).slice(0, streamingState.visibleWords).join('')
                  : msg.text

                return (
                  <article key={msg.id} className={`chat-bubble ${msg.sender === 'user' ? 'chat-bubble-user' : 'chat-bubble-ai'}`}>
                    <div className="chat-bubble-meta">
                      <span>{msg.sender === 'user' ? 'Tú' : `GymCoach AI · ${providerLabel(msg.provider)}`}</span>
                      <small>{msg.createdAt}</small>
                    </div>
                    {msg.contextLabel && (
                      <div className="context-tag-inline">Contexto técnico: {msg.contextLabel}</div>
                    )}
                    <div className="chat-bubble-body">
                      {msg.sender === 'assistant' ? renderFormattedText(displayText) : <p>{displayText}</p>}
                      {isStreaming && <span className="stream-cursor" aria-hidden="true" />}
                    </div>
                    {msg.sender === 'assistant' && (
                      <div className="chat-bubble-actions">
                        {isStreaming ? (
                          <button type="button" className="mini-chip" onClick={() => setStreamingState(null)}>
                            Completar ahora
                          </button>
                        ) : (
                          <button type="button" className="mini-chip" onClick={() => copyAnswer(msg)}>
                            <ClipboardIcon size={12} /> {copiedId === msg.id ? 'Copiado' : 'Copiar'}
                          </button>
                        )}
                      </div>
                    )}
                  </article>
                )
              })
            )}
            {busy && (
              <div className="chat-typing" role="status">
                <span className="spinner" /> Generando respuesta en tiempo real…
              </div>
            )}
          </div>

          {notice && (
            <div className="alert alert-warning chat-notice-bar" role="status">
              <span>{notice}</span>
              {isOnline && (
                <button
                  type="button"
                  className="mini-chip"
                  onClick={() => {
                    setMode('auto')
                    setApiReachable(true)
                    setNotice('')
                  }}
                >
                  <RefreshIcon size={11} /> Reintentar API
                </button>
              )}
            </div>
          )}

          <form className="chat-composer" onSubmit={handleSubmit}>
            {selectedRoutine && (
              <div className="attached-context-pill">
                <span>
                  Contexto adjunto (anónimo): <strong>{selectedRoutine.titulo}</strong>
                  {contextExercises.loading ? ' · cargando…' : ` · ${availableExercises.length} ejercicios`}
                </span>
                <button type="button" className="text-button" onClick={() => setSelectedRoutineId('')}>Quitar</button>
              </div>
            )}
            <textarea
              value={text}
              onChange={(event) => setText(event.target.value)}
              rows={3}
              maxLength={4000}
              required
              placeholder={
                isTrainer
                  ? 'Ej. ajusta este plan para 4 días priorizando espalda y hombro lateral…'
                  : 'Ej. ¿cómo sustituyo la prensa si hoy está ocupada?'
              }
            />
            <div className="form-footer">
              <small className={overLimit ? 'field-note-warn' : ''}>
                {combinedLength}/4000 caracteres · Funciona online y offline sin enviar datos personales.
              </small>
              <button type="submit" className="button button-primary" disabled={busy || !text.trim() || overLimit}>
                {busy ? 'Respondiendo…' : 'Enviar consulta'} →
              </button>
            </div>
          </form>
        </section>

        <aside className="panel chat-side-panel">
          <span className="eyebrow">CONTEXTO OPCIONAL</span>
          <h3>Adjuntar rutina técnica</h3>
          <p className="muted-copy">
            Las rutinas consultadas quedan en caché local para que el asistente pueda analizarlas incluso si te quedas sin señal en el gimnasio.
          </p>
          <label className="context-select-label">
            Rutina de referencia
            <select value={selectedRoutineId} onChange={(event) => setSelectedRoutineId(event.target.value)}>
              <option value="">Sin rutina adjunta</option>
              {availableRoutines.map((routine) => (
                <option key={routine.id} value={routine.id}>
                  {routine.titulo} ({routine.dias_semana} días/sem)
                </option>
              ))}
            </select>
          </label>

          {selectedRoutine && (
            <div className="context-preview">
              <strong>Ejercicios incluidos ({availableExercises.length})</strong>
              {availableExercises.length === 0 ? (
                <small className="muted-copy">Sin ejercicios cargados aún para esta rutina.</small>
              ) : (
                <ul>
                  {availableExercises.slice(0, 8).map((item) => (
                    <li key={item.id}>
                      Día {item.dia}: {item.ejercicio?.nombre ?? `#${item.ejercicio_id}`} ({item.series}×{item.repeticiones})
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}

          <div className="prompt-sidebar-list">
            <span className="eyebrow">CONSULTA EN 1 CLIC</span>
            {prompts.map((prompt) => (
              <button
                type="button"
                key={prompt}
                className="prompt-chip-small"
                disabled={busy}
                onClick={() => void sendQuery(prompt, contextBlock ? `${contextBlock}\n\nConsulta: ${prompt}` : prompt, selectedRoutine?.titulo)}
              >
                {prompt}
              </button>
            ))}
          </div>
        </aside>
      </div>
    </>
  )
}

function renderFormattedText(text: string): ReactNode {
  const lines = text.split('\n')
  return lines.map((line, idx) => {
    const trimmed = line.trim()
    if (!trimmed) return <div className="chat-spacer" key={idx} />
    if (trimmed.startsWith('### ')) {
      return <h4 key={idx}>{renderInlineBold(trimmed.slice(4))}</h4>
    }
    if (trimmed.startsWith('## ')) {
      return <h3 key={idx}>{renderInlineBold(trimmed.slice(3))}</h3>
    }
    if (trimmed.startsWith('- ') || trimmed.startsWith('* ')) {
      return <div className="chat-bullet" key={idx}>• {renderInlineBold(trimmed.slice(2))}</div>
    }
    return <p key={idx}>{renderInlineBold(line)}</p>
  })
}

function renderInlineBold(segment: string): ReactNode {
  const parts = segment.split(/(\*\*[^*]+\*\*)/g)
  return parts.map((part, i) => {
    if (part.startsWith('**') && part.endsWith('**') && part.length > 4) {
      return <strong key={i}>{part.slice(2, -2)}</strong>
    }
    return part
  })
}
