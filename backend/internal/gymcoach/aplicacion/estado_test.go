package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioEstadoPrueba struct {
	rutina                dominio.Rutina
	actualiza             int
	filasAfectadas        int64
	errorCrear            error
	errorActualizar       error
	forzarConflictoEstado bool
}

type repositorioRutinasPropiasPrueba struct {
	*repositorioEstadoPrueba
	actor   dominio.Actor
	rutinas []dominio.Rutina
}

func (r *repositorioRutinasPropiasPrueba) ListarRutinasPropias(_ context.Context, actor dominio.Actor, _ string) ([]dominio.Rutina, error) {
	r.actor = actor
	return r.rutinas, nil
}

func (*repositorioRutinasPropiasPrueba) CrearRutinaPropia(context.Context, dominio.Actor, *dominio.Rutina) error {
	return nil
}

func (*repositorioRutinasPropiasPrueba) ObtenerRutinaPropia(context.Context, dominio.Actor, uint) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (*repositorioRutinasPropiasPrueba) ActualizarRutinaPropia(context.Context, dominio.Actor, uint, dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (*repositorioRutinasPropiasPrueba) EliminarRutinaPropia(context.Context, dominio.Actor, uint) (int64, error) {
	return 0, nil
}

func (*repositorioRutinasPropiasPrueba) ActualizarEstadoPropia(context.Context, dominio.Actor, uint, string, string) (int64, error) {
	return 0, nil
}

func (*repositorioEstadoPrueba) ListarRutinas(context.Context, string, uint) ([]dominio.Rutina, error) {
	return nil, nil
}

func (r *repositorioEstadoPrueba) CrearRutina(_ context.Context, rutina *dominio.Rutina) error {
	if r.errorCrear != nil {
		return r.errorCrear
	}
	rutina.ID = 77
	return nil
}

func (r *repositorioEstadoPrueba) ObtenerRutina(context.Context, uint) (dominio.Rutina, error) {
	return r.rutina, nil
}

func (r *repositorioEstadoPrueba) ActualizarEstado(_ context.Context, _ uint, actual, nuevo string) (int64, error) {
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

func (r *repositorioEstadoPrueba) ObtenerRutinaConCliente(context.Context, uint) (dominio.Rutina, error) {
	return r.rutina, nil
}

func (*repositorioEstadoPrueba) ActualizarRutina(context.Context, uint, dominio.Rutina) (dominio.Rutina, error) {
	return dominio.Rutina{}, nil
}

func (*repositorioEstadoPrueba) EliminarRutina(context.Context, uint) (int64, error) {
	return 0, nil
}

type avisadorEstadoPrueba struct {
	destinatario uint
	avisos       []Aviso
}

func (a *avisadorEstadoPrueba) Enviar(clienteID uint, aviso Aviso) {
	a.destinatario = clienteID
	a.avisos = append(a.avisos, aviso)
}

func TestCambiarEstadoAvisaAlClienteDuenio(t *testing.T) {
	repo := &repositorioEstadoPrueba{rutina: dominio.Rutina{
		ID:        42,
		Estado:    "pendiente",
		ClienteID: 8,
		Cliente:   dominio.Cliente{Nombre: "Ana"},
	}}
	servicio := NuevoServicioRutinas(repo)
	avisador := &avisadorEstadoPrueba{}
	servicio.AvisarCon(avisador)

	_, err := servicio.Cambiar(context.Background(), 42, "completada")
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

	rutina, err := servicio.Cambiar(context.Background(), 42, "en_progreso")
	if err != nil {
		t.Fatalf("la transición válida falló: %v", err)
	}
	if rutina.Estado != "en_progreso" || repo.actualiza != 1 {
		t.Fatalf("resultado inesperado: estado=%q escrituras=%d", rutina.Estado, repo.actualiza)
	}
	if avisador.destinatario != 8 || len(avisador.avisos) != 1 {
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

	_, err := servicio.Cambiar(context.Background(), 1, "pausada")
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

	_, err := servicio.Cambiar(context.Background(), 1, "en_progreso")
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

	_, err := servicio.Cambiar(context.Background(), 1, "en_progreso")
	if err == nil {
		t.Fatal("se esperaba el error de escritura")
	}
	if len(avisador.avisos) != 0 {
		t.Fatal("un fallo de escritura no debe enviar avisos")
	}
}

type avisadorCreacionPrueba struct {
	entrenadorID uint
	excluir      string
	avisos       []Aviso
}

func (a *avisadorCreacionPrueba) AvisarCreacion(entrenadorID uint, excluir string, aviso Aviso) {
	a.entrenadorID = entrenadorID
	a.excluir = excluir
	a.avisos = append(a.avisos, aviso)
}

func TestCrearRutinaAvisaCreacionSoloSiSeGuardo(t *testing.T) {
	entrada := RutinaEntrada{
		Titulo:      "Fuerza base",
		Descripcion: "Sesión inicial",
		DiasSemana:  3,
		ClienteID:   1,
	}

	repoFallo := &repositorioEstadoPrueba{errorCrear: dominio.ErrClienteInvalido}
	servicioFallo := NuevoServicioRutinas(repoFallo)
	avisadorFallo := &avisadorCreacionPrueba{}
	servicioFallo.AvisarCreacionCon(avisadorFallo)

	if _, err := servicioFallo.Crear(context.Background(), entrada, "luis", 3); !errors.Is(err, dominio.ErrClienteInvalido) {
		t.Fatalf("se esperaba ErrClienteInvalido; llegó %v", err)
	}
	if len(avisadorFallo.avisos) != 0 {
		t.Fatal("un fallo al crear no debe enviar avisos")
	}

	repoOK := &repositorioEstadoPrueba{}
	servicioOK := NuevoServicioRutinas(repoOK)
	avisadorOK := &avisadorCreacionPrueba{}
	servicioOK.AvisarCreacionCon(avisadorOK)

	creada, err := servicioOK.Crear(context.Background(), entrada, "luis", 3)
	if err != nil {
		t.Fatalf("no se esperaba error al crear: %v", err)
	}
	if creada.ID != 77 || len(avisadorOK.avisos) != 1 {
		t.Fatalf("resultado inesperado al crear: id=%d avisos=%d", creada.ID, len(avisadorOK.avisos))
	}
	if avisadorOK.excluir != "luis" {
		t.Fatalf("se esperaba excluir=\"luis\"; llegó %q", avisadorOK.excluir)
	}
	if avisadorOK.entrenadorID != 3 {
		t.Fatalf("se esperaba entrenador_id=3; llegó %d", avisadorOK.entrenadorID)
	}
	aviso := avisadorOK.avisos[0]
	if aviso.Tipo != "rutina_nueva" || aviso.ID != 77 || aviso.Estado != "pendiente" {
		t.Fatalf("aviso de creación inesperado: %+v", aviso)
	}
}

func TestListarRutinasPropiasPermiteAlClienteAutenticado(t *testing.T) {
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolCliente, ClienteID: 12}
	repo := &repositorioRutinasPropiasPrueba{
		repositorioEstadoPrueba: &repositorioEstadoPrueba{},
		rutinas:                 []dominio.Rutina{{BaseModel: dominio.BaseModel{ID: 9}, Titulo: "Fuerza"}},
	}

	rutinas, err := NuevoServicioRutinas(repo).ListarPropias(context.Background(), actor, "")
	if err != nil {
		t.Fatalf("el cliente autenticado debe poder listar sus rutinas: %v", err)
	}
	if repo.actor != actor || len(rutinas) != 1 || rutinas[0].ID != 9 {
		t.Fatalf("identidad o rutinas inesperadas: actor=%+v rutinas=%+v", repo.actor, rutinas)
	}
}
