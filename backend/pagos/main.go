package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	colaCobros          = "cola:cobros"
	colaResultadosPagos = "cola:resultados_pago"
)

type repositorioGORM struct {
	db *gorm.DB
}

func (r *repositorioGORM) BuscarPorIdempotencia(ctx context.Context, clave string) (TransaccionPago, bool, error) {
	var tx TransaccionPago
	err := r.db.WithContext(ctx).Where("clave_idempotencia = ?", clave).First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return TransaccionPago{}, false, nil
	}
	if err != nil {
		return TransaccionPago{}, false, err
	}
	return tx, true, nil
}

func (r *repositorioGORM) RegistrarTransaccion(ctx context.Context, tx *TransaccionPago) (bool, error) {
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "clave_idempotencia"}},
			DoNothing: true,
		}).
		Create(tx)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	_ = godotenv.Load()

	dbURL := os.Getenv("PAGOS_DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		slog.Error("pagos_sin_base", "detalle", "Configure PAGOS_DATABASE_URL o DATABASE_URL")
		os.Exit(1)
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}
	puerto := os.Getenv("PAGOS_PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT")
	}
	if puerto == "" {
		puerto = "8081"
	}

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		slog.Error("pagos_error_db", "detalle", err.Error())
		os.Exit(1)
	}
	if os.Getenv("EJECUTAR_MIGRACIONES") != "0" {
		if err := db.AutoMigrate(&TransaccionPago{}); err != nil {
			slog.Error("pagos_error_migracion", "detalle", err.Error())
			os.Exit(1)
		}
	}
	if os.Getenv("MIGRACION_SOLO") == "1" {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		slog.Info("pagos_migracion_completada", "resultado", "ok")
		return
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		slog.Error("pagos_error_redis_url", "detalle", err.Error())
		os.Exit(1)
	}
	rdb := redis.NewClient(opts)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	procesador := NuevoProcesadorPagos(&repositorioGORM{db: db})
	go consumirColaCobros(ctx, rdb, procesador)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true,"datos":{"estado":"vivo","servicio":"pagos"}}`))
	})

	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		apagarCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = servidor.Shutdown(apagarCtx)
	}()

	slog.Info("pagos_iniciado", "puerto", puerto, "cola", colaCobros, "resultado", "escuchando")
	if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("pagos_detenido", "detalle", err.Error())
		os.Exit(1)
	}
}

func consumirColaCobros(ctx context.Context, rdb *redis.Client, procesador *ProcesadorPagos) {
	for {
		if ctx.Err() != nil {
			return
		}
		res, err := rdb.BLPop(ctx, 2*time.Second, colaCobros).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || ctx.Err() != nil {
				continue
			}
			slog.Warn("pagos_cola_reintento", "detalle", err.Error())
			time.Sleep(time.Second)
			continue
		}
		if len(res) < 2 {
			continue
		}
		var solicitud SolicitudCobro
		if err := json.Unmarshal([]byte(res[1]), &solicitud); err != nil {
			slog.Warn("pagos_mensaje_invalido", "detalle", err.Error())
			continue
		}
		resultado, cobrado, err := procesador.ProcesarCobro(ctx, solicitud)
		if err != nil {
			slog.Error("pagos_error_proceso", "orden_id", solicitud.OrdenID, "detalle", err.Error())
			continue
		}
		cuerpo, err := json.Marshal(resultado)
		if err != nil {
			continue
		}
		if err := rdb.RPush(ctx, colaResultadosPagos, string(cuerpo)).Err(); err != nil {
			slog.Error("pagos_error_publicar", "orden_id", solicitud.OrdenID, "detalle", err.Error())
			continue
		}
		slog.Info("pagos_cobro_procesado",
			"orden_id", resultado.OrdenID,
			"cliente_id", resultado.ClienteID,
			"estado", resultado.Estado,
			"monto_final_centavos", resultado.MontoFinalCentavos,
			"cobro_nuevo", cobrado,
			"resultado", "ok",
		)
	}
}
