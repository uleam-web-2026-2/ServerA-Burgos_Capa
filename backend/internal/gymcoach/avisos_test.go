package gymcoach

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

const origenPermitidoPrueba = "http://localhost:5173"

type ticketMemoria struct {
	valor []byte
	vence time.Time
}

type almacenTicketsMemoria struct {
	mu      sync.Mutex
	tickets map[string]ticketMemoria
}

func nuevoAlmacenTicketsMemoria() *almacenTicketsMemoria {
	return &almacenTicketsMemoria{tickets: make(map[string]ticketMemoria)}
}

func (a *almacenTicketsMemoria) Guardar(_ context.Context, clave string, valor []byte, ttl time.Duration) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if actual, ok := a.tickets[clave]; ok && time.Now().Before(actual.vence) {
		return ErrTicketYaExiste
	}
	a.tickets[clave] = ticketMemoria{
		valor: append([]byte(nil), valor...),
		vence: time.Now().Add(ttl),
	}
	return nil
}

func (a *almacenTicketsMemoria) Consumir(_ context.Context, clave string) ([]byte, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	actual, ok := a.tickets[clave]
	delete(a.tickets, clave)
	if !ok || !time.Now().Before(actual.vence) {
		return nil, ErrTicketNoEncontrado
	}
	return append([]byte(nil), actual.valor...), nil
}

func emitirTokenPrueba(t *testing.T, id uint, nombre, rol string) string {
	t.Helper()
	perfilID := id
	return emitirTokenPerfilPrueba(t, id, nombre, rol, perfilID)
}

func emitirTokenPerfilPrueba(t *testing.T, id uint, nombre, rol string, perfilID uint) string {
	t.Helper()
	usuario := sesion.Usuario{ID: id, Nombre: nombre, Rol: rol}
	if rol == sesion.RolCliente {
		usuario.ClienteID = &perfilID
	} else if rol == sesion.RolEntrenador {
		usuario.EntrenadorID = &perfilID
	}
	token, err := tokensDePrueba.Emitir(usuario)
	if err != nil {
		t.Fatalf("no se pudo emitir el token de prueba: %v", err)
	}
	return token
}

func servidorWebSocketPrueba(t *testing.T, timeout time.Duration) (*Avisos, *httptest.Server) {
	t.Helper()
	avisos := NuevosAvisos(origenPermitidoPrueba, nuevoAlmacenTicketsMemoria())
	r := chi.NewRouter()
	r.Group(func(httpRutas chi.Router) {
		if timeout > 0 {
			httpRutas.Use(middleware.Timeout(timeout))
		}
		(&Manejador{}).Rutas(httpRutas, tokensDePrueba)
		httpRutas.With(tokensDePrueba.Autenticar).Post("/ws/ticket", avisos.EmitirTicket)
	})
	r.Get("/ws", avisos.Conectar)

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return avisos, srv
}

func solicitarTicketWSPrueba(t *testing.T, baseURL, token, origen string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/ws/ticket", nil)
	if err != nil {
		t.Fatalf("no se pudo crear la solicitud de ticket: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Origin", origen)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("no se pudo solicitar el ticket WebSocket: %v", err)
	}
	defer res.Body.Close()
	var cuerpo struct {
		Datos struct {
			Ticket string `json:"ticket"`
		} `json:"datos"`
	}
	if err := json.NewDecoder(res.Body).Decode(&cuerpo); err != nil {
		t.Fatalf("no se pudo leer el ticket WebSocket: %v", err)
	}
	if res.StatusCode != http.StatusCreated || cuerpo.Datos.Ticket == "" {
		t.Fatalf("respuesta de ticket inesperada: estado=%d cuerpo=%+v", res.StatusCode, cuerpo)
	}
	return cuerpo.Datos.Ticket
}

func abrirTicketWSPrueba(baseURL, ticket, origen string) (*websocket.Conn, *http.Response, error) {
	wsURL := "ws" + strings.TrimPrefix(baseURL, "http") + "/ws?ticket=" + ticket
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return websocket.Dial(ctx, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{origen}},
	})
}

