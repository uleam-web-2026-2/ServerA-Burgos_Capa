package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/config"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio"
	consultassqlc "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/repositorio/sqlc"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/wger"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/ia"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/mcp"
	appmiddleware "github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/middleware"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/nutricion"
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

	redisOptions, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		slog.Error("error_configuracion_redis", "detalle", err.Error())
		os.Exit(1)
	}
	redisClient := redis.NewClient(redisOptions)
	defer redisClient.Close()
	colaPagos := &repositorio.ColaRedis{Cliente: redisClient}
	repositorioRegistro := &repositorio.Registro{DB: db}
	servicioPagos := aplicacion.NuevoServicioPagos(
		&repositorio.OrdenesPago{DB: db},
		colaPagos,
		repositorioRegistro,
	)
	servicioRegistro := aplicacion.NuevoServicioRegistro(repositorioRegistro)
	servicioReportes := aplicacion.NuevoServicioReportes(&repositorio.Reportes{DB: db})
	go colaPagos.EscucharResultados(context.Background(), servicioPagos.ProcesarResultado)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if err := servicioPagos.ProcesarVencimientos(context.Background(), time.Now().UTC()); err != nil {
				slog.Error("pago_vencimiento_error", "detalle", err.Error())
			}
		}
	}()

	r := chi.NewRouter()
	r.Use(appmiddleware.CabecerasSeguridad)
	r.Use(appmiddleware.LimitesHTTP(cfg.TiempoEspera))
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
	servicioEntrenamiento := aplicacion.NuevoServicioEntrenamiento(
		&repositorio.Entrenamiento{DB: db},
		wger.NewClient(),
	)
	servicioBienestar := aplicacion.NuevoServicioBienestar(&repositorio.Bienestar{DB: db})
	servicioPlantillas := aplicacion.NuevoServicioPlantillas(&repositorio.Plantillas{DB: db})
	modeloIA, err := ia.NuevoAdaptador(
		cfg.IAProveedor,
		map[string]string{"gemini": cfg.GeminiAPIKey, "groq": cfg.GroqAPIKey}[cfg.IAProveedor],
		map[string]string{"gemini": cfg.GeminiModelo, "groq": cfg.GroqModelo}[cfg.IAProveedor],
		cfg.IATiempoEspera,
	)
	if err != nil {
		slog.Error("error_configuracion_ia", "detalle", err.Error())
		os.Exit(1)
	}

	avisos := gymcoach.NuevosAvisos(cfg.OrigenFront, gymcoach.NuevoAlmacenTicketsRedis(redisClient))
	servicioRutinas.AvisarCon(avisos)
	servicioRutinas.AvisarCreacionCon(avisos)
	servicioPropuestas := aplicacion.NuevoServicioPropuestasRutina(ia.NuevoServicio(modeloIA), servicioEntrenamiento, repositorioRutinas)
	servicioPropuestas.AvisarCreacionCon(avisos)
	limitarPropuestasIA := limitadorUsuario(cfg.IAIntentosUsuario, time.Minute)

	r.Group(func(httpRutas chi.Router) {
		httpRutas.Use(middleware.Timeout(cfg.TiempoEspera))
		httpRutas.With(limitadorLoginConProxies(cfg.ProxiesConfiables)).Post("/login", login.Login) // pública: limitada a 5 intentos por IP y minuto
		(&gymcoach.Manejador{
			AvisosCliente:         avisos,
			ServicioClientes:      servicioClientes,
			ServicioRutinas:       servicioRutinas,
			ServicioEntrenamiento: servicioEntrenamiento,
			ServicioPlantillas:    servicioPlantillas,
			ServicioRegistro:      servicioRegistro,
			ServicioBienestar:     servicioBienestar,
			ServicioPropuestas:    servicioPropuestas,
			ServicioPagos:         servicioPagos,
			ServicioReportes:      servicioReportes,
			BuscadorAlimentos:     nutricion.NuevoOpenFoodFacts(),
			ProveedorIA:           cfg.IAProveedor,
			LimitarRegistro:       limitadorIP(5, time.Minute, cfg.ProxiesConfiables),
			LimitarEmbudo:         limitadorIP(30, time.Minute, cfg.ProxiesConfiables),
			LimitarPagos:          limitadorUsuario(5, time.Minute),
			LimitarAlimentos:      limitadorUsuario(10, time.Minute),
			LimitarPropuestasIA:   limitarPropuestasIA,
		}).Rutas(httpRutas, tokens)
		httpRutas.With(tokens.Autenticar, limitadorUsuario(20, time.Minute)).Post("/ws/ticket", avisos.EmitirTicket)
		(&ia.Manejador{
			Servicio:  ia.NuevoServicio(modeloIA),
			Proveedor: cfg.IAProveedor,
		}).Rutas(httpRutas, tokens, cfg.IAIntentosUsuario)
		(&mcp.Servidor{
			Tokens:   tokens,
			Rutinas:  servicioRutinas,
			Clientes: servicioClientes,
			Origen:   cfg.OrigenFront,
		}).Rutas(httpRutas)
	})
	r.Get("/ws", avisos.Conectar) // fuera del timeout HTTP para mantener abierta la conexión.

	servidor := &http.Server{
		Addr:              ":" + cfg.Puerto,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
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
	return limitadorLoginConProxies(nil)
}

