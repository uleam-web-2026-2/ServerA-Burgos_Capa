package config

// Package config lee los valores que cambian de máquina en máquina.
// El código no sabe cuánto valen: solo sabe cómo se llaman.
import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config es todo lo que el servidor necesita saber del entorno donde corre.
type Config struct {
	DatabaseURL         string        // secreto: lleva la contraseña
	Puerto              string        // configuración: cambia por máquina
	TiempoEspera        time.Duration // configuración: cuánto se espera antes de cortar
	ClaveFirma          string        // secreto: clave para firmar tokens
	EjecutarMigraciones bool
	MigracionSolo       bool
	ProveedorIA         string
	GeminiClave         string
	GeminiModelo        string
	GroqClave           string
	GroqModelo          string
	IATiempoEspera      time.Duration
	IAIntentosUsuario   int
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
	c.EjecutarMigraciones = os.Getenv("EJECUTAR_MIGRACIONES") != "0"
	c.MigracionSolo = os.Getenv("MIGRACION_SOLO") == "1"
	c.ProveedorIA = strings.ToLower(strings.TrimSpace(os.Getenv("PROVEEDOR_IA")))
	if c.ProveedorIA == "" {
		c.ProveedorIA = "simulado"
	}
	switch c.ProveedorIA {
	case "simulado", "gemini", "groq":
	default:
		return c, fmt.Errorf("PROVEEDOR_IA debe ser simulado, gemini o groq")
	}
	c.GeminiClave = os.Getenv("GEMINI_API_KEY")
	c.GeminiModelo = os.Getenv("GEMINI_MODELO")
	if c.GeminiModelo == "" {
		c.GeminiModelo = "gemini-2.0-flash"
	}
	c.GroqClave = os.Getenv("GROQ_API_KEY")
	c.GroqModelo = os.Getenv("GROQ_MODELO")
	if c.GroqModelo == "" {
		c.GroqModelo = "llama-3.1-8b-instant"
	}
	iaSegundos := os.Getenv("IA_TIEMPO_ESPERA_SEGUNDOS")
	if iaSegundos == "" {
		iaSegundos = "10"
	}
	nIA, err := strconv.Atoi(iaSegundos)
	if err != nil || nIA <= 0 {
		return c, fmt.Errorf("IA_TIEMPO_ESPERA_SEGUNDOS debe ser un entero mayor que cero")
	}
	c.IATiempoEspera = time.Duration(nIA) * time.Second
	intentosIA := os.Getenv("IA_INTENTOS_POR_USUARIO")
	if intentosIA == "" {
		intentosIA = "10"
	}
	c.IAIntentosUsuario, err = strconv.Atoi(intentosIA)
	if err != nil || c.IAIntentosUsuario <= 0 {
		return c, fmt.Errorf("IA_INTENTOS_POR_USUARIO debe ser un entero mayor que cero")
	}
	if c.ProveedorIA == "gemini" && c.GeminiClave == "" {
		return c, fmt.Errorf("falta GEMINI_API_KEY para PROVEEDOR_IA=gemini")
	}
	if c.ProveedorIA == "groq" && c.GroqClave == "" {
		return c, fmt.Errorf("falta GROQ_API_KEY para PROVEEDOR_IA=groq")
	}
	return c, nil
}
