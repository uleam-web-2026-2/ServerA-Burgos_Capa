package aplicacion

import (
	"context"
	"errors"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

type repositorioPlantillasPrueba struct {
	creada      *dominio.PlantillaRutina
	plantillas  []dominio.PlantillaRutina
	asignada    dominio.Rutina
	plantillaID uint
	clienteID   uint
}

func (r *repositorioPlantillasPrueba) ListarPlantillasPropias(context.Context, dominio.Actor) ([]dominio.PlantillaRutina, error) {
	return r.plantillas, nil
}

func (r *repositorioPlantillasPrueba) CrearPlantillaPropia(_ context.Context, actor dominio.Actor, plantilla *dominio.PlantillaRutina) error {
	plantilla.ID = 12
	plantilla.EntrenadorID = actor.EntrenadorID
	r.creada = plantilla
	return nil
}

func (r *repositorioPlantillasPrueba) AsignarPlantillaPropia(_ context.Context, _ dominio.Actor, plantillaID, clienteID uint) (dominio.Rutina, error) {
	r.plantillaID, r.clienteID = plantillaID, clienteID
	return r.asignada, nil
}

func TestServicioPlantillasCreaYAsignaRutinaPropia(t *testing.T) {
	repo := &repositorioPlantillasPrueba{
		asignada: dominio.Rutina{BaseModel: dominio.BaseModel{ID: 31}, Estado: "pendiente", ClienteID: 19},
	}
	servicio := NuevoServicioPlantillas(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolEntrenador, EntrenadorID: 4}
	entrada := PlantillaRutinaEntrada{
		Titulo: "  Fuerza base  ", Descripcion: "  Rutina de inicio  ", DiasSemana: 3,
		Ejercicios: []EjercicioPlantillaEntrada{{
			EjercicioID: 5, Dia: 1, Series: 4, Repeticiones: 8, RangoRPE: " 7-8 ", DescansoSeg: 90,
		}},
	}
	plantilla, err := servicio.CrearPropia(context.Background(), actor, entrada)
	if err != nil {
		t.Fatalf("error inesperado al guardar plantilla: %v", err)
	}
	if plantilla.ID != 12 || plantilla.EntrenadorID != 4 ||
		plantilla.Titulo != "Fuerza base" || plantilla.Ejercicios[0].RangoRPE != "7-8" {
		t.Fatalf("plantilla guardada inesperada: %+v", plantilla)
	}

	rutina, err := servicio.AsignarPropia(context.Background(), actor, plantilla.ID, AsignarPlantillaEntrada{ClienteID: 19})
	if err != nil {
		t.Fatalf("error inesperado al asignar plantilla: %v", err)
	}
	if rutina.ID != 31 || repo.plantillaID != 12 || repo.clienteID != 19 {
		t.Fatalf("asignación inesperada: rutina=%+v plantilla=%d cliente=%d", rutina, repo.plantillaID, repo.clienteID)
	}
}

func TestServicioPlantillasRechazaDatosInvalidosYOtrosRoles(t *testing.T) {
	repo := &repositorioPlantillasPrueba{}
	servicio := NuevoServicioPlantillas(repo)
	actor := dominio.Actor{UsuarioID: 8, Rol: dominio.RolEntrenador, EntrenadorID: 4}

	_, err := servicio.CrearPropia(context.Background(), actor, PlantillaRutinaEntrada{
		Titulo: "Rutina", Descripcion: "Descripción", DiasSemana: 3,
		Ejercicios: []EjercicioPlantillaEntrada{
			{EjercicioID: 5, Dia: 1, Series: 4, Repeticiones: 8, RangoRPE: "7-8"},
			{EjercicioID: 5, Dia: 1, Series: 3, Repeticiones: 10, RangoRPE: "7"},
		},
	})
	if !errors.Is(err, ErrDatosPlantillaInvalidos) {
		t.Fatalf("se esperaba rechazar ejercicios duplicados el mismo día, llegó %v", err)
	}
	if repo.creada != nil {
		t.Fatal("no se debe persistir una plantilla inválida")
	}

	_, err = servicio.ListarPropias(context.Background(), dominio.Actor{
		UsuarioID: 9, Rol: dominio.RolCliente, ClienteID: 2,
	})
	if !errors.Is(err, dominio.ErrPermisoDenegado) {
		t.Fatalf("se esperaba denegar el catálogo de plantillas al cliente, llegó %v", err)
	}
}
