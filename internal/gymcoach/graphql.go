package gymcoach

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/validator"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

// ProfundidadMaximaGraphQL limita la anidación para evitar consultas abusivas.
const ProfundidadMaximaGraphQL = 5

const esquemaGraphQLTexto = `type Query {
  reporteRutinasPorEstado: [ConteoEstadoRutina!]!
  reporteProgresoClientes: [ResumenProgresoCliente!]!
}

type ConteoEstadoRutina {
  estado: String!
  cantidad: Int!
}

type ResumenProgresoCliente {
  clienteId: Int!
  nombre: String!
  correo: String!
  totalResultados: Int!
  pesoPromedioKg: Float!
  rpePromedio: Float!
  rutinas: [RutinaResumen!]!
}

type RutinaResumen {
  id: Int!
  titulo: String!
  estado: String!
  diasSemana: Int!
  cliente: ResumenProgresoCliente!
}
`

var esquemaGraphQLCompilado = gqlparser.MustLoadSchema(&ast.Source{
	Name:  "esquema.graphql",
	Input: esquemaGraphQLTexto,
})

type peticionGraphQL struct {
	Query         string         `json:"query"`
	OperationName string         `json:"operationName"`
	Variables     map[string]any `json:"variables"`
}

type errorGraphQL struct {
	Message string `json:"message"`
}

func responderGraphQLError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data":   nil,
		"errors": []errorGraphQL{{Message: msg}},
	})
}

func responderGraphQLDatos(w http.ResponseWriter, data map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": data,
	})
}

func profundidadSeleccion(set ast.SelectionSet, fragmentos ast.FragmentDefinitionList) int {
	if len(set) == 0 {
		return 0
	}
	maxSub := 0
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			prof := 1 + profundidadSeleccion(s.SelectionSet, fragmentos)
			if prof > maxSub {
				maxSub = prof
			}
		case *ast.InlineFragment:
			prof := profundidadSeleccion(s.SelectionSet, fragmentos)
			if prof > maxSub {
				maxSub = prof
			}
		case *ast.FragmentSpread:
			if frag := fragmentos.ForName(s.Name); frag != nil {
				prof := profundidadSeleccion(frag.SelectionSet, fragmentos)
				if prof > maxSub {
					maxSub = prof
				}
			}
		}
	}
	return maxSub
}

func (m *Manejador) manejarGraphQL(w http.ResponseWriter, r *http.Request) {
	identidad, ok := sesion.De(r)
	if !ok || identidad.EntrenadorID == 0 {
		respuesta.Error(w, http.StatusForbidden, "entrenador_no_vinculado", "Solo los entrenadores pueden consultar reportes")
		return
	}
	var pet peticionGraphQL
	if err := decodificar(w, r, &pet); err != nil {
		responderErrorJSON(w, err, "El cuerpo GraphQL debe ser un JSON válido")
		return
	}
	if pet.Query == "" {
		responderGraphQLError(w, http.StatusBadRequest, "El campo query es obligatorio")
		return
	}

	doc, gqlErr := gqlparser.LoadQuery(esquemaGraphQLCompilado, pet.Query)
	if len(gqlErr) > 0 {
		responderGraphQLError(w, http.StatusBadRequest, gqlErr.Error())
		return
	}
	if errs := validator.Validate(esquemaGraphQLCompilado, doc); len(errs) > 0 {
		responderGraphQLError(w, http.StatusBadRequest, errs.Error())
		return
	}

	var op *ast.OperationDefinition
	for _, def := range doc.Operations {
		if pet.OperationName == "" || def.Name == pet.OperationName {
			op = def
			break
		}
	}
	if op == nil {
		responderGraphQLError(w, http.StatusBadRequest, "Operación GraphQL no encontrada")
		return
	}
	if op.Operation != ast.Query {
		responderGraphQLError(w, http.StatusBadRequest, "Solo se admiten consultas de lectura en /graphql")
		return
	}

	profundidad := profundidadSeleccion(op.SelectionSet, doc.Fragments)
	if profundidad > ProfundidadMaximaGraphQL {
		slog.Warn("graphql_profundidad_excedida",
			"usuario", identidad.Nombre,
			"rol", identidad.Rol,
			"profundidad", profundidad,
			"limite", ProfundidadMaximaGraphQL,
			"resultado", "rechazada",
		)
		responderGraphQLError(w, http.StatusBadRequest,
			fmt.Sprintf("La consulta supera la profundidad máxima permitida (%d > %d)", profundidad, ProfundidadMaximaGraphQL))
		return
	}

	if m.ServicioReportes == nil {
		responderGraphQLError(w, http.StatusInternalServerError, "El servicio de reportes no está disponible")
		return
	}

	data, err := m.ejecutarCamposGraphQL(r.Context(), op.SelectionSet, doc.Fragments, identidad.EntrenadorID)
	if err != nil {
		responderGraphQLError(w, http.StatusInternalServerError, "No se pudieron calcular los reportes")
		return
	}
	slog.Info("graphql_reporte", "usuario", identidad.Nombre, "rol", identidad.Rol, "profundidad", profundidad, "resultado", "ok")
	responderGraphQLDatos(w, data)
}

