package aplicacion

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// RepositorioEntrenamiento abstrae la persistencia de ejercicios, asignaciones y resultados.
type RepositorioEntrenamiento interface {
	ListarEjercicios(ctx context.Context, categoria, nivel string) ([]dominio.Ejercicio, error)
	CrearEjercicio(ctx context.Context, ejercicio *dominio.Ejercicio) error
	ListarEjerciciosRutina(ctx context.Context, rutinaID uint) ([]dominio.RutinaEjercicio, error)
	ExisteEjercicio(ctx context.Context, ejercicioID uint) (bool, error)
	AsignarEjercicioRutina(ctx context.Context, asignacion *dominio.RutinaEjercicio) error
	ExisteRutinaDeCliente(ctx context.Context, rutinaID, clienteID uint) (bool, error)
	ExisteAsignacionEnRutina(ctx context.Context, asignacionID, rutinaID uint) (bool, error)
	RegistrarResultado(ctx context.Context, resultado *dominio.ResultadoEntrenamiento) error
	ListarProgresoCliente(ctx context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error)
}

type CatalogoEjerciciosExterno interface {
	Buscar(ctx context.Context, consulta string) ([]EjercicioExterno, error)
	Obtener(ctx context.Context, id string) (EjercicioExterno, error)
}

type EjercicioExterno struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Categoria   string `json:"categoria"`
	Guia        string `json:"guia"`
	Musculos    string `json:"musculos"`
	Equipo      string `json:"equipo"`
	Fuente      string `json:"fuente"`
	Licencia    string `json:"licencia"`
	Autor       string `json:"autor"`
	URLLicencia string `json:"url_licencia"`
	URLFuente   string `json:"url_fuente"`
}

var ErrCatalogoExternoNoConfigurado = errors.New("catálogo externo no configurado")
var ErrEjercicioExternoNoEncontrado = errors.New("ejercicio externo no encontrado")
var ErrComentarioInvalido = errors.New("comentario inválido")

// ServicioEntrenamiento coordina catálogo de ejercicios, planificación y resultados.
type ServicioEntrenamiento struct {
	repositorio RepositorioEntrenamiento
	catalogo    CatalogoEjerciciosExterno
}

type repositorioComentarios interface {
	CrearComentarioEntrenador(context.Context, dominio.Actor, uint, uint, string) (dominio.ComentarioEntrenamiento, error)
}

type repositorioProgresoGuiado interface {
	ListarProgresoGuiado(context.Context, uint, uint) ([]dominio.ResultadoEntrenamiento, error)
}

func (s *ServicioEntrenamiento) ListarProgresoGuiado(ctx context.Context, actor dominio.Actor, clienteID uint) ([]dominio.ResultadoEntrenamiento, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return nil, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(repositorioProgresoGuiado)
	if !ok {
		return nil, errors.New("progreso guiado no disponible")
	}
	return repo.ListarProgresoGuiado(ctx, clienteID, actor.EntrenadorID)
}

type repositorioAsignacionesAutonomas interface {
	AsignarEjercicioRutinaAutonoma(context.Context, dominio.Actor, *dominio.RutinaEjercicio) error
}

type catalogoPersonal interface {
	ListarEjerciciosDeCliente(context.Context, uint, string, string) ([]dominio.Ejercicio, error)
	ExisteEjercicioDeCliente(context.Context, uint, uint) (bool, error)
}

func NuevoServicioEntrenamiento(repositorio RepositorioEntrenamiento, catalogos ...CatalogoEjerciciosExterno) *ServicioEntrenamiento {
	servicio := &ServicioEntrenamiento{repositorio: repositorio}
	if len(catalogos) > 0 {
		servicio.catalogo = catalogos[0]
	}
	return servicio
}

func (s *ServicioEntrenamiento) ListarEjercicios(ctx context.Context, categoria, nivel string) ([]dominio.Ejercicio, error) {
	return s.repositorio.ListarEjercicios(ctx, strings.TrimSpace(categoria), strings.TrimSpace(nivel))
}

func (s *ServicioEntrenamiento) CrearEjercicio(ctx context.Context, entrada EjercicioEntrada) (dominio.Ejercicio, error) {
	return s.crearEjercicio(ctx, entrada, nil)
}

func (s *ServicioEntrenamiento) ListarEjerciciosPersonales(ctx context.Context, actor dominio.Actor, categoria, nivel string) ([]dominio.Ejercicio, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	repo, ok := s.repositorio.(catalogoPersonal)
	if !ok {
		return nil, errors.New("catálogo personal no disponible")
	}
	return repo.ListarEjerciciosDeCliente(ctx, actor.ClienteID, strings.TrimSpace(categoria), strings.TrimSpace(nivel))
}

func (s *ServicioEntrenamiento) CrearEjercicioPersonal(ctx context.Context, actor dominio.Actor, entrada EjercicioEntrada) (dominio.Ejercicio, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.Ejercicio{}, dominio.ErrPermisoDenegado
	}
	return s.crearEjercicio(ctx, entrada, &actor.ClienteID)
}

