package logros

import (
	"math"
	"sort"
	"strings"

	"mtg-tracker/internal/models"
)

// eloBase es el rating con el que empieza todo jugador (el mismo que db.EloInicial).
const eloBase = 1500.0

// ordenWUBRG es el orden canónico de los colores de Magic.
const ordenWUBRG = "WUBRG"

// perfil reúne las cifras de un jugador en la temporada, ya calculadas, para que cada
// logro del catálogo solo tenga que leer la suya.
type perfil struct {
	jugador   models.Jugador
	sesiones  int // drafts jugados
	v, d      int // victorias y derrotas (las derrotas, derivadas de las victorias ajenas)
	wr        float64
	optaRatio bool // jugó el mínimo de drafts para los títulos de porcentaje o media

	ganados        []SesionRef // drafts en los que fue quien más victorias tuvo
	segundos       int         // drafts en los que quedó 2º
	rachaW, rachaL int         // rachas más largas con V > D y con D > V
	hatTricks      []SesionRef // draft en el que completó cada racha de 3 drafts ganados

	eloPico, eloMin, eloFinal float64 // redondeados al entero
	conElo                    bool    // hay datos de Elo del jugador
	sorpresas                 int     // victorias contra rivales con más Elo en ese momento
	regicidios                []SesionRef

	mediaDerrotas     float64 // derrotas por draft
	desviacion        float64 // desviación del win rate entre drafts
	draftsConPartidas int

	vecesColor       map[string]int // drafts jugados con cada color
	colorV, colorD   map[string]int // victorias y derrotas en los drafts con cada color
	draftsConColores int
	mediaColores     float64
	combos           map[string]int // drafts con cada combinación ("UB")
	comboTop         string
	comboTopN        int
	alqColor         string // color con mejor win rate (mín. partidasAlquimista)
	alqWR            float64
	alqPartidas      int

	ganadasA    map[int]int // victorias sobre cada rival presente en la sesión
	perdidasCon map[int]int // derrotas contra cada rival
	bestia      models.Jugador
	bestiaN     int

	perfectos, rosquillas, dominios, puros, venganzas []SesionRef
	arcoiris, todosCaen, asistencia                   bool
	primeraSangre, brocheOro                          int // victorias si ganó el primer / último draft

	// Para la carta: notas por arquetipo (clave en minúsculas) y el mejor draft
	notas      map[string]*notaRepetida
	mejorDraft *draftDestacado

	// estado de las rachas mientras se recorren las sesiones
	actW, actL, actTop int
	totalColores       int
	wrs                []float64
	nDraft             int // drafts recorridos (orden de cada nota)
}

// notaRepetida cuenta cuántas veces escribió un jugador la misma nota (sin distinguir
// mayúsculas) y guarda cómo la escribió la última vez.
type notaRepetida struct {
	texto  string
	veces  int
	ultima int // nº de draft (en su orden) de la última vez
}

// draftDestacado es el mejor draft de un jugador: más victorias, luego menos derrotas
// y luego el más reciente.
type draftDestacado struct {
	ref  SesionRef
	v, d int
}

// Mínimos de algunos logros.
const (
	partidasAlquimista = 6 // partidas con un color para optar a Alquimista
	draftsRegularidad  = 3 // drafts con partidas para Mr. Regular y Montaña rusa
	rivalesTodosCaen   = 3 // rivales distintos para la insignia Todos caen
)

