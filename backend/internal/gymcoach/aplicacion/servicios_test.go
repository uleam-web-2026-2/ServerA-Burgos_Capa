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
	ejercicios       []dominio.Ejercicio
}

func (*repositorioEntrenamientoPrueba) ListarEjercicios(context.Context, string, string) ([]dominio.Ejercicio, error) {
	return []dominio.Ejercicio{{Nombre: "Sentadilla"}}, nil
}

func (r *repositorioEntrenamientoPrueba) CrearEjercicio(_ context.Context, ejercicio *dominio.Ejercicio) error {
	if ejercicio.Fuente != nil && ejercicio.FuenteID != nil {
		for _, guardado := range r.ejercicios {
			if guardado.Fuente != nil && guardado.FuenteID != nil &&
				*guardado.Fuente == *ejercicio.Fuente && *guardado.FuenteID == *ejercicio.FuenteID {
				*ejercicio = guardado
				return nil
			}
		}
	}
	ejercicio.ID = uint(len(r.ejercicios) + 9)
	r.ejercicios = append(r.ejercicios, *ejercicio)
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
	servicio := NuevoServicioEntrenamiento(repo, nil)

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

type catalogoEjerciciosPrueba struct {
	ejercicios []EjercicioExterno
}

func (c catalogoEjerciciosPrueba) Buscar(_ context.Context, consulta string) ([]EjercicioExterno, error) {
	if consulta == "" {
		return c.ejercicios, nil
	}
	return c.ejercicios[:1], nil
}

func (c catalogoEjerciciosPrueba) Obtener(_ context.Context, id string) (EjercicioExterno, error) {
	for _, ejercicio := range c.ejercicios {
		if ejercicio.ID == id {
			return ejercicio, nil
		}
	}
	return EjercicioExterno{}, dominio.ErrEjercicioInvalido
}

func TestServicioImportaEjercicioExternoYConservaAtribucion(t *testing.T) {
	origen := catalogoEjerciciosPrueba{ejercicios: []EjercicioExterno{{
		ID: "42", Nombre: "Sentadilla", Categoria: "Piernas", Guia: "Baje con control",
		Musculos: "Cuádriceps", Equipo: "Barra", Fuente: "wger", Licencia: "CC-BY-SA 4",
		Autor: "autor", URLLicencia: "https://creativecommons.org/licenses/by-sa/4.0/",
		URLFuente: "https://wger.de/api/v2/exerciseinfo/42/",
	}}}
	repo := &repositorioEntrenamientoPrueba{}
	servicio := NuevoServicioEntrenamiento(repo, origen)

	importado, err := servicio.ImportarEjercicioExterno(context.Background(), "42")
	if err != nil {
		t.Fatalf("no se pudo importar el ejercicio: %v", err)
	}
	if importado.ID == 0 || importado.Nombre != "Sentadilla" || importado.Nivel != "principiante" {
		t.Fatalf("ejercicio importado inesperado: %+v", importado)
	}
	if importado.Fuente == nil || *importado.Fuente != "wger" || importado.FuenteID == nil || *importado.FuenteID != "42" {
		t.Fatalf("faltan los datos de origen: %+v", importado)
	}
	if importado.Licencia != "CC-BY-SA 4" || importado.AutorFuente != "autor" || importado.URLLicencia == "" {
		t.Fatalf("no se conservó la atribución: %+v", importado)
	}
	if !strings.Contains(importado.Descripcion, "Cuádriceps") || !strings.Contains(importado.Descripcion, "Barra") {
		t.Fatalf("faltan músculo o equipamiento en la descripción: %q", importado.Descripcion)
	}

	repetido, err := servicio.ImportarEjercicioExterno(context.Background(), "42")
	if err != nil || repetido.ID != importado.ID || len(repo.ejercicios) != 1 {
		t.Fatalf("la importación repetida debe ser idempotente: ejercicio=%+v error=%v", repetido, err)
	}
}

func TestServicioExternoRequiereCatalogoConfigurado(t *testing.T) {
	servicio := NuevoServicioEntrenamiento(&repositorioEntrenamientoPrueba{}, nil)
	if _, err := servicio.BuscarEjerciciosExternos(context.Background(), "press"); !errors.Is(err, ErrCatalogoExternoNoConfigurado) {
		t.Fatalf("se esperaba ErrCatalogoExternoNoConfigurado, llegó %v", err)
	}
}
