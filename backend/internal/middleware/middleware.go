// Paquete middleware: registro JSON estructurado y recuperación ante pánicos.
//
// El orden importa: Registro va AFUERA y Recuperacion ADENTRO, para que
// el 500 que produce un pánico quede escrito en el log. Con el orden
// invertido, ese 500 no aparece registrado.
package middleware

import (
	"log/slog"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
)

// CabecerasSeguridad aplica controles que no dependen de TLS ni del dominio.
func CabecerasSeguridad(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		siguiente.ServeHTTP(w, r)
	})
}

// LimitesHTTP aplica tiempos máximos por petición sin cortar WebSockets largos.
func LimitesHTTP(limite time.Duration) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/ws" {
				siguiente.ServeHTTP(w, r)
				return
			}
			control := http.NewResponseController(w)
			deadline := time.Now().Add(limite)
			if err := control.SetReadDeadline(deadline); err != nil {
				slog.Warn("limite_http_error", "tipo", "lectura", "detalle", err.Error())
			}
			if err := control.SetWriteDeadline(deadline); err != nil {
				slog.Warn("limite_http_error", "tipo", "escritura", "detalle", err.Error())
			}
			defer func() {
				if err := control.SetReadDeadline(time.Time{}); err != nil {
					slog.Warn("limite_http_error", "tipo", "reinicio_lectura", "detalle", err.Error())
				}
				if err := control.SetWriteDeadline(time.Time{}); err != nil {
					slog.Warn("limite_http_error", "tipo", "reinicio_escritura", "detalle", err.Error())
				}
			}()
			siguiente.ServeHTTP(w, r)
		})
	}
}

// grabador envuelve al ResponseWriter para quedarse con el código de
// estado real que escribió el manejador y mantener compatibilidad con Hijacker.
type grabador struct {
	http.ResponseWriter
	codigo int
}

func (g *grabador) WriteHeader(codigo int) {
	g.codigo = codigo
	g.ResponseWriter.WriteHeader(codigo)
}

func (g *grabador) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

// Registro escribe una línea JSON por petición con método, ruta (sin query),
// estado, duración e IP del cliente.
func Registro(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &grabador{ResponseWriter: w, codigo: http.StatusOK}
		siguiente.ServeHTTP(g, r)

		ip := chimiddleware.GetClientIP(r.Context())
		if ip == "" {
			ip = r.RemoteAddr
		}
		slog.Info("peticion_http",
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"estado", g.codigo,
			"duracion_ms", time.Since(inicio).Milliseconds(),
			"ip", ip,
		)
	})
}

// Recuperacion atrapa un pánico del manejador y responde 500 con la
// envoltura del curso, en vez de dejar caer la conexión.
func Recuperacion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panico_atrapado",
					"metodo", r.Method,
					"ruta", r.URL.Path,
					"resultado", http.StatusInternalServerError,
				)
				respuesta.Error(w, http.StatusInternalServerError,
					"error_interno", "Ocurrió un error inesperado")
			}
		}()
		siguiente.ServeHTTP(w, r)
	})
}