// construirPerfiles recorre la temporada en orden cronológico y calcula las cifras de
// todos los participantes (activos o no). Devuelve también cuántos drafts tienen algún
// resultado: los creados sin resultados todavía no cuentan para nada.
func construirPerfiles(t Temporada) (map[int]*perfil, int) {
	jugadores := make(map[int]models.Jugador, len(t.Jugadores))
	for _, j := range t.Jugadores {
		jugadores[j.ID] = j
	}
	var sesiones []Sesion
	for _, s := range t.Sesiones {
		if len(s.Participaciones) > 0 {
			sesiones = append(sesiones, s)
		}
	}

	perfiles := map[int]*perfil{}
	obtener := func(id int) *perfil {
		p, ok := perfiles[id]
		if !ok {
			j, ok := jugadores[id]
			if !ok {
				j = models.Jugador{ID: id} // sin datos: nunca opta (Activo = false)
			}
			p = &perfil{
				jugador:    j,
				vecesColor: map[string]int{}, colorV: map[string]int{}, colorD: map[string]int{},
				combos: map[string]int{}, ganadasA: map[int]int{}, perdidasCon: map[int]int{},
				notas: map[string]*notaRepetida{},
			}
			perfiles[id] = p
		}
		return p
	}

	type par [2]int // {a, b}
	type cruce struct{ aGanoB, bGanoA bool }
	ultimoCruce := map[par]cruce{} // último draft que jugaron juntos a y b
	yaJugaron := map[int]bool{}    // quién ha jugado algún draft antes del actual

	for i, s := range sesiones {
		ref := SesionRef{ID: s.ID, Fecha: s.Fecha, Descripcion: s.Descripcion}
		presentes := map[int]bool{}
		for _, pa := range s.Participaciones {
			presentes[pa.JugadorID] = true
		}

		// Victorias y derrotas de la sesión. Una victoria sobre alguien que no estaba en
		// la sesión cuenta para el ganador (como en el ranking) pero no es derrota de nadie.
		vict, derr := map[int]int{}, map[int]int{}
		gano := map[par]bool{}
		maxV := 0
		for _, pa := range s.Participaciones {
			vict[pa.JugadorID] = len(pa.Victorias)
			maxV = max(maxV, len(pa.Victorias))
			for _, r := range pa.Victorias {
				if presentes[r] && r != pa.JugadorID {
					derr[r]++
					gano[par{pa.JugadorID, r}] = true
				}
			}
		}

		// Líder del Elo al empezar el draft, entre quienes ya habían jugado: solo si es
		// único (redondeando como se muestra).
		lider := 0
		if len(yaJugaron) > 0 {
			mejor, empatados := math.Inf(-1), 0
			for id := range yaJugaron {
				e := math.Round(s.EloInicio[id])
				switch {
				case e > mejor:
					mejor, lider, empatados = e, id, 1
				case e == mejor:
					empatados++
				}
			}
			if empatados != 1 {
				lider = 0
			}
		}

		for _, pa := range s.Participaciones {
			id := pa.JugadorID
			p := obtener(id)
			v, d := vict[id], derr[id]
			p.sesiones++
			p.v += v
			p.d += d

			top := maxV > 0 && v == maxV
			pos := 1
			for _, otra := range s.Participaciones {
				if vict[otra.JugadorID] > v {
					pos++
				}
			}
			if pos == 2 {
				p.segundos++
			}
			if top {
				p.ganados = append(p.ganados, ref)
				p.actTop++
				if p.actTop == 3 {
					p.hatTricks = append(p.hatTricks, ref)
				}
			} else {
				p.actTop = 0
			}
			if i == 0 && top {
				p.primeraSangre = v
			}
			if i == len(sesiones)-1 && top {
				p.brocheOro = v
			}

			// Rachas como la racha récord del perfil: un draft empatado corta las dos
			switch {
			case v > d:
				p.actW++
				p.actL = 0
			case d > v:
				p.actL++
				p.actW = 0
			default:
				p.actW, p.actL = 0, 0
			}
			p.rachaW = max(p.rachaW, p.actW)
			p.rachaL = max(p.rachaL, p.actL)

			if v+d > 0 {
				p.wrs = append(p.wrs, float64(v)/float64(v+d)*100)
			}
			p.nDraft++
			if nota := strings.TrimSpace(pa.Notas); nota != "" {
				clave := strings.ToLower(nota)
				n := p.notas[clave]
				if n == nil {
					n = &notaRepetida{}
					p.notas[clave] = n
				}
				n.texto, n.ultima = nota, p.nDraft
				n.veces++
			}
			if m := p.mejorDraft; v > 0 && (m == nil || v > m.v || (v == m.v && d <= m.d)) {
				p.mejorDraft = &draftDestacado{ref: ref, v: v, d: d}
			}
			if d == 0 && v >= 2 {
				p.perfectos = append(p.perfectos, ref)
			}
			if v == 0 && d >= 2 {
				p.rosquillas = append(p.rosquillas, ref)
			}

			colores := ordenarColores(pa.Colores)
			if len(colores) >= 4 {
				p.dominios = append(p.dominios, ref)
			}
			if top && len(colores) == 1 {
				p.puros = append(p.puros, ref)
			}
			if len(colores) > 0 {
				p.draftsConColores++
				p.totalColores += len(colores)
				p.combos[strings.Join(colores, "")]++
			}
			for _, c := range colores {
				p.vecesColor[c]++
				p.colorV[c] += v
				p.colorD[c] += d
			}

			miElo := math.Round(s.EloInicio[id])
			for _, r := range pa.Victorias {
				if !presentes[r] || r == id {
					continue
				}
				p.ganadasA[r]++
				obtener(r).perdidasCon[id]++
				if math.Round(s.EloInicio[r]) > miElo {
					p.sorpresas++
				}
			}
			if lider != 0 && lider != id && gano[par{id, lider}] {
				p.regicidios = append(p.regicidios, ref)
			}
		}

		// Venganza servida: a gana a b en este draft cuando, en el último que jugaron
		// juntos, b le ganó y a no le devolvió la victoria. Cuenta una vez por draft.
		for _, pa := range s.Participaciones {
			a := pa.JugadorID
			for _, pb := range s.Participaciones {
				b := pb.JugadorID
				if a == b {
					continue
				}
				if prev, ok := ultimoCruce[par{a, b}]; ok && prev.bGanoA && !prev.aGanoB && gano[par{a, b}] {
					pf := obtener(a)
					if n := len(pf.venganzas); n == 0 || pf.venganzas[n-1].ID != s.ID {
						pf.venganzas = append(pf.venganzas, ref)
					}
				}
			}
		}
		for _, pa := range s.Participaciones {
			for _, pb := range s.Participaciones {
				a, b := pa.JugadorID, pb.JugadorID
				if a != b {
					ultimoCruce[par{a, b}] = cruce{aGanoB: gano[par{a, b}], bGanoA: gano[par{b, a}]}
				}
			}
		}
		for id := range presentes {
			yaJugaron[id] = true
		}
	}

	minSes := (len(sesiones) + 1) / 2
	for id, p := range perfiles {
		p.finalizar(t, sesiones, jugadores, id, minSes)
	}
	return perfiles, len(sesiones)
}

