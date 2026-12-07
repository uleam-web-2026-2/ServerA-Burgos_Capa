package ia

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

var (
	ErrTextoRequerido        = errors.New("el texto es requerido")
	ErrTextoMuyLargo         = errors.New("el texto supera el límite de 4000 caracteres")
	ErrProveedorNoDisponible = errors.New("el proveedor de IA no está disponible")
	ErrProveedorInvalido     = errors.New("proveedor de IA no configurado")
)

type claveContexto string

const claveRolIA claveContexto = "gymcoach_rol_ia"

// ConRol adjunta el rol autenticado al contexto para orientar las respuestas de gimnasio.
func ConRol(ctx context.Context, rol string) context.Context {
	return context.WithValue(ctx, claveRolIA, strings.ToLower(strings.TrimSpace(rol)))
}

// RolDe obtiene el rol del usuario asociado al contexto de la consulta.
func RolDe(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	rol, _ := ctx.Value(claveRolIA).(string)
	return rol
}

type Modelo interface {
	Interpretar(ctx context.Context, texto string) (string, error)
}

type ModeloSimulado struct{}

func (ModeloSimulado) Interpretar(ctx context.Context, texto string) (string, error) {
	var planSolicitud struct {
		Modo       string `json:"modo"`
		Objetivo   string `json:"objetivo"`
		DiasSemana int    `json:"dias_semana"`
		Candidatos []struct {
			ID uint `json:"id"`
		} `json:"candidatos"`
	}
	if json.Unmarshal([]byte(texto), &planSolicitud) == nil && planSolicitud.Modo == "rutina_estructurada" {
		if len(planSolicitud.Candidatos) == 0 || planSolicitud.DiasSemana < 1 || planSolicitud.DiasSemana > 7 {
			return "", ErrProveedorNoDisponible
		}
		type ejercicioSugerido struct {
			EjercicioID  uint   `json:"ejercicio_id"`
			Dia          int    `json:"dia"`
			Series       int    `json:"series"`
			Repeticiones int    `json:"repeticiones"`
			RangoRPE     string `json:"rango_rpe"`
			DescansoSeg  int    `json:"descanso_seg"`
			Notas        string `json:"notas"`
		}
		type planSugerido struct {
			Titulo      string              `json:"titulo"`
			Descripcion string              `json:"descripcion"`
			DiasSemana  int                 `json:"dias_semana"`
			Ejercicios  []ejercicioSugerido `json:"ejercicios"`
		}
		plan := planSugerido{
			Titulo: "Rutina sugerida",
			Descripcion: "Propuesta general basada en el objetivo indicado: " +
				strings.TrimSpace(planSolicitud.Objetivo),
			DiasSemana: planSolicitud.DiasSemana,
		}
		for dia := 1; dia <= planSolicitud.DiasSemana; dia++ {
			cantidad := len(planSolicitud.Candidatos)
			if cantidad > 3 {
				cantidad = 3
			}
			for indice := 0; indice < cantidad; indice++ {
				candidato := planSolicitud.Candidatos[((dia-1)*3+indice)%len(planSolicitud.Candidatos)]
				plan.Ejercicios = append(plan.Ejercicios, ejercicioSugerido{
					EjercicioID: candidato.ID, Dia: dia, Series: 3, Repeticiones: 10,
					RangoRPE: "6-8", DescansoSeg: 90,
				})
			}
		}
		resultado, err := json.Marshal(plan)
		return string(resultado), err
	}

	consulta := strings.ToLower(strings.TrimSpace(texto))
	rol := RolDe(ctx)
	enfoque := "enfoque práctico para tu entrenamiento"
	if rol == "entrenador" {
		enfoque = "enfoque técnico de programación y coaching"
	} else if rol == "cliente" {
		enfoque = "guía clara y segura para ejecutar en sala"
	}

	switch {
	case strings.Contains(consulta, "rpe") || strings.Contains(consulta, "descanso") || strings.Contains(consulta, "fatiga"):
		return "**Gestión de RPE y descanso (" + enfoque + ")**\n" +
			"- **RPE 7–8 (2–3 RIR):** rango ideal para acumular volumen efectivo sin fatiga excesiva.\n" +
			"- **RPE 9–10:** resérvalo para la última serie de ejercicios seguros o bloques de pico; si la sensación es difícil, reduce 5–10% la carga o 1 serie.\n" +
			"- **Descansos recomendados:** 120–180 s en básicos compuestos (sentadilla, press, peso muerto) y 60–90 s en accesorios.\n" +
			"*Nota: respuesta generada en modo simulado.*", nil

	case strings.Contains(consulta, "alternativa") || strings.Contains(consulta, "ocupada") || strings.Contains(consulta, "sustitu"):
		return "**Sustitución equivalente en gimnasio (" + enfoque + ")**\n" +
			"- **Si falta barra o rack:** cambia sentadilla trasera por sentadilla goblet, prensa inclinada o búlgara con mancuernas.\n" +
			"- **Si falta máquina de jalón/remo:** usa dominadas asistidas, remo con mancuerna a una mano o remo invertido.\n" +
			"- **Criterio clave:** mantén el mismo patrón de movimiento y rango de **RPE 7–8** con 90 s de descanso.\n" +
			"*Nota: respuesta generada en modo simulado.*", nil

	case strings.Contains(consulta, "movilidad") || strings.Contains(consulta, "calentamiento"):
		return "**Calentamiento y movilidad pre-entreno (8–10 min · " + enfoque + ")**\n" +
			"- **Movilidad articular (3 min):** rotaciones torácicas, círculos de cadera 90/90 y dislocaciones de hombro con banda.\n" +
			"- **Activación (3 min):** 2 × 12 puente de glúteo + 2 × 10 plancha escapular.\n" +
			"- **Series de aproximación (3 min):** 2 series ligeras del primer ejercicio al 40% y 65% de tu carga objetivo.\n" +
			"*Nota: respuesta generada en modo simulado.*", nil

	default:
		return "**Propuesta GymCoach AI (" + enfoque + ")**\n" +
			"- **Estructura sugerida:** 1 ejercicio principal compuesto (3–4 series × 6–8 reps, RPE 7–8, descanso 120–150 s) + 2 accesorios guiados (3 series × 10–12 reps, RPE 8, descanso 75–90 s).\n" +
			"- **Progresión:** cuando completes todas las repeticiones por debajo de RPE 8 con buena técnica, incrementa 2.5 kg en la siguiente sesión.\n" +
			"- **Consulta recibida:** " + texto + "\n" +
			"*Nota: respuesta generada en modo simulado.*", nil
	}
}

type Servicio struct {
	modelo Modelo
}

func NuevoServicio(modelo Modelo) *Servicio {
	return &Servicio{modelo: modelo}
}

func (s *Servicio) Interpretar(ctx context.Context, texto string) (string, error) {
	if s == nil || s.modelo == nil {
		return "", ErrProveedorInvalido
	}
	if len([]rune(texto)) == 0 {
		return "", ErrTextoRequerido
	}
	if len([]rune(texto)) > 4000 {
		return "", ErrTextoMuyLargo
	}
	return s.modelo.Interpretar(ctx, texto)
}
