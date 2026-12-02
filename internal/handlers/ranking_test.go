package handlers

import (
	"reflect"
	"testing"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
)

func evo(sesion, jugador, v, d int) db.EvolucionFila {
	return db.EvolucionFila{SesionID: sesion, JugadorID: jugador, VictoriasSesion: v, DerrotasSesion: d}
}

var (
	rkAna  = models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	rkBeto = models.Jugador{ID: 2, Nombre: "Beto", Activo: true}
	rkCris = models.Jugador{ID: 3, Nombre: "Cris", Activo: true}
	rkEva  = models.Jugador{ID: 5, Nombre: "Eva", Activo: false}
)

func TestConstruirFilas(t *testing.T) {
	// Antes del último draft (3): Beto 3V, Ana 2V, Eva 2V; Cris debuta en el 3.
	// Con el 3: Ana 4V, Beto 3V, Cris 1V (Eva, inactiva, no cuenta).
	evolucion := []db.EvolucionFila{
		evo(1, 1, 1, 1), evo(1, 2, 2, 0), evo(1, 5, 1, 1),
		evo(2, 1, 1, 1), evo(2, 2, 1, 1), evo(2, 5, 1, 0),
		evo(3, 1, 2, 0), evo(3, 2, 0, 2), evo(3, 3, 1, 1),
	}
	ranking := []models.FilaRanking{
		{Jugador: rkAna, Victorias: 4, Derrotas: 2},
		{Jugador: rkBeto, Victorias: 3, Derrotas: 3},
		{Jugador: rkEva, Victorias: 2, Derrotas: 1},
		{Jugador: rkCris, Victorias: 1, Derrotas: 1},
	}
	palmares := &logros.Resultado{Vitrinas: []logros.Vitrina{{Jugador: rkAna, Principal: "Rey de la mesa"}}}

	filas := construirFilas(ranking, evolucion, palmares)
	var nombres []string
	for _, f := range filas {
		nombres = append(nombres, f.Jugador.Nombre)
	}
	if !reflect.DeepEqual(nombres, []string{"Ana", "Beto", "Cris"}) {
		t.Fatalf("filas %v: Eva (inactiva) no debe salir", nombres)
	}
	ana, beto, cris := filas[0], filas[1], filas[2]
	if ana.Posicion != 1 || cris.Posicion != 3 {
		t.Errorf("posiciones %d / %d", ana.Posicion, cris.Posicion)
	}
	// Ana pasa del 2º al 1º y Beto del 1º al 2º; Cris es nuevo
	if ana.Mov != 1 || beto.Mov != -1 || ana.Nuevo || !cris.Nuevo {
		t.Errorf("movimiento: Ana %+d, Beto %+d, Cris nuevo=%v", ana.Mov, beto.Mov, cris.Nuevo)
	}
	if !reflect.DeepEqual(ana.Forma, []string{"E", "E", "V"}) || !reflect.DeepEqual(beto.Forma, []string{"V", "E", "D"}) {
		t.Errorf("forma: Ana %v, Beto %v", ana.Forma, beto.Forma)
	}
	if ana.Titulo != "Rey de la mesa" || beto.Titulo != "" {
		t.Errorf("títulos: %q / %q", ana.Titulo, beto.Titulo)
	}
	if v := ventajaLider(filas); v != "1 victoria por delante de Beto" {
		t.Errorf("ventaja: %q", v)
	}
}

func TestFormaSoloUltimos5(t *testing.T) {
	var evolucion []db.EvolucionFila
	for s, vd := range [][2]int{{2, 0}, {0, 2}, {1, 1}, {2, 0}, {2, 0}, {0, 2}, {1, 0}} {
		evolucion = append(evolucion, evo(s+1, 1, vd[0], vd[1]))
	}
	if f := formaReciente(evolucion)[1]; !reflect.DeepEqual(f, []string{"E", "V", "V", "D", "V"}) {
		t.Errorf("forma %v, quiero los 5 últimos [E V V D V]", f)
	}
}

func TestSinMovimientoConUnDraft(t *testing.T) {
	filas := construirFilas(
		[]models.FilaRanking{{Jugador: rkAna, Victorias: 1}, {Jugador: rkBeto}},
		[]db.EvolucionFila{evo(1, 1, 1, 0), evo(1, 2, 0, 1)}, nil)
	for _, f := range filas {
		if f.Mov != 0 || f.Nuevo {
			t.Errorf("%s: con un solo draft no hay movimiento (%+d, nuevo=%v)", f.Jugador.Nombre, f.Mov, f.Nuevo)
		}
	}
}

func TestVentajaLider(t *testing.T) {
	fila := func(j models.Jugador, v int, wr float64) FilaVista {
		return FilaVista{FilaRanking: models.FilaRanking{Jugador: j, Victorias: v, WinRate: wr}}
	}
	casos := []struct {
		filas []FilaVista
		want  string
	}{
		{[]FilaVista{fila(rkAna, 5, 50)}, ""},
		{[]FilaVista{fila(rkAna, 5, 50), fila(rkBeto, 2, 60)}, "3 victorias por delante de Beto"},
		{[]FilaVista{fila(rkAna, 5, 60), fila(rkBeto, 5, 50)}, "empatado a victorias con Beto, por delante en win rate"},
		{[]FilaVista{fila(rkAna, 5, 50), fila(rkBeto, 5, 50)}, "empatado con Beto"},
	}
	for _, c := range casos {
		if got := ventajaLider(c.filas); got != c.want {
			t.Errorf("ventaja %q, quiero %q", got, c.want)
		}
	}
}