// finalizar calcula las cifras que dependen de toda la temporada.
func (p *perfil) finalizar(t Temporada, sesiones []Sesion, jugadores map[int]models.Jugador, id, minSes int) {
	if partidas := p.v + p.d; partidas > 0 {
		p.wr = redondear(float64(p.v)/float64(partidas)*100, 1)
	}
	p.optaRatio = p.sesiones > 0 && p.sesiones >= minSes
	if p.sesiones > 0 {
		p.mediaDerrotas = redondear(float64(p.d)/float64(p.sesiones), 2)
	}
	p.draftsConPartidas = len(p.wrs)
	p.desviacion = redondear(desviacionTipica(p.wrs), 1)
	if p.draftsConColores > 0 {
		p.mediaColores = redondear(float64(p.totalColores)/float64(p.draftsConColores), 2)
	}
	p.arcoiris = len(p.vecesColor) == len(ordenWUBRG)
	p.asistencia = len(sesiones) >= 2 && p.sesiones == len(sesiones)

	// Combinación más repetida; en empate, la de menos colores y primera en WUBRG
	for _, k := range clavesOrdenadas(p.combos) {
		if n := p.combos[k]; n > p.comboTopN {
			p.comboTop, p.comboTopN = k, n
		}
	}

	// Color con mejor win rate (mín. partidasAlquimista partidas); en empate, el de más
	// partidas y luego el primero en WUBRG
	for _, c := range ordenWUBRG {
		col := string(c)
		partidas := p.colorV[col] + p.colorD[col]
		if partidas < partidasAlquimista {
			continue
		}
		wr := redondear(float64(p.colorV[col])/float64(partidas)*100, 1)
		if p.alqColor == "" || wr > p.alqWR || (wr == p.alqWR && partidas > p.alqPartidas) {
			p.alqColor, p.alqWR, p.alqPartidas = col, wr, partidas
		}
	}

	// Rivales: solo cuentan los activos (un inactivo nunca aparece como rival)
	var rivales []int
	vistos := map[int]bool{}
	for _, m := range []map[int]int{p.ganadasA, p.perdidasCon} {
		for r := range m {
			if !vistos[r] && r != id && jugadores[r].Activo {
				vistos[r] = true
				rivales = append(rivales, r)
			}
		}
	}
	sort.Ints(rivales)
	todosCaidos := len(rivales) >= rivalesTodosCaen
	for _, r := range rivales {
		n := p.ganadasA[r]
		if n == 0 {
			todosCaidos = false
		}
		// Bestia negra: más victorias; en empate, contra quien menos ha perdido
		if n > p.bestiaN || (n == p.bestiaN && n > 0 && p.perdidasCon[r] < p.perdidasCon[p.bestia.ID]) {
			p.bestia, p.bestiaN = jugadores[r], n
		}
	}
	p.todosCaen = todosCaidos

	// Elo: los valores que fue teniendo (al inicio de cada draft y al final)
	primero := true
	anotar := func(e float64, ok bool) {
		if !ok {
			return
		}
		e = math.Round(e)
		if primero {
			p.eloPico, p.eloMin, primero = e, e, false
			return
		}
		p.eloPico = max(p.eloPico, e)
		p.eloMin = min(p.eloMin, e)
	}
	for _, s := range sesiones {
		e, ok := s.EloInicio[id]
		anotar(e, ok)
	}
	final, ok := t.EloFinal[id]
	anotar(final, ok)
	p.conElo = !primero
	if ok {
		p.eloFinal = math.Round(final)
	}
}

