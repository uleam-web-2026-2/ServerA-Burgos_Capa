package sesion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestTokensEmitirYLeer(t *testing.T) {
	tokens := NuevosTokens("secreto-de-prueba-muy-seguro-123456")
	entrenadorID := uint(4)
	usuario := Usuario{ID: 10, Nombre: "carlos", Rol: RolEntrenador, EntrenadorID: &entrenadorID}

	tokenStr, err := tokens.Emitir(usuario)
	if err != nil {
		t.Fatalf("error al emitir token: %v", err)
	}

	sesion, err := tokens.Leer(tokenStr)
	if err != nil {
		t.Fatalf("error al leer token válido: %v", err)
	}

	if sesion.UsuarioID != usuario.ID || sesion.Nombre != usuario.Nombre || sesion.Rol != usuario.Rol ||
		sesion.EntrenadorID != entrenadorID {
		t.Fatalf("los datos de sesión no coinciden: obtenido %+v, esperado %+v", sesion, usuario)
	}
}

func TestTokensConFirmaInvalida(t *testing.T) {
	tokensA := NuevosTokens("secreto-A-12345678901234567890")
	tokensB := NuevosTokens("secreto-B-12345678901234567890")

	clienteID := uint(1)
	tokenStr, err := tokensA.Emitir(Usuario{ID: 1, Nombre: "ana", Rol: RolCliente, ClienteID: &clienteID})
	if err != nil {
		t.Fatalf("error al emitir token: %v", err)
	}

	_, err = tokensB.Leer(tokenStr)
	if err == nil {
		t.Fatal("se esperaba error al validar token firmado con otra clave")
	}
}

func TestTokensRechazanPerfilAusenteOCruzado(t *testing.T) {
	tokens := NuevosTokens("secreto-perfil-12345678901234567890")
	clienteID, entrenadorID := uint(1), uint(2)
	casos := []Usuario{
		{ID: 1, Nombre: "ana", Rol: RolCliente},
		{ID: 2, Nombre: "luis", Rol: RolEntrenador},
		{ID: 3, Nombre: "ana", Rol: RolCliente, ClienteID: &clienteID, EntrenadorID: &entrenadorID},
		{ID: 4, Nombre: "luis", Rol: RolEntrenador, ClienteID: &clienteID, EntrenadorID: &entrenadorID},
	}
	for _, usuario := range casos {
		if _, err := tokens.Emitir(usuario); err == nil {
			t.Fatalf("no debía emitir token sin perfil coherente: %+v", usuario)
		}
	}
}

func TestGuardiaAutenticar(t *testing.T) {
	tokens := NuevosTokens("secreto-guardia-1234567890123456")
	handlerFinal := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := De(r)
		if !ok {
			t.Error("se esperaba sesión en contexto pero no se encontró")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(s.Nombre))
	})

	middleware := tokens.Autenticar(handlerFinal)

	casos := []struct {
		nombre     string
		authHeader string
		codigo     int
	}{
		{"sin cabecera", "", http.StatusUnauthorized},
		{"sin prefijo Bearer", "Token abcdef", http.StatusUnauthorized},
		{"token basura", "Bearer token-invalido-o-roto", http.StatusUnauthorized},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ruta-protegida", nil)
			if c.authHeader != "" {
				req.Header.Set("Authorization", c.authHeader)
			}
			rec := httptest.NewRecorder()
			middleware.ServeHTTP(rec, req)

			if rec.Code != c.codigo {
				t.Fatalf("se esperaba código %d y llegó %d con cuerpo %s", c.codigo, rec.Code, rec.Body.String())
			}
		})
	}

	// Caso exitoso con token real
	clienteID := uint(1)
	tokenValido, err := tokens.Emitir(Usuario{ID: 1, Nombre: "ana", Rol: RolCliente, ClienteID: &clienteID})
	if err != nil {
		t.Fatalf("error emitiendo token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ruta-protegida", nil)
	req.Header.Set("Authorization", "Bearer "+tokenValido)
	rec := httptest.NewRecorder()
	middleware.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 con token válido y llegó %d", rec.Code)
	}
	if rec.Body.String() != "ana" {
		t.Fatalf("se esperaba cuerpo 'ana' y llegó '%s'", rec.Body.String())
	}
}

