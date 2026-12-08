package repositorio

import (
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/ServerA-Burgos_Capa/internal/gymcoach/dominio"
)

// Sembrar carga entrenadores, clientes, rutinas y ejercicios de ejemplo.
func Sembrar(db *gorm.DB) error {
	entrenador := dominio.Entrenador{Nombre: "Entrenador de ejemplo", Correo: "entrenador@example.test"}
	if err := db.Where("correo = ?", entrenador.Correo).FirstOrCreate(&entrenador).Error; err != nil {
		return err
	}

	clientes := []dominio.Cliente{
		{Nombre: "Daniela Vera", Correo: "daniela@example.test", Objetivo: "Mejorar fuerza general", EntrenadorID: entrenador.ID},
		{Nombre: "Luis Mera", Correo: "luis@example.test", Objetivo: "Aumentar resistencia", EntrenadorID: entrenador.ID},
	}
	for i := range clientes {
		if err := db.Where("correo = ?", clientes[i].Correo).FirstOrCreate(&clientes[i]).Error; err != nil {
			return err
		}
	}

	rutinas := []dominio.Rutina{
		{
			Titulo: "Fuerza inicial", Descripcion: "Rutina de cuerpo completo con cargas progresivas.",
			DiasSemana: 3, Estado: "pendiente", ClienteID: clientes[0].ID,
		},
		{
			Titulo: "Resistencia base", Descripcion: "Trabajo de acondicionamiento y movilidad.",
			DiasSemana: 4, Estado: "en_progreso", ClienteID: clientes[1].ID,
		},
	}
	for i := range rutinas {
		rutinas[i].EntrenadorAutorID = &entrenador.ID
		if err := db.Where("titulo = ? AND cliente_id = ?", rutinas[i].Titulo, rutinas[i].ClienteID).
			FirstOrCreate(&rutinas[i]).Error; err != nil {
			return err
		}
	}

	ejercicios := []dominio.Ejercicio{
		{
			Nombre: "Sentadilla trasera", Descripcion: "Movimiento de pierna con barra apoyada sobre los trapecios.",
			Categoria: "Piernas", Nivel: "intermedio",
			Guia: "Mantenga la columna neutra, descienda con control y empuje el suelo al subir.",
		},
		{
			Nombre: "Press de banca", Descripcion: "Empuje horizontal con barra para el tren superior.",
			Categoria: "Pecho", Nivel: "intermedio",
			Guia: "Retraiga escápulas, descienda la barra al esternón y extienda los codos sin perder control.",
		},
		{
			Nombre: "Remo con mancuerna", Descripcion: "Jalon unilateral para espalda dorsal.",
			Categoria: "Espalda", Nivel: "principiante",
			Guia: "Mantenga el tronco estable y lleve el codo hacia la cadera sin girar el torso.",
		},
		{
			Nombre: "Plancha abdominal", Descripcion: "Ejercicio isométrico de estabilidad central.",
			Categoria: "Core", Nivel: "principiante",
			Guia: "Alinee hombros, caderas y tobillos mientras mantiene una respiración continua.",
		},
	}
	for i := range ejercicios {
		if err := db.Where("nombre = ?", ejercicios[i].Nombre).FirstOrCreate(&ejercicios[i]).Error; err != nil {
			return err
		}
	}

	asignaciones := []dominio.RutinaEjercicio{
		{RutinaID: rutinas[0].ID, EjercicioID: ejercicios[0].ID, Dia: 1, Series: 4, Repeticiones: 8, RangoRPE: "7-8", DescansoSeg: 120, Notas: "Técnica prioritaria"},
		{RutinaID: rutinas[0].ID, EjercicioID: ejercicios[1].ID, Dia: 1, Series: 4, Repeticiones: 8, RangoRPE: "7-8", DescansoSeg: 120, Notas: "Control excéntrico"},
		{RutinaID: rutinas[0].ID, EjercicioID: ejercicios[3].ID, Dia: 2, Series: 3, Repeticiones: 30, RangoRPE: "6-7", DescansoSeg: 45, Notas: "30 segundos por serie"},
	}
	for i := range asignaciones {
		if err := db.Where("rutina_id = ? AND ejercicio_id = ? AND dia = ?",
			asignaciones[i].RutinaID, asignaciones[i].EjercicioID, asignaciones[i].Dia).
			FirstOrCreate(&asignaciones[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
