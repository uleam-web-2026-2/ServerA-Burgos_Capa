package aplicacion

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioClientesPrueba struct {
	existeEntrenador bool
	pertenece        bool
	creado           *dominio.Cliente
	actualizado      *dominio.Cliente
	clientes         []dominio.Cliente
	estadoConsultado string
	errorCrear       error
	errorActualizar  error
}

func (r *repositorioClientesPrueba) ExisteEntrenador(context.Context, uint) (bool, error) {
	return r.existeEntrenador, nil
}

func (r *repositorioClientesPrueba) CrearCliente(_ context.Context, cliente *dominio.Cliente) error {
	if r.errorCrear != nil {
		return r.errorCrear
	}
	cliente.ID = 15
	r.creado = cliente
	return nil
}

func (r *repositorioClientesPrueba) ListarClientesPorEntrenador(_ context.Context, _ uint, estado string) ([]dominio.Cliente, error) {
	r.estadoConsultado = estado
	return r.clientes, nil
}

func (r *repositorioClientesPrueba) PerteneceAEntrenador(context.Context, uint, uint) (bool, error) {
	return r.pertenece, nil
}

func (r *repositorioClientesPrueba) ActualizarClientePropio(_ context.Context, actor dominio.Actor, clienteID uint, cliente dominio.Cliente) (dominio.Cliente, error) {
	if r.errorActualizar != nil {
		return dominio.Cliente{}, r.errorActualizar
	}
	cliente.ID = clienteID
	cliente.EntrenadorID = actor.EntrenadorID
	r.actualizado = &cliente
	return cliente, nil
}

func TestServicioClientesCrearYListar(t *testing.T) {
	repo := &repositorioClientesPrueba{existeEntrenador: false}
	servicio := NuevoServicioClientes(repo)

	_, err := servicio.Crear(context.Background(), ClienteEntrada{
		Nombre: "Daniela", Correo: "daniela@example.test", Objetivo: "Fuerza", EntrenadorID: 1,
	})
	if !errors.Is(err, dominio.ErrEntrenadorInvalido) {
		t.Fatalf("esperado ErrEntrenadorInvalido, obtenido %v", err)
	}

	repo.existeEntrenador = true
	salida, err := servicio.Crear(context.Background(), ClienteEntrada{
		Nombre: " Daniela ", Correo: " daniela@example.test ", Objetivo: " Fuerza ", EntrenadorID: 1,
	})
	if err != nil {
		t.Fatalf("error inesperado al crear cliente: %v", err)
	}
	if salida.ID != 15 || salida.Nombre != "Daniela" {
		t.Fatalf("salida inesperada: %+v", salida)
	}

	if _, err := servicio.Listar(context.Background(), 1, "inventado"); !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("esperado ErrEstadoInvalido para filtro inválido, obtenido %v", err)
	}

	repo.clientes = []dominio.Cliente{{
		BaseModel:    dominio.BaseModel{ID: 15},
		Nombre:       "Daniela",
		Correo:       "daniela@example.test",
		Objetivo:     "Fuerza",
		EntrenadorID: 1,
	}}
	lista, err := servicio.Listar(context.Background(), 1, "pendiente")
	if err != nil {
		t.Fatalf("error inesperado al listar clientes: %v", err)
	}
	if len(lista) != 1 || repo.estadoConsultado != "pendiente" {
		t.Fatalf("resultado inesperado: lista=%+v estado=%q", lista, repo.estadoConsultado)
	}
}

func TestServicioClientesActualizaSoloPerfilesPropios(t *testing.T) {
	repo := &repositorioClientesPrueba{}
	servicio := NuevoServicioClientes(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolEntrenador, EntrenadorID: 3}

	salida, err := servicio.ActualizarPropio(context.Background(), actor, 15, ClienteActualizacion{
		Nombre: " Dana ", Correo: " dana@example.test ", Objetivo: " Fuerza ",
	})
	if err != nil {
		t.Fatalf("error inesperado al actualizar cliente: %v", err)
	}
	if salida.ID != 15 || salida.Nombre != "Dana" || salida.EntrenadorID != 3 ||
		repo.actualizado == nil || repo.actualizado.Objetivo != "Fuerza" {
		t.Fatalf("cliente actualizado inesperado: salida=%+v persistido=%+v", salida, repo.actualizado)
	}

	_, err = servicio.ActualizarPropio(context.Background(), dominio.Actor{
		UsuarioID: 9, Rol: dominio.RolCliente, ClienteID: 15,
	}, 15, ClienteActualizacion{Nombre: "Dana", Correo: "dana@example.test", Objetivo: "Fuerza"})
	if !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba negar la edición a un cliente, llegó %v", err)
	}
	if _, err := servicio.ActualizarPropio(context.Background(), actor, 15, ClienteActualizacion{
		Nombre: "Dana", Correo: "correo-invalido", Objetivo: "Fuerza",
	}); !errors.Is(err, ErrDatosClienteInvalidos) {
		t.Fatalf("se esperaba rechazar correo inválido, llegó %v", err)
	}
}

