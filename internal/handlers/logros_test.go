package handlers

import (
	"testing"

	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
)

func TestCartasTemporada(t *testing.T) {
	ana := models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	beto := models.Jugador{ID: 2, Nombre: "Beto", Activo: true}
	eva := models.Jugador{ID: 5, Nombre: "Eva", Activo: false} // en el ranking, sin vitrina
	palmares := &logros.Resultado{Vitrinas: []logros.Vitrina{{Jugador: ana}, {Jugador: beto}}}
	ranking := []models.FilaRanking{{Jugador: eva}, {Jugador: beto}, {Jugador: ana}}
	temporada := models.Temporada{ID: 7, Anio: 2026}

	cartas := cartasTemporada(palmares, ranking, temporada)
	if len(cartas) != 2 {
		t.Fatalf("%d cartas, quiero 2 (Eva está inactiva)", len(cartas))
	}
	// Orden y puestos del ranking completo (Eva cuenta para el puesto y el total)
	if cartas[0].V.Jugador.ID != beto.ID || cartas[0].Posicion != 2 || cartas[0].Total != 3 || cartas[0].Rareza != logros.Rara {
		t.Errorf("primera carta: %s puesto %d/%d %s", cartas[0].V.Jugador.Nombre, cartas[0].Posicion, cartas[0].Total, cartas[0].Rareza)
	}
	if cartas[1].V.Jugador.ID != ana.ID || cartas[1].Posicion != 3 || cartas[1].Rareza != logros.Rara {
		t.Errorf("segunda carta: %s puesto %d %s", cartas[1].V.Jugador.Nombre, cartas[1].Posicion, cartas[1].Rareza)
	}
	if cartas[0].V != &palmares.Vitrinas[1] {
		t.Error("la carta debe apuntar a la vitrina del palmarés")
	}

	// Sin ranking (si fallara su carga) las cartas salen igual, sin puesto
	sin := cartasTemporada(palmares, nil, temporada)
	if len(sin) != 2 || sin[0].Posicion != 0 || sin[0].Rareza != logros.Comun {
		t.Errorf("sin ranking: %+v", sin)
	}
}
