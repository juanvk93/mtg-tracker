package handlers

import (
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/models"
)

// Salón de la fama (sección de la pestaña Logros): campeones de cada temporada, clasificación
// histórica y récords, con todas las temporadas. Decisiones del usuario: la temporada en
// curso cuenta, marcada como provisional, y salen también los jugadores inactivos, porque es
// historia (como el resumen de temporada; en los títulos de Logros, en cambio, no optan).

// maxQuienes es cuántos poseedores de un récord se enseñan; el resto sale como «y N más».
const maxQuienes = 4

// SalonVista es todo lo que pinta la sección.
type SalonVista struct {
	Campeones []PodioTemporada
	Historica []FilaHistorica
	Records   []Record
}

// PodioTemporada son los tres primeros de una temporada, según su ranking (como su resumen).
type PodioTemporada struct {
	Temporada   models.Temporada
	Provisional bool // la temporada sigue abierta
	Podio       []models.FilaRanking
}

// FilaHistorica suma lo de todas las temporadas de un jugador.
type FilaHistorica struct {
	Jugador    models.Jugador
	Temporadas int
	Drafts     int
	Victorias  int
	Derrotas   int
	WinRate    float64
	Titulos    int // temporadas cerradas que ha ganado
}

// Record es un récord con quién o quiénes lo tienen (empates incluidos).
type Record struct {
	Titulo  string
	Nota    string // cómo se cuenta
	Valor   string
	Quienes []Poseedor // los que se enseñan (como mucho maxQuienes)
	Mas     int        // cuántos empatados más no se enseñan
}

// Poseedor es un jugador que tiene un récord, con dónde lo consiguió.
type Poseedor struct {
	Jugador     models.Jugador
	Detalle     string
	Enlace      string // a la sesión o al resumen de la temporada, si lo hay
	Provisional bool   // es de la temporada en curso (o la racha sigue viva): puede cambiar
}