func limitadorLoginConProxies(proxies []netip.Prefix) func(http.Handler) http.Handler {
	return limitadorIP(5, time.Minute, proxies)
}

func limitadorIP(maximo int, ventana time.Duration, proxies []netip.Prefix) func(http.Handler) http.Handler {
	return httprate.LimitBy(maximo, ventana, func(r *http.Request) (string, error) {
		ip := ipSolicitante(r, proxies)
		return "ip:" + httprate.CanonicalizeIP(ip), nil
	})
}

func limitadorUsuario(maximo int, ventana time.Duration) func(http.Handler) http.Handler {
	return httprate.LimitBy(maximo, ventana, func(r *http.Request) (string, error) {
		identidad, ok := sesion.De(r)
		if !ok || identidad.UsuarioID == 0 {
			return "usuario:sin-sesion", nil
		}
		return "usuario:" + strconv.FormatUint(uint64(identidad.UsuarioID), 10), nil
	})
}

func porIP(r *http.Request) (string, error) {
	ip := ipSolicitante(r, nil)
	return httprate.CanonicalizeIP(ip), nil
}

func ipSolicitante(r *http.Request, proxies []netip.Prefix) string {
	remota := direccionRemota(r.RemoteAddr)
	if !remota.IsValid() {
		return "ip-invalida"
	}
	if !proxyConfiable(remota, proxies) {
		return remota.String()
	}
	cadena := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	actual := remota
	for i := len(cadena) - 1; i >= 0; i-- {
		if !proxyConfiable(actual, proxies) {
			break
		}
		siguiente, err := netip.ParseAddr(strings.TrimSpace(cadena[i]))
		if err != nil {
			return remota.String()
		}
		actual = siguiente
	}
	return actual.String()
}

func direccionRemota(valor string) netip.Addr {
	host, _, err := net.SplitHostPort(valor)
	if err != nil {
		host = strings.Trim(valor, "[]")
	}
	direccion, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return direccion.Unmap()
}

func proxyConfiable(direccion netip.Addr, proxies []netip.Prefix) bool {
	for _, prefijo := range proxies {
		if prefijo.Contains(direccion) {
			return true
		}
	}
	return false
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
	if err := db.Transaction(func(tx *gorm.DB) error {
		heredadas := tx.Migrator().HasTable(&dominio.Rutina{}) && !tx.Migrator().HasColumn(&dominio.Rutina{}, "entrenador_autor_id")
		if err := tx.AutoMigrate(
			&dominio.Rutina{}, &dominio.Ejercicio{}, &dominio.RutinaEjercicio{},
			&dominio.ResultadoEntrenamiento{}, &dominio.PlantillaRutina{},
			&dominio.PlantillaRutinaEjercicio{}, &dominio.ComentarioEntrenamiento{},
			&dominio.PerfilBienestar{}, &dominio.MedicionCorporal{}, &dominio.RegistroAlimentacion{},
			&dominio.SesionEntrenamiento{}, &dominio.EventoEmbudo{}, &dominio.OrdenPago{},
		); err != nil {
			return err
		}
		if !heredadas {
			return nil
		}
		// Conserva el acceso histórico de entrenadores cuando el plan era visible
		// y no contiene ejercicios guardados en un catálogo personal.
		return tx.Exec(`
			UPDATE rutinas r SET entrenador_autor_id = c.entrenador_id
			FROM clientes c WHERE c.id = r.cliente_id AND c.modalidad_entrenamiento = 'guiado'
			AND NOT EXISTS (
				SELECT 1 FROM rutina_ejercicios re JOIN ejercicios e ON e.id = re.ejercicio_id
				WHERE re.rutina_id = r.id AND e.cliente_propietario_id IS NOT NULL
			)
		`).Error
	}); err != nil {
		return fmt.Errorf("no se pudo migrar la autoría de las rutinas: %w", err)
	}
	if err := db.AutoMigrate(&sesion.Usuario{}); err != nil {
		return fmt.Errorf("no se pudo migrar la tabla de usuarios: %w", err)
	}
	if err := agregarRestriccionesUsuarios(db); err != nil {
		return fmt.Errorf("no se pudieron crear las relaciones de usuarios: %w", err)
	}
	if err := repositorio.SembrarCatalogoBase(db); err != nil {
		return fmt.Errorf("no se pudo cargar el catálogo básico de ejercicios: %w", err)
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
