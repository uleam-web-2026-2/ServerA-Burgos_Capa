package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioClientesPrueba struct {
	existeEntrenador bool
	pertenece        bool
	creado           *dominio.Cliente
	clientes         []dominio.Cliente
	estadoConsultado string
	errorCrear       error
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

type repositorioEntrenamientoPrueba struct {
	existeEjercicio  bool
	existeRutina     bool
	existeAsignacion bool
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

func (*repositorioEntrenamientoPrueba) ListarProgresoCliente(context.Context, uint) ([]dominio.ResultadoEntrenamiento, error) {
	return nil, nil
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