type repositorioEntrenamientoPrueba struct {
	existeEjercicio  bool
	existeRutina     bool
	existeAsignacion bool
	progreso         []dominio.ResultadoEntrenamiento
	progresoCliente  uint
	comentario       dominio.ComentarioEntrenamiento
}

func (r *repositorioEntrenamientoPrueba) AsignarEjercicioRutinaAutonoma(_ context.Context, _ dominio.Actor, asignacion *dominio.RutinaEjercicio) error {
	asignacion.ID = 22
	return nil
}

func (*repositorioEntrenamientoPrueba) ListarEjercicios(context.Context, string, string) ([]dominio.Ejercicio, error) {
	return []dominio.Ejercicio{{Nombre: "Sentadilla"}}, nil
}

func (*repositorioEntrenamientoPrueba) CrearEjercicio(_ context.Context, ejercicio *dominio.Ejercicio) error {
	ejercicio.ID = 9
	return nil
}

func (*repositorioEntrenamientoPrueba) ListarEjerciciosRutina(context.Context, uint) ([]dominio.RutinaEjercicio, error) {
	return nil, nil
}

func (r *repositorioEntrenamientoPrueba) ExisteEjercicio(context.Context, uint) (bool, error) {
	return r.existeEjercicio, nil
}

func (*repositorioEntrenamientoPrueba) AsignarEjercicioRutina(_ context.Context, asignacion *dominio.RutinaEjercicio) error {
	asignacion.ID = 21
	return nil
}

func (r *repositorioEntrenamientoPrueba) ExisteRutinaDeCliente(context.Context, uint, uint) (bool, error) {
	return r.existeRutina, nil
}

func (r *repositorioEntrenamientoPrueba) ExisteAsignacionEnRutina(context.Context, uint, uint) (bool, error) {
	return r.existeAsignacion, nil
}

func (*repositorioEntrenamientoPrueba) RegistrarResultado(_ context.Context, resultado *dominio.ResultadoEntrenamiento) error {
	resultado.ID = 33
	return nil
}

func (r *repositorioEntrenamientoPrueba) ListarProgresoCliente(_ context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error) {
	r.progresoCliente = clienteID
	return r.progreso, nil
}

func (r *repositorioEntrenamientoPrueba) CrearComentarioEntrenador(_ context.Context, actor dominio.Actor, clienteID, resultadoID uint, texto string) (dominio.ComentarioEntrenamiento, error) {
	r.comentario = dominio.ComentarioEntrenamiento{
		ResultadoEntrenamientoID: resultadoID,
		EntrenadorID:             actor.EntrenadorID,
		Texto:                    texto,
	}
	return r.comentario, nil
}

func TestServicioEntrenamientoValidaRelaciones(t *testing.T) {
	repo := &repositorioEntrenamientoPrueba{}
	servicio := NuevoServicioEntrenamiento(repo)

	_, err := servicio.AsignarEjercicioRutina(context.Background(), 1, RutinaEjercicioEntrada{EjercicioID: 99})
	if !errors.Is(err, dominio.ErrEjercicioInvalido) {
		t.Fatalf("esperado ErrEjercicioInvalido, obtenido %v", err)
	}

	_, err = servicio.RegistrarResultado(context.Background(), 1, 2, ResultadoEntrenamientoEntrada{RutinaEjercicioID: 3})
	if !errors.Is(err, dominio.ErrRutinaNoEncontrada) {
		t.Fatalf("esperado ErrRutinaNoEncontrada, obtenido %v", err)
	}

	repo.existeRutina = true
	_, err = servicio.RegistrarResultado(context.Background(), 1, 2, ResultadoEntrenamientoEntrada{RutinaEjercicioID: 3})
	if !errors.Is(err, dominio.ErrAsignacionInvalida) {
		t.Fatalf("esperado ErrAsignacionInvalida, obtenido %v", err)
	}

	repo.existeAsignacion = true
	res, err := servicio.RegistrarResultado(context.Background(), 1, 2, ResultadoEntrenamientoEntrada{
		RutinaEjercicioID: 3, SeriesCompletadas: 4, Repeticiones: 8, PesoKg: 40, RPE: 8, Sensacion: " bien ",
	})
	if err != nil {
		t.Fatalf("error inesperado al registrar resultado: %v", err)
	}
	if res.ID != 33 || res.Sensacion != "bien" {
		t.Fatalf("resultado inesperado: %+v", res)
	}
}

