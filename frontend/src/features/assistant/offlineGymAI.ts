import type { EjercicioRutina, Rutina } from '../../services/api'

export interface OfflineQueryContext {
  role: 'entrenador' | 'cliente'
  routine?: Rutina | null
  exercises?: EjercicioRutina[]
}

function hasAny(text: string, words: string[]): boolean {
  return words.some((word) => text.includes(word))
}

function formatRoutineAnalysis(routine: Rutina, exercises: EjercicioRutina[], isTrainer: boolean): string {
  const totalEx = exercises.length
  const totalSets = exercises.reduce((acc, item) => acc + item.series, 0)
  const avgRest = totalEx > 0
    ? Math.round(exercises.reduce((acc, item) => acc + item.descanso_seg, 0) / totalEx)
    : 90

  const highRpeItems = exercises.filter((item) => item.rango_rpe.includes('9') || item.rango_rpe.includes('10'))
  const dayCounts = new Map<number, number>()
  for (const item of exercises) {
    dayCounts.set(item.dia, (dayCounts.get(item.dia) ?? 0) + item.series)
  }

  const daySummary = Array.from(dayCounts.entries())
    .sort((a, b) => a[0] - b[0])
    .map(([day, sets]) => `Día ${day}: ${sets} series`)
    .join(' · ')

  return [
    `### Análisis de tu rutina "${routine.titulo}"`,
    `- **Estructura actual:** ${routine.dias_semana} días/semana · ${totalEx} ejercicios asignados · ${totalSets} series totales semanales · descanso medio de ${avgRest} s.`,
    daySummary ? `- **Distribución por día:** ${daySummary}.` : '- **Distribución:** aún no tiene ejercicios asignados en caché.',
    highRpeItems.length > 0
      ? `- **Carga de intensidad:** detecté ${highRpeItems.length} ejercicio(s) en rango RPE 9–10. ${isTrainer ? 'Vigila la recuperación y valora descargar 1 serie si el cliente reporta sensación difícil.' : 'Mantén técnica estricta y respeta al máximo los descansos indicados.'}`
      : `- **Carga de intensidad:** los rangos RPE permiten progresar con seguridad. ${isTrainer ? 'Puedes aplicar doble progresión (+1–2 reps antes de subir 2.5 kg).' : 'Cuando completes todas las repeticiones con RPE ≤ 7, podrás subir ligeramente el peso.'}`,
  ].join('\n')
}

