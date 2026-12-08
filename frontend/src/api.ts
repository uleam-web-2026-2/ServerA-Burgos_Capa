import { useCallback, useEffect, useState } from 'react'

export const API_URL = (import.meta.env.VITE_API_URL ?? 'http://127.0.0.1:8080').replace(/\/$/, '')

export interface SessionProfile {
  id: number
  nombre: string
  rol: 'cliente' | 'entrenador'
  cliente_id?: number
  entrenador_id?: number
  exp?: number
}

export interface Cliente {
  id: number
  nombre: string
  correo: string
  objetivo: string
  entrenador_id: number
  rutinas?: Rutina[]
}

export interface Rutina {
  dias_con_ejercicios?: number[]
  entrenador_autor_id?: number
  id: number
  titulo: string
  descripcion: string
  dias_semana: number
  estado: 'pendiente' | 'en_progreso' | 'completada'
  cliente_id: number
  cliente?: Cliente
}

export interface EjercicioPropuesto {
  ejercicio_id: number
  ejercicio_nombre: string
  dia: number
  series: number
  repeticiones: number
  rango_rpe: string
  descanso_seg: number
  notas?: string
}

export interface PropuestaRutina {
  titulo: string
  descripcion: string
  dias_semana: number
  ejercicios: EjercicioPropuesto[]
}

export interface RespuestaPropuestaRutina {
  proveedor: string
  propuesta: PropuestaRutina
}

export interface Ejercicio {
  id: number
  nombre: string
  descripcion: string
  categoria: string
  equipo?: string
  nivel: string
  guia: string
  video_url?: string
  fuente?: string
  fuente_id?: string
  licencia?: string
  autor_fuente?: string
  url_licencia?: string
  url_fuente?: string
}

export interface EjercicioRutina {
  id: number
  rutina_id: number
  ejercicio_id: number
  ejercicio?: Ejercicio
  dia: number
  series: number
  repeticiones: number
  rango_rpe: string
  descanso_seg: number
  notas?: string
}

export interface EjercicioPlantilla {
  id: number
  plantilla_id: number
  ejercicio_id: number
  ejercicio?: Ejercicio
  dia: number
  series: number
  repeticiones: number
  rango_rpe: string
  descanso_seg: number
  notas?: string
}

export interface PlantillaRutina {
  id: number
  entrenador_id: number
  titulo: string
  descripcion: string
  dias_semana: number
  ejercicios?: EjercicioPlantilla[]
}

export interface OrdenPago {
  id: number
  plan: string
  metodo_pago: string
  monto_original_centavos: number
  descuento_centavos: number
  monto_final_centavos: number
  cupon?: string
  ultimos_cuatro?: string
  estado: string
  detalle_estado?: string
  vence_en?: string
}

export interface ResultadoEntrenamiento {
  id: number
  rutina_ejercicio_id: number
  sesion_id?: number
  numero_serie?: number
  ejercicio_id?: number
  ejercicio_nombre?: string
  ejercicio_realizado_id?: number
  series_completadas: number
  repeticiones: number
  peso_kg: number
  rpe: number
  sensacion?: string
  notas?: string
  comentarios?: ComentarioEntrenamiento[]
  created_at?: string
}

export interface PerfilBienestar {
  id?: number
  cliente_id?: number
  modalidad_entrenamiento: 'guiado' | 'autonomo'
  entrenador_id?: number
  estatura_cm: number
  objetivo: string
  compartir_entrenador: boolean
  consentimiento_compartir_en?: string
}

export interface EntrenadorDisponible {
  id: number
  nombre: string
}

export interface MedicionCorporal {
  id: number
  peso_kg: number
  grasa_corporal_pct?: number
  masa_muscular_kg?: number
  cintura_cm?: number
  created_at?: string
}

export interface RegistroAlimentacion {
  id: number
  nombre: string
  marca?: string
  codigo_producto?: string
  cantidad_gramos: number
  calorias_kcal: number
  proteina_g: number
  carbohidratos_g: number
  grasa_g: number
  consumido_en?: string
  fuente: string
}

export interface SesionEntrenamiento {
  id: number
  rutina_id?: number
  rutina_titulo?: string
  dia?: number
  series_registradas?: ResultadoEntrenamiento[]
  duracion_minutos: number
  calorias_estimadas?: number
  completada_en?: string
}

export interface ProductoAlimenticio {
  codigo: string
  nombre: string
  marca: string
  calorias_100g: number
  proteina_100g: number
  carbohidratos_100g: number
  grasa_100g: number
  fuente: string
}

export interface ComentarioEntrenamiento {
  id: number
  entrenador_id: number
  entrenador?: { nombre: string }
  texto: string
  created_at?: string
}

interface ApiEnvelope<T> {
  datos?: T
  error?: { codigo?: string; mensaje?: string }
}

