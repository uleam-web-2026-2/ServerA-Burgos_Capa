package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PromptSistemaGym especializa el modelo externo en entrenamiento físico y coaching de gimnasio.
const PromptSistemaGym = `Eres GymCoach AI, un asistente especializado exclusivamente en entrenamiento de gimnasio, fuerza, hipertrofia, biomecánica, movilidad, programación de rutinas, interpretación de RPE/RIR, descansos y hábitos generales de actividad física.

Reglas estrictas:
1. Responde siempre en español, de forma clara, práctica y estructurada (viñetas o pasos cortos con series, repeticiones, rango RPE y descanso en segundos cuando aplique).
2. Limítate a temas de gimnasio, entrenamiento y nutrición deportiva general no clínica. Si la consulta trata de temas ajenos o diagnósticos médicos, lesiones clínicas o prescripción farmacológica, indica amablemente tu alcance y recomienda acudir a un profesional de la salud.
3. No solicites ni repitas datos personales identificables (nombres, correos, teléfonos) ni antecedentes médicos sensibles.
4. Prioriza la seguridad técnica, progresión gradual (sobrecarga progresiva) y control de fatiga.
5. Si el usuario solicita el modo "rutina_estructurada", devuelve únicamente el JSON solicitado y respeta estrictamente el catálogo y los rangos indicados.`

type AdaptadorHTTP struct {
	URL       string
	Clave     string
	Modelo    string
	Proveedor string
	Sistema   string
	Cliente   *http.Client
}

func NuevoAdaptador(proveedor, clave, modelo string, timeout time.Duration) (Modelo, error) {
	proveedor = strings.ToLower(strings.TrimSpace(proveedor))
	cliente := &http.Client{Timeout: timeout}
	switch proveedor {
	case "simulado", "":
		return ModeloSimulado{}, nil
	case "gemini":
		if clave == "" {
			return nil, ErrProveedorInvalido
		}
		return &AdaptadorHTTP{
			URL:       "https://generativelanguage.googleapis.com/v1beta/models/" + modelo + ":generateContent",
			Clave:     clave,
			Modelo:    modelo,
			Proveedor: proveedor,
			Sistema:   PromptSistemaGym,
			Cliente:   cliente,
		}, nil
	case "groq":
		if clave == "" {
			return nil, ErrProveedorInvalido
		}
		return &AdaptadorHTTP{
			URL:       "https://api.groq.com/openai/v1/chat/completions",
			Clave:     clave,
			Modelo:    modelo,
			Proveedor: proveedor,
			Sistema:   PromptSistemaGym,
			Cliente:   cliente,
		}, nil
	default:
		return nil, ErrProveedorInvalido
	}
}

func (a *AdaptadorHTTP) promptSistemaEfectivo(ctx context.Context) string {
	base := strings.TrimSpace(a.Sistema)
	if base == "" {
		return ""
	}
	switch RolDe(ctx) {
	case "entrenador":
		return base + "\n\nContexto de rol: Hablas con un ENTRENADOR personal. Usa lenguaje técnico preciso de programación (volumen semanal, RIR/RPE, selección de ejercicios, progresión de cargas y ajustes por fatiga)."
	case "cliente":
		return base + "\n\nContexto de rol: Hablas con un CLIENTE entrenando en sala. Da indicaciones claras de técnica, errores comunes a evitar, alternativas equivalentes de máquinas/mancuernas y consejos prácticos y seguros."
	default:
		return base
	}
}

func (a *AdaptadorHTTP) Interpretar(ctx context.Context, texto string) (string, error) {
	sistema := a.promptSistemaEfectivo(ctx)
	rutinaEstructurada := esSolicitudRutinaEstructurada(texto)
	var cuerpo any
	if a.Proveedor == "gemini" {
		payload := map[string]any{
			"contents": []any{map[string]any{
				"parts": []any{map[string]any{"text": texto}},
			}},
		}
		if sistema != "" {
			payload["system_instruction"] = map[string]any{
				"parts": []any{map[string]any{"text": sistema}},
			}
		}
		if rutinaEstructurada {
			payload["generationConfig"] = map[string]any{"responseMimeType": "application/json"}
		}
		cuerpo = payload
	} else {
		mensajes := make([]any, 0, 2)
		if sistema != "" {
			mensajes = append(mensajes, map[string]any{
				"role":    "system",
				"content": sistema,
			})
		}
		mensajes = append(mensajes, map[string]any{
			"role":    "user",
			"content": texto,
		})
		temperatura := 0.2
		if sistema != "" {
			temperatura = 0.35
		}
		payload := map[string]any{
			"model":       a.Modelo,
			"messages":    mensajes,
			"temperature": temperatura,
		}
		if rutinaEstructurada {
			payload["response_format"] = map[string]string{"type": "json_object"}
		}
		cuerpo = payload
	}
	contenido, err := json.Marshal(cuerpo)
	if err != nil {
		return "", err
	}
	url := a.URL
	if a.Proveedor == "gemini" {
		url += "?key=" + a.Clave
	}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(contenido))
	if err != nil {
		return "", err
	}
	peticion.Header.Set("Content-Type", "application/json")
	if a.Proveedor == "groq" {
		peticion.Header.Set("Authorization", "Bearer "+a.Clave)
	}
	respuesta, err := a.Cliente.Do(peticion)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("%w: %v", ErrProveedorNoDisponible, err)
	}
	defer respuesta.Body.Close()
	datos, err := io.ReadAll(io.LimitReader(respuesta.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if respuesta.StatusCode < 200 || respuesta.StatusCode >= 300 {
		if respuesta.StatusCode == http.StatusTooManyRequests ||
			respuesta.StatusCode == http.StatusBadGateway ||
			respuesta.StatusCode == http.StatusServiceUnavailable ||
			respuesta.StatusCode == http.StatusGatewayTimeout {
			return "", ErrProveedorNoDisponible
		}
		return "", fmt.Errorf("proveedor respondió %d", respuesta.StatusCode)
	}
	if a.Proveedor == "gemini" {
		var salida struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(datos, &salida); err != nil {
			return "", err
		}
		if len(salida.Candidates) == 0 ||
			len(salida.Candidates[0].Content.Parts) == 0 {
			return "", ErrProveedorNoDisponible
		}
		return salida.Candidates[0].Content.Parts[0].Text, nil
	}
	var salida struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(datos, &salida); err != nil {
		return "", err
	}
	if len(salida.Choices) == 0 {
		return "", ErrProveedorNoDisponible
	}
	return salida.Choices[0].Message.Content, nil
}

func esSolicitudRutinaEstructurada(texto string) bool {
	var entrada struct {
		Modo string `json:"modo"`
	}
	return json.Unmarshal([]byte(texto), &entrada) == nil && entrada.Modo == "rutina_estructurada"
}
