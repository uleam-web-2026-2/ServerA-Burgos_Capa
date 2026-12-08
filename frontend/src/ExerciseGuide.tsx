import type { Ejercicio } from './api'
import { VideoIcon } from './icons'

export function ExerciseGuide({ exercise }: { exercise: Ejercicio }) {
  let videoURL: URL | null = null
  try {
    if (exercise.video_url) videoURL = new URL(exercise.video_url)
  } catch {
    // Los ejercicios anteriores pueden tener enlaces no válidos.
  }
  const video = videoURL?.protocol === 'https:' ? videoURL : null
  const steps = (exercise.guia || '').split(/\n+|(?<=\.)\s+(?=[\p{Lu}])/u).map((step) => step.trim()).filter(Boolean)

  return <details className="exercise-technique">
    <summary>Guía de técnica</summary>
    <div className="exercise-technique-body">
      {exercise.fuente === 'gymcoach' && exercise.fuente_id === 'remo-mancuerna' && (
        <img src="/gymcoach-training.jpg" alt="Postura del remo con una mancuerna y apoyo en un banco" loading="lazy" />
      )}
      <div>
        <p><strong>Grupo:</strong> {exercise.categoria} · <strong>Equipo:</strong> {exercise.equipo || 'Sin especificar'}</p>
        {steps.length > 1 ? <ol>{steps.map((step, index) => <li key={index}>{step}</li>)}</ol> : <p>{steps[0] || exercise.descripcion}</p>}
        {video && <a className="button button-quiet button-small" href={video.href} target="_blank" rel="noreferrer"><VideoIcon size={15} /> Ver vídeo de técnica</a>}
      </div>
    </div>
  </details>
}
