import { useMemo, useState, type FormEvent } from 'react'
import { apiRequest, type Ejercicio, useApiData } from '../../services/api'
import { CloseIcon, DumbbellIcon, ExternalLinkIcon, SearchIcon, VideoIcon } from '../../components/icons'
import { EmptyState, ErrorState, LoadingState, PageHeading } from '../../components/ui'
import { catalogOptions, exerciseEquipment, normalizeExerciseText, usesEquipment } from '../exercises/exerciseCatalog'
import { ExerciseGuide } from '../exercises/ExerciseGuide'

interface ExternalExercise {
  id: string
  nombre: string
  descripcion: string
  categoria: string
  guia: string
  musculos: string
  equipo: string
  fuente: string
  licencia: string
  autor: string
  url_licencia: string
  url_fuente: string
}

const categorySuggestions = ['Fuerza', 'Pecho', 'Espalda', 'Piernas', 'Hombros', 'Brazos', 'Core', 'Movilidad']

export function ExercisesPage({ token }: { token: string }) {
  const [categoryFilter, setCategoryFilter] = useState('')
  const [levelFilter, setLevelFilter] = useState('')
  const [equipmentFilter, setEquipmentFilter] = useState('')
  const [localSearch, setLocalSearch] = useState('')

  const catalogPath = useMemo(() => {
    const params = new URLSearchParams()
    if (categoryFilter) params.set('categoria', categoryFilter)
    if (levelFilter) params.set('nivel', levelFilter)
    const qs = params.toString()
    return qs ? `/ejercicios?${qs}` : '/ejercicios'
  }, [categoryFilter, levelFilter])

  const catalog = useApiData<Ejercicio[]>(catalogPath, token)
  const allCatalog = useApiData<Ejercicio[]>('/ejercicios', token)

  const [query, setQuery] = useState('')
  const [results, setResults] = useState<ExternalExercise[]>([])
  const [searched, setSearched] = useState(false)
  const [loadingSearch, setLoadingSearch] = useState(false)
  const [importingId, setImportingId] = useState<string | null>(null)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [busy, setBusy] = useState(false)
  const [categoryInput, setCategoryInput] = useState('')
  const [detailExercise, setDetailExercise] = useState<Ejercicio | null>(null)

  const categories = useMemo(() => {
    const set = new Set<string>()
    for (const item of allCatalog.data ?? []) {
      if (item.categoria.trim()) set.add(item.categoria.trim())
    }
    return Array.from(set).sort((a, b) => a.localeCompare(b))
  }, [allCatalog.data])

  const importedWgerIds = useMemo(() => {
    const ids = new Set<string>()
    for (const item of allCatalog.data ?? []) {
      if (item.fuente === 'wger' && item.fuente_id) ids.add(item.fuente_id)
    }
    return ids
  }, [allCatalog.data])

  const filteredLocal = useMemo(() => {
    const term = normalizeExerciseText(localSearch)
    return (catalog.data ?? []).filter((item) => usesEquipment(item, equipmentFilter) &&
      normalizeExerciseText(`${item.nombre} ${item.descripcion} ${item.categoria} ${item.equipo ?? ''}`).includes(term))
  }, [catalog.data, localSearch, equipmentFilter])

  async function createExercise(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const target = event.currentTarget
    const form = new FormData(target)
    setBusy(true)
    setError('')
    setSuccess('')
    try {
      await apiRequest('/ejercicios', {
        token,
        method: 'POST',
        body: {
          nombre: String(form.get('nombre')),
          descripcion: String(form.get('descripcion')),
          categoria: categoryInput.trim() || String(form.get('categoria')),
          nivel: String(form.get('nivel')),
          equipo: String(form.get('equipo') ?? ''),
          guia: String(form.get('guia')),
          video_url: String(form.get('video_url') ?? ''),
        },
      })
      target.reset()
      setCategoryInput('')
      setSuccess('El ejercicio se agregó al catálogo local.')
      catalog.reload()
      allCatalog.reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo crear el ejercicio.')
    } finally {
      setBusy(false)
    }
  }

  async function searchExternal(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setLoadingSearch(true)
    setSearched(true)
    setError('')
    setResults([])
    try {
      const found = await apiRequest<ExternalExercise[]>(`/ejercicios/wger?q=${encodeURIComponent(query.trim())}`, { token })
      setResults(found)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo buscar en wger.')
    } finally {
      setLoadingSearch(false)
    }
  }

  async function importExercise(id: string) {
    setError('')
    setSuccess('')
    setImportingId(id)
    try {
      await apiRequest(`/ejercicios/wger/${encodeURIComponent(id)}/importar`, { token, method: 'POST' })
      setSuccess('Ejercicio importado. Se conservaron los datos de atribución y licencia.')
      catalog.reload()
      allCatalog.reload()
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'No se pudo importar el ejercicio.')
    } finally {
      setImportingId(null)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="BIBLIOTECA"
        title="Ejercicios"
        description="Administra tu catálogo local por categoría y nivel o incorpora movimientos desde wger con su atribución."
      />
      {error && <div className="alert alert-error" role="alert">{error}</div>}
      {success && <div className="alert alert-success" role="status">{success}</div>}

      <div className="split-layout exercise-layout">
        <section className="panel form-panel">
          <div className="panel-heading"><div><span className="eyebrow">CREACIÓN LOCAL</span><h2>Agregar ejercicio</h2></div></div>
          <form className="form-stack" onSubmit={createExercise}>
            <label>Nombre<input name="nombre" required maxLength={120} placeholder="Ej. Press banca con mancuernas" /></label>
            <label>Descripción<textarea name="descripcion" required rows={2} maxLength={500} placeholder="Resumen del movimiento y grupo muscular" /></label>
            <div className="form-grid">
              <label>
                Categoría
                <input
                  name="categoria"
                  value={categoryInput}
                  onChange={(event) => setCategoryInput(event.target.value)}
                  required
                  maxLength={80}
                  placeholder="Ej. Pecho"
                />
              </label>
              <label>
                Nivel
                <select name="nivel" defaultValue="principiante">
                  <option value="principiante">Principiante</option>
                  <option value="intermedio">Intermedio</option>
                  <option value="avanzado">Avanzado</option>
                </select>
              </label>
            </div>
            <div className="chip-row" aria-label="Categorías sugeridas">
              {categorySuggestions.map((cat) => (
                <button
                  type="button"
                  key={cat}
                  className={`chip-button ${categoryInput === cat ? 'chip-active' : ''}`}
                  onClick={() => setCategoryInput(cat)}
                >
                  {cat}
                </button>
              ))}
            </div>
            <label>Guía de ejecución<textarea name="guia" required rows={3} maxLength={1000} placeholder="Posición inicial, recorrido, respiración y puntos clave de técnica" /></label>
            <label>Equipo<input name="equipo" maxLength={160} placeholder="Ej. Mancuernas, Banco" /></label>
            <label>Video HTTPS <span className="optional">(opcional)</span><input name="video_url" type="url" placeholder="https://..." /></label>
            <button type="submit" className="button button-primary" disabled={busy}>{busy ? 'Guardando…' : 'Agregar al catálogo'}</button>
          </form>
        </section>

        <section className="panel">
          <div className="panel-heading"><div><span className="eyebrow">CATÁLOGO PÚBLICO</span><h2>Buscar en wger</h2></div><span className="source-tag">wger</span></div>
          <p className="muted-copy">La búsqueda se ejecuta desde el backend y respeta la traducción y licencia de origen.</p>
          <form className="search-form" onSubmit={searchExternal}>
            <input value={query} onChange={(event) => setQuery(event.target.value)} minLength={2} maxLength={100} placeholder="Ej. sentadilla, press, remo…" required />
            <button type="submit" className="button button-dark" disabled={loadingSearch || query.trim().length < 2}>
              <SearchIcon size={15} /> {loadingSearch ? 'Buscando…' : 'Buscar'}
            </button>
          </form>
          {loadingSearch && <LoadingState label="Consultando catálogo wger…" />}
          {searched && results.length === 0 && !loadingSearch && <EmptyState title="Sin resultados" description="Prueba con otro término o grupo muscular." />}
          <div className="external-list">{results.map((exercise) => {
            const alreadyImported = importedWgerIds.has(exercise.id)
            return (
              <article className="external-card" key={exercise.id}>
                <div className="external-card-title">
                  <div>
                    <span className="eyebrow">{exercise.categoria || 'EJERCICIO'}</span>
                    <h3>{exercise.nombre}</h3>
                  </div>
                  {alreadyImported
                    ? <span className="source-tag">Ya importado</span>
                    : (
                      <button
                        type="button"
                        className="button button-small button-quiet"
                        disabled={importingId === exercise.id}
                        onClick={() => void importExercise(exercise.id)}
                      >
                        {importingId === exercise.id ? 'Importando…' : 'Importar'}
                      </button>
                    )}
                </div>
                <p>{exercise.guia || exercise.descripcion}</p>
                {(exercise.musculos || exercise.equipo) && (
                  <div className="meta-pills">
                    {exercise.musculos && <span className="meta-pill">Músculos: {exercise.musculos}</span>}
                    {exercise.equipo && <span className="meta-pill">Equipo: {exercise.equipo}</span>}
                  </div>
                )}
                <small>Autor: {exercise.autor || 'No indicado'} · Licencia: {exercise.licencia || 'Consultar fuente'}</small>
                <div className="external-links">
                  {exercise.url_fuente && <a href={exercise.url_fuente} target="_blank" rel="noreferrer">Fuente <ExternalLinkIcon size={11} /></a>}
                  {exercise.url_licencia && <a href={exercise.url_licencia} target="_blank" rel="noreferrer">Licencia <ExternalLinkIcon size={11} /></a>}
                </div>
              </article>
            )
          })}</div>
        </section>
      </div>

      <section className="panel">
        <div className="panel-heading">
          <div><span className="eyebrow">LISTA LOCAL</span><h2>Tu catálogo</h2></div>
          <span className="count-badge">{filteredLocal.length}</span>
        </div>

        <div className="filter-bar">
          <div className="search-input-wrap">
            <SearchIcon size={16} />
            <input
              type="search"
              value={localSearch}
              onChange={(event) => setLocalSearch(event.target.value)}
              placeholder="Buscar en tu catálogo…"
              aria-label="Buscar en catálogo local"
            />
          </div>
          <select value={categoryFilter} onChange={(event) => setCategoryFilter(event.target.value)} aria-label="Filtrar por categoría">
            <option value="">Todas las categorías</option>
            {categories.map((cat) => <option key={cat} value={cat}>{cat}</option>)}
          </select>
          <select value={levelFilter} onChange={(event) => setLevelFilter(event.target.value)} aria-label="Filtrar por nivel">
            <option value="">Todos los niveles</option>
            <option value="principiante">Principiante</option>
            <option value="intermedio">Intermedio</option>
            <option value="avanzado">Avanzado</option>
          </select>
          <select value={equipmentFilter} onChange={(event) => setEquipmentFilter(event.target.value)} aria-label="Filtrar por equipo">
            <option value="">Cualquier equipo</option>
            {catalogOptions((allCatalog.data ?? []).flatMap(exerciseEquipment)).map((item) => <option key={item}>{item}</option>)}
          </select>
        </div>

        {catalog.loading && <LoadingState />}
        {catalog.error && <ErrorState error={catalog.error} onRetry={() => catalog.reload()} />}
        {filteredLocal.length === 0 && !catalog.loading && (
          <EmptyState
            title="No se encontraron ejercicios"
            description={categoryFilter || levelFilter || equipmentFilter || localSearch ? 'Prueba limpiando los filtros actuales.' : 'Crea un ejercicio o importa uno desde wger.'}
          />
        )}

        <div className="exercise-grid">{filteredLocal.map((exercise) => (
          <article className="exercise-card" key={exercise.id}>
            <div className="exercise-card-top">
              <span className="exercise-icon"><DumbbellIcon size={15} /></span>
              <div className="badge-group">
                {exercise.video_url && <span className="video-tag" title="Incluye video HTTPS"><VideoIcon size={12} /> Video</span>}
                <span className="level-tag">{exercise.nivel}</span>
              </div>
            </div>
            <h3>{exercise.nombre}</h3>
            <p>{exercise.descripcion}</p>
            <small>{exercise.categoria}</small>
            {exercise.fuente && (
              <div className="attribution">
                <span>Fuente: {exercise.fuente} · {exercise.licencia}</span>
              </div>
            )}
            <div className="exercise-card-actions">
              <button type="button" className="text-button" onClick={() => setDetailExercise(exercise)}>Ver guía y detalles →</button>
            </div>
          </article>
        ))}</div>
      </section>

      {detailExercise && (
        <div className="modal-backdrop" role="presentation" onClick={() => setDetailExercise(null)}>
          <div className="modal-card modal-wide" role="dialog" aria-modal="true" aria-labelledby="exercise-detail-title" onClick={(event) => event.stopPropagation()}>
            <div className="modal-head">
              <div>
                <span className="eyebrow">{detailExercise.categoria} · {detailExercise.nivel}</span>
                <h3 id="exercise-detail-title">{detailExercise.nombre}</h3>
              </div>
              <button type="button" className="icon-button" onClick={() => setDetailExercise(null)} aria-label="Cerrar ficha">
                <CloseIcon size={18} />
              </button>
            </div>
            <div className="detail-stack">
              <div>
                <span className="eyebrow">DESCRIPCIÓN</span>
                <p className="detail-copy">{detailExercise.descripcion}</p>
              </div>
              <ExerciseGuide exercise={detailExercise} />
              {detailExercise.fuente && (
                <div className="attribution">
                  <span>Origen: {detailExercise.fuente} · Autor: {detailExercise.autor_fuente || 'No indicado'} · Licencia: {detailExercise.licencia || 'Ver enlace'}</span>
                  <div className="external-links">
                    {detailExercise.url_fuente && <a href={detailExercise.url_fuente} target="_blank" rel="noreferrer">Fuente <ExternalLinkIcon size={11} /></a>}
                    {detailExercise.url_licencia && <a href={detailExercise.url_licencia} target="_blank" rel="noreferrer">Licencia <ExternalLinkIcon size={11} /></a>}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  )
}
