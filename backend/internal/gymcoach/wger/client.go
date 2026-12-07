package wger

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
)

const (
	apiBaseURL       = "https://wger.de/api/v2"
	idiomaEspanol    = 4
	idiomaIngles     = 2
	maximoPaginas    = 10
	maximoRespuesta  = 16 << 20
	duracionCache    = 6 * time.Hour
	maximoResultados = 50
)

var (
	brTags    = regexp.MustCompile(`(?i)<br\s*/?>`)
	blockTags = regexp.MustCompile(`(?i)</(li|p|div|h[1-6]|ol|ul)\s*>`)
	htmlTags  = regexp.MustCompile(`(?s)<[^>]*>`)
	espacios  = regexp.MustCompile(`[ \t\r\f\v]+`)
)

type Client struct {
	httpClient  *http.Client
	baseURL     string
	mu          sync.Mutex
	cache       []aplicacion.EjercicioExterno
	cacheAt     time.Time
	cacheLoaded bool
}

func NewClient() *Client {
	return newClient(apiBaseURL, &http.Client{Timeout: 20 * time.Second})
}

func newClient(baseURL string, httpClient *http.Client) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
	}
}

func (c *Client) Buscar(ctx context.Context, consulta string) ([]aplicacion.EjercicioExterno, error) {
	catalogo, err := c.cargarCatalogo(ctx)
	if err != nil {
		return nil, err
	}
	consulta = strings.ToLower(strings.TrimSpace(consulta))
	resultados := make([]aplicacion.EjercicioExterno, 0, maximoResultados)
	for _, ejercicio := range catalogo {
		if consulta == "" || contieneConsulta(ejercicio, consulta) {
			resultados = append(resultados, ejercicio)
			if len(resultados) == maximoResultados {
				break
			}
		}
	}
	return resultados, nil
}

func (c *Client) Obtener(ctx context.Context, id string) (aplicacion.EjercicioExterno, error) {
	catalogo, err := c.cargarCatalogo(ctx)
	if err != nil {
		return aplicacion.EjercicioExterno{}, err
	}
	for _, ejercicio := range catalogo {
		if ejercicio.ID == id {
			return ejercicio, nil
		}
	}
	return aplicacion.EjercicioExterno{}, aplicacion.ErrEjercicioExternoNoEncontrado
}

func (c *Client) cargarCatalogo(ctx context.Context) ([]aplicacion.EjercicioExterno, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cacheLoaded && time.Since(c.cacheAt) < duracionCache {
		return c.cache, nil
	}

	next := c.baseURL + "/exerciseinfo/?limit=1000&language=" + strconv.Itoa(idiomaEspanol)
	catalogo := make([]aplicacion.EjercicioExterno, 0)
	for pagina := 0; next != ""; pagina++ {
		if pagina >= maximoPaginas {
			return nil, fmt.Errorf("wger excedió el máximo de páginas consultables")
		}
		respuesta, siguiente, err := c.obtenerPagina(ctx, next)
		if err != nil {
			return nil, err
		}
		for _, ejercicio := range respuesta {
			if mapeado, ok := mapearEjercicio(ejercicio); ok {
				catalogo = append(catalogo, mapeado)
			}
		}
		next = siguiente
	}
	c.cache = catalogo
	c.cacheAt = time.Now()
	c.cacheLoaded = true
	return c.cache, nil
}

func (c *Client) obtenerPagina(ctx context.Context, direccion string) ([]ejercicioInfo, string, error) {
	parsed, err := url.Parse(direccion)
	if err != nil {
		return nil, "", fmt.Errorf("URL de wger inválida: %w", err)
	}
	base, err := url.Parse(c.baseURL)
	if err != nil || parsed.Scheme != base.Scheme || parsed.Host != base.Host || parsed.Path != base.Path+"/exerciseinfo/" {
		return nil, "", fmt.Errorf("wger devolvió una URL de paginación no confiable")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo construir la solicitud a wger: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo consultar wger: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("wger respondió con HTTP %d", resp.StatusCode)
	}
	var body listadoEjercicios
	if err := json.NewDecoder(io.LimitReader(resp.Body, maximoRespuesta)).Decode(&body); err != nil {
		return nil, "", fmt.Errorf("respuesta JSON inválida de wger: %w", err)
	}
	return body.Results, body.Next, nil
}

