package ia

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdaptadorGeminiEnvíaTextoYLeeRespuesta(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Query().Get("key") != "clave-prueba" {
			t.Errorf("petición Gemini inesperada: %s %s", r.Method, r.URL.String())
		}
		var cuerpo struct {
			Contents []struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"contents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("JSON de Gemini inválido: %v", err)
		}
		if len(cuerpo.Contents) != 1 || cuerpo.Contents[0].Parts[0].Text != "rutina de fuerza" {
			t.Errorf("Gemini recibió un texto inesperado: %+v", cuerpo)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Respuesta de prueba"}]}}]}`))
	}))
	defer servidor.Close()

	adaptador := &AdaptadorHTTP{
		URL:       servidor.URL,
		Clave:     "clave-prueba",
		Modelo:    "modelo-prueba",
		Proveedor: "gemini",
		Cliente:   servidor.Client(),
	}
	respuesta, err := adaptador.Interpretar(context.Background(), "rutina de fuerza")
	if err != nil || respuesta != "Respuesta de prueba" {
		t.Fatalf("respuesta=%q err=%v", respuesta, err)
	}
}

func TestAdaptadorGroqUsaBearerYParseaRespuesta(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer clave-prueba" {
			t.Errorf("faltó la autorización esperada")
		}
		var cuerpo struct {
			Model    string `json:"model"`
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
			t.Errorf("JSON de Groq inválido: %v", err)
		}
		if cuerpo.Model != "modelo-prueba" || len(cuerpo.Messages) != 1 ||
			cuerpo.Messages[0].Content != "objetivo" {
			t.Errorf("Groq recibió un cuerpo inesperado: %+v", cuerpo)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Respuesta de Groq"}}]}`))
	}))
	defer servidor.Close()

	adaptador := &AdaptadorHTTP{
		URL:       servidor.URL,
		Clave:     "clave-prueba",
		Modelo:    "modelo-prueba",
		Proveedor: "groq",
		Cliente:   servidor.Client(),
	}
	respuesta, err := adaptador.Interpretar(context.Background(), "objetivo")
	if err != nil || respuesta != "Respuesta de Groq" {
		t.Fatalf("respuesta=%q err=%v", respuesta, err)
	}
}

func TestAdaptadorHTTPIndisponibleDevuelveErrorControlado(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer servidor.Close()

	adaptador := &AdaptadorHTTP{
		URL:       servidor.URL,
		Clave:     "clave-prueba",
		Modelo:    "modelo-prueba",
		Proveedor: "groq",
		Cliente:   servidor.Client(),
	}
	_, err := adaptador.Interpretar(context.Background(), "objetivo")
	if !errors.Is(err, ErrProveedorNoDisponible) {
		t.Fatalf("se esperaba ErrProveedorNoDisponible, llegó %v", err)
	}
}

func TestServicioIARespetaCancelacionPorTimeout(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
	}))
	defer servidor.Close()

	adaptador := &AdaptadorHTTP{
		URL:       servidor.URL,
		Clave:     "clave-prueba",
		Modelo:    "modelo-prueba",
		Proveedor: "groq",
		Cliente:   &http.Client{Timeout: 20 * time.Millisecond},
	}
	_, err := adaptador.Interpretar(context.Background(), "objetivo")
	if !errors.Is(err, ErrProveedorNoDisponible) {
		t.Fatalf("se esperaba timeout seguro del proveedor, llegó %v", err)
	}
}
