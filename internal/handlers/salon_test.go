package handlers

import (
	"sort"
	"strings"
	"testing"
	"time"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/models"
)

// rankingsDe calcula el ranking de cada temporada a partir de los drafts, como
// db.ObtenerRanking: victorias, luego win rate y luego nombre. El Elo sale de elo[temporada][jugador].
func rankingsDe(filas []db.FilaSesion, elo map[int]map[int]int) map[int][]models.FilaRanking {
	acum := map[int]map[int]*models.FilaRanking{}
	for _, f := range filas {
		if acum[f.TemporadaID] == nil {
			acum[f.TemporadaID] = map[int]*models.FilaRanking{}
		}
		r, ok := acum[f.TemporadaID][f.Jugador.ID]
		if !ok {
			r = &models.FilaRanking{Jugador: f.Jugador, Elo: elo[f.TemporadaID][f.Jugador.ID]}
			acum[f.TemporadaID][f.Jugador.ID] = r
		}
		r.Victorias += f.Victorias
		r.Derrotas += f.Derrotas
	}
	res := map[int][]models.FilaRanking{}
	for t, m := range acum {
		for _, r := range m {
			r.Partidas = r.Victorias + r.Derrotas
			if r.Partidas > 0 {
				r.WinRate = float64(r.Victorias) / float64(r.Partidas) * 100
			}
			res[t] = append(res[t], *r)
		}
		sort.Slice(res[t], func(i, j int) bool {
			a, b := res[t][i], res[t][j]
			if a.Victorias != b.Victorias {
				return a.Victorias > b.Victorias
			}
			if a.WinRate != b.WinRate {
				return a.WinRate > b.WinRate
			}
			return a.Jugador.Nombre < b.Jugador.Nombre
		})
	}
	return res
}