func mapearEjercicio(origen ejercicioInfo) (aplicacion.EjercicioExterno, bool) {
	traduccion := seleccionarTraduccion(origen.Translations)
	nombre := strings.TrimSpace(traduccion.Name)
	guia := limpiarHTML(traduccion.Description)
	licenciaURL, err := url.Parse(origen.License.URL)
	if nombre == "" || guia == "" || origen.License.ShortName == "" || err != nil || licenciaURL.Scheme != "https" || licenciaURL.Host == "" {
		return aplicacion.EjercicioExterno{}, false
	}
	id := strconv.Itoa(origen.ID)
	musculos := nombresMusculos(origen.Muscles)
	equipo := nombresEquipo(origen.Equipment)
	return aplicacion.EjercicioExterno{
		ID:          id,
		Nombre:      nombre,
		Descripcion: origen.Category.Name,
		Categoria:   origen.Category.Name,
		Guia:        guia,
		Musculos:    musculos,
		Equipo:      equipo,
		Fuente:      "wger",
		Licencia:    origen.License.ShortName,
		Autor:       origen.LicenseAuthor,
		URLLicencia: origen.License.URL,
		URLFuente:   apiBaseURL + "/exerciseinfo/" + id + "/",
	}, true
}

func seleccionarTraduccion(traducciones []traduccion) traduccion {
	var primera traduccion
	for _, actual := range traducciones {
		if strings.TrimSpace(actual.Name) == "" || limpiarHTML(actual.Description) == "" {
			continue
		}
		if actual.Language == idiomaEspanol {
			return actual
		}
		if actual.Language == idiomaIngles {
			primera = actual
		} else if primera.Name == "" {
			primera = actual
		}
	}
	return primera
}

func limpiarHTML(valor string) string {
	valor = brTags.ReplaceAllString(valor, "\n")
	valor = blockTags.ReplaceAllString(valor, "\n")
	valor = htmlTags.ReplaceAllString(valor, " ")
	valor = html.UnescapeString(valor)
	lineas := strings.Split(valor, "\n")
	limpias := make([]string, 0, len(lineas))
	for _, linea := range lineas {
		linea = espacios.ReplaceAllString(strings.TrimSpace(linea), " ")
		if linea != "" {
			limpias = append(limpias, linea)
		}
	}
	return strings.Join(limpias, "\n")
}

func nombresMusculos(items []musculo) string {
	nombres := make([]string, 0, len(items))
	for _, item := range items {
		if item.NameEn != "" {
			nombres = append(nombres, item.NameEn)
		} else if item.Name != "" {
			nombres = append(nombres, item.Name)
		}
	}
	return strings.Join(nombresUnicos(nombres), ", ")
}

func nombresEquipo(items []equipo) string {
	nombres := make([]string, 0, len(items))
	for _, item := range items {
		if item.Name != "" {
			nombres = append(nombres, item.Name)
		}
	}
	return strings.Join(nombresUnicos(nombres), ", ")
}

func nombresUnicos(nombres []string) []string {
	vistos := make(map[string]struct{}, len(nombres))
	unicos := make([]string, 0, len(nombres))
	for _, nombre := range nombres {
		if _, existe := vistos[nombre]; !existe {
			vistos[nombre] = struct{}{}
			unicos = append(unicos, nombre)
		}
	}
	sort.Strings(unicos)
	return unicos
}

func contieneConsulta(ejercicio aplicacion.EjercicioExterno, consulta string) bool {
	texto := strings.ToLower(strings.Join([]string{
		ejercicio.Nombre, ejercicio.Descripcion, ejercicio.Categoria,
		ejercicio.Guia, ejercicio.Musculos, ejercicio.Equipo,
	}, " "))
	return strings.Contains(texto, consulta)
}

type listadoEjercicios struct {
	Next    string          `json:"next"`
	Results []ejercicioInfo `json:"results"`
}

type ejercicioInfo struct {
	ID       int `json:"id"`
	Category struct {
		Name string `json:"name"`
	} `json:"category"`
	Muscles       []musculo    `json:"muscles"`
	Equipment     []equipo     `json:"equipment"`
	Translations  []traduccion `json:"translations"`
	License       licencia     `json:"license"`
	LicenseAuthor string       `json:"license_author"`
}

type musculo struct {
	Name   string `json:"name"`
	NameEn string `json:"name_en"`
}

type equipo struct {
	Name string `json:"name"`
}

type traduccion struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    int    `json:"language"`
}

type licencia struct {
	ShortName string `json:"short_name"`
	URL       string `json:"url"`
}
