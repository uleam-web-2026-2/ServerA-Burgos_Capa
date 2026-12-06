package notificaciones

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

const tiempoEscritura = 5 * time.Second

type conexion struct {
	socket *websocket.Conn
	mu     sync.Mutex
}

type Hub struct {
	mu         sync.RWMutex
	conexiones map[uint]map[*conexion]struct{}
	origen     string
}

func NuevoHub(origen string) *Hub {
	return &Hub{
		conexiones: make(map[uint]map[*conexion]struct{}),
		origen:     origen,
	}
}

func (h *Hub) Handler(tokens *sesion.Tokens) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		valores := r.URL.Query()["token"]
		if len(valores) != 1 || valores[0] == "" {
			respuesta.Error(w, http.StatusUnauthorized, "sin_token",
				"falta un token de sesión válido")
			return
		}
		identidad, err := tokens.Leer(valores[0])
		if errors.Is(err, sesion.ErrVencido) {
			respuesta.Error(w, http.StatusUnauthorized, "token_vencido",
				"el token está vencido: inicie sesión otra vez")
			return
		}
		if err != nil {
			respuesta.Error(w, http.StatusUnauthorized, "token_invalido",
				"el token no es válido")
			return
		}
		if r.Header.Get("Origin") != h.origen {
			respuesta.Error(w, http.StatusForbidden, "origen_no_permitido",
				"el origen no está permitido")
			return
		}

		control := http.NewResponseController(w)
		if err := control.SetReadDeadline(time.Time{}); err != nil {
			log.Printf("websocket: no se pudo quitar el límite de lectura: %v", err)
			respuesta.Error(w, http.StatusInternalServerError, "websocket_no_disponible",
				"no se pudo abrir la conexión")
			return
		}
		if err := control.SetWriteDeadline(time.Time{}); err != nil {
			log.Printf("websocket: no se pudo quitar el límite de escritura: %v", err)
			respuesta.Error(w, http.StatusInternalServerError, "websocket_no_disponible",
				"no se pudo abrir la conexión")
			return
		}

		socket, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{h.origen},
		})
		if err != nil {
			log.Printf("websocket: no se pudo aceptar una conexión: %v", err)
			return
		}

		con := &conexion{socket: socket}
		h.registrar(identidad.UsuarioID, con)
		defer func() {
			h.quitar(identidad.UsuarioID, con)
			_ = socket.CloseNow()
		}()

		for {
			if _, _, err := socket.Read(r.Context()); err != nil {
				return
			}
		}
	})
}

func (h *Hub) Enviar(usuarioID uint, aviso aplicacion.Aviso) {
	contenido, err := json.Marshal(aviso)
	if err != nil {
		log.Printf("websocket: no se pudo codificar un aviso: %v", err)
		return
	}

	h.mu.RLock()
	destinatarios := make([]*conexion, 0, len(h.conexiones[usuarioID]))
	for con := range h.conexiones[usuarioID] {
		destinatarios = append(destinatarios, con)
	}
	h.mu.RUnlock()

	for _, con := range destinatarios {
		ctx, cancelar := context.WithTimeout(context.Background(), tiempoEscritura)
		con.mu.Lock()
		err := con.socket.Write(ctx, websocket.MessageText, contenido)
		con.mu.Unlock()
		cancelar()
		if err != nil {
			log.Printf("websocket: no se pudo enviar un aviso: %v", err)
			h.quitar(usuarioID, con)
			_ = con.socket.CloseNow()
		}
	}
}

func (h *Hub) registrar(usuarioID uint, con *conexion) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.conexiones[usuarioID] == nil {
		h.conexiones[usuarioID] = make(map[*conexion]struct{})
	}
	h.conexiones[usuarioID][con] = struct{}{}
}

func (h *Hub) quitar(usuarioID uint, con *conexion) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.conexiones[usuarioID], con)
	if len(h.conexiones[usuarioID]) == 0 {
		delete(h.conexiones, usuarioID)
	}
}