func conectarWSPrueba(t *testing.T, baseURL, token, origen string) *websocket.Conn {
	t.Helper()
	ticket := solicitarTicketWSPrueba(t, baseURL, token, origen)
	conn, _, err := abrirTicketWSPrueba(baseURL, ticket, origen)
	if err != nil {
		t.Fatalf("no se pudo abrir WebSocket para %q: %v", origen, err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func leerAvisosAsync(conn *websocket.Conn) <-chan aplicacion.Aviso {
	ch := make(chan aplicacion.Aviso, 8)
	go func() {
		defer close(ch)
		for {
			var aviso aplicacion.Aviso
			if err := wsjson.Read(context.Background(), conn, &aviso); err != nil {
				return
			}
			ch <- aviso
		}
	}()
	return ch
}

func esperarAvisoCanal(t *testing.T, ch <-chan aplicacion.Aviso, plazo time.Duration) aplicacion.Aviso {
	t.Helper()
	select {
	case aviso, ok := <-ch:
		if !ok {
			t.Fatal("la conexión WebSocket se cerró antes de recibir el aviso")
		}
		return aviso
	case <-time.After(plazo):
		t.Fatalf("no llegó ningún aviso en %s", plazo)
		return aplicacion.Aviso{}
	}
}

func confirmarSinAvisoCanal(t *testing.T, ch <-chan aplicacion.Aviso, espera time.Duration) {
	t.Helper()
	select {
	case aviso, ok := <-ch:
		if ok {
			t.Fatalf("no debía llegar aviso, pero llegó: %+v", aviso)
		}
	case <-time.After(espera):
	}
}

func esperarAviso(t *testing.T, conn *websocket.Conn, plazo time.Duration) aplicacion.Aviso {
	t.Helper()
	return esperarAvisoCanal(t, leerAvisosAsync(conn), plazo)
}

func confirmarSinAviso(t *testing.T, conn *websocket.Conn, espera time.Duration) {
	t.Helper()
	confirmarSinAvisoCanal(t, leerAvisosAsync(conn), espera)
}

func TestWebSocketSinTicketResponde401(t *testing.T) {
	_, srv := servidorWebSocketPrueba(t, 0)

	for _, ruta := range []string{"/ws", "/ws?ticket=no-valido"} {
		req, err := http.NewRequest(http.MethodGet, srv.URL+ruta, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", origenPermitidoPrueba)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("falló la petición a %s: %v", ruta, err)
		}
		var cuerpo struct {
			OK    bool `json:"ok"`
			Error struct {
				Codigo string `json:"codigo"`
			} `json:"error"`
		}
		_ = json.NewDecoder(res.Body).Decode(&cuerpo)
		_ = res.Body.Close()

		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s: esperado 401, obtenido %d", ruta, res.StatusCode)
		}
		if cuerpo.OK || cuerpo.Error.Codigo != "ticket_invalido" {
			t.Fatalf("%s: se esperaba código ticket_invalido; llegó %+v", ruta, cuerpo)
		}
	}
}

func TestEmisionTicketWebSocketRequiereSesion(t *testing.T) {
	_, srv := servidorWebSocketPrueba(t, 0)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/ws/ticket", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", origenPermitidoPrueba)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin sesión se esperaba 401, se recibió %d", res.StatusCode)
	}
}

func TestWebSocketOtroOrigenResponde403(t *testing.T) {
	_, srv := servidorWebSocketPrueba(t, 0)
	token := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)
	ticket := solicitarTicketWSPrueba(t, srv.URL, token, origenPermitidoPrueba)
	conn, res, err := abrirTicketWSPrueba(srv.URL, ticket, "http://malo.example")
	if err == nil {
		_ = conn.CloseNow()
		t.Fatal("se esperaba rechazo 403 para origen no autorizado")
	}
	if res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("esperado 403, obtenido %v (err=%v)", res, err)
	}
	conn, _, err = abrirTicketWSPrueba(srv.URL, ticket, origenPermitidoPrueba)
	if err != nil {
		t.Fatalf("un origen rechazado no debe consumir el ticket: %v", err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
}

func TestWebSocketTicketSoloSePuedeUsarUnaVez(t *testing.T) {
	_, srv := servidorWebSocketPrueba(t, 0)
	token := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)
	ticket := solicitarTicketWSPrueba(t, srv.URL, token, origenPermitidoPrueba)

	conn, _, err := abrirTicketWSPrueba(srv.URL, ticket, origenPermitidoPrueba)
	if err != nil {
		t.Fatalf("el primer uso del ticket debía conectar: %v", err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })

	replay, res, err := abrirTicketWSPrueba(srv.URL, ticket, origenPermitidoPrueba)
	if err == nil {
		_ = replay.CloseNow()
		t.Fatal("el segundo uso del ticket debía rechazarse")
	}
	if res == nil || res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("el replay debía responder 401, se recibió %v (err=%v)", res, err)
	}
}

