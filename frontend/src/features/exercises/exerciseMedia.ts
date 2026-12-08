import type { Ejercicio } from '../../services/api'

interface IllustratedGuide {
  image: string
  start: string
  movement: string
  returnCue: string
}

const guides: Record<string, IllustratedGuide> = {
  'curl-banda': {
    image: '/guias/curl-banda.jpg',
    start: 'Pisa el centro de la banda y sujeta los extremos.',
    movement: 'Flexiona los codos junto al cuerpo.',
    returnCue: 'Baja las manos despacio.',
  },
  'curl-mancuernas': {
    image: '/guias/curl-mancuernas.jpg',
    start: 'Deja una mancuerna a cada lado del cuerpo.',
    movement: 'Flexiona los codos sin balancear el tronco.',
    returnCue: 'Extiende los brazos con control.',
  },
  'dead-bug': {
    image: '/guias/dead-bug.jpg',
    start: 'Boca arriba, eleva los brazos y flexiona caderas y rodillas.',
    movement: 'Extiende un brazo y la pierna contraria sin arquear la espalda.',
    returnCue: 'Vuelve al centro y alterna de lado.',
  },
  'plancha-alternada': {
    image: '/guias/plancha-alternada.jpg',
    start: 'Apoya ambas manos y separa los pies en plancha alta.',
    movement: 'Toca el hombro contrario manteniendo estable la cadera.',
    returnCue: 'Apoya la mano y alterna de lado.',
  },
  'press-banda': {
    image: '/guias/press-banda.jpg',
    start: 'Pisa la banda y sostén los extremos a la altura de los hombros.',
    movement: 'Extiende los brazos sobre la cabeza.',
    returnCue: 'Regresa lentamente a los hombros.',
  },
  'press-mancuernas': {
    image: '/guias/press-mancuernas.jpg',
    start: 'Sostén las mancuernas junto a los hombros.',
    movement: 'Empuja hacia arriba manteniendo estable el tronco.',
    returnCue: 'Desciende con control.',
  },
  'press-suelo': {
    image: '/guias/press-suelo.jpg',
    start: 'Boca arriba, apoya los pies y sostén las mancuernas sobre el pecho.',
    movement: 'Flexiona los codos hasta apoyar suavemente los brazos en el suelo.',
    returnCue: 'Empuja las mancuernas hacia arriba.',
  },
  'puente-unilateral': {
    image: '/guias/puente-unilateral.jpg',
    start: 'Boca arriba, apoya un pie y extiende la otra pierna.',
    movement: 'Eleva la cadera manteniendo la pelvis nivelada.',
    returnCue: 'Baja con control y repite del otro lado.',
  },
  'remo-banda': {
    image: '/guias/remo-banda.jpg',
    start: 'Siéntate con la banda alrededor de las plantas y los brazos extendidos.',
    movement: 'Lleva los codos atrás y las manos hacia las costillas.',
    returnCue: 'Extiende los brazos despacio.',
  },
  'sentadilla-goblet': {
    image: '/guias/sentadilla-goblet.jpg',
    start: 'Sujeta una mancuerna frente al pecho con ambas manos.',
    movement: 'Flexiona caderas y rodillas manteniendo los pies apoyados.',
    returnCue: 'Vuelve a ponerte de pie.',
  },
  'zancada-inversa': {
    image: '/guias/zancada-inversa.jpg',
    start: 'Ponte de pie con los pies bajo las caderas.',
    movement: 'Da un paso atrás y flexiona ambas rodillas.',
    returnCue: 'Empuja con el pie delantero y regresa al inicio.',
  },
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
