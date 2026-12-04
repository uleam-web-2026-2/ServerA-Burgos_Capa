package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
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
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio"
	consultassqlc "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio/sqlc"
	appmiddleware "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/middleware"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
	sesionrepo "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion/repositorio"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Cargar()
	if err != nil {
		slog.Error("error_configuracion", "detalle", err.Error())
		os.Exit(1)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		slog.Error("error_conexion_base", "detalle", err.Error())
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("error_conexion_sql", "detalle", err.Error())
		os.Exit(1)
	}

	if cfg.EjecutarMigraciones {
		if err := ejecutarMigraciones(db, cfg.CargarDatosDemo); err != nil {
			slog.Error("error_migraciones", "detalle", err.Error())
			os.Exit(1)
		}
	}
	if cfg.MigracionSolo {
		if err := sqlDB.Close(); err != nil {
			slog.Error("error_cierre_base", "detalle", err.Error())
			os.Exit(1)
		}
		slog.Info("migracion_completada", "resultado", "ok")
		return
	}

	r := chi.NewRouter()
	r.Use(configurarCORS(cfg.OrigenFront))
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(appmiddleware.Registro)
	r.Use(appmiddleware.Recuperacion)
	r.Get("/salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"datos":{"estado":"vivo"}}`))
	})

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{
		Repositorio: &sesionrepo.Usuarios{DB: db},
		Tokens:      tokens,
	}
	servicioClientes := aplicacion.NuevoServicioClientes(&repositorio.Clientes{DB: db})
	repositorioRutinas := repositorio.NuevoRutinasSqlc(
		&repositorio.Rutinas{DB: db},
		consultassqlc.New(sqlDB),
	)
	servicioRutinas := aplicacion.NuevoServicioRutinas(repositorioRutinas)
	servicioEntrenamiento := aplicacion.NuevoServicioEntrenamiento(&repositorio.Entrenamiento{DB: db})

	avisos := gymcoach.NuevosAvisos(tokens, cfg.OrigenFront)
	servicioRutinas.AvisarCon(avisos)
	servicioRutinas.AvisarCreacionCon(avisos)

	r.Group(func(httpRutas chi.Router) {
		httpRutas.Use(middleware.Timeout(cfg.TiempoEspera))
		httpRutas.With(limitadorLogin()).Post("/login", login.Login) // pública: limitada a 5 intentos por IP y minuto
		(&gymcoach.Manejador{
			ServicioClientes:      servicioClientes,
			ServicioRutinas:       servicioRutinas,
			ServicioEntrenamiento: servicioEntrenamiento,
		}).Rutas(httpRutas, tokens)
	})
	r.Get("/ws", avisos.Conectar) // fuera del guardia y del timeout HTTP: el token viaja en la query

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}
	slog.Info("servidor_iniciado", "puerto", cfg.Puerto, "resultado", "escuchando")
	if err := servidor.ListenAndServe(); err != nil {
		slog.Error("servidor_detenido", "detalle", err.Error())
		os.Exit(1)
	}
}

func configurarCORS(origen string) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   []string{origen},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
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

func ejecutarMigraciones(db *gorm.DB, cargarDatosDemo bool) error {
	if err := db.AutoMigrate(&dominio.Entrenador{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de entrenadores: %w", err)
	}
	registrosActualizados, err := repositorio.MigrarDatosAntiguos(db)
	if err != nil {
		return fmt.Errorf("no se pudieron adaptar los datos existentes: %w", err)
	}
	if registrosActualizados > 0 {
		slog.Info("datos_antiguos_adaptados", "registros", registrosActualizados)
	}
	if err := db.AutoMigrate(&dominio.Cliente{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de clientes: %w", err)
	}
	if err := db.AutoMigrate(&dominio.Rutina{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de rutinas: %w", err)
	}
	if err := db.AutoMigrate(
		&dominio.Ejercicio{},
		&dominio.RutinaEjercicio{},
		&dominio.ResultadoEntrenamiento{},
	); err != nil {
		return fmt.Errorf("no se pudieron migrar ejercicios, asignaciones y resultados: %w", err)
	}
	if err := db.AutoMigrate(&sesion.Usuario{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de usuarios: %w", err)
	}
	if err := agregarRestriccionesUsuarios(db); err != nil {
		return fmt.Errorf("no se pudieron crear las relaciones de usuarios: %w", err)
	}
	if cargarDatosDemo {
		if err := repositorio.Sembrar(db); err != nil {
			return fmt.Errorf("no se pudieron cargar los datos de ejemplo: %w", err)
		}
		if err := sesionrepo.Sembrar(db); err != nil {
			return fmt.Errorf("no se pudieron sembrar los usuarios: %w", err)
		}
	}
	return nil
}

func agregarRestriccionesUsuarios(db *gorm.DB) error {
	constraints := []string{
		`DO $$ BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_usuarios_cliente' AND conrelid = 'usuarios'::regclass) THEN
				ALTER TABLE usuarios ADD CONSTRAINT fk_usuarios_cliente FOREIGN KEY (cliente_id) REFERENCES clientes(id);
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_usuarios_entrenador' AND conrelid = 'usuarios'::regclass) THEN
				ALTER TABLE usuarios ADD CONSTRAINT fk_usuarios_entrenador FOREIGN KEY (entrenador_id) REFERENCES entrenadores(id);
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_usuarios_perfil_rol' AND conrelid = 'usuarios'::regclass) THEN
				ALTER TABLE usuarios ADD CONSTRAINT ck_usuarios_perfil_rol CHECK (
					(cliente_id IS NULL OR rol = 'cliente')
					AND (entrenador_id IS NULL OR rol = 'entrenador')
				);
			END IF;
		END $$`,
	}
	for _, query := range constraints {
		if err := db.Exec(query).Error; err != nil {
			return err
		}
	}
	return nil
}
