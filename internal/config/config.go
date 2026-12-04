package config

// Package config lee los valores que cambian de máquina en máquina.
// El código no sabe cuánto valen: solo sabe cómo se llaman.
import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config es todo lo que el servidor necesita saber del entorno donde corre.
type Config struct {
	DatabaseURL         string // secreto: lleva la contraseña
	RedisURL            string // conexión a la cola Redis (ej. redis://cola:6379/0)
	Puerto              string // configuración: cambia por máquina
	OrigenFront         string
	TiempoEspera        time.Duration // configuración: cuánto se espera antes de cortar
	ClaveFirma          string        // secreto: clave para firmar tokens
	CargarDatosDemo     bool
	EjecutarMigraciones bool
	MigracionSolo       bool
	IAProveedor         string // gemini o groq
	GeminiAPIKey        string
	GeminiModelo        string
	GroqAPIKey          string
	GroqModelo          string
}

// Cargar lee .env si existe, después las variables del sistema.
// Se detiene con un error claro si falta un valor sin valor por defecto.
func Cargar() (Config, error) {
	// Si no hay .env no es un error: en el servidor real las variables
	// ya vienen puestas por el sistema.
	_ = godotenv.Load()
	var c Config
	c.ClaveFirma = os.Getenv("CLAVE_FIRMA")
	if c.ClaveFirma == "" {
		return c, fmt.Errorf("falta CLAVE_FIRMA (copie .env.example a .env)")
	}
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("falta DATABASE_URL " +
			"(copie .env.example a .env y complete la contraseña)")
	}
	c.Puerto = os.Getenv("PUERTO")
	if c.Puerto == "" {
		c.Puerto = "8080" // valor por defecto: no es un secreto y casi nunca cambia
	}
	c.OrigenFront = os.Getenv("ORIGEN_FRONT")
	if c.OrigenFront == "" {
		c.OrigenFront = "http://localhost:5173"
	}
	segundos := os.Getenv("TIEMPO_ESPERA_SEGUNDOS")
	if segundos == "" {
		segundos = "5"
	}
	n, err := strconv.Atoi(segundos)
	if err != nil || n <= 0 {
		return c, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero "+
			"mayor que cero, llegó %q", segundos)
	}
	c.TiempoEspera = time.Duration(n) * time.Second
	c.CargarDatosDemo = os.Getenv("CARGAR_DATOS_DEMO") == "1"
	c.EjecutarMigraciones = os.Getenv("EJECUTAR_MIGRACIONES") != "0"
	c.MigracionSolo = os.Getenv("MIGRACION_SOLO") == "1"
	c.RedisURL = os.Getenv("REDIS_URL")
	c.IAProveedor = os.Getenv("IA_PROVEEDOR")
	if c.IAProveedor == "" {
		c.IAProveedor = "gemini"
	}
	c.GeminiAPIKey = os.Getenv("GEMINI_API_KEY")
	c.GeminiModelo = os.Getenv("GEMINI_MODELO")
	if c.GeminiModelo == "" {
		c.GeminiModelo = "gemini-2.5-flash"
	}
	c.GroqAPIKey = os.Getenv("GROQ_API_KEY")
	c.GroqModelo = os.Getenv("GROQ_MODELO")
	if c.GroqModelo == "" {
		c.GroqModelo = "llama-3.3-70b-versatile"
	}
	return c, nil
}
