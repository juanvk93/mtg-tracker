package handlers

import (
	"testing"
	"time"

	"mtg-tracker/internal/db"
)

func TestConstruirGraficaEvolucionVacia(t *testing.T) {
	g := construirGraficaEvolucion(nil)
	if !g.Vacia {
		t.Fatal("una gráfica sin filas debería marcarse como Vacia")
	}
}

func TestConstruirGraficaEvolucion(t *testing.T) {
	f1 := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	f2 := time.Date(2026, 2, 14, 0, 0, 0, 0, time.UTC)
	filas := []db.EvolucionFila{
		{JugadorID: 1, Nombre: "Ana", Color: "#e63946", SesionID: 10, Fecha: f1, VictoriasSesion: 2},
		{JugadorID: 2, Nombre: "Bea", Color: "#2a9d5c", SesionID: 10, Fecha: f1, VictoriasSesion: 0},
		{JugadorID: 1, Nombre: "Ana", Color: "#e63946", SesionID: 11, Fecha: f2, VictoriasSesion: 1},
		{JugadorID: 2, Nombre: "Bea", Color: "#2a9d5c", SesionID: 11, Fecha: f2, VictoriasSesion: 3},
	}

	g := construirGraficaEvolucion(filas)
	if g.Vacia {
		t.Fatal("no debería estar vacía")
	}
	if len(g.Series) != 2 {
		t.Fatalf("quiero 2 series, tengo %d", len(g.Series))
	}
	if len(g.EjeX) != 2 {
		t.Fatalf("quiero 2 etiquetas de eje X (2 sesiones), tengo %d", len(g.EjeX))
	}

	// La serie está en orden de aparición: Ana primero. Acumulados: Ana 2→3, Bea 0→3.
	if g.Series[0].Jugador.Nombre != "Ana" || g.Series[0].Total != 3 {
		t.Errorf("serie 0 = (%q, total %d); quiero (Ana, 3)", g.Series[0].Jugador.Nombre, g.Series[0].Total)
	}
	if g.Series[1].Jugador.Nombre != "Bea" || g.Series[1].Total != 3 {
		t.Errorf("serie 1 = (%q, total %d); quiero (Bea, 3)", g.Series[1].Jugador.Nombre, g.Series[1].Total)
	}
	for _, s := range g.Series {
		if len(s.Puntos) != 2 {
			t.Errorf("serie %s: %d puntos, quiero 2", s.Jugador.Nombre, len(s.Puntos))
		}
		if s.PuntosStr == "" {
			t.Errorf("serie %s: PuntosStr no debería estar vacío", s.Jugador.Nombre)
		}
	}
}

func TestGraficaWinRateEmpiezaEnLaPrimeraPartida(t *testing.T) {
	f := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	filas := []db.EvolucionFila{
		{JugadorID: 1, Nombre: "Ana", SesionID: 1, Fecha: f(1), VictoriasSesion: 1},
		{JugadorID: 2, Nombre: "Bea", SesionID: 1, Fecha: f(1), DerrotasSesion: 1},
		{JugadorID: 1, Nombre: "Ana", SesionID: 2, Fecha: f(2), VictoriasSesion: 1},
		{JugadorID: 2, Nombre: "Bea", SesionID: 2, Fecha: f(2), DerrotasSesion: 1},
		// Carla se incorpora en la sesión 3
		{JugadorID: 3, Nombre: "Carla", SesionID: 3, Fecha: f(3), VictoriasSesion: 1},
		{JugadorID: 1, Nombre: "Ana", SesionID: 3, Fecha: f(3), DerrotasSesion: 1},
	}
	g := construirGraficaWinRate(filas)
	for _, s := range g.Series {
		if s.Jugador.Nombre == "Carla" {
			if len(s.Puntos) != 1 {
				t.Fatalf("Carla debería tener 1 punto (solo la sesión 3), tiene %d", len(s.Puntos))
			}
			if s.Puntos[0].X != g.EjeX[2].X {
				t.Errorf("el punto de Carla debería estar en la sesión 3")
			}
			if s.Total != 100 {
				t.Errorf("win rate final de Carla = %d, quiero 100", s.Total)
			}
		}
	}
}

func TestConstruirGraficaElo(t *testing.T) {
	if g := construirGraficaElo(nil); !g.Vacia {
		t.Error("sin drafts la gráfica debe estar vacía")
	}
	d := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	g := construirGraficaElo([]db.PuntoElo{{SesionID: 1, Fecha: d, Elo: 1530.4}, {SesionID: 2, Fecha: d.AddDate(0, 1, 0), Elo: 1488}})
	if g.Vacia || len(g.Puntos) != 3 || g.EjeX[0].Texto != "Inicio" || g.EjeX[1].Texto != "01/03" {
		t.Fatalf("debe empezar en «Inicio» y tener un punto por draft: %+v", g)
	}
	if g.Final != 1488 || g.Delta != -12 {
		t.Errorf("final %d delta %d, quiero 1488 y -12", g.Final, g.Delta)
	}
	// La línea de 1500 cae dentro del área de dibujo, y el primer punto está sobre ella
	if g.Y1500 <= 0 || g.Y1500 >= g.Alto || g.Puntos[0].Y != g.Y1500 {
		t.Errorf("la referencia de 1500 (%v) debe estar dentro y coincidir con el inicio (%v)", g.Y1500, g.Puntos[0].Y)
	}
	// Una variación de pocos puntos no debe ocupar toda la altura: rango mínimo de 50
	p := construirGraficaElo([]db.PuntoElo{{SesionID: 1, Fecha: d, Elo: 1502}})
	if p.EjeY[1].Texto == p.EjeY[0].Texto || p.Puntos[1].Y < 20 {
		t.Errorf("el rango debe ser de al menos 50: %+v", p.EjeY)
	}
}
