package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/aplicacion"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/respuesta"
	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/sesion"
)

type Peticion struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type Respuesta struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *ErrorRPC `json:"error,omitempty"`
}

type ErrorRPC struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var errParametrosInvalidos = errors.New("parámetros inválidos")

type Servidor struct {
	Tokens   *sesion.Tokens
	Rutinas  *aplicacion.ServicioRutinas
	Clientes *aplicacion.ServicioClientes
	Origen   string
}

func (s *Servidor) Rutas(r chi.Router) {
	r.Post("/mcp", s.Handler)
	r.Get("/mcp", s.Handler)
}

func (s *Servidor) Handler(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		status := http.StatusUnauthorized
		codigo := "sin_autorizacion"
		if strings.Contains(err.Error(), "origen") {
			status = http.StatusForbidden
			codigo = "origen_no_permitido"
		}
		respuesta.Error(w, status, codigo, err.Error())
		return
	}
	if s.Rutinas == nil || s.Clientes == nil {
		respuesta.Error(w, http.StatusInternalServerError, "servicios_no_configurados", "El servidor MCP no está configurado")
		return
	}

	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":         true,
			"servicio":   "GymCoach MCP",
			"protocolos": []string{"tools/list", "tools/call", "initialize", "ping"},
		})
		return
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var peticion Peticion
	if err := decoder.Decode(&peticion); err != nil {
		responderRPC(w, Respuesta{JSONRPC: "2.0", Error: &ErrorRPC{Code: -32700, Message: "JSON-RPC inválido"}})
		return
	}
	if peticion.JSONRPC != "2.0" {
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Error: &ErrorRPC{Code: -32600, Message: "Se requiere JSON-RPC 2.0"}})
		return
	}
	peticion.Params = normalizarParams(peticion.Params)

	switch peticion.Method {
	case "initialize":
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Result: map[string]any{
			"protocolVersion": "2025-03-26",
			"serverInfo":      map[string]any{"name": "gymcoach-mcp", "version": "1.0.0"},
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
		}})
	case "ping":
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Result: map[string]any{}})
	case "tools/list":
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Result: map[string]any{"tools": herramientas()}})
	case "tools/call":
		resultado, err := s.llamar(r.Context(), actor, peticion.Params)
		if err != nil {
			slog.Warn("mcp_herramienta_rechazada",
				"herramienta", nombreHerramienta(peticion.Params),
				"usuario_id", actor.UsuarioID,
				"resultado", "rechazada",
			)
			responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Error: &ErrorRPC{Code: codigoRPC(err), Message: err.Error()}})
			return
		}
		slog.Info("mcp_herramienta_ejecutada",
			"herramienta", nombreHerramienta(peticion.Params),
			"usuario_id", actor.UsuarioID,
			"resultado", "ok",
		)
		contenido, _ := json.Marshal(resultado)
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Result: map[string]any{
			"content":           []map[string]any{{"type": "text", "text": string(contenido)}},
			"structuredContent": resultado,
		}})
	default:
		responderRPC(w, Respuesta{JSONRPC: "2.0", ID: peticion.ID, Error: &ErrorRPC{Code: -32601, Message: "Método no encontrado"}})
	}
}

func nombreHerramienta(params any) string {
	objeto, ok := params.(map[string]any)
	if !ok {
		return "desconocida"
	}
	nombre, ok := objeto["name"].(string)
	if !ok {
		return "desconocida"
	}
	switch nombre {
	case "listar_clientes", "crear_cliente", "listar_rutinas", "crear_rutina":
		return nombre
	default:
		return "desconocida"
	}
}

func (s *Servidor) actor(r *http.Request) (dominio.Actor, error) {
	texto, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || strings.TrimSpace(texto) == "" {
		return dominio.Actor{}, errors.New("falta el token de autorización")
	}
	if s.Origen != "" && r.Header.Get("Origin") != "" && r.Header.Get("Origin") != s.Origen {
		return dominio.Actor{}, errors.New("origen no permitido")
	}
	sesionLeida, err := s.Tokens.Leer(texto)
	if err != nil {
		return dominio.Actor{}, errors.New("token inválido")
	}
	return dominio.Actor{
		UsuarioID:    sesionLeida.UsuarioID,
		Nombre:       sesionLeida.Nombre,
		Rol:          sesionLeida.Rol,
		ClienteID:    sesionLeida.ClienteID,
		EntrenadorID: sesionLeida.EntrenadorID,
	}, nil
}

func normalizarParams(params any) any {
	if params == nil {
		return map[string]any{}
	}
	return params
}

func responderRPC(w http.ResponseWriter, respuesta Respuesta) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(respuesta)
}

func herramientas() []map[string]any {
	return []map[string]any{
		{
			"name":        "listar_clientes",
			"description": "Lista los clientes del entrenador autenticado",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"estado": map[string]any{"type": "string", "enum": []string{"pendiente", "en_progreso", "completada"}},
				},
				"additionalProperties": false,
			},
		},
		{
			"name":        "crear_cliente",
			"description": "Crea un cliente bajo el entrenador autenticado",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"nombre", "correo", "objetivo", "entrenador_id"},
				"properties": map[string]any{
					"nombre":        map[string]any{"type": "string", "minLength": 1},
					"correo":        map[string]any{"type": "string", "minLength": 1},
					"objetivo":      map[string]any{"type": "string", "minLength": 1},
					"entrenador_id": map[string]any{"type": "integer", "minimum": 1},
				},
				"additionalProperties": false,
			},
		},
		{
			"name":        "listar_rutinas",
			"description": "Lista las rutinas propias del entrenador autenticado",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"estado": map[string]any{"type": "string", "enum": []string{"pendiente", "en_progreso", "completada"}},
				},
				"additionalProperties": false,
			},
		},
		{
			"name":        "crear_rutina",
			"description": "Crea una rutina para un cliente propio",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"titulo", "descripcion", "dias_semana", "cliente_id"},
				"properties": map[string]any{
					"titulo":      map[string]any{"type": "string", "minLength": 1},
					"descripcion": map[string]any{"type": "string", "minLength": 1},
					"dias_semana": map[string]any{"type": "integer", "minimum": 1, "maximum": 7},
					"cliente_id":  map[string]any{"type": "integer", "minimum": 1},
				},
				"additionalProperties": false,
			},
		},
	}
}