func (m *Manejador) ejecutarCamposGraphQL(ctx context.Context, set ast.SelectionSet, frags ast.FragmentDefinitionList, entrenadorID uint) (map[string]any, error) {
	datos := make(map[string]any)
	for _, sel := range set {
		campo, ok := sel.(*ast.Field)
		if !ok {
			continue
		}
		nombreSalida := campo.Alias
		if nombreSalida == "" {
			nombreSalida = campo.Name
		}
		switch campo.Name {
		case "reporteRutinasPorEstado":
			estados, err := m.ServicioReportes.RutinasPorEstado(ctx, entrenadorID)
			if err != nil {
				return nil, err
			}
			lista := make([]map[string]any, 0, len(estados))
			for _, e := range estados {
				lista = append(lista, map[string]any{
					"estado":   e.Estado,
					"cantidad": e.Cantidad,
				})
			}
			datos[nombreSalida] = lista
		case "reporteProgresoClientes":
			clientes, err := m.ServicioReportes.ProgresoClientes(ctx, entrenadorID)
			if err != nil {
				return nil, err
			}
			lista := make([]map[string]any, 0, len(clientes))
			for _, c := range clientes {
				lista = append(lista, proyectarClienteGraphQL(c, campo.SelectionSet, frags))
			}
			datos[nombreSalida] = lista
		}
	}
	return datos, nil
}

func proyectarClienteGraphQL(c aplicacion.ResumenProgresoCliente, set ast.SelectionSet, frags ast.FragmentDefinitionList) map[string]any {
	obj := make(map[string]any)
	for _, sel := range expandirSelecciones(set, frags) {
		nombre := claveCampo(sel)
		switch sel.Name {
		case "clienteId":
			obj[nombre] = c.ClienteID
		case "nombre":
			obj[nombre] = c.Nombre
		case "correo":
			obj[nombre] = c.Correo
		case "totalResultados":
			obj[nombre] = c.TotalResultados
		case "pesoPromedioKg":
			obj[nombre] = c.PesoPromedioKg
		case "rpePromedio":
			obj[nombre] = c.RPEPromedio
		case "rutinas":
			rutinas := make([]map[string]any, 0, len(c.Rutinas))
			for _, rt := range c.Rutinas {
				rutinas = append(rutinas, proyectarRutinaGraphQL(rt, c, sel.SelectionSet, frags))
			}
			obj[nombre] = rutinas
		}
	}
	return obj
}

func proyectarRutinaGraphQL(rt aplicacion.RutinaResumenReporte, dueño aplicacion.ResumenProgresoCliente, set ast.SelectionSet, frags ast.FragmentDefinitionList) map[string]any {
	obj := make(map[string]any)
	for _, sel := range expandirSelecciones(set, frags) {
		nombre := claveCampo(sel)
		switch sel.Name {
		case "id":
			obj[nombre] = rt.ID
		case "titulo":
			obj[nombre] = rt.Titulo
		case "estado":
			obj[nombre] = rt.Estado
		case "diasSemana":
			obj[nombre] = rt.DiasSemana
		case "cliente":
			obj[nombre] = proyectarClienteGraphQL(dueño, sel.SelectionSet, frags)
		}
	}
	return obj
}

func expandirSelecciones(set ast.SelectionSet, frags ast.FragmentDefinitionList) []*ast.Field {
	var campos []*ast.Field
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			campos = append(campos, s)
		case *ast.InlineFragment:
			campos = append(campos, expandirSelecciones(s.SelectionSet, frags)...)
		case *ast.FragmentSpread:
			if frag := frags.ForName(s.Name); frag != nil {
				campos = append(campos, expandirSelecciones(frag.SelectionSet, frags)...)
			}
		}
	}
	return campos
}

func claveCampo(f *ast.Field) string {
	if f.Alias != "" {
		return f.Alias
	}
	return f.Name
}