// construirSalon monta el salón con las temporadas, el ranking de cada una (que ya trae
// victorias, derrotas y Elo, inactivos incluidos) y el resultado de cada jugador en cada
// draft. Función pura (sin BD) para poder probarla.
func construirSalon(temporadas []models.Temporada, rankings map[int][]models.FilaRanking, filas []db.FilaSesion) SalonVista {
	var s SalonVista
	porID := map[int]models.Temporada{}
	for _, t := range temporadas {
		porID[t.ID] = t
	}
	activa := func(id int) bool { return porID[id].Estado == "activa" }

	// Temporadas de la más reciente a la más antigua
	orden := append([]models.Temporada(nil), temporadas...)
	sort.SliceStable(orden, func(i, j int) bool { return orden[i].Anio > orden[j].Anio })

	// --- Campeones (y títulos de la clasificación histórica) ---
	titulos := map[int]int{}
	for _, t := range orden {
		var podio []models.FilaRanking
		for _, f := range rankings[t.ID] {
			if f.Partidas > 0 && len(podio) < 3 {
				podio = append(podio, f)
			}
		}
		if len(podio) == 0 {
			continue
		}
		s.Campeones = append(s.Campeones, PodioTemporada{Temporada: t, Provisional: t.Estado == "activa", Podio: podio})
		if t.Estado != "activa" {
			titulos[podio[0].Jugador.ID]++
		}
	}

	// --- Drafts por temporada y por jugador, a partir de cada resultado ---
	type clave struct{ temporada, jugador int }
	draftsTemporada := map[int]map[int]bool{} // temporada → sesiones con resultados
	draftsJugadorTemp := map[clave]int{}
	historica := map[int]*FilaHistorica{}
	tempsJugador := map[int]map[int]bool{}
	var ordenJugadores []int
	for _, f := range filas {
		if draftsTemporada[f.TemporadaID] == nil {
			draftsTemporada[f.TemporadaID] = map[int]bool{}
		}
		draftsTemporada[f.TemporadaID][f.SesionID] = true
		draftsJugadorTemp[clave{f.TemporadaID, f.Jugador.ID}]++
		h, ok := historica[f.Jugador.ID]
		if !ok {
			h = &FilaHistorica{Jugador: f.Jugador}
			historica[f.Jugador.ID] = h
			tempsJugador[f.Jugador.ID] = map[int]bool{}
			ordenJugadores = append(ordenJugadores, f.Jugador.ID)
		}
		h.Drafts++
		h.Victorias += f.Victorias
		h.Derrotas += f.Derrotas
		tempsJugador[f.Jugador.ID][f.TemporadaID] = true
	}

	// --- Clasificación histórica: victorias, luego win rate, drafts y nombre ---
	for _, id := range ordenJugadores {
		h := historica[id]
		h.Temporadas = len(tempsJugador[id])
		h.Titulos = titulos[id]
		if p := h.Victorias + h.Derrotas; p > 0 {
			h.WinRate = float64(h.Victorias) / float64(p) * 100
		}
		s.Historica = append(s.Historica, *h)
	}
	sort.SliceStable(s.Historica, func(i, j int) bool {
		a, b := s.Historica[i], s.Historica[j]
		if a.Victorias != b.Victorias {
			return a.Victorias > b.Victorias
		}
		if a.WinRate != b.WinRate {
			return a.WinRate > b.WinRate
		}
		if a.Drafts != b.Drafts {
			return a.Drafts > b.Drafts
		}
		return a.Jugador.Nombre < b.Jugador.Nombre
	})

	// --- Récords ---
	// Candidatos de una temporada (ranking con partidas), de la más reciente a la más antigua
	type candTemp struct {
		fila models.FilaRanking
		t    models.Temporada
	}
	var porTemporada []candTemp
	for _, t := range orden {
		for _, f := range rankings[t.ID] {
			if f.Partidas > 0 {
				porTemporada = append(porTemporada, candTemp{f, t})
			}
		}
	}
	detalleTemp := func(c candTemp) Poseedor {
		return Poseedor{
			Jugador:     c.fila.Jugador,
			Detalle:     fmt.Sprintf("Temporada %d · %dV–%dD", c.t.Anio, c.fila.Victorias, c.fila.Derrotas),
			Enlace:      fmt.Sprintf("/temporada/%d/resumen", c.t.ID),
			Provisional: c.t.Estado == "activa",
		}
	}

	// 1) Más victorias en una temporada
	if r, ok := recordMax(porTemporada, func(c candTemp) float64 { return float64(c.fila.Victorias) }, detalleTemp); ok {
		r.Titulo, r.Nota = "Más victorias en una temporada", ""
		r.Valor = plural(int(r.valor), "victoria", "victorias")
		s.Records = append(s.Records, r.Record)
	}

	// 2) Mejor win rate en una temporada, jugando al menos la mitad de sus drafts
	var conMinimo []candTemp
	for _, c := range porTemporada {
		if 2*draftsJugadorTemp[clave{c.t.ID, c.fila.Jugador.ID}] >= len(draftsTemporada[c.t.ID]) {
			conMinimo = append(conMinimo, c)
		}
	}
	if r, ok := recordMax(conMinimo, func(c candTemp) float64 { return math.Round(c.fila.WinRate*10) / 10 }, detalleTemp); ok {
		r.Titulo, r.Nota = "Mejor win rate en una temporada", "Jugando al menos la mitad de sus drafts"
		r.Valor = fmt.Sprintf("%.1f %%", r.valor)
		s.Records = append(s.Records, r.Record)
	}

	// 3) Racha más larga: drafts seguidos (de los que jugó) con más victorias que derrotas,
	// a través de todas las temporadas
	type racha struct {
		jugador     models.Jugador
		largo       int
		desde, hast time.Time
		viva        bool
	}
	actual := map[int]*racha{}
	mejor := map[int]racha{}
	ultimaTemp := map[int]int{}
	for _, f := range filas {
		id := f.Jugador.ID
		ultimaTemp[id] = f.TemporadaID
		a := actual[id]
		if f.Victorias > f.Derrotas {
			if a == nil {
				a = &racha{jugador: f.Jugador, desde: f.Fecha}
				actual[id] = a
			}
			a.largo++
			a.hast = f.Fecha
			// Con dos rachas igual de largas vale la más reciente
			if a.largo >= mejor[id].largo {
				mejor[id] = *a
			}
		} else {
			actual[id] = nil
		}
	}
	var rachas []racha
	for _, id := range ordenJugadores {
		m, ok := mejor[id]
		if !ok || m.largo == 0 {
			continue
		}
		// Sigue viva si no se ha cortado y su último draft es de la temporada en curso
		m.viva = actual[id] != nil && actual[id].largo == m.largo && activa(ultimaTemp[id])
		rachas = append(rachas, m)
	}
	if r, ok := recordMax(rachas, func(c racha) float64 { return float64(c.largo) }, func(c racha) Poseedor {
		detalle := "del " + c.desde.Format("02/01/2006") + " al " + c.hast.Format("02/01/2006")
		if c.largo == 1 {
			detalle = "el " + c.desde.Format("02/01/2006")
		}
		if c.viva {
			detalle += " · sigue viva" // ya dice que puede cambiar: no se marca además como provisional
		}
		return Poseedor{Jugador: c.jugador, Detalle: detalle}
	}); ok && r.valor >= 2 {
		r.Titulo, r.Nota = "Racha más larga", "Drafts seguidos con más victorias que derrotas"
		r.Valor = plural(int(r.valor), "draft seguido", "drafts seguidos")
		s.Records = append(s.Records, r.Record)
	}

	// 4) Más victorias en un solo draft
	if r, ok := recordMax(filas, func(f db.FilaSesion) float64 { return float64(f.Victorias) }, func(f db.FilaSesion) Poseedor {
		nombre := f.Descripcion
		if nombre == "" {
			nombre = "Draft del " + f.Fecha.Format("02/01/2006")
		} else {
			nombre += " · " + f.Fecha.Format("02/01/2006")
		}
		return Poseedor{Jugador: f.Jugador, Detalle: nombre, Enlace: fmt.Sprintf("/sesion/%d", f.SesionID), Provisional: activa(f.TemporadaID)}
	}); ok && r.valor > 0 {
		r.Titulo, r.Nota = "Más victorias en un solo draft", ""
		r.Valor = plural(int(r.valor), "victoria", "victorias")
		s.Records = append(s.Records, r.Record)
	}

	// 5) Elo más alto al final de una temporada (en la que sigue abierta, el de ahora)
	if r, ok := recordMax(porTemporada, func(c candTemp) float64 { return float64(c.fila.Elo) }, func(c candTemp) Poseedor {
		p := detalleTemp(c)
		p.Detalle = fmt.Sprintf("Temporada %d", c.t.Anio)
		return p
	}); ok {
		r.Titulo, r.Nota = "Elo más alto", "Al acabar una temporada; en la que está en curso, el de ahora"
		r.Valor = fmt.Sprintf("%d", int(r.valor))
		s.Records = append(s.Records, r.Record)
	}

	// 6) Más drafts jugados
	if r, ok := recordMax(s.Historica, func(h FilaHistorica) float64 { return float64(h.Drafts) }, func(h FilaHistorica) Poseedor {
		return Poseedor{Jugador: h.Jugador, Detalle: "en " + plural(h.Temporadas, "temporada", "temporadas")}
	}); ok {
		r.Titulo, r.Nota = "Más drafts jugados", "Sumando todas las temporadas"
		r.Valor = plural(int(r.valor), "draft", "drafts")
		s.Records = append(s.Records, r.Record)
	}
	return s
}

