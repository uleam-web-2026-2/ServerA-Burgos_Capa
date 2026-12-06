package config

// Package config lee los valores que cambian de máquina en máquina.
// El código no sabe cuánto valen: solo sabe cómo se llaman.
import (
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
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
	IATiempoEspera      time.Duration
	IAIntentosUsuario   int
	ProxiesConfiables   []netip.Prefix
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
	if err := validarClaveFirma(c.ClaveFirma); err != nil {
		return c, err
	}
	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("falta DATABASE_URL " +
			"(copie .env.example a .env y complete la contraseña)")
	}
	c.Puerto = puertoDesdeEntorno()
	c.OrigenFront = os.Getenv("ORIGEN_FRONT")
	if c.OrigenFront == "" {
		c.OrigenFront = "http://localhost:5173"
	}
	if strings.Contains(c.OrigenFront, "*") {
		return c, fmt.Errorf("ORIGEN_FRONT debe ser un origen exacto; no se permiten comodines")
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
	if c.RedisURL == "" {
		c.RedisURL = "redis://localhost:6379/0"
	}
	c.IAProveedor = strings.ToLower(strings.TrimSpace(os.Getenv("IA_PROVEEDOR")))
	if c.IAProveedor == "" {
		c.IAProveedor = strings.ToLower(strings.TrimSpace(os.Getenv("PROVEEDOR_IA")))
	}
	if c.IAProveedor == "" {
		c.IAProveedor = "simulado"
	}
	switch c.IAProveedor {
	case "simulado", "gemini", "groq":
	default:
		return c, fmt.Errorf("IA_PROVEEDOR debe ser simulado, gemini o groq")
	}
	c.GeminiAPIKey = os.Getenv("GEMINI_API_KEY")
	c.GeminiModelo = os.Getenv("GEMINI_MODELO")
	if c.GeminiModelo == "" {
		c.GeminiModelo = "gemini-2.0-flash"
	}
	c.GroqAPIKey = os.Getenv("GROQ_API_KEY")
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
	if c.IAProveedor == "gemini" && c.GeminiAPIKey == "" {
		return c, fmt.Errorf("falta GEMINI_API_KEY para IA_PROVEEDOR=gemini")
	}
	if c.IAProveedor == "groq" && c.GroqAPIKey == "" {
		return c, fmt.Errorf("falta GROQ_API_KEY para IA_PROVEEDOR=groq")
	}
	c.ProxiesConfiables, err = parseTrustedProxies(os.Getenv("PROXIES_CONFIABLES"))
	if err != nil {
		return c, err
	}
	return c, nil
}

func parseTrustedProxies(value string) ([]netip.Prefix, error) {
	var proxies []netip.Prefix
	for _, entrada := range strings.Split(value, ",") {
		entrada = strings.TrimSpace(entrada)
		if entrada == "" {
			continue
		}
		prefijo, err := netip.ParsePrefix(entrada)
		if err != nil {
			direccion, addrErr := netip.ParseAddr(entrada)
			if addrErr != nil {
				return nil, fmt.Errorf("PROXIES_CONFIABLES contiene una IP o CIDR inválida: %q", entrada)
			}
			prefijo = netip.PrefixFrom(direccion, direccion.BitLen())
		}
		if prefijo.Bits() == 0 {
			return nil, fmt.Errorf("PROXIES_CONFIABLES no puede confiar en todas las direcciones")
		}
		proxies = append(proxies, prefijo.Masked())
	}
	return proxies, nil
}

func puertoDesdeEntorno() string {
	if puerto := os.Getenv("PUERTO"); puerto != "" {
		return puerto
	}
	if puerto := os.Getenv("PORT"); puerto != "" {
		return puerto
	}
	return "8080"
}

func validarClaveFirma(clave string) error {
	if len([]byte(clave)) < 32 {
		return fmt.Errorf("CLAVE_FIRMA debe tener al menos 32 bytes")
	}
	return nil
}
