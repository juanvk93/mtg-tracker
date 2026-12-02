// ranking.go — Datos de la vista de Ranking (y del modo TV): solo jugadores activos,
// con su forma reciente, los puestos ganados o perdidos en el último draft y la ventaja
// del líder. Todo se calcula aquí, en funciones puras, a partir del ranking y de la
// evolución por sesión que ya trae la capa db.
package handlers

import (
	"sort"
	"strconv"
	"strings"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
)

// draftsForma es cuántos drafts recientes se muestran en la forma.
const draftsForma = 5

// FilaVista es una fila del ranking con lo que añade la vista.
type FilaVista struct {
	models.FilaRanking
	Posicion int
	// Mov: puestos ganados (+) o perdidos (−) en el último draft. Nuevo: no tenía puesto
	// antes del último draft (debutó en él). Sin movimiento si solo hay un draft.
	Mov   int
	Nuevo bool
	// Forma: resultado de sus últimos drafts, del más antiguo al más reciente: "V" (más
	// victorias que derrotas), "D" (más derrotas) o "E" (empate).
	Forma []string
	// Titulo: su título principal en Logros ("" si no tiene).
	Titulo string
}

// soloActivos quita del ranking a los jugadores inactivos (conserva el orden).
func soloActivos(ranking []models.FilaRanking) []models.FilaRanking {
	var r []models.FilaRanking
	for _, f := range ranking {
		if f.Jugador.Activo {
			r = append(r, f)
		}
	}
	return r
}

// construirFilas prepara las filas del ranking de activos. evolucion son las victorias
// y derrotas de cada jugador en cada sesión, en orden cronológico; palmares puede ser
// nil (entonces no hay títulos).
func construirFilas(ranking []models.FilaRanking, evolucion []db.EvolucionFila, palmares *logros.Resultado) []FilaVista {
	activos := soloActivos(ranking)
	forma := formaReciente(evolucion)
	antes, ahora, hayMovimiento := posicionesUltimoDraft(evolucion, activos)

	filas := make([]FilaVista, len(activos))
	for i, f := range activos {
		fv := FilaVista{FilaRanking: f, Posicion: i + 1, Forma: forma[f.Jugador.ID]}
		if hayMovimiento {
			if pa, ok := antes[f.Jugador.ID]; ok {
				fv.Mov = pa - ahora[f.Jugador.ID]
			} else {
				fv.Nuevo = true
			}
		}
		if palmares != nil {
			if v := palmares.VitrinaDe(f.Jugador.ID); v != nil {
				fv.Titulo = v.Principal
			}
		}
		filas[i] = fv
	}
	return filas
}

// formaReciente devuelve, por jugador, el resultado de sus últimos draftsForma drafts.
func formaReciente(evolucion []db.EvolucionFila) map[int][]string {
	forma := map[int][]string{}
	for _, e := range evolucion {
		r := "E"
		switch {
		case e.VictoriasSesion > e.DerrotasSesion:
			r = "V"
		case e.DerrotasSesion > e.VictoriasSesion:
			r = "D"
		}
		forma[e.JugadorID] = append(forma[e.JugadorID], r)
	}
	for id, f := range forma {
		if len(f) > draftsForma {
			forma[id] = f[len(f)-draftsForma:]
		}
	}
	return forma
}

// posicionesUltimoDraft calcula el puesto de cada jugador activo antes del último draft
// y con todos los drafts, con el mismo criterio que el ranking (victorias, luego win
// rate) para que el movimiento sea coherente. Quien no había jugado antes del último
// draft no aparece en antes. hayMovimiento es false si solo hay un draft.
func posicionesUltimoDraft(evolucion []db.EvolucionFila, activos []models.FilaRanking) (antes, ahora map[int]int, hayMovimiento bool) {
	if len(evolucion) == 0 {
		return nil, nil, false
	}
	ultima := evolucion[len(evolucion)-1].SesionID
	sesiones := map[int]bool{}
	for _, e := range evolucion {
		sesiones[e.SesionID] = true
	}
	if len(sesiones) < 2 {
		return nil, nil, false
	}
	jugadores := make(map[int]models.Jugador, len(activos))
	for _, f := range activos {
		jugadores[f.Jugador.ID] = f.Jugador
	}
	return posiciones(evolucion, jugadores, ultima), posiciones(evolucion, jugadores, 0), true
}

// posiciones ordena a los jugadores dados por victorias y win rate con las sesiones de
// evolucion salvo excluir (0 = ninguna). Solo puntúa quien jugó alguna sesión contada.
func posiciones(evolucion []db.EvolucionFila, jugadores map[int]models.Jugador, excluir int) map[int]int {
	type acc struct {
		j    models.Jugador
		v, d int
	}
	totales := map[int]*acc{}
	for _, e := range evolucion {
		j, ok := jugadores[e.JugadorID]
		if !ok || e.SesionID == excluir {
			continue
		}
		a := totales[e.JugadorID]
		if a == nil {
			a = &acc{j: j}
			totales[e.JugadorID] = a
		}
		a.v += e.VictoriasSesion
		a.d += e.DerrotasSesion
	}
	lista := make([]*acc, 0, len(totales))
	for _, a := range totales {
		lista = append(lista, a)
	}
	wr := func(a *acc) float64 {
		if a.v+a.d == 0 {
			return 0
		}
		return float64(a.v) / float64(a.v+a.d)
	}
	sort.Slice(lista, func(i, k int) bool {
		a, b := lista[i], lista[k]
		if a.v != b.v {
			return a.v > b.v
		}
		if wa, wb := wr(a), wr(b); wa != wb {
			return wa > wb
		}
		if na, nb := strings.ToLower(a.j.Nombre), strings.ToLower(b.j.Nombre); na != nb {
			return na < nb
		}
		return a.j.ID < b.j.ID
	})
	pos := make(map[int]int, len(lista))
	for i, a := range lista {
		pos[a.j.ID] = i + 1
	}
	return pos
}

// ventajaLider describe la ventaja del 1º sobre el 2º: "2 victorias por delante de Ana",
// o el desempate por win rate si van igualados. "" si no hay segundo.
func ventajaLider(filas []FilaVista) string {
	if len(filas) < 2 {
		return ""
	}
	l, s := filas[0], filas[1]
	switch dif := l.Victorias - s.Victorias; {
	case dif == 1:
		return "1 victoria por delante de " + s.Jugador.Nombre
	case dif > 1:
		return strconv.Itoa(dif) + " victorias por delante de " + s.Jugador.Nombre
	case l.WinRate > s.WinRate:
		return "empatado a victorias con " + s.Jugador.Nombre + ", por delante en win rate"
	default:
		return "empatado con " + s.Jugador.Nombre
	}
}