// ordenarColores devuelve una copia de los colores en orden WUBRG.
func ordenarColores(colores []string) []string {
	c := append([]string(nil), colores...)
	sort.SliceStable(c, func(i, k int) bool {
		return strings.Index(ordenWUBRG, c[i]) < strings.Index(ordenWUBRG, c[k])
	})
	return c
}

// clavesOrdenadas devuelve las combinaciones de menos a más colores y, a igual número,
// en orden WUBRG (las claves ya vienen ordenadas por dentro, como "UB").
func clavesOrdenadas(combos map[string]int) []string {
	claves := make([]string, 0, len(combos))
	for k := range combos {
		claves = append(claves, k)
	}
	posicion := func(k string) string {
		var b strings.Builder
		for _, c := range k {
			b.WriteByte(byte('0' + strings.IndexRune(ordenWUBRG, c)))
		}
		return b.String()
	}
	sort.Slice(claves, func(i, k int) bool {
		if len(claves[i]) != len(claves[k]) {
			return len(claves[i]) < len(claves[k])
		}
		return posicion(claves[i]) < posicion(claves[k])
	})
	return claves
}

// desviacionTipica es la desviación típica poblacional (la misma fórmula que
// db.CalcularDesviacionWinRate). Con menos de 2 valores devuelve 0.
func desviacionTipica(valores []float64) float64 {
	if len(valores) < 2 {
		return 0
	}
	media := 0.0
	for _, v := range valores {
		media += v
	}
	media /= float64(len(valores))
	suma := 0.0
	for _, v := range valores {
		suma += (v - media) * (v - media)
	}
	return math.Sqrt(suma / float64(len(valores)))
}

// redondear deja el valor con los decimales con los que se muestra, para que dos valores
// que se ven iguales empaten también al comparar.
func redondear(v float64, decimales int) float64 {
	f := math.Pow(10, float64(decimales))
	return math.Round(v*f) / f
}