func (s *Servidor) llamar(ctx context.Context, actor dominio.Actor, params any) (any, error) {
	objeto, ok := params.(map[string]any)
	if !ok {
		objeto = map[string]any{}
	}
	nombre, _ := objeto["name"].(string)
	argRaw, _ := objeto["arguments"]
	args, ok := argRaw.(map[string]any)
	if !ok {
		args = map[string]any{}
	}
	switch nombre {
	case "listar_clientes":
		if actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
			return nil, dominio.ErrPermisoDenegado
		}
		estado, _ := args["estado"].(string)
		return s.Clientes.ListarPropios(ctx, actor, estado)
	case "crear_cliente":
		if actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
			return nil, dominio.ErrPermisoDenegado
		}
		entrada, err := entradaCliente(args)
		if err != nil {
			return nil, err
		}
		if entrada.EntrenadorID != actor.EntrenadorID {
			return nil, dominio.ErrPermisoDenegado
		}
		return s.Clientes.CrearPropio(ctx, actor, entrada)
	case "listar_rutinas":
		if actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
			return nil, dominio.ErrPermisoDenegado
		}
		estado, _ := args["estado"].(string)
		return s.Rutinas.ListarPropias(ctx, actor, estado)
	case "crear_rutina":
		if actor.Rol != sesion.RolEntrenador || actor.EntrenadorID == 0 {
			return nil, dominio.ErrPermisoDenegado
		}
		entrada, err := entradaRutina(args)
		if err != nil {
			return nil, err
		}
		return s.Rutinas.CrearPropia(ctx, actor, entrada)
	default:
		return nil, errors.New("herramienta no encontrada")
	}
}

func entradaCliente(args map[string]any) (aplicacion.ClienteEntrada, error) {
	entrenadorID, err := entero(args["entrenador_id"])
	if err != nil {
		return aplicacion.ClienteEntrada{}, fmt.Errorf("%w: entrenador_id debe ser un entero positivo", errParametrosInvalidos)
	}
	nombre, _ := args["nombre"].(string)
	correo, _ := args["correo"].(string)
	objetivo, _ := args["objetivo"].(string)
	nombre = strings.TrimSpace(nombre)
	correo = strings.TrimSpace(correo)
	objetivo = strings.TrimSpace(objetivo)
	if nombre == "" || correo == "" || objetivo == "" || entrenadorID == 0 {
		return aplicacion.ClienteEntrada{}, fmt.Errorf("%w: nombre, correo, objetivo y entrenador_id son requeridos", errParametrosInvalidos)
	}
	return aplicacion.ClienteEntrada{Nombre: nombre, Correo: correo, Objetivo: objetivo, EntrenadorID: entrenadorID}, nil
}

func entradaRutina(args map[string]any) (aplicacion.RutinaEntrada, error) {
	clienteID, err := entero(args["cliente_id"])
	if err != nil {
		return aplicacion.RutinaEntrada{}, fmt.Errorf("%w: cliente_id debe ser un entero positivo", errParametrosInvalidos)
	}
	dias, err := entero(args["dias_semana"])
	if err != nil {
		return aplicacion.RutinaEntrada{}, fmt.Errorf("%w: dias_semana debe ser un entero entre 1 y 7", errParametrosInvalidos)
	}
	titulo, _ := args["titulo"].(string)
	descripcion, _ := args["descripcion"].(string)
	titulo = strings.TrimSpace(titulo)
	descripcion = strings.TrimSpace(descripcion)
	if titulo == "" || descripcion == "" || dias < 1 || dias > 7 || clienteID == 0 {
		return aplicacion.RutinaEntrada{}, fmt.Errorf("%w: datos de rutina inválidos", errParametrosInvalidos)
	}
	return aplicacion.RutinaEntrada{Titulo: titulo, Descripcion: descripcion, DiasSemana: int(dias), ClienteID: clienteID}, nil
}

func entero(valor any) (uint, error) {
	switch v := valor.(type) {
	case float64:
		if v <= 0 || v != float64(uint(v)) {
			return 0, errors.New("entero inválido")
		}
		return uint(v), nil
	case int:
		if v <= 0 {
			return 0, errors.New("entero inválido")
		}
		return uint(v), nil
	case json.Number:
		n, err := strconv.ParseUint(v.String(), 10, 64)
		return uint(n), err
	default:
		return 0, errors.New("entero inválido")
	}
}

func codigoRPC(err error) int {
	switch {
	case errors.Is(err, dominio.ErrPermisoDenegado):
		return -32003
	case errors.Is(err, dominio.ErrRutinaNoEncontrada):
		return -32004
	case errors.Is(err, errParametrosInvalidos), errors.Is(err, dominio.ErrClienteInvalido), errors.Is(err, dominio.ErrEntrenadorInvalido):
		return -32602
	default:
		return -32000
	}
}
