package db

import (
	"reflect"
	"testing"
	"time"

	"mtg-tracker/internal/models"
)

func fecha(s string) time.Time {
	f, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return f
}

func TestArmarDatosLogros(t *testing.T) {
	ana := models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	beto := models.Jugador{ID: 2, Nombre: "Beto", Activo: false}
	carla := models.Jugador{ID: 3, Nombre: "Carla", Activo: true}

	// Filas desordenadas a propósito: sesiones 20 y 10 el mismo día (gana el ID menor)
	// y la 30 antes que ambas.
	sesiones := []filaSesionLogros{
		{ID: 20, Fecha: fecha("2026-03-01"), Descripcion: "Segunda"},
		{ID: 10, Fecha: fecha("2026-03-01"), Descripcion: "Primera"},
		{ID: 30, Fecha: fecha("2026-02-01"), Descripcion: "Cero"},
	}
	resultados := []filaResultadoLogros{
		{ID: 103, SesionID: 10, Jugador: carla},
		{ID: 101, SesionID: 10, Jugador: ana, Notas: "Elfos"},
		{ID: 102, SesionID: 10, Jugador: beto},
		{ID: 201, SesionID: 20, Jugador: ana},
		{ID: 202, SesionID: 20, Jugador: carla},
		{ID: 999, SesionID: 77, Jugador: ana}, // sesión de otra temporada: se ignora
	}
	victorias := []filaVictoriaLogros{
		{ResultadoID: 101, RivalID: 3},
		{ResultadoID: 101, RivalID: 2},
		{ResultadoID: 103, RivalID: 2},
		{ResultadoID: 202, RivalID: 1},
		{ResultadoID: 555, RivalID: 1}, // resultado que no existe: se ignora
	}
	colores := []filaColorLogros{
		{ResultadoID: 101, Color: "G"},
		{ResultadoID: 101, Color: "W"},
		{ResultadoID: 101, Color: "U"},
		{ResultadoID: 999, Color: "R"},
	}

	got := armarDatosLogros(sesiones, resultados, victorias, colores)

	// Sesiones en orden cronológico (fecha y luego ID), también la que no tiene resultados
	var orden []int
	for _, s := range got.Sesiones {
		orden = append(orden, s.ID)
	}
	if !reflect.DeepEqual(orden, []int{30, 10, 20}) {
		t.Fatalf("orden de sesiones %v, quiero [30 10 20]", orden)
	}
	if len(got.Sesiones[0].Participaciones) != 0 {
		t.Errorf("la sesión 30 no tiene resultados y tiene %d", len(got.Sesiones[0].Participaciones))
	}

	// Participaciones por jugador, victorias por rival y colores en orden WUBRG
	s10 := got.Sesiones[1]
	var jugs []int
	for _, p := range s10.Participaciones {
		jugs = append(jugs, p.JugadorID)
	}
	if !reflect.DeepEqual(jugs, []int{1, 2, 3}) {
		t.Fatalf("participantes de la sesión 10: %v, quiero [1 2 3]", jugs)
	}
	pAna := s10.Participaciones[0]
	if !reflect.DeepEqual(pAna.Victorias, []int{2, 3}) {
		t.Errorf("victorias de Ana %v, quiero [2 3]", pAna.Victorias)
	}
	if !reflect.DeepEqual(pAna.Colores, []string{"W", "U", "G"}) {
		t.Errorf("colores de Ana %v, quiero [W U G]", pAna.Colores)
	}
	if pAna.Notas != "Elfos" {
		t.Errorf("notas de Ana %q", pAna.Notas)
	}
	if got.Sesiones[2].Participaciones[0].Victorias != nil {
		t.Errorf("Ana no ganó en la sesión 20: %v", got.Sesiones[2].Participaciones[0].Victorias)
	}

	// Jugadores únicos, por ID, con su estado activo
	if !reflect.DeepEqual(got.Jugadores, []models.Jugador{ana, beto, carla}) {
		t.Errorf("jugadores %+v", got.Jugadores)
	}

	// Elo: todos empiezan en el inicial, y el final coincide con el del ranking
	for _, s := range got.Sesiones[:2] {
		for _, j := range got.Jugadores {
			if s.EloInicio[j.ID] != EloInicial {
				t.Errorf("sesión %d, jugador %d empieza con %v", s.ID, j.ID, s.EloInicio[j.ID])
			}
		}
	}
	esperado := calcularElo([]partidaElo{{10, 1, 2}, {10, 1, 3}, {10, 3, 2}, {20, 3, 1}})
	for id, r := range esperado {
		if got.EloFinal[id] != r.Rating {
			t.Errorf("Elo final del jugador %d: %v, quiero %v", id, got.EloFinal[id], r.Rating)
		}
	}
	// Ana ganó sus dos partidas de la sesión 10 entre iguales: llega a la 20 con +32
	if !cerca(got.Sesiones[2].EloInicio[1], 1532) {
		t.Errorf("Ana empieza la sesión 20 con %v, quiero 1532", got.Sesiones[2].EloInicio[1])
	}
}

func TestArmarDatosLogrosVacia(t *testing.T) {
	got := armarDatosLogros(nil, nil, nil, nil)
	if len(got.Sesiones) != 0 || len(got.Jugadores) != 0 || len(got.EloFinal) != 0 {
		t.Errorf("temporada vacía: %+v", got)
	}
}