func TestConstruirSalon(t *testing.T) {
	ana := models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	beto := models.Jugador{ID: 2, Nombre: "Beto", Activo: true}
	carla := models.Jugador{ID: 3, Nombre: "Carla", Activo: true}
	dani := models.Jugador{ID: 4, Nombre: "Dani", Activo: false} // inactivo: es historia y sale
	t2025 := models.Temporada{ID: 1, Anio: 2025, Estado: "cerrada"}
	t2026 := models.Temporada{ID: 2, Anio: 2026, Estado: "activa"}
	dia := func(a, m, d int) time.Time { return time.Date(a, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
	f := func(temp, sesion int, fecha time.Time, desc string, j models.Jugador, v, d int) db.FilaSesion {
		return db.FilaSesion{TemporadaID: temp, SesionID: sesion, Fecha: fecha, Descripcion: desc, Jugador: j, Victorias: v, Derrotas: d}
	}
	filas := []db.FilaSesion{
		// 2025 (cerrada): 2 drafts
		f(1, 10, dia(2025, 3, 1), "", ana, 2, 0), f(1, 10, dia(2025, 3, 1), "", beto, 0, 1), f(1, 10, dia(2025, 3, 1), "", dani, 0, 1),
		f(1, 11, dia(2025, 4, 1), "", dani, 2, 0), f(1, 11, dia(2025, 4, 1), "", ana, 0, 1), f(1, 11, dia(2025, 4, 1), "", beto, 0, 1),
		// 2026 (en curso): 3 drafts; Carla solo juega uno
		f(2, 20, dia(2026, 3, 1), "Draft marzo", beto, 3, 0), f(2, 20, dia(2026, 3, 1), "Draft marzo", ana, 0, 2),
		f(2, 21, dia(2026, 4, 1), "", beto, 1, 0), f(2, 21, dia(2026, 4, 1), "", carla, 1, 0), f(2, 21, dia(2026, 4, 1), "", ana, 0, 2),
		f(2, 22, dia(2026, 5, 1), "", beto, 2, 0), f(2, 22, dia(2026, 5, 1), "", ana, 0, 1),
	}
	elo := map[int]map[int]int{1: {1: 1520, 2: 1465, 4: 1515}, 2: {1: 1440, 2: 1560, 3: 1516}}
	s := construirSalon([]models.Temporada{t2025, t2026}, rankingsDe(filas, elo), filas)

	// Campeones: la más reciente primero, la en curso como provisional; en 2025 empatan Ana y
	// Dani a victorias y win rate, y gana Ana por nombre (como el ranking)
	if len(s.Campeones) != 2 {
		t.Fatalf("quiero 2 temporadas con podio, hay %d", len(s.Campeones))
	}
	nombres := func(p PodioTemporada) string {
		var n []string
		for _, f := range p.Podio {
			n = append(n, f.Jugador.Nombre)
		}
		return strings.Join(n, ",")
	}
	if c := s.Campeones[0]; c.Temporada.Anio != 2026 || !c.Provisional || nombres(c) != "Beto,Carla,Ana" {
		t.Errorf("podio 2026: %d %v %s", c.Temporada.Anio, c.Provisional, nombres(c))
	}
	if c := s.Campeones[1]; c.Temporada.Anio != 2025 || c.Provisional || nombres(c) != "Ana,Dani,Beto" {
		t.Errorf("podio 2025: %d %v %s", c.Temporada.Anio, c.Provisional, nombres(c))
	}

	// Clasificación histórica: victorias, luego win rate; el título solo cuenta temporadas cerradas
	var orden []string
	for _, h := range s.Historica {
		orden = append(orden, h.Jugador.Nombre)
	}
	if strings.Join(orden, ",") != "Beto,Dani,Ana,Carla" {
		t.Fatalf("orden histórico: %v", orden)
	}
	beto0, ana2 := s.Historica[0], s.Historica[2]
	if beto0.Victorias != 6 || beto0.Derrotas != 2 || beto0.Drafts != 5 || beto0.Temporadas != 2 || beto0.Titulos != 0 {
		t.Errorf("Beto histórico: %+v", beto0)
	}
	if ana2.Victorias != 2 || ana2.Derrotas != 6 || ana2.Titulos != 1 {
		t.Errorf("Ana histórico (campeona de 2025): %+v", ana2)
	}

	// Récords
	porTitulo := map[string]Record{}
	for _, r := range s.Records {
		porTitulo[r.Titulo] = r
	}
	quienes := func(r Record) string {
		var n []string
		for _, q := range r.Quienes {
			n = append(n, q.Jugador.Nombre)
		}
		return strings.Join(n, ",")
	}
	casos := []struct{ titulo, valor, quienes string }{
		{"Más victorias en una temporada", "6 victorias", "Beto"},
		// Carla tiene un 100 % en 2026, pero solo jugó 1 de 3 drafts: no llega a la mitad
		{"Mejor win rate en una temporada", "100.0 %", "Beto"},
		{"Racha más larga", "3 drafts seguidos", "Beto"},
		{"Más victorias en un solo draft", "3 victorias", "Beto"},
		{"Elo más alto", "1560", "Beto"},
		{"Más drafts jugados", "5 drafts", "Beto,Ana"},
	}
	for _, c := range casos {
		r, ok := porTitulo[c.titulo]
		if !ok {
			t.Errorf("falta el récord %q", c.titulo)
			continue
		}
		if r.Valor != c.valor || quienes(r) != c.quienes {
			t.Errorf("%s: %q de %s, quiero %q de %s", c.titulo, r.Valor, quienes(r), c.valor, c.quienes)
		}
	}
	if q := porTitulo["Racha más larga"].Quienes[0]; q.Detalle != "del 01/03/2026 al 01/05/2026 · sigue viva" || q.Provisional {
		t.Errorf("racha de Beto: %+v", q)
	}
	if q := porTitulo["Más victorias en un solo draft"].Quienes[0]; q.Detalle != "Draft marzo · 01/03/2026" || q.Enlace != "/sesion/20" || !q.Provisional {
		t.Errorf("mejor draft de Beto: %+v", q)
	}
	if q := porTitulo["Más victorias en una temporada"].Quienes[0]; q.Detalle != "Temporada 2026 · 6V–0D" || q.Enlace != "/temporada/2/resumen" || !q.Provisional {
		t.Errorf("más victorias de Beto: %+v", q)
	}

	// Sin drafts no hay nada que enseñar
	vacio := construirSalon([]models.Temporada{t2025}, map[int][]models.FilaRanking{}, nil)
	if len(vacio.Campeones) != 0 || len(vacio.Historica) != 0 || len(vacio.Records) != 0 {
		t.Errorf("salón vacío: %+v", vacio)
	}
}

func TestRecordMaxEmpatesYTope(t *testing.T) {
	var cands []int
	for i := 0; i < 7; i++ {
		cands = append(cands, 5)
	}
	cands = append(cands, 3)
	r, ok := recordMax(cands, func(v int) float64 { return float64(v) }, func(v int) Poseedor { return Poseedor{} })
	if !ok || r.valor != 5 || len(r.Quienes) != maxQuienes || r.Mas != 7-maxQuienes {
		t.Errorf("7 empatados a 5: %d enseñados y %d más (valor %v)", len(r.Quienes), r.Mas, r.valor)
	}
	if _, ok := recordMax([]int{}, func(v int) float64 { return 0 }, func(v int) Poseedor { return Poseedor{} }); ok {
		t.Error("sin candidatos no hay récord")
	}
}