func TestWebSocketAvisoLlegaSoloAlDuenio(t *testing.T) {
	avisos, srv := servidorWebSocketPrueba(t, 0)
	tokenDaniela := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)
	tokenLuisMera := emitirTokenPrueba(t, 4, "Luis Mera", sesion.RolCliente)

	connDaniela := conectarWSPrueba(t, srv.URL, tokenDaniela, origenPermitidoPrueba)
	connLuisMera := conectarWSPrueba(t, srv.URL, tokenLuisMera, origenPermitidoPrueba)

	avisos.Enviar(3, aplicacion.Aviso{
		Tipo:   "estado_cambiado",
		ID:     15,
		Estado: "en_progreso",
	})

	aviso := esperarAviso(t, connDaniela, time.Second)
	if aviso.Tipo != "estado_cambiado" || aviso.ID != 15 || aviso.Estado != "en_progreso" {
		t.Fatalf("aviso inesperado para Daniela Vera: %+v", aviso)
	}
	confirmarSinAviso(t, connLuisMera, 300*time.Millisecond)
}

func TestWebSocketVariasConexionesDesconexionYTimeout(t *testing.T) {
	avisos, srv := servidorWebSocketPrueba(t, 60*time.Millisecond)
	tokenDaniela := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)

	conn1 := conectarWSPrueba(t, srv.URL, tokenDaniela, origenPermitidoPrueba)
	conn2 := conectarWSPrueba(t, srv.URL, tokenDaniela, origenPermitidoPrueba)
	ch1 := leerAvisosAsync(conn1)
	ch2 := leerAvisosAsync(conn2)

	// Supera el middleware.Timeout para comprobar que CloseRead(context.Background()) mantiene el socket abierto.
	time.Sleep(120 * time.Millisecond)

	avisos.Enviar(3, aplicacion.Aviso{Tipo: "estado_cambiado", ID: 1, Estado: "en_progreso"})
	if got := esperarAvisoCanal(t, ch1, time.Second); got.ID != 1 {
		t.Fatalf("conn1 recibió aviso inesperado: %+v", got)
	}
	if got := esperarAvisoCanal(t, ch2, time.Second); got.ID != 1 {
		t.Fatalf("conn2 recibió aviso inesperado: %+v", got)
	}

	_ = conn1.Close(websocket.StatusNormalClosure, "cierre")
	time.Sleep(40 * time.Millisecond)

	avisos.Enviar(3, aplicacion.Aviso{Tipo: "estado_cambiado", ID: 2, Estado: "completada"})
	if got := esperarAvisoCanal(t, ch2, time.Second); got.ID != 2 {
		t.Fatalf("conn2 tras desconexión de conn1 recibió aviso inesperado: %+v", got)
	}
}

func TestWebSocketConcurrencia(t *testing.T) {
	avisos, srv := servidorWebSocketPrueba(t, 0)
	tokenDaniela := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)
	tokenLuisMera := emitirTokenPrueba(t, 4, "Luis Mera", sesion.RolCliente)

	connDaniela := conectarWSPrueba(t, srv.URL, tokenDaniela, origenPermitidoPrueba)
	connLuisMera := conectarWSPrueba(t, srv.URL, tokenLuisMera, origenPermitidoPrueba)
	chDaniela := leerAvisosAsync(connDaniela)
	chLuisMera := leerAvisosAsync(connLuisMera)

	const total = 6
	var wg sync.WaitGroup
	for i := 1; i <= total; i++ {
		wg.Add(1)
		go func(id uint) {
			defer wg.Done()
			avisos.Enviar(3, aplicacion.Aviso{Tipo: "estado_cambiado", ID: id, Estado: "en_progreso"})
		}(uint(i))
	}
	wg.Wait()

	recibidos := make(map[uint]bool, total)
	for i := 0; i < total; i++ {
		av := esperarAvisoCanal(t, chDaniela, time.Second)
		recibidos[av.ID] = true
	}
	if len(recibidos) != total {
		t.Fatalf("se esperaban %d avisos distintos; llegaron %d", total, len(recibidos))
	}
	confirmarSinAvisoCanal(t, chLuisMera, 200*time.Millisecond)
}

type repoRetoPrueba struct {
	rutina dominio.Rutina
}

func (*repoRetoPrueba) ListarRutinas(context.Context, string, uint) ([]dominio.Rutina, error) {
	return nil, nil
}

func (r *repoRetoPrueba) CrearRutina(_ context.Context, rutina *dominio.Rutina) error {
	rutina.ID = 91
	r.rutina = *rutina
	r.rutina.Cliente = dominio.Cliente{ID: 3, Nombre: "Daniela Vera"}
	return nil
}

