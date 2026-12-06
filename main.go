package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/config"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio"
	consultassqlc "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio/sqlc"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/ia"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/mcp"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/notificaciones"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/pagos"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

const origenFrontend = "http://localhost:5173"

func main() {
	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar: ", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo acceder a la conexión SQL: ", err)
	}

	if cfg.EjecutarMigraciones {
		if err := ejecutarMigraciones(db); err != nil {
			log.Fatal(err)
		}
	}
	if cfg.MigracionSolo {
		if err := sqlDB.Close(); err != nil {
			log.Fatal("no se pudo cerrar la conexión de migración: ", err)
		}
		log.Println("migración y siembra completadas")
		return
	}

	r := chi.NewRouter()
	r.Use(configurarCORS())
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.RequestLogger(formateadorSeguro{}))
	r.Use(middleware.Recoverer)
	r.Use(timeoutExceptoWebSocket(cfg.TiempoEspera))

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}
	r.With(limitadorLogin()).Post("/login", login.Login) // pública: limitada a 5 intentos por IP y minuto
	repositorioRutinas := repositorio.NuevoRutinasSqlc(
		&repositorio.Rutinas{DB: db},
		consultassqlc.New(sqlDB),
	)
	servicioRutinas := aplicacion.NuevoServicioRutinas(repositorioRutinas)
	hubAvisos := notificaciones.NuevoHub(origenFrontend)
	servicioRutinas.AvisarCon(hubAvisos)
	servicioClientes := aplicacion.NuevoServicioClientes(&repositorio.Clientes{DB: db})
	(&gymcoach.Manejador{
		ServicioClientes: servicioClientes,
		ServicioRutinas:  servicioRutinas,
	}).Rutas(r, tokens)
	repositorioPagos := pagos.NuevoRepositorio(db)
	(&pagos.Manejador{
		Servicio: pagos.NuevoServicio(repositorioPagos),
	}).Rutas(r, tokens)
	modeloIA, err := ia.NuevoAdaptador(
		cfg.ProveedorIA,
		map[string]string{
			"gemini": cfg.GeminiClave,
			"groq":   cfg.GroqClave,
		}[cfg.ProveedorIA],
		map[string]string{
			"gemini": cfg.GeminiModelo,
			"groq":   cfg.GroqModelo,
		}[cfg.ProveedorIA],
		cfg.IATiempoEspera,
	)
	if err != nil {
		log.Fatal("configuración de IA: ", err)
	}
	(&ia.Manejador{
		Servicio:  ia.NuevoServicio(modeloIA),
		Proveedor: cfg.ProveedorIA,
	}).Rutas(r, tokens, cfg.IAIntentosUsuario)
	(&mcp.Servidor{
		Tokens:   tokens,
		Rutinas:  servicioRutinas,
		Clientes: servicioClientes,
		Origen:   origenFrontend,
	}).Rutas(r)
	r.Get("/ws", hubAvisos.Handler(tokens).ServeHTTP)

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}
	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(servidor.ListenAndServe())
}

func configurarCORS() func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{origenFrontend},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "Idempotency-Key", "X-Idempotency-Key"},
		AllowCredentials: false,
		MaxAge:           300,
	})
}

func limitadorLogin() func(http.Handler) http.Handler {
	return httprate.LimitBy(5, time.Minute, porIP)
}

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

func timeoutExceptoWebSocket(timeout time.Duration) func(http.Handler) http.Handler {
	aplicarTimeout := middleware.Timeout(timeout)
	return func(siguiente http.Handler) http.Handler {
		conTimeout := aplicarTimeout(siguiente)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/ws" {
				siguiente.ServeHTTP(w, r)
				return
			}
			conTimeout.ServeHTTP(w, r)
		})
	}
}

type formateadorSeguro struct{}

func (formateadorSeguro) NewLogEntry(r *http.Request) middleware.LogEntry {
	solicitud := r.Clone(r.Context())
	solicitud.RequestURI = uriParaRegistro(r)
	return (&middleware.DefaultLogFormatter{
		Logger:  log.Default(),
		NoColor: true,
	}).NewLogEntry(solicitud)
}

func uriParaRegistro(r *http.Request) string {
	ruta := r.URL.EscapedPath()
	if ruta == "" {
		ruta = "/"
	}
	if r.URL.RawQuery == "" {
		return ruta
	}

	parametros, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return ruta
	}
	encontroToken := false
	for clave := range parametros {
		if strings.EqualFold(clave, "token") {
			parametros[clave] = []string{"[redacted]"}
			encontroToken = true
		}
	}
	if !encontroToken {
		return r.RequestURI
	}
	return ruta + "?" + parametros.Encode()
}

func ejecutarMigraciones(db *gorm.DB) error {
	if err := db.AutoMigrate(&gymcoach.Entrenador{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de entrenadores: %w", err)
	}
	registrosActualizados, err := gymcoach.MigrarDatosAntiguos(db)
	if err != nil {
		return fmt.Errorf("no se pudieron adaptar los datos existentes: %w", err)
	}
	if registrosActualizados > 0 {
		log.Printf("se adaptaron %d valores de clientes y rutinas existentes; revise los datos temporales .invalid", registrosActualizados)
	}
	if err := db.AutoMigrate(&gymcoach.Cliente{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de clientes: %w", err)
	}
	if err := db.AutoMigrate(&gymcoach.Rutina{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de rutinas: %w", err)
	}
	if err := db.AutoMigrate(&pagos.Pago{}, &pagos.MensajeCola{}); err != nil {
		return fmt.Errorf("no se pudieron migrar las tablas de pagos: %w", err)
	}
	if err := gymcoach.Sembrar(db); err != nil {
		return fmt.Errorf("no se pudieron cargar los datos de ejemplo: %w", err)
	}
	if err := db.AutoMigrate(&sesion.Usuario{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de usuarios: %w", err)
	}
	if err := sesion.Sembrar(db); err != nil {
		return fmt.Errorf("no se pudieron sembrar los usuarios: %w", err)
	}
	if err := gymcoach.VincularCuentasDemo(db); err != nil {
		return fmt.Errorf("no se pudieron asociar las cuentas demo a sus perfiles: %w", err)
	}
	return nil
}