func TestGuardiaSoloRol(t *testing.T) {
	handlerFinal := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	guardiaEntrenador := SoloRol(RolEntrenador)(handlerFinal)

	// Petición con rol entrenador -> 200 OK
	reqValido := httptest.NewRequest(http.MethodGet, "/solo-entrenador", nil)
	ctxValido := context.WithValue(reqValido.Context(), clave{}, Sesion{UsuarioID: 1, Nombre: "luis", Rol: RolEntrenador})
	recValido := httptest.NewRecorder()
	guardiaEntrenador.ServeHTTP(recValido, reqValido.WithContext(ctxValido))

	if recValido.Code != http.StatusOK {
		t.Fatalf("se esperaba 200 para entrenador y llegó %d", recValido.Code)
	}

	// Petición con rol cliente -> 403 Forbidden
	reqCliente := httptest.NewRequest(http.MethodGet, "/solo-entrenador", nil)
	ctxCliente := context.WithValue(reqCliente.Context(), clave{}, Sesion{UsuarioID: 2, Nombre: "ana", Rol: RolCliente})
	recCliente := httptest.NewRecorder()
	guardiaEntrenador.ServeHTTP(recCliente, reqCliente.WithContext(ctxCliente))

	if recCliente.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 para cliente en ruta de entrenador y llegó %d", recCliente.Code)
	}

	// Petición sin contexto de sesión -> 403 Forbidden
	reqSinSesion := httptest.NewRequest(http.MethodGet, "/solo-entrenador", nil)
	recSinSesion := httptest.NewRecorder()
	guardiaEntrenador.ServeHTTP(recSinSesion, reqSinSesion)

	if recSinSesion.Code != http.StatusForbidden {
		t.Fatalf("se esperaba 403 sin sesión y llegó %d", recSinSesion.Code)
	}
}

func TestLoginJSONInvalidoResponde400(t *testing.T) {
	manejador := &Manejador{Tokens: NuevosTokens("clave")}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{usuario: "invalido"`))
	rec := httptest.NewRecorder()

	manejador.Login(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("se esperaba 400 para JSON roto en login y llegó %d", rec.Code)
	}
}

func TestLoginRechazaCuerpoJSONExcesivo(t *testing.T) {
	manejador := &Manejador{Tokens: NuevosTokens("clave")}
	cuerpo := `{"usuario":"ana","clave":"` + strings.Repeat("x", 1<<20) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(cuerpo))
	rec := httptest.NewRecorder()

	manejador.Login(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("se esperaba 413 para un cuerpo excesivo y llegó %d", rec.Code)
	}
}

type repositorioUsuariosPrueba struct {
	usuario Usuario
	err     error
}

func (r *repositorioUsuariosPrueba) BuscarPorNombre(context.Context, string) (Usuario, error) {
	return r.usuario, r.err
}

func TestLoginConRepositorioFalso(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("ana-2026"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("error generando hash de prueba: %v", err)
	}
	clienteID := uint(1)
	repo := &repositorioUsuariosPrueba{
		usuario: Usuario{ID: 1, Nombre: "ana", Rol: RolCliente, ClienteID: &clienteID, ClaveHash: string(hash)},
	}
	manejador := &Manejador{Repositorio: repo, Tokens: NuevosTokens("clave-secreta-de-prueba")}

	reqOK := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"usuario":"ana","clave":"ana-2026"}`))
	recOK := httptest.NewRecorder()
	manejador.Login(recOK, reqOK)
	if recOK.Code != http.StatusOK || !strings.Contains(recOK.Body.String(), `"token"`) {
		t.Fatalf("se esperaba 200 con token, llegó %d (%s)", recOK.Code, recOK.Body.String())
	}

	reqMal := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"usuario":"ana","clave":"incorrecta"}`))
	recMal := httptest.NewRecorder()
	manejador.Login(recMal, reqMal)
	if recMal.Code != http.StatusUnauthorized {
		t.Fatalf("se esperaba 401 con clave incorrecta, llegó %d", recMal.Code)
	}
}
