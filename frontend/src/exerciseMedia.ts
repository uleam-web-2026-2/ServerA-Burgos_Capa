import type { Ejercicio } from './api'

interface IllustratedGuide {
  image: string
  start: string
  movement: string
  returnCue: string
}

const guides: Record<string, IllustratedGuide> = {
  'sentadilla-peso-corporal': {
    image: '/guias/sentadilla.jpg',
    start: 'Colócate de pie, con los pies separados y las plantas apoyadas.',
    movement: 'Lleva la cadera atrás y abajo. Deja que las rodillas sigan la dirección de los pies.',
    returnCue: 'Sube de forma controlada sin despegar los talones.',
  },
  flexion: {
    image: '/guias/flexion.jpg',
    start: 'Apoya las manos bajo los hombros y mantén el cuerpo alineado de cabeza a talones.',
    movement: 'Flexiona los codos en diagonal hacia atrás y baja el pecho con control.',
    returnCue: 'Empuja el suelo para volver al inicio sin dejar caer la cadera.',
  },
  'puente-gluteos': {
    image: '/guias/puente.jpg',
    start: 'Acuéstate boca arriba con las rodillas flexionadas y las plantas apoyadas.',
    movement: 'Empuja con los pies y eleva la cadera sin arquear la espalda.',
    returnCue: 'Baja la cadera con control hasta volver a la posición inicial.',
  },
  'remo-mancuerna': {
    image: '/guias/remo.jpg',
    start: 'Apoya una mano y una rodilla en el banco. Deja la mancuerna colgando bajo el otro hombro.',
    movement: 'Lleva el codo hacia la cadera, cerca del costado. Mantén el tronco estable.',
    returnCue: 'Baja la mancuerna despacio hasta extender el brazo.',
  },
}

export function illustratedGuide(exercise: Ejercicio) {
  return exercise.fuente === 'gymcoach' && exercise.fuente_id ? guides[exercise.fuente_id] : undefined
}

export function techniqueVideo(exercise: Ejercicio) {
  if (!exercise.video_url) return null
  try {
    const url = new URL(exercise.video_url)
    return url.protocol === 'https:' && !url.username && !url.password ? url.href : null
  } catch {
    return null
  }
}