// recordCalculado lleva el valor del récord para darle formato después.
type recordCalculado struct {
	Record
	valor float64
}

// recordMax busca el valor máximo y a todos los que lo tienen, en el orden en que llegan.
// Devuelve false si no hay candidatos.
func recordMax[T any](candidatos []T, valor func(T) float64, poseedor func(T) Poseedor) (recordCalculado, bool) {
	if len(candidatos) == 0 {
		return recordCalculado{}, false
	}
	max := math.Inf(-1)
	for _, c := range candidatos {
		if v := valor(c); v > max {
			max = v
		}
	}
	r := recordCalculado{valor: max}
	for _, c := range candidatos {
		if valor(c) != max {
			continue
		}
		if len(r.Quienes) < maxQuienes {
			r.Quienes = append(r.Quienes, poseedor(c))
		} else {
			r.Mas++
		}
	}
	return r, true
}

func plural(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// salonDeLaFama carga los datos de todas las temporadas y monta el salón. Si algo falla lo
// registra y devuelve nil: la página de Logros se pinta igual, sin la sección.
func (a *AppHandlers) salonDeLaFama(temporadas []models.Temporada) *SalonVista {
	filas, err := db.ObtenerResultadosTodasLasSesiones(a.DB)
	if err != nil {
		log.Println("Error al cargar los drafts para el salón de la fama:", err)
		return nil
	}
	if len(filas) == 0 {
		return nil
	}
	rankings := map[int][]models.FilaRanking{}
	for _, t := range temporadas {
		r, err := db.ObtenerRanking(a.DB, t.ID)
		if err != nil {
			log.Printf("Error al cargar el ranking de %d para el salón de la fama: %v", t.Anio, err)
			return nil
		}
		rankings[t.ID] = r
	}
	s := construirSalon(temporadas, rankings, filas)
	return &s
}
