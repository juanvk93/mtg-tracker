package db

import (
	"math"
	"testing"
	"time"
)

func cerca(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestCalcularEloPrimeraPartida(t *testing.T) {
	// Entre iguales (1500 vs 1500) el ganador suma K/2 = 16 y el perdedor resta 16
	elo := calcularElo([]partidaElo{{SesionID: 1, Ganador: 1, Perdedor: 2}})
	if !cerca(elo[1].Rating, 1516) || !cerca(elo[2].Rating, 1484) {
		t.Errorf("got %v / %v, quiero 1516 / 1484", elo[1].Rating, elo[2].Rating)
	}
	if !cerca(elo[1].DeltaUltimo, 16) || !cerca(elo[2].DeltaUltimo, -16) {
		t.Errorf("deltas %v / %v", elo[1].DeltaUltimo, elo[2].DeltaUltimo)
	}
}

func TestCalcularEloGanarAlFuerteValeMas(t *testing.T) {
	// Sesión 1: A gana a B y a C (A sube, B y C bajan). Sesión 2: D gana a A, E gana a B.
	// D (que gana al líder) debe sumar más que E (que gana al que va abajo).
	elo := calcularElo([]partidaElo{
		{1, 1, 2}, {1, 1, 3},
		{2, 4, 1}, {2, 5, 2},
	})
	if !(elo[4].DeltaUltimo > elo[5].DeltaUltimo) {
		t.Errorf("ganar al líder (%.2f) debería valer más que ganar al último (%.2f)", elo[4].DeltaUltimo, elo[5].DeltaUltimo)
	}
}

func TestCalcularEloNoDependeDelOrdenDentroDeLaSesion(t *testing.T) {
	a := calcularElo([]partidaElo{{1, 1, 2}, {1, 2, 3}, {1, 3, 1}, {1, 1, 3}})
	b := calcularElo([]partidaElo{{1, 1, 3}, {1, 3, 1}, {1, 2, 3}, {1, 1, 2}})
	for id := 1; id <= 3; id++ {
		if !cerca(a[id].Rating, b[id].Rating) {
			t.Errorf("jugador %d: %.2f vs %.2f según el orden", id, a[id].Rating, b[id].Rating)
		}
	}
}

func TestCalcularEloSumaCero(t *testing.T) {
	// Lo que gana uno lo pierde otro: la media siempre sigue en 1500
	elo := calcularElo([]partidaElo{{1, 1, 2}, {1, 3, 2}, {2, 2, 1}, {2, 2, 3}, {3, 3, 1}})
	total := 0.0
	for _, r := range elo {
		total += r.Rating
	}
	if !cerca(total/float64(len(elo)), EloInicial) {
		t.Errorf("media %.2f, quiero %v", total/float64(len(elo)), EloInicial)
	}
}

func TestCalcularEloDeltaUltimoSoloDondeJugo(t *testing.T) {
	// El jugador 3 solo juega la sesión 1: su "último draft" es esa, no la 2
	elo := calcularElo([]partidaElo{{1, 3, 1}, {2, 1, 2}})
	if !cerca(elo[3].DeltaUltimo, 16) {
		t.Errorf("delta del jugador 3 = %.2f, quiero 16", elo[3].DeltaUltimo)
	}
}

func TestEloPorSesionCoincideConCalcularElo(t *testing.T) {
	// Tres sesiones con partidas y una vacía en medio; el jugador 9 nunca juega
	porSesion := [][]partidaElo{
		{{1, 1, 2}, {1, 1, 3}, {1, 3, 2}},
		{},
		{{3, 2, 1}, {3, 3, 1}},
		{{4, 1, 3}},
	}
	var todas []partidaElo
	for _, s := range porSesion {
		todas = append(todas, s...)
	}
	esperado := calcularElo(todas)

	inicio, final := eloPorSesion(porSesion, []int{1, 2, 3, 9})
	if len(inicio) != len(porSesion) {
		t.Fatalf("%d fotos de inicio, quiero %d", len(inicio), len(porSesion))
	}
	for id, r := range esperado {
		if final[id] != r.Rating {
			t.Errorf("jugador %d: final %v, calcularElo %v", id, final[id], r.Rating)
		}
	}
	if final[9] != EloInicial {
		t.Errorf("quien no juega debe seguir en %v, tiene %v", EloInicial, final[9])
	}
	// Al empezar la temporada todos están en el rating inicial
	for _, id := range []int{1, 2, 3, 9} {
		if inicio[0][id] != EloInicial {
			t.Errorf("inicio de la sesión 1, jugador %d: %v", id, inicio[0][id])
		}
	}
	// Tras la sesión 1 el jugador 1 ganó sus dos partidas entre iguales: +32
	if !cerca(inicio[1][1], 1532) {
		t.Errorf("inicio de la sesión 2, jugador 1: %v, quiero 1532", inicio[1][1])
	}
	// Una sesión sin partidas no cambia nada
	for id, r := range inicio[1] {
		if inicio[2][id] != r {
			t.Errorf("la sesión vacía cambió el rating del jugador %d: %v → %v", id, r, inicio[2][id])
		}
	}
}

func TestSerieEloJugador(t *testing.T) {
	d1 := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	d2 := d1.AddDate(0, 1, 0)
	d3 := d2.AddDate(0, 1, 0)
	sesiones := []sesionEloJugador{{ID: 1, Fecha: d1, Jugo: true}, {ID: 2, Fecha: d2, Jugo: false}, {ID: 3, Fecha: d3, Jugo: true}}
	partidas := []partidaElo{{SesionID: 1, Ganador: 1, Perdedor: 2}, {SesionID: 2, Ganador: 2, Perdedor: 3}, {SesionID: 3, Ganador: 2, Perdedor: 1}}

	serie := serieEloJugador(1, sesiones, partidas)
	if len(serie) != 2 || serie[0].SesionID != 1 || serie[1].SesionID != 3 {
		t.Fatalf("debe tener un punto por draft jugado (1 y 3): %+v", serie)
	}
	if math.Abs(serie[0].Elo-1516) > 0.01 {
		t.Errorf("tras ganar su primera partida debe tener 1516: %v", serie[0].Elo)
	}
	final := calcularElo(partidas)[1].Rating
	if math.Abs(serie[1].Elo-final) > 1e-9 {
		t.Errorf("el último punto (%v) debe ser el Elo del ranking (%v)", serie[1].Elo, final)
	}
	// Un draft jugado sin partidas repite el Elo que tenía; si nunca jugó una partida, 1500
	if s := serieEloJugador(9, []sesionEloJugador{{ID: 1, Fecha: d1, Jugo: true}}, partidas); len(s) != 1 || s[0].Elo != EloInicial {
		t.Errorf("sin partidas debe quedarse en %v: %+v", EloInicial, s)
	}
}
