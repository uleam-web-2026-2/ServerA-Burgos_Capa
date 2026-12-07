package gymcoach

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
)

func (m *Manejador) registrarLlegadaEmbudo(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.LlegadaEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido")
		return
	}
	if m.ServicioRegistro == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo registrar la visita")
		return
	}
	salida, err := m.ServicioRegistro.RegistrarLlegada(r.Context(), entrada)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo registrar la visita")
		return
	}
	slog.Info("embudo_llegada", "origen", salida.Origen, "cupon", salida.Cupon, "resultado", "ok")
	respuesta.Exito(w, http.StatusOK, salida)
}

func (m *Manejador) registrarUsuario(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.RegistroEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	entrada.Correo = strings.TrimSpace(entrada.Correo)
	entrada.Usuario = strings.TrimSpace(entrada.Usuario)
	if entrada.Nombre == "" || entrada.Correo == "" || entrada.Usuario == "" || len(strings.TrimSpace(entrada.Clave)) < 6 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_requeridos",
			"Nombre, correo, usuario y una clave de al menos 6 caracteres son obligatorios")
		return
	}
	if !strings.Contains(entrada.Correo, "@") {
		respuesta.Error(w, http.StatusUnprocessableEntity, "correo_invalido", "Ingrese un correo válido")
		return
	}
	if m.ServicioRegistro == nil || m.Tokens == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "No se pudo completar el registro")
		return
	}
	res, err := m.ServicioRegistro.Registrar(r.Context(), entrada)
	if errors.Is(err, dominio.ErrCuponInvalido) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cupon_invalido", "El cupón indicado no es válido")
		return
	}
	if errors.Is(err, dominio.ErrUsuarioDuplicado) {
		respuesta.Error(w, http.StatusConflict, "usuario_existente", "Ese usuario o correo ya está registrado")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo completar el registro")
		return
	}
	token, err := m.Tokens.Emitir(res.Usuario)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "token_no_emitido", "No se pudo iniciar sesión tras el registro")
		return
	}
	slog.Info("registro_exitoso", "usuario", res.Usuario.Nombre, "rol", res.Usuario.Rol, "acepta_contacto", entrada.AceptaContacto, "resultado", "creado")
	respuesta.Exito(w, http.StatusCreated, map[string]any{
		"token":   token,
		"cliente": res.Cliente,
		"cupon":   res.Cupon,
	})
}
