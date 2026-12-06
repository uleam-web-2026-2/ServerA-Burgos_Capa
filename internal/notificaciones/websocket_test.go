package notificaciones

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

const origenPrueba = "http://localhost:5173"

func TestHandlerRechazaTokenAusenteInvalidoYOrigenNoPermitido(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-notificaciones-prueba-123456")
	hub := NuevoHub(origenPrueba)
	servidor := httptest.NewServer(hub.Handler(tokens))
	defer servidor.Close()

	token, err := tokens.Emitir(sesion.Usuario{ID: 1, Nombre: "Ana", Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nombre string
		token  string
		origen string
		want   int
	}{
		{nombre: "token ausente", origen: origenPrueba, want: http.StatusUnauthorized},
		{nombre: "token inválido", token: "invalido", origen: origenPrueba, want: http.StatusUnauthorized},
		{nombre: "origen no permitido", token: token, origen: "https://sitio-no-permitido.test", want: http.StatusForbidden},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			query := url.Values{}
			if caso.token != "" {
				query.Set("token", caso.token)
			}
			req, err := http.NewRequest(http.MethodGet, servidor.URL+"/ws?"+query.Encode(), nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Origin", caso.origen)
			respuesta, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer respuesta.Body.Close()
			if respuesta.StatusCode != caso.want {
				t.Fatalf("código recibido %d; se esperaba %d", respuesta.StatusCode, caso.want)
			}
		})
	}
}

func TestHubEnviaSoloAlDestinatarioYEliminaDesconexion(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-notificaciones-prueba-123456")
	hub := NuevoHub(origenPrueba)
	servidor := httptest.NewServer(hub.Handler(tokens))
	defer servidor.Close()

	ana1 := conectar(t, servidor, tokens, 1, "Ana")
	defer ana1.Close(websocket.StatusNormalClosure, "fin de prueba")
	ana2 := conectar(t, servidor, tokens, 1, "Ana")
	bob := conectar(t, servidor, tokens, 2, "Bob")
	defer bob.Close(websocket.StatusNormalClosure, "fin de prueba")
	esperarConexiones(t, hub, 1, 2)
	esperarConexiones(t, hub, 2, 1)

	aviso := aplicacion.Aviso{Tipo: "estado_cambiado", ID: 42, Estado: "en_progreso"}
	hub.Enviar(1, aviso)
	for _, conn := range []*websocket.Conn{ana1, ana2} {
		if recibido := leerAviso(t, conn); recibido != aviso {
			t.Fatalf("aviso recibido %+v; se esperaba %+v", recibido, aviso)
		}
	}
	exigirSinAviso(t, bob)

	if err := ana2.Close(websocket.StatusNormalClosure, "desconectado"); err != nil {
		t.Fatal(err)
	}
	esperarConexiones(t, hub, 1, 1)

	aviso.Estado = "completada"
	hub.Enviar(1, aviso)
	if recibido := leerAviso(t, ana1); recibido != aviso {
		t.Fatalf("aviso recibido %+v; se esperaba %+v", recibido, aviso)
	}
}

func TestHandlerMantieneLaConexionDespuesDelTimeoutHTTP(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-notificaciones-prueba-123456")
	hub := NuevoHub(origenPrueba)
	servidor := httptest.NewUnstartedServer(hub.Handler(tokens))
	servidor.Config.ReadTimeout = 100 * time.Millisecond
	servidor.Config.WriteTimeout = 100 * time.Millisecond
	servidor.Start()
	defer servidor.Close()

	conn := conectar(t, servidor, tokens, 1, "Ana")
	defer conn.Close(websocket.StatusNormalClosure, "fin de prueba")
	esperarConexiones(t, hub, 1, 1)
	time.Sleep(150 * time.Millisecond)

	aviso := aplicacion.Aviso{Tipo: "estado_cambiado", ID: 42, Estado: "en_progreso"}
	hub.Enviar(1, aviso)
	if recibido := leerAviso(t, conn); recibido != aviso {
		t.Fatalf("aviso recibido %+v; se esperaba %+v", recibido, aviso)
	}
}

func TestHubSerializaEnviosConcurrentes(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-notificaciones-prueba-123456")
	hub := NuevoHub(origenPrueba)
	servidor := httptest.NewServer(hub.Handler(tokens))
	defer servidor.Close()

	conn := conectar(t, servidor, tokens, 1, "Ana")
	defer conn.Close(websocket.StatusNormalClosure, "fin de prueba")
	esperarConexiones(t, hub, 1, 1)

	const total = 16
	var wg sync.WaitGroup
	for i := 1; i <= total; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			hub.Enviar(1, aplicacion.Aviso{
				Tipo: "estado_cambiado",
				ID:   uint(id),
			})
		}(i)
	}
	wg.Wait()

	ids := make(map[uint]bool, total)
	for i := 0; i < total; i++ {
		aviso := leerAviso(t, conn)
		ids[aviso.ID] = true
	}
	if len(ids) != total {
		t.Fatalf("se recibieron %d avisos distintos; se esperaban %d", len(ids), total)
	}
}

func conectar(t *testing.T, servidor *httptest.Server, tokens *sesion.Tokens, id uint, nombre string) *websocket.Conn {
	t.Helper()
	token, err := tokens.Emitir(sesion.Usuario{ID: id, Nombre: nombre, Rol: sesion.RolCliente})
	if err != nil {
		t.Fatal(err)
	}

	query := url.Values{"token": []string{token}}
	address := "ws" + strings.TrimPrefix(servidor.URL, "http") + "/ws?" + query.Encode()
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()

	conn, respuesta, err := websocket.Dial(ctx, address, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origenPrueba}},
	})
	if err != nil {
		if respuesta != nil {
			t.Fatalf("no se pudo conectar: %v (HTTP %d)", err, respuesta.StatusCode)
		}
		t.Fatalf("no se pudo conectar: %v", err)
	}
	return conn
}

func leerAviso(t *testing.T, conn *websocket.Conn) aplicacion.Aviso {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()

	_, contenido, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("no se recibió el aviso: %v", err)
	}
	var aviso aplicacion.Aviso
	if err := json.Unmarshal(contenido, &aviso); err != nil {
		t.Fatalf("el aviso no es JSON válido: %v", err)
	}
	return aviso
}

func exigirSinAviso(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelar()

	if _, _, err := conn.Read(ctx); err == nil {
		t.Fatal("se recibió un aviso destinado a otro usuario")
	}
}

func esperarConexiones(t *testing.T, hub *Hub, usuarioID uint, cantidad int) {
	t.Helper()
	limite := time.Now().Add(2 * time.Second)
	for time.Now().Before(limite) {
		hub.mu.RLock()
		actual := len(hub.conexiones[usuarioID])
		hub.mu.RUnlock()
		if actual == cantidad {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("conexiones del usuario %d: se esperaban %d", usuarioID, cantidad)
}
