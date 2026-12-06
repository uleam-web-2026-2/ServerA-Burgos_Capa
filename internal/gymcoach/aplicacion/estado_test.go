package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioEstadoPrueba struct {
	rutina                dominio.Rutina
	consultas             int
	actualiza             int
	filasAfectadas        int64
	errorActualizar       error
	forzarConflictoEstado bool
}

func (r *repositorioEstadoPrueba) ListarRutinasPropias(context.Context, dominio.Actor, string) ([]dominio.Rutina, error) {
	r.consultas++
	return nil, nil
}

func (r *repositorioEstadoPrueba) CrearRutinaPropia(context.Context, dominio.Actor, *dominio.Rutina) error {
	r.consultas++
	return nil
}

func (r *repositorioEstadoPrueba) ObtenerRutinaPropia(context.Context, dominio.Actor, uint) (dominio.Rutina, error) {
	r.consultas++
	return r.rutina, nil
}

func (r *repositorioEstadoPrueba) ActualizarEstadoPropia(_ context.Context, _ dominio.Actor, _ uint, actual, nuevo string) (int64, error) {
	r.actualiza++
	if r.errorActualizar != nil {
		return 0, r.errorActualizar
	}
	if r.forzarConflictoEstado {
		return 0, nil
	}
	if r.rutina.Estado != actual {
		return 0, nil
	}
	r.rutina.Estado = nuevo
	if r.filasAfectadas != 0 {
		return r.filasAfectadas, nil
	}
	return 1, nil
}

func (r *repositorioEstadoPrueba) ActualizarRutinaPropia(context.Context, dominio.Actor, uint, dominio.Rutina) (dominio.Rutina, error) {
	r.consultas++
	return dominio.Rutina{}, nil
}

func (r *repositorioEstadoPrueba) EliminarRutinaPropia(context.Context, dominio.Actor, uint) (int64, error) {
	r.consultas++
	return 0, nil
}

type avisadorEstadoPrueba struct {
	destinatario uint
	avisos       []Aviso
}

func (a *avisadorEstadoPrueba) Enviar(usuarioID uint, aviso Aviso) {
	a.destinatario = usuarioID
	a.avisos = append(a.avisos, aviso)
}

func TestCambiarEstadoAvisaAlClienteDuenio(t *testing.T) {
	repo := &repositorioEstadoPrueba{rutina: dominio.Rutina{
		ID:      42,
		Estado:  "pendiente",
		Cliente: dominio.Cliente{Nombre: "Ana"},
	}}
	servicio := NuevoServicioRutinas(repo)
	avisador := &avisadorEstadoPrueba{}
	servicio.AvisarCon(avisador)

	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente}
	_, err := servicio.Cambiar(context.Background(), actor, 42, "completada")
	var prohibida *TransicionProhibidaError
	if !errors.As(err, &prohibida) {
		t.Fatalf("se esperaba transición prohibida; llegó %v", err)
	}
	if repo.actualiza != 0 {
		t.Fatal("una transición prohibida no debe llegar al repositorio de escritura")
	}
	if len(avisador.avisos) != 0 {
		t.Fatal("una transición prohibida no debe enviar avisos")
	}

	rutina, err := servicio.Cambiar(context.Background(), actor, 42, "en_progreso")
	if err != nil {
		t.Fatalf("la transición válida falló: %v", err)
	}
	if rutina.Estado != "en_progreso" || repo.actualiza != 1 {
		t.Fatalf("resultado inesperado: estado=%q escrituras=%d", rutina.Estado, repo.actualiza)
	}
	if avisador.destinatario != actor.UsuarioID || len(avisador.avisos) != 1 {
		t.Fatalf("destinatario/avisos inesperados: %d, %d", avisador.destinatario, len(avisador.avisos))
	}
	aviso := avisador.avisos[0]
	if aviso.Tipo != "estado_cambiado" || aviso.ID != 42 || aviso.Estado != "en_progreso" {
		t.Fatalf("contenido de aviso inesperado: %+v", aviso)
	}
}

func TestCambiarEstadoRechazaEstadoInvalidoAntesDeConsultar(t *testing.T) {
	repo := &repositorioEstadoPrueba{}
	servicio := NuevoServicioRutinas(repo)

	_, err := servicio.Cambiar(context.Background(), dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente}, 1, "pausada")
	if !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("se esperaba ErrEstadoInvalido; llegó %v", err)
	}
	if repo.actualiza != 0 {
		t.Fatal("el estado inválido no debe generar escrituras")
	}
}

func TestCambiarEstadoNoAvisaSiNoSeActualizo(t *testing.T) {
	repo := &repositorioEstadoPrueba{
		rutina: dominio.Rutina{
			Estado:  "pendiente",
			Cliente: dominio.Cliente{Nombre: "Ana"},
		},
		forzarConflictoEstado: true,
	}
	servicio := NuevoServicioRutinas(repo)
	avisador := &avisadorEstadoPrueba{}
	servicio.AvisarCon(avisador)

	_, err := servicio.Cambiar(context.Background(), dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente}, 1, "en_progreso")
	if !errors.Is(err, dominio.ErrEstadoModificado) {
		t.Fatalf("se esperaba ErrEstadoModificado; llegó %v", err)
	}
	if len(avisador.avisos) != 0 {
		t.Fatal("un estado que no se actualizó no debe enviar avisos")
	}
}

func TestCambiarEstadoNoAvisaSiFallaLaEscritura(t *testing.T) {
	repo := &repositorioEstadoPrueba{
		rutina: dominio.Rutina{
			Estado:  "pendiente",
			Cliente: dominio.Cliente{Nombre: "Ana"},
		},
		errorActualizar: errors.New("fallo de base de datos"),
	}
	servicio := NuevoServicioRutinas(repo)
	avisador := &avisadorEstadoPrueba{}
	servicio.AvisarCon(avisador)

	_, err := servicio.Cambiar(context.Background(), dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente}, 1, "en_progreso")
	if err == nil {
		t.Fatal("se esperaba el error de escritura")
	}
	if len(avisador.avisos) != 0 {
		t.Fatal("un fallo de escritura no debe enviar avisos")
	}
}

func TestServicioRutinasRechazaRolIncorrectoAntesDelRepositorio(t *testing.T) {
	repo := &repositorioEstadoPrueba{}
	servicio := NuevoServicioRutinas(repo)

	_, err := servicio.Cambiar(context.Background(), dominio.Actor{
		UsuarioID: 8,
		Rol:       dominio.RolEntrenador,
	}, 42, "en_progreso")
	if !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado; llegó %v", err)
	}
	if repo.consultas != 0 {
		t.Fatalf("el servicio no debe consultar el repositorio para el rol incorrecto; consultas=%d", repo.consultas)
	}

	_, err = servicio.Obtener(context.Background(), dominio.Actor{
		Rol: dominio.RolCliente,
	}, 42)
	if !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba ErrPermisoDenegado para una sesión sin usuario; llegó %v", err)
	}
	if repo.consultas != 0 {
		t.Fatalf("el servicio no debe consultar el repositorio sin un usuario autenticado; consultas=%d", repo.consultas)
	}
}
