package gymcoach

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"unicode"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

func tarjetaValidaFormato(numero string) bool {
	limpio := strings.ReplaceAll(strings.TrimSpace(numero), " ", "")
	if len(limpio) != 16 {
		return false
	}
	for _, r := range limpio {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func (m *Manejador) iniciarPago(w http.ResponseWriter, r *http.Request) {
	var entrada aplicacion.OrdenPagoEntrada
	if err := decodificar(w, r, &entrada); err != nil {
		responderErrorJSON(w, err, "El cuerpo debe ser un único JSON válido con campos conocidos")
		return
	}
	entrada.Plan = strings.TrimSpace(entrada.Plan)
	if entrada.MetodoPago == "" {
		entrada.MetodoPago = dominio.MetodoPagoTarjeta
	}
	entrada.MetodoPago = strings.ToLower(strings.TrimSpace(entrada.MetodoPago))
	tarjetaInvalida := entrada.MetodoPago == dominio.MetodoPagoTarjeta &&
		!tarjetaValidaFormato(entrada.NumeroTarjeta)
	tarjetaInesperada := entrada.MetodoPago != dominio.MetodoPagoTarjeta &&
		strings.TrimSpace(entrada.NumeroTarjeta) != ""
	if entrada.Plan == "" || entrada.MontoCentavos <= 0 || tarjetaInvalida ||
		tarjetaInesperada ||
		(entrada.MetodoPago != dominio.MetodoPagoTarjeta &&
			entrada.MetodoPago != dominio.MetodoPagoDeUna &&
			entrada.MetodoPago != dominio.MetodoPagoEfectivo) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_pago_invalidos",
			"Plan y monto_centavos positivo son obligatorios; el medio debe ser tarjeta, deuna o efectivo")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "cliente_no_vinculado", "La cuenta no tiene un perfil de cliente asociado")
		return
	}
	if m.ServicioPagos == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El servicio de pagos no está disponible")
		return
	}
	orden, err := m.ServicioPagos.IniciarPago(r.Context(), identidad.ClienteID, entrada)
	if errors.Is(err, dominio.ErrCuponInvalido) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "cupon_invalido", "El cupón ingresado no es válido")
		return
	}
	if errors.Is(err, dominio.ErrMetodoPagoInvalido) || errors.Is(err, dominio.ErrDatosPagoInvalidos) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "datos_pago_invalidos", "El medio o los datos del pago no son válidos")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_cola_pagos", "No se pudo encolar el pago")
		return
	}
	slog.Info("pago_encolado", "usuario", identidad.Nombre, "rol", identidad.Rol, "orden_id", orden.ID, "estado", orden.Estado, "resultado", "pendiente")
	respuesta.Exito(w, http.StatusAccepted, orden)
}

func (m *Manejador) listarPagosCliente(w http.ResponseWriter, r *http.Request) {
	identidad, ok := sesion.De(r)
	if !ok || identidad.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "cliente_no_vinculado", "La cuenta no tiene un perfil de cliente asociado")
		return
	}
	if m.ServicioPagos == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El servicio de pagos no está disponible")
		return
	}
	ordenes, err := m.ServicioPagos.ListarCliente(r.Context(), identidad.ClienteID)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudieron consultar los pagos")
		return
	}
	respuesta.Exito(w, http.StatusOK, ordenes)
}

func (m *Manejador) cancelarPago(w http.ResponseWriter, r *http.Request) {
	id, ok := idDeRuta(w, r)
	if !ok {
		return
	}
	identidad, ok := sesion.De(r)
	if !ok || identidad.ClienteID == 0 {
		respuesta.Error(w, http.StatusForbidden, "cliente_no_vinculado", "La cuenta no tiene un perfil de cliente asociado")
		return
	}
	if m.ServicioPagos == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicio_no_configurado", "El servicio de pagos no está disponible")
		return
	}
	orden, err := m.ServicioPagos.Cancelar(r.Context(), identidad.ClienteID, id)
	switch {
	case errors.Is(err, dominio.ErrOrdenPagoNoEncontrada):
		respuesta.Error(w, http.StatusNotFound, "orden_no_encontrada", "No se encontró la orden de pago")
	case errors.Is(err, dominio.ErrOrdenPagoNoCancelable):
		respuesta.Error(w, http.StatusConflict, "pago_no_cancelable", "Solo se pueden cancelar órdenes pendientes y no vencidas")
	case err != nil:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo cancelar el pago")
	default:
		slog.Info("pago_cancelado", "usuario", identidad.Nombre, "orden_id", orden.ID, "estado", orden.Estado, "resultado", "ok")
		respuesta.Exito(w, http.StatusOK, orden)
	}
}
