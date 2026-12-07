package gymcoach

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

const bufferAvisos = 8
const duracionTicketWebSocket = 30 * time.Second

type suscripcionAviso struct {
	identidad sesion.Sesion
	ch        chan aplicacion.Aviso
}

// Avisos mantiene las conexiones WebSocket activas por usuario y reparte
// avisos en tiempo real sin bloquear cuando una conexión es lenta.
type Avisos struct {
	origen  string
	tickets AlmacenTickets

	mu      sync.Mutex
	canales map[string][]*suscripcionAviso
}

func NuevosAvisos(origen string, tickets AlmacenTickets) *Avisos {
	return &Avisos{
		origen:  origen,
		tickets: tickets,
		canales: make(map[string][]*suscripcionAviso),
	}
}

func (a *Avisos) suscribir(identidad sesion.Sesion) *suscripcionAviso {
	sub := &suscripcionAviso{
		identidad: identidad,
		ch:        make(chan aplicacion.Aviso, bufferAvisos),
	}
	a.mu.Lock()
	a.canales[identidad.Nombre] = append(a.canales[identidad.Nombre], sub)
	a.mu.Unlock()
	return sub
}

func (a *Avisos) desuscribir(nombre string, objetivo *suscripcionAviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	actuales := a.canales[nombre]
	for i, sub := range actuales {
		if sub != objetivo {
			continue
		}
		actuales[i] = actuales[len(actuales)-1]
		actuales[len(actuales)-1] = nil
		restantes := actuales[:len(actuales)-1]
		if len(restantes) == 0 {
			delete(a.canales, nombre)
		} else {
			a.canales[nombre] = restantes
		}
		close(objetivo.ch)
		return
	}
}

func enviarSinBloquear(sub *suscripcionAviso, aviso aplicacion.Aviso) {
	select {
	case sub.ch <- aviso:
	default:
	}
}

// Enviar entrega un aviso únicamente a las conexiones activas del usuario indicado.
func (a *Avisos) Enviar(clienteID uint, aviso aplicacion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, subs := range a.canales {
		for _, sub := range subs {
			if sub.identidad.ClienteID == clienteID {
				enviarSinBloquear(sub, aviso)
			}
		}
	}
}

// AvisarCreacion notifica a las conexiones del entrenador responsable,
// excluyendo al usuario que originó la creación.
func (a *Avisos) AvisarCreacion(entrenadorID uint, excluir string, aviso aplicacion.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for nombre, subs := range a.canales {
		if nombre == excluir {
			continue
		}
		for _, sub := range subs {
			if sub.identidad.EntrenadorID == entrenadorID {
				enviarSinBloquear(sub, aviso)
			}
		}
	}
}

// EmitirTicket crea una credencial efímera para la conexión WebSocket.
func (a *Avisos) EmitirTicket(w http.ResponseWriter, r *http.Request) {
	if a.tickets == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "ws_no_disponible",
			"El servicio de notificaciones no está disponible")
		return
	}
	identidad, ok := sesion.De(r)
	if !ok {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "Inicie sesión para conectar las notificaciones")
		return
	}
	valor, err := json.Marshal(identidad)
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "ws_no_disponible",
			"No se pudo crear el ticket de notificaciones")
		return
	}

	var ticket string
	for intento := 0; intento < 3; intento++ {
		aleatorio := make([]byte, 32)
		if _, err := rand.Read(aleatorio); err != nil {
			respuesta.Error(w, http.StatusInternalServerError, "ws_no_disponible",
				"No se pudo crear el ticket de notificaciones")
			return
		}
		ticket = base64.RawURLEncoding.EncodeToString(aleatorio)
		if err := a.tickets.Guardar(r.Context(), claveTicketWebSocket(ticket), valor, duracionTicketWebSocket); err != nil {
			if errors.Is(err, ErrTicketYaExiste) {
				continue
			}
			slog.Error("ws_ticket_error", "resultado", "guardar_fallido", "detalle", err.Error())
			respuesta.Error(w, http.StatusServiceUnavailable, "ws_no_disponible",
				"No se pudo crear el ticket de notificaciones")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		respuesta.Exito(w, http.StatusCreated, map[string]string{"ticket": ticket})
		return
	}

	respuesta.Error(w, http.StatusServiceUnavailable, "ws_no_disponible",
		"No se pudo crear el ticket de notificaciones")
}

// Conectar consume un ticket de un solo uso antes de aceptar el WebSocket.
func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	if a.tickets == nil {
		respuesta.Error(w, http.StatusServiceUnavailable, "ws_no_disponible",
			"El servicio de notificaciones no está disponible")
		return
	}
	ticket := r.URL.Query().Get("ticket")
	aleatorio, err := base64.RawURLEncoding.DecodeString(ticket)
	if err != nil || len(aleatorio) != 32 {
		respuesta.Error(w, http.StatusUnauthorized, "ticket_invalido",
			"Solicite un ticket nuevo para conectar las notificaciones")
		return
	}
	if r.Header.Get("Origin") != a.origen {
		respuesta.Error(w, http.StatusForbidden, "origen_no_permitido",
			"El origen no está autorizado para conectar las notificaciones")
		return
	}
	valor, err := a.tickets.Consumir(r.Context(), claveTicketWebSocket(ticket))
	if errors.Is(err, ErrTicketNoEncontrado) {
		respuesta.Error(w, http.StatusUnauthorized, "ticket_invalido",
			"El ticket venció o ya fue utilizado; solicite uno nuevo")
		return
	}
	if err != nil {
		slog.Error("ws_ticket_error", "resultado", "consumo_fallido", "detalle", err.Error())
		respuesta.Error(w, http.StatusServiceUnavailable, "ws_no_disponible",
			"No se pudo validar el ticket de notificaciones")
		return
	}
	var s sesion.Sesion
	if err := json.Unmarshal(valor, &s); err != nil || !identidadWebSocketValida(s) {
		slog.Error("ws_ticket_error", "resultado", "identidad_invalida")
		respuesta.Error(w, http.StatusUnauthorized, "ticket_invalido",
			"Solicite un ticket nuevo para conectar las notificaciones")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{a.origen},
	})
	if err != nil {
		slog.Warn("ws_rechazado", "usuario", s.Nombre, "rol", s.Rol, "ruta", r.URL.Path, "resultado", "handshake_fallido")
		return
	}
	defer conn.CloseNow()

	sub := a.suscribir(s)
	defer a.desuscribir(s.Nombre, sub)
	slog.Info("ws_conectado", "usuario", s.Nombre, "rol", s.Rol, "resultado", "ok")
	defer slog.Info("ws_desconectado", "usuario", s.Nombre, "rol", s.Rol, "resultado", "cerrado")

	// Se usa context.Background() porque middleware.Timeout cancela r.Context().
	ctx := conn.CloseRead(context.Background())

	for {
		select {
		case <-ctx.Done():
			return
		case aviso, ok := <-sub.ch:
			if !ok {
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := wsjson.Write(writeCtx, conn, aviso)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func identidadWebSocketValida(s sesion.Sesion) bool {
	if s.UsuarioID == 0 || s.Nombre == "" {
		return false
	}
	switch s.Rol {
	case sesion.RolCliente:
		return s.ClienteID != 0 && s.EntrenadorID == 0
	case sesion.RolEntrenador:
		return s.EntrenadorID != 0 && s.ClienteID == 0
	default:
		return false
	}
}

func claveTicketWebSocket(ticket string) string {
	resumen := sha256.Sum256([]byte(ticket))
	return "gymcoach:ws:ticket:" + hex.EncodeToString(resumen[:])
}
