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
