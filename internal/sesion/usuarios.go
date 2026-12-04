package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
)

// Los dos roles de GymCoach (sección 6 de la ficha).
const (
	RolCliente    = "cliente"    // sigue sus rutinas: inicia y completa
	RolEntrenador = "entrenador" // administra clientes y rutinas
)

// Usuario es una persona que puede iniciar sesión.
// De la contraseña se guarda un resumen (bcrypt), nunca la contraseña.
// Va a la tabla «usuarios»: GymCoach no tiene otra con ese nombre.
type Usuario struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	Nombre       string `json:"nombre" gorm:"uniqueIndex;not null"`
	Rol          string `json:"rol" gorm:"not null;check:rol IN ('cliente', 'entrenador')"`
	ClienteID    *uint  `json:"cliente_id,omitempty" gorm:"index"`
	EntrenadorID *uint  `json:"entrenador_id,omitempty" gorm:"index"`
	ClaveHash    string `json:"-" gorm:"not null"`
}

// RepositorioUsuarios consulta los usuarios sin acoplar el manejador a GORM ni SQL.
type RepositorioUsuarios interface {
	BuscarPorNombre(ctx context.Context, nombre string) (Usuario, error)
}

// Manejador tiene la única ruta de este paquete: iniciar sesión.
type Manejador struct {
	Repositorio RepositorioUsuarios
	Tokens      *Tokens
}

// Login: POST /login con {"usuario": "...", "clave": "..."}.
// 400 si el JSON está roto · 413 si el cuerpo supera 1 MiB · 401 si no coincide · 200 con el token.
func (m *Manejador) Login(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Usuario string `json:"usuario"`
		Clave   string `json:"clave"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&pedido); err != nil {
		var limite *http.MaxBytesError
		if errors.As(err, &limite) {
			respuesta.Error(w, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande", "El cuerpo JSON no puede superar 1 MiB")
			return
		}
		respuesta.Error(w, http.StatusBadRequest, "json_invalido",
			"el cuerpo no es JSON válido")
		return
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		var limite *http.MaxBytesError
		if errors.As(err, &limite) {
			respuesta.Error(w, http.StatusRequestEntityTooLarge, "cuerpo_demasiado_grande", "El cuerpo JSON no puede superar 1 MiB")
			return
		}
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "el cuerpo debe contener un solo objeto JSON")
		return
	}

	// El mismo mensaje para «no existe» y para «contraseña incorrecta»:
	// quien prueba nombres al azar no averigua cuáles existen.
	const noCoincide = "usuario o contraseña incorrectos"

	if m.Repositorio == nil || m.Tokens == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado",
			"no se pudo iniciar sesión")
		return
	}

	u, err := m.Repositorio.BuscarPorNombre(r.Context(), pedido.Usuario)
	if err != nil {
		slog.Error("login_error_base", "usuario", pedido.Usuario, "resultado", "error_base", "detalle", err.Error())
		respuesta.Error(w, http.StatusInternalServerError, "error_base",
			"no se pudo leer")
		return
	}

	// bcrypt compara la contraseña que llegó con el resumen guardado.
	// Si el usuario no existe, u.ID es 0 y no hay nada que comparar.
	if u.ID == 0 || bcrypt.CompareHashAndPassword(
		[]byte(u.ClaveHash), []byte(pedido.Clave)) != nil {
		slog.Warn("login_fallido", "usuario", pedido.Usuario, "resultado", "credenciales_invalidas")
		respuesta.Error(w, http.StatusUnauthorized, "credenciales_invalidas",
			noCoincide)
		return
	}

	token, err := m.Tokens.Emitir(u)
	if err != nil {
		slog.Error("login_error_emision", "usuario", u.Nombre, "rol", u.Rol, "resultado", "token_no_emitido")
		respuesta.Error(w, http.StatusInternalServerError, "token_no_emitido",
			"no se pudo emitir el token")
		return
	}
	slog.Info("login_exitoso", "usuario", u.Nombre, "rol", u.Rol, "resultado", "ok")
	respuesta.Exito(w, http.StatusOK, map[string]string{"token": token})
}