export function generateOfflineGymResponse(prompt: string, context: OfflineQueryContext): string {
  const clean = prompt.trim()
  const q = clean.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '')
  const isTrainer = context.role === 'entrenador'
  const roleHeader = isTrainer ? 'Modo Entrenador · Offline' : 'Modo Cliente · Offline'

  // 1. Seguridad médica / temas clínicos
  if (hasAny(q, ['dolor agudo', 'lesion grave', 'fractura', 'desgarro', 'hernia', 'medicamento', 'farmaco', 'esteroide', 'inyect', 'receta', 'diagnostico'])) {
    return [
      `### Recomendación de seguridad (${roleHeader})`,
      '- Como asistente de entrenamiento, no realizo diagnósticos médicos ni indico fármacos o rehabilitación clínica.',
      '- Si existe **dolor agudo, punzante, hormigueo o inflamación**, detén el ejercicio de inmediato y consulta con un médico o fisioterapeuta.',
      '- Una vez tengas alta profesional, puedo ayudarte a adaptar variantes de menor impacto o rangos de movimiento cómodos.',
    ].join('\n')
  }

  const sections: string[] = []

  if (context.routine) {
    sections.push(formatRoutineAnalysis(context.routine, context.exercises ?? [], isTrainer))
  }

  // 2. RPE / RIR / Fatiga / Estancamiento / Descanso
  if (hasAny(q, ['rpe', 'rir', 'fatiga', 'pesado', 'dificil', 'estanc', 'descarga', 'deload', 'descans'])) {
    const mentionsRpe8 = q.includes('rpe 8') || q.includes('rpe8')
    sections.push([
      `### Control de RPE y tiempos de descanso (${roleHeader})`,
      mentionsRpe8
        ? '- **¿Qué significa trabajar a RPE 8?** Significa terminar la serie sintiendo que **podrías haber hecho exactamente 2 repeticiones más** con buena técnica (equivale a **RIR 2**). Es el punto óptimo para estimular fuerza e hipertrofia sin acumular fatiga excesiva.'
        : '- **Escala RPE práctica:** RPE 7 = ~3 repeticiones en reserva (RIR 3); RPE 8 = 2 RIR; RPE 9 = 1 RIR; RPE 10 = esfuerzo máximo sin reps en reserva.',
      isTrainer
        ? '- **Ajuste de coaching:** si el cliente marca **RPE ≥ 9.5** o sensación **difícil** dos sesiones seguidas, reduce el volumen semanal en **20–30%** (1 serie menos por ejercicio) o baja la carga **5–7.5%**.'
        : '- **Cómo aplicarlo hoy:** si ves que llegar a la última repetición te cuesta más de RPE 8 y empeora la técnica, detén la serie ahí o baja un 5% el peso en la siguiente.',
      '- **¿Cuánto descansar entre series?**\n  - **Ejercicios básicos pesados** (sentadilla, press banca, peso muerto, remo con barra): **2 a 3 minutos (120–180 s)**.\n  - **Multiarticulares medios** (prensa, press mancuernas, jalón): **90 a 120 s**.\n  - **Aislados / accesorios** (elevaciones laterales, bíceps, tríceps, gemelos): **60 a 90 s**.',
    ].join('\n'))
  }

  // 3. Técnica de ejercicios específicos
  if (hasAny(q, ['tecnica', 'error', 'sentadilla', 'squat', 'peso muerto', 'deadlift', 'press', 'banca', 'militar', 'remo', 'jalon', 'dominada', 'hip thrust', 'zancada'])) {
    const tips: string[] = [`### Puntos clave de técnica (${roleHeader})`]
    if (hasAny(q, ['sentadilla', 'squat'])) {
      tips.push('- **Sentadilla:** pies al ancho de hombros con puntas ligeramente hacia fuera, activa el core (respiración 360°), rodillas siguiendo la línea de los pies y bajada controlada de 2–3 s.')
      tips.push('- **Errores frecuentes:** despegar talones, colapsar rodillas hacia dentro (valgo) o perder tensión lumbar abajo.')
    }
    if (hasAny(q, ['peso muerto', 'deadlift'])) {
      tips.push('- **Peso muerto:** barra pegada a las espinillas, escápulas activas ("proteger axilas"), empuja el suelo con las piernas y bloquea cadera con glúteos sin hiperextender la espalda.')
    }
    if (hasAny(q, ['press', 'banca', 'militar'])) {
      tips.push('- **Press (banca / militar):** retracción escapular estable, muñecas neutras alineadas con el antebrazo, codos a ~45° respecto al torso (evita abrir a 90°).')
    }
    if (hasAny(q, ['remo', 'jalon', 'dominada'])) {
      tips.push('- **Tracciones (remo / jalón / dominadas):** inicia el movimiento deprimiendo hombros (lejos de las orejas), lleva los codos hacia la cadera/costillas y controla la fase excéntrica 2 s.')
    }
    if (tips.length === 1) {
      tips.push('- **Regla universal:** controla la bajada en 2–3 segundos, pausa 0.5 s en el punto de máxima tensión y sube explosivo pero sin balanceo ni perder postura.')
    }
    sections.push(tips.join('\n'))
  }

  // 4. Sustituciones / máquina ocupada
  if (hasAny(q, ['ocupada', 'sustitu', 'alternativa', 'reemplaz', 'no tengo', 'sin maquina', 'falta', 'lumbar'])) {
    sections.push([
      `### Sustituciones equivalentes (${roleHeader})`,
      '- **Sentadilla con barra →** Sentadilla goblet con mancuerna, prensa inclinada 45° o sentadilla búlgara (menor carga axial lumbar).',
      '- **Peso muerto convencional →** Peso muerto rumano con mancuernas, hip thrust o hiperextensiones controladas en banco a 45°.',
      '- **Press banca en banco plano →** Press con mancuernas, flexiones lastradas o press en máquina convergente.',
      '- **Jalón al pecho / máquina de remo →** Dominadas asistidas, remo con mancuerna a una mano o remo invertido en barra baja.',
      '- **Regla de cambio:** mantén las mismas **series**, un rango similar de **repeticiones** y trabaja a **RPE 7–8** con 90 s de descanso.',
    ].join('\n'))
  }

  // 5. Calentamiento y movilidad
  if (hasAny(q, ['calentamiento', 'movilidad', 'estirar', 'antes de entrenar', 'activar'])) {
    sections.push([
      `### Calentamiento efectivo de 8–10 minutos (${roleHeader})`,
      '- **Movilidad articular (3 min):** rotaciones torácicas en cuadrupedia (8/lado), balanceos de cadera 90/90 (10 reps) y dislocaciones de hombro con banda (12 reps).',
      '- **Activación específica (3 min):** 2 × 12 puente de glúteo + 2 × 10 dead-bug o plancha con toque de hombro.',
      '- **Series de aproximación (3–4 min):** en el primer ejercicio del día haz 8 reps al 45%, 5 reps al 65% y 2–3 reps al 80% de tu carga de trabajo (descanso breve 45–60 s).',
    ].join('\n'))
  }

  // 6. Diseño de rutina / splits / fuerza / hipertrofia / grasa
  if (hasAny(q, ['rutina', 'plan', 'bloque', 'torso', 'pierna', 'full body', 'empuje', 'tiron', 'hipertrofia', 'fuerza', 'grasa', 'principiante', 'semana', 'progresion'])) {
    const days = q.includes('4') ? '4 días (Torso / Pierna)' : q.includes('5') ? '5 días (Empuje / Tirón / Pierna + Torso/Pierna)' : '3 días (Full Body)'
    sections.push([
      `### Propuesta de programación: ${days} (${roleHeader})`,
      '- **Estructura por sesión (50–60 min):**',
      '  - **1 básico principal:** 3–4 series × 6–8 reps · RPE 7–8 · descanso 150 s.',
      '  - **2 compuestos secundarios:** 3 series × 8–12 reps · RPE 7–8 · descanso 90–120 s.',
      '  - **2 accesorios aislados/core:** 2–3 series × 12–15 reps · RPE 8–9 · descanso 60–75 s.',
      isTrainer
        ? '- **Progresión de 4 semanas:** Semana 1–2 en RPE 7 (adapta técnica), Semana 3 sube +2.5 kg en básicos o +1 rep por serie (RPE 8), Semana 4 consolida o descarga según sensaciones.'
        : '- **Cómo progresar:** anota tu peso y repeticiones en GymCoach; cuando logres el máximo de repeticiones con buena técnica y RPE ≤ 8, sube 2.5 kg en la siguiente semana.',
    ].join('\n'))
  }

  // 7. Grupos musculares específicos (pecho, espalda, pierna, glúteo, hombro, brazo, abdomen)
  if (hasAny(q, ['pecho', 'pectoral', 'espalda', 'dorsal', 'pierna', 'cuadriceps', 'femoral', 'isquio', 'gluteo', 'hombro', 'deltoide', 'brazo', 'bicep', 'tricep', 'abdomen', 'core'])) {
    const muscleLines: string[] = [`### Selección de ejercicios por grupo muscular (${roleHeader})`]
    if (hasAny(q, ['pecho', 'pectoral'])) {
      muscleLines.push('- **Pecho:** Press inclinado con mancuernas (3×8–10, RPE 8) + Press plano barra/máquina (3×6–8, RPE 8) + Aperturas en polea/pec-deck (3×12–15, RPE 9).')
    }
    if (hasAny(q, ['espalda', 'dorsal'])) {
      muscleLines.push('- **Espalda:** Jalón al pecho o dominadas (3×8–10, RPE 8) + Remo en polea o con mancuerna (3×10–12, RPE 8) + Face-pull para espalda alta (3×15).')
    }
    if (hasAny(q, ['pierna', 'cuadriceps', 'femoral', 'isquio', 'gluteo'])) {
      muscleLines.push('- **Pierna y glúteo:** Sentadilla o prensa 45° (3–4×8–10, RPE 8) + Peso muerto rumano o curl femoral (3×8–12) + Zancadas o hip thrust (3×10–12) + gemelos.')
    }
    if (hasAny(q, ['hombro', 'deltoide', 'brazo', 'bicep', 'tricep'])) {
      muscleLines.push('- **Hombro y brazos:** Press militar (3×8–10) + Elevaciones laterales en polea/mancuerna (3–4×12–15) + Curl inclinado (3×10–12) + Extensión tríceps en polea (3×10–12).')
    }
    if (hasAny(q, ['abdomen', 'core'])) {
      muscleLines.push('- **Core:** Crunch en polea o elevación de piernas colgado (3×12–15) + Plancha RKC o Pallof press anti-rotación (3×30–40 s).')
    }
    sections.push(muscleLines.join('\n'))
  }

  // 8. Nutrición / hidratación / descanso general
  if (hasAny(q, ['proteina', 'comida', 'dieta', 'nutricion', 'agua', 'hidrat', 'sueno', 'dormir', 'creatina', 'caloria'])) {
    sections.push([
      `### Hábitos de recuperación y nutrición deportiva general (${roleHeader})`,
      '- **Proteína diaria orientativa:** ~1.6 a 2.0 g por kg de peso corporal repartidos en 3–4 tomas para apoyar la recuperación muscular.',
      '- **Pre y post entreno:** prioriza carbohidratos fáciles de digerir 60–90 min antes (fruta, avena, tostadas) y combina proteína + carbohidrato después.',
      '- **Hidratación y sueño:** 35 ml de agua/kg al día (+500 ml por hora de entreno intenso) y 7–9 h de sueño para sostener rendimiento y fuerza.',
    ].join('\n'))
  }

  // Fallback especializado si fue una consulta general de gym no cubierta arriba
  if (sections.length === 0) {
    sections.push([
      `### Guía práctica GymCoach AI (${roleHeader})`,
      `- **Sobre tu consulta:** "${clean}"`,
      '- **Base recomendada para progreso seguro:**',
      '  - Trabaja entre **10 y 18 series semanales efectivas** por grupo muscular grande según tu nivel.',
      '  - Mantén la mayoría de series en **RPE 7–8 (2–3 repeticiones en reserva)** para maximizar estímulo sin quemar el sistema nervioso.',
      '  - Usa el **cronómetro de descanso** de GymCoach: 120–180 s en básicos y 60–90 s en accesorios.',
      isTrainer
        ? '- **Sugerencia para coaching:** adjunta una rutina del panel derecho para que analice su volumen por día y distribución RPE.'
        : '- **Tip rápido:** puedes adjuntar tu rutina en el panel lateral o preguntarme por técnica, sustituciones o descansos.',
    ].join('\n'))
  }

  return sections.join('\n\n')
}
