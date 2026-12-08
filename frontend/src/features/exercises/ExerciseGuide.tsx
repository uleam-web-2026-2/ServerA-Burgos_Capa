import { useState } from 'react'
import type { Ejercicio } from '../../services/api'
import { VideoIcon } from '../../components/icons'
import { illustratedGuide, techniqueVideo } from './exerciseMedia'

export function ExerciseGuide({ exercise }: { exercise: Ejercicio }) {
  return <details className="exercise-technique">
    <summary>Guía de técnica</summary>
    <ExerciseGuideContent key={exercise.id} exercise={exercise} />
  </details>
}

export function ExerciseGuideContent({ exercise, showImage = false }: { exercise: Ejercicio; showImage?: boolean }) {
  const [phase, setPhase] = useState<'compare' | 'start' | 'movement'>('compare')
  const [imageFailed, setImageFailed] = useState(false)
  const visual = illustratedGuide(exercise)
  const video = techniqueVideo(exercise)
  const steps = visual ? [visual.start, visual.movement, visual.returnCue]
    : (exercise.guia || exercise.descripcion || '').split(/\n+|(?<=\.)\s+(?=[\p{Lu}])/u).map((step) => step.trim()).filter(Boolean)

  return <div className="movement-guide">
    {showImage && visual && !imageFailed && <>
      <div className="movement-phases" aria-label="Posiciones del ejercicio">
        <button type="button" aria-pressed={phase === 'compare'} onClick={() => setPhase('compare')}>Comparar</button>
        <button type="button" aria-pressed={phase === 'start'} onClick={() => setPhase('start')}>Posición inicial</button>
        <button type="button" aria-pressed={phase === 'movement'} onClick={() => setPhase('movement')}>Movimiento</button>
      </div>
      <figure className={`movement-figure movement-${phase}`}>
        <div className="movement-image">
          <img src={visual.image} alt={phase === 'compare' ? `${visual.start} ${visual.movement}` : phase === 'start' ? visual.start : visual.movement}
            loading="lazy" decoding="async" onError={() => setImageFailed(true)} />
        </div>
        <figcaption>{phase === 'compare' ? <><span>Posición inicial</span><span>Movimiento</span></> : phase === 'start' ? visual.start : visual.movement}</figcaption>
      </figure>
    </>}
    <div className="movement-tags">
      <span className="meta-pill">{exercise.categoria}</span>
      {exercise.equipo && <span className="meta-pill">{exercise.equipo}</span>}
    </div>
    {steps.length > 0 && <ol className="movement-steps">
      {steps.map((step, index) => <li key={index}>
        {visual && <strong>{['Prepárate', 'Ejecuta', 'Regresa'][index]}</strong>}
        <span>{step}</span>
      </li>)}
    </ol>}
    {video && <a className="button button-quiet button-small" href={video} target="_blank" rel="noreferrer"><VideoIcon size={15} /> Ver vídeo de técnica</a>}
  </div>
}