func TestAsignarEjercicioRutinaAutonomaValidaEjercicioYCliente(t *testing.T) {
	repo := &repositorioEntrenamientoPrueba{existeEjercicio: true}
	servicio := NuevoServicioEntrenamiento(repo)
	actor := dominio.Actor{UsuarioID: 2, Rol: dominio.RolCliente, ClienteID: 23}

	asignacion, err := servicio.AsignarEjercicioRutinaAutonoma(context.Background(), actor, 17, RutinaEjercicioEntrada{
		EjercicioID: 4, Dia: 2, Series: 3, Repeticiones: 10, RangoRPE: "6-8", DescansoSeg: 90,
	})
	if err != nil {
		t.Fatalf("no se pudo asignar el ejercicio autónomo: %v", err)
	}
	if asignacion.ID != 22 || asignacion.RutinaID != 17 || asignacion.EjercicioID != 4 ||
		asignacion.Dia != 2 || asignacion.RangoRPE != "6-8" {
		t.Fatalf("asignación incorrecta: %+v", asignacion)
	}

	_, err = servicio.AsignarEjercicioRutinaAutonoma(context.Background(), actor, 17, RutinaEjercicioEntrada{
		EjercicioID: 4, Dia: 2,
	})
	if !errors.Is(err, dominio.ErrAsignacionInvalida) {
		t.Fatalf("se esperaba rechazar una asignación incompleta: %v", err)
	}
}

func TestServicioEntrenamientoListaProgresoSoloDelClienteAutenticado(t *testing.T) {
	resultados := []dominio.ResultadoEntrenamiento{{BaseModel: dominio.BaseModel{ID: 2}, ClienteID: 9}}
	repo := &repositorioEntrenamientoPrueba{progreso: resultados}
	servicio := NuevoServicioEntrenamiento(repo)

	lista, err := servicio.ListarProgresoPropio(context.Background(), dominio.Actor{
		UsuarioID: 4, Rol: dominio.RolCliente, ClienteID: 9,
	})
	if err != nil || len(lista) != 1 || lista[0].ClienteID != 9 || repo.progresoCliente != 9 {
		t.Fatalf("progreso propio inesperado: lista=%+v error=%v", lista, err)
	}
	if _, err := servicio.ListarProgresoPropio(context.Background(), dominio.Actor{
		UsuarioID: 5, Rol: dominio.RolEntrenador, EntrenadorID: 3,
	}); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba rechazar un actor que no es cliente, llegó %v", err)
	}
}

func TestServicioEntrenamientoGuardaComentarioDelEntrenador(t *testing.T) {
	repo := &repositorioEntrenamientoPrueba{}
	servicio := NuevoServicioEntrenamiento(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolEntrenador, EntrenadorID: 4}

	comentario, err := servicio.CrearComentarioPropio(context.Background(), actor, 9, 15, "  Buena técnica  ")
	if err != nil {
		t.Fatalf("error inesperado al guardar comentario: %v", err)
	}
	if comentario.Texto != "Buena técnica" || comentario.EntrenadorID != 4 ||
		comentario.ResultadoEntrenamientoID != 15 {
		t.Fatalf("comentario inesperado: %+v", comentario)
	}
	if _, err := servicio.CrearComentarioPropio(context.Background(), dominio.Actor{
		UsuarioID: 10, Rol: dominio.RolCliente, ClienteID: 9,
	}, 9, 15, "Comentario"); !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba negar comentarios al cliente, llegó %v", err)
	}
	if _, err := servicio.CrearComentarioPropio(context.Background(), actor, 9, 15, strings.Repeat("x", 2001)); !errors.Is(err, ErrComentarioInvalido) {
		t.Fatalf("se esperaba rechazar comentarios demasiado largos, llegó %v", err)
	}
}