func (r *repoRetoPrueba) ObtenerRutina(context.Context, uint) (dominio.Rutina, error) {
	return r.rutina, nil
}

func (r *repoRetoPrueba) ObtenerRutinaConCliente(context.Context, uint) (dominio.Rutina, error) {
	return r.rutina, nil
}

func (*repoRetoPrueba) ActualizarRutina(context.Context, uint, dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (*repoRetoPrueba) EliminarRutina(context.Context, uint) (int64, error) {
	return 0, nil
}

func (r *repoRetoPrueba) ActualizarEstado(_ context.Context, _ uint, actual, nuevo string) (int64, error) {
	if r.rutina.Estado != actual {
		return 0, nil
	}
	r.rutina.Estado = nuevo
	return 1, nil
}

func TestRetoAvisaSoloAlEntrenadorResponsableSinAvisarAlClienteNiCreador(t *testing.T) {
	avisos, srv := servidorWebSocketPrueba(t, 0)
	servicio := aplicacion.NuevoServicioRutinas(&repoRetoPrueba{})
	servicio.AvisarCon(avisos)
	servicio.AvisarCreacionCon(avisos)

	tokenEntrenador1 := emitirTokenPrueba(t, 2, "luis", sesion.RolEntrenador)
	tokenOtraCuentaEntrenador1 := emitirTokenPerfilPrueba(t, 7, "luis-secundario", sesion.RolEntrenador, 2)
	tokenEntrenador2 := emitirTokenPrueba(t, 5, "carla", sesion.RolEntrenador)
	tokenEntrenador3 := emitirTokenPrueba(t, 6, "marco", sesion.RolEntrenador)
	tokenCliente := emitirTokenPrueba(t, 3, "Daniela Vera", sesion.RolCliente)

	connLuis := conectarWSPrueba(t, srv.URL, tokenEntrenador1, origenPermitidoPrueba)
	connLuisSecundario := conectarWSPrueba(t, srv.URL, tokenOtraCuentaEntrenador1, origenPermitidoPrueba)
	connCarla := conectarWSPrueba(t, srv.URL, tokenEntrenador2, origenPermitidoPrueba)
	connMarco := conectarWSPrueba(t, srv.URL, tokenEntrenador3, origenPermitidoPrueba)
	connDaniela := conectarWSPrueba(t, srv.URL, tokenCliente, origenPermitidoPrueba)

	chLuis := leerAvisosAsync(connLuis)
	chLuisSecundario := leerAvisosAsync(connLuisSecundario)
	chCarla := leerAvisosAsync(connCarla)
	chMarco := leerAvisosAsync(connMarco)
	chDaniela := leerAvisosAsync(connDaniela)

	_, err := servicio.Crear(context.Background(), aplicacion.RutinaEntrada{
		Titulo:      "Fuerza nueva",
		Descripcion: "Plan semanal",
		DiasSemana:  3,
		ClienteID:   3,
	}, "luis", 2)
	if err != nil {
		t.Fatalf("no se esperaba error al crear rutina: %v", err)
	}

	// La segunda cuenta del mismo entrenador recibe el aviso; otros entrenadores no.
	aviso := esperarAvisoCanal(t, chLuisSecundario, time.Second)
	if aviso.Tipo != "rutina_nueva" || aviso.ID != 91 || aviso.Estado != "pendiente" {
		t.Fatalf("aviso inesperado para otra cuenta del entrenador: %+v", aviso)
	}
	confirmarSinAvisoCanal(t, chLuis, 250*time.Millisecond)
	confirmarSinAvisoCanal(t, chCarla, 250*time.Millisecond)
	confirmarSinAvisoCanal(t, chMarco, 250*time.Millisecond)
	confirmarSinAvisoCanal(t, chDaniela, 250*time.Millisecond)

	// El aviso del punto 1 sigue llegando solo al cliente dueño al cambiar estado.
	if _, err := servicio.Cambiar(context.Background(), 91, "en_progreso"); err != nil {
		t.Fatalf("error al cambiar estado: %v", err)
	}
	avisoDuenio := esperarAvisoCanal(t, chDaniela, time.Second)
	if avisoDuenio.Tipo != "estado_cambiado" || avisoDuenio.ID != 91 || avisoDuenio.Estado != "en_progreso" {
		t.Fatalf("aviso de estado inesperado para Daniela Vera: %+v", avisoDuenio)
	}
	confirmarSinAvisoCanal(t, chCarla, 250*time.Millisecond)
}