interface RequestOptions {
  token?: string | null
  method?: string
  body?: unknown
  signal?: AbortSignal
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers({ Accept: 'application/json' })
  if (options.body !== undefined) headers.set('Content-Type', 'application/json')
  if (options.token) headers.set('Authorization', `Bearer ${options.token}`)

  let response: Response
  try {
    response = await fetch(`${API_URL}${path}`, {
      method: options.method ?? 'GET',
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
      signal: options.signal,
    })
  } catch (reason) {
    if (reason instanceof DOMException && reason.name === 'AbortError') throw reason
    throw new Error(`No se pudo conectar con la API en ${API_URL}.`)
  }

  const text = await response.text()
  const contentType = response.headers.get('content-type') ?? ''
  let payload: ApiEnvelope<T> | T | null = null
  if (text && !contentType.toLowerCase().includes('json')) {
    const endpoint = new URL(`${API_URL}${path}`, window.location.origin).pathname
    if (response.status === 404) {
      throw new Error(`La API activa no tiene la ruta ${endpoint} (HTTP 404). Reinicia o reconstruye el backend correcto y verifica VITE_API_URL.`)
    }
    throw new Error(`La API no respondiÃ³ JSON en ${endpoint} (HTTP ${response.status}). Verifica VITE_API_URL y que el backend estÃ© activo.`)
  }
  if (text) {
    try {
      payload = JSON.parse(text) as ApiEnvelope<T> | T
    } catch {
      throw new Error('La API devolvió una respuesta que no es JSON válido.')
    }
  }

  if (!response.ok) {
    const envelope = payload as ApiEnvelope<T> | null
    const graphQLErrors = payload && typeof payload === 'object' && 'errors' in payload
      ? (payload as { errors?: { message?: string }[] }).errors
      : undefined
    throw new Error(envelope?.error?.mensaje ?? graphQLErrors?.[0]?.message ?? `La solicitud falló (${response.status}).`)
  }

  if (payload && typeof payload === 'object' && 'datos' in payload) {
    return (payload as ApiEnvelope<T>).datos as T
  }
  return payload as T
}

export function decodeProfile(token: string): SessionProfile | null {
  try {
    const segment = token.split('.')[1]
    if (!segment) return null
    const normalized = segment.replace(/-/g, '+').replace(/_/g, '/')
    const binary = atob(normalized.padEnd(Math.ceil(normalized.length / 4) * 4, '='))
    const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0))
    const claims = JSON.parse(new TextDecoder().decode(bytes)) as {
      sub?: string
      nombre?: string
      rol?: string
      cliente_id?: number
      entrenador_id?: number
      exp?: number
    }
    if (!claims.nombre || (claims.rol !== 'cliente' && claims.rol !== 'entrenador')) return null
    return {
      id: Number(claims.sub),
      nombre: claims.nombre,
      rol: claims.rol,
      cliente_id: claims.cliente_id,
      entrenador_id: claims.entrenador_id,
      exp: claims.exp,
    }
  } catch {
    return null
  }
}

export function useApiData<T>(path: string | null, token: string | null, refreshSignal = 0) {
  const [result, setResult] = useState<{ path: string; data: T | null; error: string; loading: boolean } | null>(null)
  const [revision, setRevision] = useState(0)

  useEffect(() => {
    if (!path) return
    const controller = new AbortController()
    void apiRequest<T>(path, { token, signal: controller.signal }).then((data) => {
      setResult({ path, data, error: '', loading: false })
    }).catch((reason: unknown) => {
      if (controller.signal.aborted) return
      setResult({
        path,
        data: null,
        error: reason instanceof Error ? reason.message : 'No se pudo cargar la información.',
        loading: false,
      })
    })
    return () => controller.abort()
  }, [path, token, revision, refreshSignal])

  const reload = useCallback(() => {
    if (!path) return
    setResult((current) => current?.path === path
      ? { ...current, loading: true, error: '' }
      : current)
    setRevision((current) => current + 1)
  }, [path])

  return {
    data: result?.path === path ? result.data : null,
    loading: Boolean(path) && (result?.path !== path || result.loading),
    error: result?.path === path ? result.error : '',
    reload,
  }
}

export function visitorId(): string {
  const key = 'gymcoach-visitor-id'
  const existing = sessionStorage.getItem(key)
  if (existing) return existing
  const created = typeof crypto.randomUUID === 'function'
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random().toString(36).slice(2)}`
  sessionStorage.setItem(key, created)
  return created
}

export function visitorSource(): string {
  const params = new URLSearchParams(window.location.search)
  const source = params.get('origen') ?? params.get('utm_source')
  if (source?.trim()) return source.trim().slice(0, 100)
  if (document.referrer) {
    try {
      return new URL(document.referrer).hostname
    } catch {
      return 'referido'
    }
  }
  return 'directo'
}