func (s *ServicioEntrenamiento) crearEjercicio(ctx context.Context, entrada EjercicioEntrada, propietario *uint) (dominio.Ejercicio, error) {
	ejercicio := dominio.Ejercicio{
		ClientePropietarioID: propietario,
		Equipo:               strings.TrimSpace(entrada.Equipo),
		Nombre:               strings.TrimSpace(entrada.Nombre),
		Descripcion:          strings.TrimSpace(entrada.Descripcion),
		Categoria:            strings.TrimSpace(entrada.Categoria),
		Nivel:                strings.TrimSpace(entrada.Nivel),
		VideoURL:             strings.TrimSpace(entrada.VideoURL),
		Guia:                 strings.TrimSpace(entrada.Guia),
	}
	if err := s.repositorio.CrearEjercicio(ctx, &ejercicio); err != nil {
		return dominio.Ejercicio{}, err
	}
	return ejercicio, nil
}

func (s *ServicioEntrenamiento) BuscarEjerciciosExternos(ctx context.Context, consulta string) ([]EjercicioExterno, error) {
	if s.catalogo == nil {
		return nil, ErrCatalogoExternoNoConfigurado
	}
	return s.catalogo.Buscar(ctx, strings.TrimSpace(consulta))
}

func (s *ServicioEntrenamiento) ImportarEjercicioExterno(ctx context.Context, id string) (dominio.Ejercicio, error) {
	if s.catalogo == nil {
		return dominio.Ejercicio{}, ErrCatalogoExternoNoConfigurado
	}
	externo, err := s.catalogo.Obtener(ctx, strings.TrimSpace(id))
	if err != nil {
		return dominio.Ejercicio{}, err
	}
	if externo.ID == "" || externo.Nombre == "" || externo.Guia == "" {
		return dominio.Ejercicio{}, errors.New("el ejercicio externo no contiene los datos requeridos")
	}

	fuente, fuenteID := externo.Fuente, externo.ID
	descripcion := strings.TrimSpace(externo.Descripcion)
	if externo.Musculos != "" {
		descripcion = strings.TrimSpace(strings.Join([]string{descripcion, "Músculos objetivo: " + externo.Musculos}, "\n"))
	}
	if externo.Equipo != "" {
		descripcion = strings.TrimSpace(strings.Join([]string{descripcion, "Equipamiento: " + externo.Equipo}, "\n"))
	}
	ejercicio := dominio.Ejercicio{
		Nombre:      externo.Nombre,
		Equipo:      limitarRunas(externo.Equipo, 160),
		Descripcion: descripcion,
		Categoria:   externo.Categoria,
		Nivel:       "principiante",
		Guia:        externo.Guia,
		Fuente:      &fuente,
		FuenteID:    &fuenteID,
		Licencia:    externo.Licencia,
		AutorFuente: externo.Autor,
		URLLicencia: externo.URLLicencia,
		URLFuente:   externo.URLFuente,
	}
	if err := s.repositorio.CrearEjercicio(ctx, &ejercicio); err != nil {
		return dominio.Ejercicio{}, err
	}
	return ejercicio, nil
}

func limitarRunas(texto string, limite int) string {
	runas := []rune(strings.TrimSpace(texto))
	if len(runas) > limite {
		runas = runas[:limite]
	}
	return string(runas)
}

func (s *ServicioEntrenamiento) ListarEjerciciosRutina(ctx context.Context, rutinaID uint) ([]dominio.RutinaEjercicio, error) {
	return s.repositorio.ListarEjerciciosRutina(ctx, rutinaID)
}

func (s *ServicioEntrenamiento) AsignarEjercicioRutina(ctx context.Context, rutinaID uint, entrada RutinaEjercicioEntrada) (dominio.RutinaEjercicio, error) {
	existe, err := s.repositorio.ExisteEjercicio(ctx, entrada.EjercicioID)
	if err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	if !existe {
		return dominio.RutinaEjercicio{}, dominio.ErrEjercicioInvalido
	}
	asignacion := dominio.RutinaEjercicio{
		RutinaID:     rutinaID,
		EjercicioID:  entrada.EjercicioID,
		Dia:          entrada.Dia,
		Series:       entrada.Series,
		Repeticiones: entrada.Repeticiones,
		RangoRPE:     strings.TrimSpace(entrada.RangoRPE),
		DescansoSeg:  entrada.DescansoSeg,
		Notas:        strings.TrimSpace(entrada.Notas),
	}
	if err := s.repositorio.AsignarEjercicioRutina(ctx, &asignacion); err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	return asignacion, nil
}

