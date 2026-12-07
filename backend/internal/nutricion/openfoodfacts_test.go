package nutricion

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuscarPorCodigoDevuelveDatosNutricionales(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/product/3017620422003" {
			t.Fatalf("ruta inesperada: %s", r.URL.Path)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Fatal("la solicitud debe identificar GymCoach")
		}
		_, _ = w.Write([]byte(`{
			"status":1,
			"product":{
				"_id":"3017620422003",
				"product_name":"Crema de cacao",
				"brands":"Marca de prueba",
				"nutriments":{
					"energy-kcal_100g":539,
					"proteins_100g":6.3,
					"carbohydrates_100g":57.5,
					"fat_100g":30.9
				}
			}
		}`))
	}))
	defer server.Close()

	client := &OpenFoodFacts{BaseURL: server.URL, HTTPClient: server.Client()}
	product, err := client.BuscarPorCodigo(context.Background(), "3017620422003")
	if err != nil {
		t.Fatalf("búsqueda inesperada: %v", err)
	}
	if product.Nombre != "Crema de cacao" || product.Calorias100g != 539 ||
		product.Proteina100g != 6.3 || product.Fuente != "Open Food Facts" {
		t.Fatalf("datos del producto inesperados: %+v", product)
	}
}

func TestBuscarPorCodigoRechazaCodigoInvalidoSinConsultar(t *testing.T) {
	client := NuevoOpenFoodFacts()
	_, err := client.BuscarPorCodigo(context.Background(), "abc")
	if !errors.Is(err, ErrCodigoProductoInvalido) {
		t.Fatalf("se esperaba ErrCodigoProductoInvalido, se obtuvo %v", err)
	}
}

func TestBuscarPorCodigoRechazaProductoSinNutrientes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":1,"product":{"_id":"3017620422003","product_name":"Producto"}}`))
	}))
	defer server.Close()

	client := &OpenFoodFacts{BaseURL: server.URL, HTTPClient: server.Client()}
	_, err := client.BuscarPorCodigo(context.Background(), "3017620422003")
	if !errors.Is(err, ErrNutricionNoDisponible) {
		t.Fatalf("se esperaba ErrNutricionNoDisponible, se obtuvo %v", err)
	}
}
