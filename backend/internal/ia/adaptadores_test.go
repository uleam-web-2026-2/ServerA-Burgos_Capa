package ia

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestAdaptadorSolicitaFormatoJSONParaRutinasEstructuradas(t *testing.T) {
	for _, proveedor := range []string{"gemini", "groq"} {
		t.Run(proveedor, func(t *testing.T) {
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var cuerpo map[string]any
				if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
					t.Fatalf("JSON de solicitud inválido: %v", err)
				}
				if proveedor == "gemini" {
					configuracion, ok := cuerpo["generationConfig"].(map[string]any)
					if !ok || configuracion["responseMimeType"] != "application/json" {
						t.Errorf("Gemini no recibió el modo JSON: %+v", cuerpo)
					}
					_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{}"}]}}]}`))
					return
				}
				formato, ok := cuerpo["response_format"].(map[string]any)
				if !ok || formato["type"] != "json_object" {
					t.Errorf("Groq no recibió el modo JSON: %+v", cuerpo)
				}
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{}"}}]}`))
			}))
			defer servidor.Close()

			adaptador := &AdaptadorHTTP{
				URL: servidor.URL, Clave: "clave-prueba", Modelo: "modelo-prueba",
				Proveedor: proveedor, Cliente: servidor.Client(),
			}
			entrada := `{"modo":"rutina_estructurada","objetivo":"Fuerza","dias_semana":2}`
			if _, err := adaptador.Interpretar(context.Background(), entrada); err != nil {
				t.Fatalf("la petición estructurada falló: %v", err)
			}
		})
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

func TestAdaptadorIncluyeSystemPromptGymSegunRol(t *testing.T) {
	t.Run("gemini", func(t *testing.T) {
		servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var cuerpo struct {
				SystemInstruction *struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"system_instruction"`
			}
			if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
				t.Fatalf("JSON inválido: %v", err)
			}
			if cuerpo.SystemInstruction == nil || len(cuerpo.SystemInstruction.Parts) == 0 {
				t.Fatal("se esperaba system_instruction en Gemini")
			}
			sys := cuerpo.SystemInstruction.Parts[0].Text
			if !strings.Contains(sys, "GymCoach AI") || !strings.Contains(sys, "ENTRENADOR") {
				t.Fatalf("system_instruction inesperado: %q", sys)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Plan OK"}]}}]}`))
		}))
		defer servidor.Close()

		modelo, err := NuevoAdaptador("gemini", "clave-test", "gemini-test", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		adaptador := modelo.(*AdaptadorHTTP)
		adaptador.URL = servidor.URL
		adaptador.Cliente = servidor.Client()

		resp, err := adaptador.Interpretar(ConRol(context.Background(), "entrenador"), "rutina torso pierna")
		if err != nil || resp != "Plan OK" {
			t.Fatalf("respuesta=%q err=%v", resp, err)
		}
	})

	t.Run("groq", func(t *testing.T) {
		servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var cuerpo struct {
				Messages []struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"messages"`
			}
			if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
				t.Fatalf("JSON inválido: %v", err)
			}
			if len(cuerpo.Messages) != 2 || cuerpo.Messages[0].Role != "system" || cuerpo.Messages[1].Role != "user" {
				t.Fatalf("mensajes inesperados: %+v", cuerpo.Messages)
			}
			if !strings.Contains(cuerpo.Messages[0].Content, "CLIENTE") {
				t.Fatalf("faltó contexto de rol cliente en system: %q", cuerpo.Messages[0].Content)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Alternativa OK"}}]}`))
		}))
		defer servidor.Close()

		modelo, err := NuevoAdaptador("groq", "clave-test", "llama-test", time.Second)
		if err != nil {
			t.Fatal(err)
		}
		adaptador := modelo.(*AdaptadorHTTP)
		adaptador.URL = servidor.URL
		adaptador.Cliente = servidor.Client()

		resp, err := adaptador.Interpretar(ConRol(context.Background(), "cliente"), "alternativa a sentadilla")
		if err != nil || resp != "Alternativa OK" {
			t.Fatalf("respuesta=%q err=%v", resp, err)
		}
	})
}
