package repositorio

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRutinasDelActorFiltraPorCuentaVinculada(t *testing.T) {
	conexion := sql.OpenDB(sinFilasConnector{})
	defer conexion.Close()

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: conexion}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("no se pudo abrir GORM en modo DryRun: %v", err)
	}

	casos := []struct {
		nombre        string
		actor         dominio.Actor
		fragmentosSQL []string
	}{
		{
			nombre: "entrenador",
			actor:  dominio.Actor{UsuarioID: 42, Rol: dominio.RolEntrenador, EntrenadorID: 7},
			fragmentosSQL: []string{
				`rutinas.cliente_id IN (SELECT`,
				`entrenador_id = $1 AND modalidad_entrenamiento = $2`,
			},
		},
		{
			nombre: "cliente",
			actor:  dominio.Actor{UsuarioID: 84, Rol: dominio.RolCliente, ClienteID: 9},
			fragmentosSQL: []string{
				`rutinas.cliente_id = $1`,
			},
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			var rutinas []dominio.Rutina
			resultado := (&Rutinas{DB: db}).rutinasDelActor(context.Background(), caso.actor).Find(&rutinas)
			if resultado.Error != nil {
				t.Fatalf("no se pudo construir la consulta: %v", resultado.Error)
			}
			consulta := resultado.Statement.SQL.String()
			for _, fragmento := range caso.fragmentosSQL {
				if !strings.Contains(consulta, fragmento) {
					t.Errorf("la consulta no filtra por %q: %s", fragmento, consulta)
				}
			}
			esperado := caso.actor.EntrenadorID
			if caso.actor.Rol == dominio.RolCliente {
				esperado = caso.actor.ClienteID
			}
			if caso.actor.Rol == dominio.RolEntrenador {
				if len(resultado.Statement.Vars) != 3 || resultado.Statement.Vars[0] != esperado ||
					resultado.Statement.Vars[1] != dominio.ModalidadGuiada || resultado.Statement.Vars[2] != esperado {
					t.Errorf("la consulta debe filtrar por relación guiada y autor; SQL=%s vars=%v", consulta, resultado.Statement.Vars)
				}
			} else if len(resultado.Statement.Vars) != 1 || resultado.Statement.Vars[0] != esperado {
				t.Errorf("la consulta debe filtrar por el perfil autenticado; SQL=%s vars=%v", consulta, resultado.Statement.Vars)
			}
		})
	}

	if _, err := (&Rutinas{DB: db}).ListarRutinasPropias(context.Background(), dominio.Actor{
		UsuarioID: 84, Rol: dominio.RolCliente, ClienteID: 9,
	}, ""); err != nil {
		t.Fatalf("el cliente autenticado debe poder listar sus propias rutinas: %v", err)
	}
}

func TestRutinasPropiasRechazaIdentidadIncompletaAntesDeConsultar(t *testing.T) {
	repo := &Rutinas{}
	ctx := context.Background()

	if _, err := repo.ListarRutinasPropias(ctx, dominio.Actor{Rol: dominio.RolEntrenador}, ""); err != dominio.ErrPermisoDenegado {
		t.Fatalf("se esperaba ErrPermisoDenegado al listar sin ID; llegó %v", err)
	}
	if _, err := repo.ObtenerRutinaPropia(ctx, dominio.Actor{UsuarioID: 42, Rol: "desconocido"}, 1); err != dominio.ErrPermisoDenegado {
		t.Fatalf("se esperaba ErrPermisoDenegado para rol desconocido; llegó %v", err)
	}
}
