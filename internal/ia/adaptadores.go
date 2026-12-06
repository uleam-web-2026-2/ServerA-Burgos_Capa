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

type AdaptadorHTTP struct {
	URL       string
	Clave     string
	Modelo    string
	Proveedor string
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
			Cliente:   cliente,
		}, nil
	default:
		return nil, ErrProveedorInvalido
	}
}

func (a *AdaptadorHTTP) Interpretar(ctx context.Context, texto string) (string, error) {
	var cuerpo any
	if a.Proveedor == "gemini" {
		cuerpo = map[string]any{
			"contents": []any{map[string]any{
				"parts": []any{map[string]any{"text": texto}},
			}},
		}
	} else {
		cuerpo = map[string]any{
			"model": a.Modelo,
			"messages": []any{map[string]any{
				"role":    "user",
				"content": texto,
			}},
			"temperature": 0.2,
		}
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
