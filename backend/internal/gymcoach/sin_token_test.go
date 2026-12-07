package gymcoach

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Prueba de integración: arma el servidor entero (rutas, guardia y
// manejadores) y le envía cada petición SIN token.
//
// Es la prueba que cuida la puerta: ninguna ruta protegida responde sin
// token. Si mañana alguien saca una ruta del grupo protegido, esta
// prueba lo dice antes de que el cambio llegue a los usuarios.
func TestSinTokenLasRutasProtegidasResponden401(t *testing.T) {
	// CAMBIEN la lista: una fila por cada ruta de su matriz que NO sea
	// pública. Método, ruta con un id cualquiera, y cuerpo si lo lleva.
	protegidas := []struct{ metodo, ruta, cuerpo string }{
		{"GET", "/clientes", ""},
		{"POST", "/clientes", `{"nombre":"Ana","correo":"ana@example.test","objetivo":"Fuerza","entrenador_id":1}`},
		{"GET", "/rutinas", ""},
		{"POST", "/rutinas", `{"titulo":"Fuerza","descripcion":"Cuerpo completo","dias_semana":3,"cliente_id":1}`},
		{"GET", "/rutinas/1", ""},
		{"PUT", "/rutinas/1", `{"titulo":"Fuerza","descripcion":"Cuerpo completo","dias_semana":3,"cliente_id":1}`},
		{"PATCH", "/rutinas/1", `{"estado":"en_progreso"}`},
		{"DELETE", "/rutinas/1", ""},
		{"GET", "/ejercicios", ""},
		{"GET", "/ejercicios/wger?q=press", ""},
		{"POST", "/ejercicios", `{"nombre":"Sentadilla","descripcion":"Base","categoria":"Piernas","nivel":"principiante","guia":"Espalda neutra"}`},
		{"POST", "/ejercicios/wger/1/importar", ""},
		{"GET", "/rutinas/1/ejercicios", ""},
		{"POST", "/rutinas/1/ejercicios", `{"ejercicio_id":1,"dia":1,"series":3,"repeticiones":10,"rango_rpe":"7-8","descanso_seg":60}`},
		{"POST", "/rutinas/1/resultados", `{"rutina_ejercicio_id":1,"series_completadas":3,"repeticiones":10,"peso_kg":20,"rpe":7}`},
		{"GET", "/clientes/1/progreso", ""},
	}

	servidor := enrutadorCon("") // "" = nadie inició sesión

	for _, p := range protegidas {
		peticion := httptest.NewRequest(p.metodo, p.ruta,
			strings.NewReader(p.cuerpo))
		grabadora := httptest.NewRecorder()

		cayo := seCayo(t, func() { servidor.ServeHTTP(grabadora, peticion) })

		if cayo {
			t.Errorf("%s %s sin token: el guardia no la detuvo y la "+
				"petición llegó hasta la base de datos", p.metodo, p.ruta)
			continue
		}
		if grabadora.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sin token: se esperaba 401 y llegó %d",
				p.metodo, p.ruta, grabadora.Code)
		}
	}
}