func (s *ServicioEntrenamiento) AsignarEjercicioRutinaAutonoma(ctx context.Context, actor dominio.Actor, rutinaID uint, entrada RutinaEjercicioEntrada) (dominio.RutinaEjercicio, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return dominio.RutinaEjercicio{}, dominio.ErrPermisoDenegado
	}
	if rutinaID == 0 || entrada.EjercicioID == 0 || entrada.Dia < 1 || entrada.Dia > 7 ||
		entrada.Series < 1 || entrada.Repeticiones < 1 || entrada.DescansoSeg < 0 ||
		strings.TrimSpace(entrada.RangoRPE) == "" {
		return dominio.RutinaEjercicio{}, dominio.ErrAsignacionInvalida
	}
	comprobarEjercicio := s.repositorio.ExisteEjercicio
	if catalogo, ok := s.repositorio.(catalogoPersonal); ok {
		comprobarEjercicio = func(ctx context.Context, id uint) (bool, error) {
			return catalogo.ExisteEjercicioDeCliente(ctx, actor.ClienteID, id)
		}
	}
	existe, err := comprobarEjercicio(ctx, entrada.EjercicioID)
	if err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	if !existe {
		return dominio.RutinaEjercicio{}, dominio.ErrEjercicioInvalido
	}
	repo, ok := s.repositorio.(repositorioAsignacionesAutonomas)
	if !ok {
		return dominio.RutinaEjercicio{}, errors.New("el repositorio no admite asignaciones autónomas")
	}
	asignacion := dominio.RutinaEjercicio{
		RutinaID:     rutinaID,
		EjercicioID:  entrada.EjercicioID,
		Dia:          entrada.Dia,
		Series:       entrada.Series,
		Repeticiones: entrada.Repeticiones,
		RangoRPE:     strings.TrimSpace(entrada.RangoRPE),
		DescansoSeg:  entrada.DescansoSeg,
		Notas:        strings.TrimSpace(entrada.Notas),
	}
	if err := repo.AsignarEjercicioRutinaAutonoma(ctx, actor, &asignacion); err != nil {
		return dominio.RutinaEjercicio{}, err
	}
	return asignacion, nil
}

func (s *ServicioEntrenamiento) RegistrarResultado(ctx context.Context, rutinaID, clienteID uint, entrada ResultadoEntrenamientoEntrada) (dominio.ResultadoEntrenamiento, error) {
	perteneceRutina, err := s.repositorio.ExisteRutinaDeCliente(ctx, rutinaID, clienteID)
	if err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	if !perteneceRutina {
		return dominio.ResultadoEntrenamiento{}, dominio.ErrRutinaNoEncontrada
	}
	perteneceAsignacion, err := s.repositorio.ExisteAsignacionEnRutina(ctx, entrada.RutinaEjercicioID, rutinaID)
	if err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	if !perteneceAsignacion {
		return dominio.ResultadoEntrenamiento{}, dominio.ErrAsignacionInvalida
	}
	resultado := dominio.ResultadoEntrenamiento{
		RutinaEjercicioID: entrada.RutinaEjercicioID,
		ClienteID:         clienteID,
		SeriesCompletadas: entrada.SeriesCompletadas,
		Repeticiones:      entrada.Repeticiones,
		PesoKg:            entrada.PesoKg,
		RPE:               entrada.RPE,
		Sensacion:         strings.TrimSpace(entrada.Sensacion),
		Notas:             strings.TrimSpace(entrada.Notas),
	}
	if err := s.repositorio.RegistrarResultado(ctx, &resultado); err != nil {
		return dominio.ResultadoEntrenamiento{}, err
	}
	return resultado, nil
}

func (s *ServicioEntrenamiento) ListarProgresoCliente(ctx context.Context, clienteID uint) ([]dominio.ResultadoEntrenamiento, error) {
	return s.repositorio.ListarProgresoCliente(ctx, clienteID)
}

func (s *ServicioEntrenamiento) ListarProgresoPropio(ctx context.Context, actor dominio.Actor) ([]dominio.ResultadoEntrenamiento, error) {
	if !actorValido(actor, dominio.RolCliente) {
		return nil, dominio.ErrPermisoDenegado
	}
	return s.repositorio.ListarProgresoCliente(ctx, actor.ClienteID)
}

func (s *ServicioEntrenamiento) CrearComentarioPropio(ctx context.Context, actor dominio.Actor, clienteID, resultadoID uint, texto string) (dominio.ComentarioEntrenamiento, error) {
	if !actorValido(actor, dominio.RolEntrenador) {
		return dominio.ComentarioEntrenamiento{}, dominio.ErrPermisoDenegado
	}
	texto = strings.TrimSpace(texto)
	if clienteID == 0 || resultadoID == 0 || texto == "" || utf8.RuneCountInString(texto) > 2000 {
		return dominio.ComentarioEntrenamiento{}, ErrComentarioInvalido
	}
	repo, ok := s.repositorio.(repositorioComentarios)
	if !ok {
		return dominio.ComentarioEntrenamiento{}, errors.New("el repositorio no admite comentarios de entrenador")
	}
	return repo.CrearComentarioEntrenador(ctx, actor, clienteID, resultadoID, texto)
}
