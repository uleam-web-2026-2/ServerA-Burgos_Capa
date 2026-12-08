import { useMemo, useState, type FormEvent } from 'react'
import {
  apiRequest,
  type EntrenadorDisponible,
  type MedicionCorporal,
  type PerfilBienestar,
  type ProductoAlimenticio,
  type RegistroAlimentacion,
  useApiData,
} from '../../services/api'
import { EmptyState, ErrorState, LoadingState, PageHeading } from '../../components/ui'

export function ClientWellnessPage({ token, liveRevision }: { token: string; liveRevision: number }) {
  const profile = useApiData<PerfilBienestar>('/mi/perfil-bienestar', token, liveRevision)
  const trainers = useApiData<EntrenadorDisponible[]>('/entrenadores/disponibles', token, liveRevision)
  const measurements = useApiData<MedicionCorporal[]>('/mi/mediciones', token, liveRevision)
  const meals = useApiData<RegistroAlimentacion[]>('/mi/alimentacion', token, liveRevision)

  const [weight, setWeight] = useState('')
  const [bodyFat, setBodyFat] = useState('')
  const [muscleMass, setMuscleMass] = useState('')
  const [waist, setWaist] = useState('')
  const [measurementBusy, setMeasurementBusy] = useState(false)
  const [measurementError, setMeasurementError] = useState('')
  const [measurementNotice, setMeasurementNotice] = useState('')
  const [barcode, setBarcode] = useState('')
  const [product, setProduct] = useState<ProductoAlimenticio | null>(null)
  const [lookupBusy, setLookupBusy] = useState(false)
  const [foodBusy, setFoodBusy] = useState(false)
  const [foodError, setFoodError] = useState('')
  const [foodNotice, setFoodNotice] = useState('')
  const [foodName, setFoodName] = useState('')
  const [brand, setBrand] = useState('')
  const [portion, setPortion] = useState('100')
  const [kcalPer100, setKcalPer100] = useState('')
  const [proteinPer100, setProteinPer100] = useState('')
  const [carbsPer100, setCarbsPer100] = useState('')
  const [fatPer100, setFatPer100] = useState('')

  const [mealDate, setMealDate] = useState('')
  const [today] = useState(() => localDateKey(new Date()))
  const summaryDate = mealDate || today
  const todayCalories = (meals.data ?? []).reduce((total, entry) =>
    entry.consumido_en && localDateKey(new Date(entry.consumido_en)) === today ? total + entry.calorias_kcal : total, 0)

  const filteredMeals = useMemo(() => (meals.data ?? []).filter((entry) =>
    !mealDate || (entry.consumido_en && localDateKey(new Date(entry.consumido_en)) === mealDate),
  ), [meals.data, mealDate])

  const dailyNutrition = useMemo(() => {
    return filteredMeals.filter((entry) =>
      entry.consumido_en && localDateKey(new Date(entry.consumido_en)) === summaryDate,
    ).reduce((total, entry) => ({
      calories: total.calories + entry.calorias_kcal,
      protein: total.protein + entry.proteina_g,
      carbs: total.carbs + entry.carbohidratos_g,
      fat: total.fat + entry.grasa_g,
    }), { calories: 0, protein: 0, carbs: 0, fat: 0 })
  }, [filteredMeals, summaryDate])

  async function saveMeasurement(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setMeasurementBusy(true)
    setMeasurementError('')
    setMeasurementNotice('')
    try {
      await apiRequest<MedicionCorporal>('/mi/mediciones', {
        token,
        method: 'POST',
        body: {
          peso_kg: Number(weight),
          grasa_corporal_pct: optionalNumber(bodyFat),
          masa_muscular_kg: optionalNumber(muscleMass),
          cintura_cm: optionalNumber(waist),
        },
      })
      setWeight('')
      setBodyFat('')
      setMuscleMass('')
      setWaist('')
      measurements.reload()
      setMeasurementNotice('Medición registrada. Los cambios se mostrarán con tus datos medidos.')
    } catch (reason) {
      setMeasurementError(reason instanceof Error ? reason.message : 'No se pudo guardar la medición.')
    } finally {
      setMeasurementBusy(false)
    }
  }

  async function lookupProduct(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setLookupBusy(true)
    setFoodError('')
    setFoodNotice('')
    setProduct(null)
    try {
      const result = await apiRequest<ProductoAlimenticio>(
        `/alimentos/open-food-facts?codigo=${encodeURIComponent(barcode.trim())}`,
        { token },
      )
      setProduct(result)
      setFoodName(result.nombre)
      setBrand(result.marca)
      setKcalPer100(String(result.calorias_100g))
      setProteinPer100(String(result.proteina_100g))
      setCarbsPer100(String(result.carbohidratos_100g))
      setFatPer100(String(result.grasa_100g))
      setFoodNotice('Producto encontrado. Revisa los datos y ajusta la porción antes de registrarlo.')
    } catch (reason) {
      setFoodError(reason instanceof Error ? reason.message : 'No se pudo consultar el producto.')
    } finally {
      setLookupBusy(false)
    }
  }

  async function saveMeal(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFoodBusy(true)
    setFoodError('')
    setFoodNotice('')
    const multiplier = Number(portion) / 100
    try {
      await apiRequest<RegistroAlimentacion>('/mi/alimentacion', {
        token,
        method: 'POST',
        body: {
          nombre: foodName,
          marca: brand,
          codigo_producto: product?.codigo ?? '',
          cantidad_gramos: Number(portion),
          calorias_kcal: Number(kcalPer100) * multiplier,
          proteina_g: Number(proteinPer100) * multiplier,
          carbohidratos_g: Number(carbsPer100) * multiplier,
          grasa_g: Number(fatPer100) * multiplier,
          fuente: product ? 'open_food_facts' : 'manual',
        },
      })
      setFoodName('')
      setBrand('')
      setPortion('100')
      setKcalPer100('')
      setProteinPer100('')
      setCarbsPer100('')
      setFatPer100('')
      setProduct(null)
      setBarcode('')
      meals.reload()
      setFoodNotice('Alimento registrado en tu diario.')
    } catch (reason) {
      setFoodError(reason instanceof Error ? reason.message : 'No se pudo registrar el alimento.')
    } finally {
      setFoodBusy(false)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="EVALUACIÓN Y HÁBITOS"
        title="Salud y nutrición"
        description="Registra tus medidas y alimentos. Estos datos son orientativos y no sustituyen una evaluación profesional."
      />

      <section className="wellness-hero" aria-label="Resumen de bienestar">
        <div className="wellness-hero-copy">
          <span className="wellness-hero-kicker">TU PROGRESO, TU RITMO</span>
          <h2>Construye habitos que puedas sostener.</h2>
          <p>Registra tus avances, entiende tus datos y llega a cada entrenamiento con un plan claro.</p>
        </div>
        <div className="wellness-hero-stats">
          <div><strong>{measurements.data?.length ?? 0}</strong><span>mediciones</span></div>
          <div><strong>{meals.data?.length ?? 0}</strong><span>registros de comida</span></div>
          <div><strong>{Math.round(todayCalories)}</strong><span>kcal hoy</span></div>
        </div>
      </section>

      <section className="panel wellness-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">EVALUACIÓN INICIAL</span><h2>Tu perfil</h2></div>
          {profile.data?.consentimiento_compartir_en && (
            <span className="source-tag">Consentimiento registrado</span>
          )}
        </div>
        {profile.loading && <LoadingState label="Cargando tu perfil…" />}
        {profile.error && <ErrorState error={profile.error} onRetry={() => profile.reload()} />}
        {profile.data && (
          <WellnessProfileForm
            token={token}
            initialProfile={profile.data}
            trainers={trainers.data ?? []}
            trainersError={trainers.error}
            trainersLoading={trainers.loading}
            onRetryTrainers={() => trainers.reload()}
            onSaved={() => profile.reload()}
          />
        )}
      </section>

      <section className="panel wellness-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">MEDICIONES REGISTRADAS</span><h2>Seguimiento corporal</h2></div>
          <span className="source-tag">No se infieren cambios</span>
        </div>
        <p className="muted-copy">El peso es obligatorio; grasa corporal, masa muscular y cintura son opcionales y solo deben registrarse si las mediste.</p>
        {measurementError && <div className="alert alert-error" role="alert">{measurementError}</div>}
        {measurementNotice && <div className="alert alert-success" role="status">{measurementNotice}</div>}
        <form className="form-grid wellness-form" onSubmit={(event) => void saveMeasurement(event)}>
          <label>Peso (kg)<input type="number" min="0.1" max="500" step="0.1" value={weight} onChange={(event) => setWeight(event.target.value)} required /></label>
          <label>Grasa corporal (%) <span className="optional">(medida)</span><input type="number" min="0" max="100" step="0.1" value={bodyFat} onChange={(event) => setBodyFat(event.target.value)} /></label>
          <label>Masa muscular (kg) <span className="optional">(medida)</span><input type="number" min="0" max="300" step="0.1" value={muscleMass} onChange={(event) => setMuscleMass(event.target.value)} /></label>
          <label>Cintura (cm) <span className="optional">(opcional)</span><input type="number" min="0.1" max="300" step="0.1" value={waist} onChange={(event) => setWaist(event.target.value)} /></label>
          <div className="span-two"><button type="submit" className="button button-primary button-small" disabled={measurementBusy}>{measurementBusy ? 'Guardando…' : 'Registrar medición'}</button></div>
        </form>
        {measurements.loading && <LoadingState label="Cargando mediciones…" />}
        {measurements.error && <ErrorState error={measurements.error} onRetry={() => measurements.reload()} />}
        {!measurements.loading && !measurements.error && measurements.data?.length === 0 && (
          <EmptyState title="Aún no registras medidas" description="Registra tu primera medición para comenzar el historial." />
        )}
        {measurements.data && measurements.data.length > 0 && (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Fecha</th><th>Peso</th><th>Grasa medida</th><th>Masa muscular medida</th><th>Cintura</th></tr></thead>
              <tbody>
                {measurements.data.map((item) => (
                  <tr key={item.id}>
                    <td>{formatDate(item.created_at)}</td>
                    <td>{item.peso_kg} kg</td>
                    <td>{formatMetric(item.grasa_corporal_pct, '%')}</td>
                    <td>{formatMetric(item.masa_muscular_kg, ' kg')}</td>
                    <td>{formatMetric(item.cintura_cm, ' cm')}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="panel wellness-panel">
        <div className="panel-heading">
          <div><span className="eyebrow">ALIMENTACIÓN</span><h2>Diario de alimentos</h2></div>
          {!meals.loading && !meals.error && (
            <span className="source-tag">{mealDate ? 'Día seleccionado' : 'Hoy'}: {Math.round(dailyNutrition.calories)} kcal</span>
          )}
        </div>
        <form className="wellness-lookup" onSubmit={(event) => void lookupProduct(event)}>
          <label>
            Buscar producto por código de barras
            <input inputMode="numeric" pattern="[0-9]{8,14}" minLength={8} maxLength={14} value={barcode} onChange={(event) => setBarcode(event.target.value)} placeholder="8 a 14 dígitos" required />
          </label>
          <button type="submit" className="button button-dark button-small" disabled={lookupBusy}>{lookupBusy ? 'Buscando…' : 'Consultar producto'}</button>
        </form>
        <p className="food-attribution">
          Datos del producto consultados en <a href="https://world.openfoodfacts.org/" target="_blank" rel="noreferrer">Open Food Facts</a>. La búsqueda envía solo el código de barras, no tus datos personales. Revisa la etiqueta del producto: la base puede estar incompleta.
        </p>
        {foodError && <div className="alert alert-error" role="alert">{foodError}</div>}
        {foodNotice && <div className="alert alert-success" role="status">{foodNotice}</div>}
        <form className="form-grid wellness-form" onSubmit={(event) => void saveMeal(event)}>
          <label>Alimento<input value={foodName} onChange={(event) => setFoodName(event.target.value)} maxLength={200} required /></label>
          <label>Marca <span className="optional">(opcional)</span><input value={brand} onChange={(event) => setBrand(event.target.value)} maxLength={200} /></label>
          <label>Porción (g)<input type="number" min="1" max="5000" step="1" value={portion} onChange={(event) => setPortion(event.target.value)} required /></label>
          <label>Calorías por 100 g<input type="number" min="0" max="10000" step="0.1" value={kcalPer100} onChange={(event) => setKcalPer100(event.target.value)} required /></label>
          <label>Proteína por 100 g<input type="number" min="0" max="1000" step="0.1" value={proteinPer100} onChange={(event) => setProteinPer100(event.target.value)} required /></label>
          <label>Carbohidratos por 100 g<input type="number" min="0" max="1000" step="0.1" value={carbsPer100} onChange={(event) => setCarbsPer100(event.target.value)} required /></label>
          <label>Grasa por 100 g<input type="number" min="0" max="1000" step="0.1" value={fatPer100} onChange={(event) => setFatPer100(event.target.value)} required /></label>
          <div className="span-two">
            <button type="submit" className="button button-primary button-small" disabled={foodBusy}>{foodBusy ? 'Guardando…' : 'Añadir alimento'}</button>
            {!product && <span className="optional food-manual-note">Sin producto seleccionado, los valores se guardarán como entrada manual.</span>}
          </div>
        </form>
        <div className="panel-heading">
          <h3>Historial de alimentos</h3>
          <span className="source-tag">Hasta 100 registros recientes</span>
        </div>
        <div className="wellness-lookup">
          <label>
            Fecha del registro
            <input type="date" value={mealDate} onChange={(event) => setMealDate(event.target.value)} />
          </label>
          {mealDate && <button type="button" className="button button-quiet button-small" onClick={() => setMealDate('')}>Todas las fechas</button>}
        </div>
        {!meals.loading && !meals.error && (
          <div className="mini-kpi-grid" aria-label={mealDate ? 'Nutrientes del día seleccionado' : 'Nutrientes de hoy'}>
            <div className="mini-kpi"><span>Proteína</span><strong>{dailyNutrition.protein.toFixed(1)} g</strong></div>
            <div className="mini-kpi"><span>Carbohidratos</span><strong>{dailyNutrition.carbs.toFixed(1)} g</strong></div>
            <div className="mini-kpi"><span>Grasa</span><strong>{dailyNutrition.fat.toFixed(1)} g</strong></div>
          </div>
        )}
        {meals.loading && <LoadingState label="Cargando diario…" />}
        {meals.error && <ErrorState error={meals.error} onRetry={() => meals.reload()} />}
        {!meals.loading && !meals.error && filteredMeals.length === 0 && (
          <EmptyState
            title={mealDate ? 'No hay registros recientes en esa fecha' : 'Tu diario está vacío'}
            description={mealDate ? 'Selecciona otra fecha o vuelve a todas las fechas.' : 'Busca un producto por código o registra sus nutrientes manualmente.'}
          />
        )}
        {filteredMeals.length > 0 && (
          <div className="table-wrap">
            <table>
              <thead><tr><th>Fecha</th><th>Alimento</th><th>Porción</th><th>Calorías</th><th>Proteína</th><th>Carbohidratos</th><th>Grasa</th><th>Fuente</th></tr></thead>
              <tbody>
                {filteredMeals.map((entry) => (
                  <tr key={entry.id}>
                    <td>{formatDate(entry.consumido_en)}</td>
                    <td><strong>{entry.nombre}</strong>{entry.marca && <small className="block-note">{entry.marca}</small>}</td>
                    <td>{entry.cantidad_gramos} g</td>
                    <td>{Math.round(entry.calorias_kcal)} kcal</td>
                    <td>{entry.proteina_g.toFixed(1)} g</td>
                    <td>{entry.carbohidratos_g.toFixed(1)} g</td>
                    <td>{entry.grasa_g.toFixed(1)} g</td>
                    <td>{entry.fuente === 'open_food_facts' ? 'Open Food Facts' : 'Manual'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </>
  )
}

function WellnessProfileForm({
  token,
  initialProfile,
  trainers,
  trainersError,
  trainersLoading,
  onRetryTrainers,
  onSaved,
}: {
  token: string
  initialProfile: PerfilBienestar
  trainers: EntrenadorDisponible[]
  trainersError: string
  trainersLoading: boolean
  onRetryTrainers: () => void
  onSaved: () => void
}) {
  const [height, setHeight] = useState(initialProfile.estatura_cm > 0 ? String(initialProfile.estatura_cm) : '')
  const [goal, setGoal] = useState(initialProfile.objetivo ?? '')
  const [mode, setMode] = useState<'guiado' | 'autonomo'>(initialProfile.modalidad_entrenamiento)
  const [trainerId, setTrainerId] = useState(initialProfile.entrenador_id ? String(initialProfile.entrenador_id) : '')
  const [shareMeasurements, setShareMeasurements] = useState(initialProfile.compartir_entrenador)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  async function saveProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await apiRequest<PerfilBienestar>('/mi/perfil-bienestar', {
        token,
        method: 'PUT',
        body: {
          estatura_cm: Number(height),
          objetivo: goal,
          modalidad_entrenamiento: mode,
          entrenador_id: mode === 'guiado' ? Number(trainerId) : 0,
          compartir_entrenador: mode === 'guiado' && shareMeasurements,
        },
      })
      onSaved()
      setNotice('Tu perfil se guardó correctamente.')
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo guardar tu perfil.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {notice && <div className="alert alert-success" role="status">{notice}</div>}
      {trainersError && <ErrorState error={trainersError} onRetry={onRetryTrainers} />}
      <form className="form-grid wellness-form profile-form" onSubmit={(event) => void saveProfile(event)}>
        <label>
          Modalidad de entrenamiento
          <select value={mode} onChange={(event) => {
            const nextMode = event.target.value as 'guiado' | 'autonomo'
            setMode(nextMode)
            if (nextMode === 'autonomo') setShareMeasurements(false)
          }}>
            <option value="autonomo">Autónomo: organizo mi propio plan</option>
            <option value="guiado">Guiado: elijo un entrenador</option>
          </select>
        </label>
        {mode === 'guiado' && (
          <label>
            Entrenador
            <select value={trainerId} onChange={(event) => setTrainerId(event.target.value)} required>
              <option value="">{trainersLoading ? 'Cargando entrenadores…' : 'Selecciona un entrenador'}</option>
              {trainers.map((trainer) => <option key={trainer.id} value={trainer.id}>{trainer.nombre}</option>)}
            </select>
          </label>
        )}
        <label>
          Estatura (cm)
          <input type="number" min="80" max="250" step="0.1" value={height} onChange={(event) => setHeight(event.target.value)} required />
        </label>
        <label>
          Objetivo personal
          <input maxLength={300} value={goal} onChange={(event) => setGoal(event.target.value)} placeholder="Ej. mejorar fuerza y constancia" required />
        </label>
        {mode === 'guiado' && (
          <label className="check-label wellness-consent">
            <input type="checkbox" checked={shareMeasurements} onChange={(event) => setShareMeasurements(event.target.checked)} />
            <span>Autorizo compartir mi estatura, objetivo y mediciones corporales con el entrenador elegido. Puedo retirar este permiso cuando quiera. Mi diario de alimentos no se comparte.</span>
          </label>
        )}
        <div className="profile-guidance span-two">
          <span className="profile-guidance-dot" aria-hidden="true" />
          <span><strong>Consejo de GymCoach</strong> Manten tu objetivo concreto y actualiza tus medidas cuando tengas una nueva medicion.</span>
        </div>
        <div className="span-two">
          <button type="submit" className="button button-primary button-small" disabled={busy}>
            {busy ? 'Guardando…' : 'Guardar perfil'}
          </button>
        </div>
      </form>
    </>
  )
}

function optionalNumber(value: string): number | null {
  return value.trim() === '' ? null : Number(value)
}

function localDateKey(date: Date) {
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${date.getFullYear()}-${month}-${day}`
}

function formatDate(value?: string) {
  return value ? new Date(value).toLocaleDateString() : '—'
}

function formatMetric(value: number | undefined, suffix: string) {
  return value === undefined ? '—' : `${value}${suffix}`
}
