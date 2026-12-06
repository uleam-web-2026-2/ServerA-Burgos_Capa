package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/pagos"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("falta DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar a PostgreSQL: ", err)
	}
	repositorio := pagos.NuevoRepositorio(db)
	consumidor := pagos.NuevoConsumidor(repositorio, pagos.ProveedorSimulado{})

	ctx, cancelar := context.WithCancel(context.Background())
	senales := make(chan os.Signal, 1)
	signal.Notify(senales, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-senales
		cancelar()
	}()

	log.Println("consumidor de pagos iniciado")
	if err := consumidor.Ejecutar(ctx); err != nil {
		log.Fatal("consumidor detenido por error: ", err)
	}
	log.Println("consumidor de pagos detenido")
}
