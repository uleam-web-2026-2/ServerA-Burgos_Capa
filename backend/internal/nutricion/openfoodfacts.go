package nutricion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	ErrCodigoProductoInvalido = errors.New("el código del producto no es válido")
	ErrProductoNoEncontrado   = errors.New("no se encontró el producto")
	ErrNutricionNoDisponible  = errors.New("el producto no tiene datos nutricionales suficientes")
)

var codigoProductoValido = regexp.MustCompile(`^[0-9]{8,14}$`)

type Producto struct {
	Codigo            string  `json:"codigo"`
	Nombre            string  `json:"nombre"`
	Marca             string  `json:"marca"`
	Calorias100g      float64 `json:"calorias_100g"`
	Proteina100g      float64 `json:"proteina_100g"`
	Carbohidratos100g float64 `json:"carbohidratos_100g"`
	Grasa100g         float64 `json:"grasa_100g"`
	Fuente            string  `json:"fuente"`
}

type Buscador interface {
	BuscarPorCodigo(context.Context, string) (Producto, error)
}

type OpenFoodFacts struct {
	BaseURL    string
	UserAgent  string
	HTTPClient *http.Client
}

func NuevoOpenFoodFacts() *OpenFoodFacts {
	return &OpenFoodFacts{
		BaseURL:   "https://world.openfoodfacts.org",
		UserAgent: "GymCoach/1.0 (food nutrition lookup)",
		HTTPClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (c *OpenFoodFacts) BuscarPorCodigo(ctx context.Context, codigo string) (Producto, error) {
	codigo = strings.TrimSpace(codigo)
	if !codigoProductoValido.MatchString(codigo) {
		return Producto{}, ErrCodigoProductoInvalido
	}
	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://world.openfoodfacts.org"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		baseURL+"/api/v3/product/"+url.PathEscape(codigo), nil)
	if err != nil {
		return Producto{}, err
	}
	userAgent := c.UserAgent
	if userAgent == "" {
		userAgent = "GymCoach/1.0 (food nutrition lookup)"
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Producto{}, fmt.Errorf("Open Food Facts no está disponible: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Producto{}, ErrProductoNoEncontrado
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Producto{}, fmt.Errorf("Open Food Facts respondió con HTTP %d", resp.StatusCode)
	}

	var data struct {
		Status  int `json:"status"`
		Product struct {
			Code       string `json:"_id"`
			Name       string `json:"product_name"`
			Brand      string `json:"brands"`
			Nutriments struct {
				Calories      *float64 `json:"energy-kcal_100g"`
				Protein       *float64 `json:"proteins_100g"`
				Carbohydrates *float64 `json:"carbohydrates_100g"`
				Fat           *float64 `json:"fat_100g"`
			} `json:"nutriments"`
		} `json:"product"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data); err != nil {
		return Producto{}, fmt.Errorf("respuesta inválida de Open Food Facts: %w", err)
	}
	if data.Status != 1 || strings.TrimSpace(data.Product.Name) == "" {
		return Producto{}, ErrProductoNoEncontrado
	}
	if data.Product.Nutriments.Calories == nil ||
		data.Product.Nutriments.Protein == nil ||
		data.Product.Nutriments.Carbohydrates == nil ||
		data.Product.Nutriments.Fat == nil {
		return Producto{}, ErrNutricionNoDisponible
	}
	productCode := data.Product.Code
	if productCode == "" {
		productCode = codigo
	}
	return Producto{
		Codigo:            productCode,
		Nombre:            strings.TrimSpace(data.Product.Name),
		Marca:             strings.TrimSpace(data.Product.Brand),
		Calorias100g:      *data.Product.Nutriments.Calories,
		Proteina100g:      *data.Product.Nutriments.Protein,
		Carbohidratos100g: *data.Product.Nutriments.Carbohydrates,
		Grasa100g:         *data.Product.Nutriments.Fat,
		Fuente:            "Open Food Facts",
	}, nil
}
