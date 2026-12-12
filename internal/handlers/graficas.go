// graficas.go — Precalcula la geometría de la gráfica de evolución del ranking
// (victorias acumuladas por sesión) para que la plantilla solo tenga que pintar el SVG.
package handlers

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/models"
)

// PuntoSVG es un punto en coordenadas del lienzo SVG.
type PuntoSVG struct {
	X float64
	Y float64
}

// SerieEvolucion es la línea de un jugador (victorias acumuladas por sesión).
type SerieEvolucion struct {
	Jugador   models.Jugador
	Puntos    []PuntoSVG
	PuntosStr string // atributo "points" de la polilínea
	Total     int
}

// EtiquetaEje es una etiqueta posicionada de un eje.
type EtiquetaEje struct {
	X     float64
	Y     float64
	Texto string
}

// GraficaEvolucion contiene todo lo necesario para pintar el SVG.
type GraficaEvolucion struct {
	Ancho  float64
	Alto   float64
	Series []SerieEvolucion
	EjeX   []EtiquetaEje
	EjeY   []EtiquetaEje
	PlotX0 float64
	PlotX1 float64
	Vacia  bool
}

// construirGraficaEvolucion transforma las filas cronológicas en geometría SVG.
func construirGraficaEvolucion(filas []db.EvolucionFila) GraficaEvolucion {
	g := GraficaEvolucion{Ancho: 680, Alto: 260}
	padLeft, padRight, padTop, padBottom := 34.0, 26.0, 16.0, 30.0
	if len(filas) == 0 {
		g.Vacia = true
		return g
	}

	// Sesiones únicas en orden cronológico (una fila representativa por sesión).
	var sesiones []db.EvolucionFila
	posSesion := map[int]int{}
	for _, f := range filas {
		if _, ok := posSesion[f.SesionID]; !ok {
			posSesion[f.SesionID] = len(sesiones)
			sesiones = append(sesiones, f)
		}
	}
	n := len(sesiones)

	// Acumulado de victorias por jugador y sesión, en orden de aparición.
	type acc struct {
		jug models.Jugador
		cum []int
	}
	orden := []int{}
	jugMap := map[int]*acc{}
	for _, f := range filas {
		a, ok := jugMap[f.JugadorID]
		if !ok {
			a = &acc{
				jug: models.Jugador{ID: f.JugadorID, Nombre: f.Nombre, Color: f.Color, Avatar: f.Avatar},
				cum: make([]int, n),
			}
			jugMap[f.JugadorID] = a
			orden = append(orden, f.JugadorID)
		}
		a.cum[posSesion[f.SesionID]] += f.VictoriasSesion
	}

	// Convertir a suma acumulada y hallar el máximo para escalar el eje Y.
	maxY := 1
	for _, id := range orden {
		a := jugMap[id]
		suma := 0
		for i := 0; i < n; i++ {
			suma += a.cum[i]
			a.cum[i] = suma
			if suma > maxY {
				maxY = suma
			}
		}
	}

	plotW := g.Ancho - padLeft - padRight
	plotH := g.Alto - padTop - padBottom
	xDe := func(i int) float64 {
		if n == 1 {
			return padLeft + plotW/2
		}
		return padLeft + float64(i)*plotW/float64(n-1)
	}
	yDe := func(v int) float64 {
		return padTop + plotH - float64(v)/float64(maxY)*plotH
	}

	for _, id := range orden {
		a := jugMap[id]
		s := SerieEvolucion{Jugador: a.jug, Total: a.cum[n-1]}
		var b strings.Builder
		for i := 0; i < n; i++ {
			x, y := redondea(xDe(i)), redondea(yDe(a.cum[i]))
			s.Puntos = append(s.Puntos, PuntoSVG{X: x, Y: y})
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%g,%g", x, y)
		}
		s.PuntosStr = b.String()
		g.Series = append(g.Series, s)
	}

	for i := 0; i < n; i++ {
		g.EjeX = append(g.EjeX, EtiquetaEje{X: redondea(xDe(i)), Y: g.Alto - padBottom + 14, Texto: sesiones[i].Fecha.Format("02/01")})
	}
	for _, v := range gridValores(maxY) {
		g.EjeY = append(g.EjeY, EtiquetaEje{X: padLeft, Y: redondea(yDe(v)), Texto: strconv.Itoa(v)})
	}
	g.PlotX0 = padLeft
	g.PlotX1 = g.Ancho - padRight
	return g
}

// construirGraficaWinRate dibuja la evolución del win rate acumulado (0-100%) por sesión.
func construirGraficaWinRate(filas []db.EvolucionFila) GraficaEvolucion {
	g := GraficaEvolucion{Ancho: 680, Alto: 260}
	padLeft, padRight, padTop, padBottom := 40.0, 26.0, 16.0, 30.0
	if len(filas) == 0 {
		g.Vacia = true
		return g
	}

	var sesiones []db.EvolucionFila
	posSesion := map[int]int{}
	for _, f := range filas {
		if _, ok := posSesion[f.SesionID]; !ok {
			posSesion[f.SesionID] = len(sesiones)
			sesiones = append(sesiones, f)
		}
	}
	n := len(sesiones)

	type acc struct {
		jug        models.Jugador
		cumV, cumD []int
	}
	orden := []int{}
	jugMap := map[int]*acc{}
	for _, f := range filas {
		a, ok := jugMap[f.JugadorID]
		if !ok {
			a = &acc{
				jug:  models.Jugador{ID: f.JugadorID, Nombre: f.Nombre, Color: f.Color, Avatar: f.Avatar},
				cumV: make([]int, n),
				cumD: make([]int, n),
			}
			jugMap[f.JugadorID] = a
			orden = append(orden, f.JugadorID)
		}
		p := posSesion[f.SesionID]
		a.cumV[p] += f.VictoriasSesion
		a.cumD[p] += f.DerrotasSesion
	}

	plotW := g.Ancho - padLeft - padRight
	plotH := g.Alto - padTop - padBottom
	xDe := func(i int) float64 {
		if n == 1 {
			return padLeft + plotW/2
		}
		return padLeft + float64(i)*plotW/float64(n-1)
	}
	yDe := func(pct float64) float64 { return padTop + plotH - pct/100*plotH }

	for _, id := range orden {
		a := jugMap[id]
		s := SerieEvolucion{Jugador: a.jug}
		var b strings.Builder
		sumV, sumD := 0, 0
		var ultimoPct float64
		for i := 0; i < n; i++ {
			sumV += a.cumV[i]
			sumD += a.cumD[i]
			// Hasta su primera partida no hay win rate: la línea empieza ahí. Pintar un 0%
			// en las sesiones anteriores parecería que el jugador se hundió.
			if sumV+sumD == 0 {
				continue
			}
			pct := float64(sumV) / float64(sumV+sumD) * 100
			ultimoPct = pct
			x, y := redondea(xDe(i)), redondea(yDe(pct))
			if len(s.Puntos) > 0 {
				b.WriteByte(' ')
			}
			s.Puntos = append(s.Puntos, PuntoSVG{X: x, Y: y})
			fmt.Fprintf(&b, "%g,%g", x, y)
		}
		s.PuntosStr = b.String()
		s.Total = int(ultimoPct + 0.5)
		g.Series = append(g.Series, s)
	}

	for i := 0; i < n; i++ {
		g.EjeX = append(g.EjeX, EtiquetaEje{X: redondea(xDe(i)), Y: g.Alto - padBottom + 14, Texto: sesiones[i].Fecha.Format("02/01")})
	}
	for _, v := range []int{0, 50, 100} {
		g.EjeY = append(g.EjeY, EtiquetaEje{X: padLeft, Y: redondea(yDe(float64(v))), Texto: strconv.Itoa(v)})
	}
	g.PlotX0 = padLeft
	g.PlotX1 = g.Ancho - padRight
	return g
}

// gridValores devuelve los valores de las líneas guía del eje Y.
func gridValores(maxY int) []int {
	if maxY <= 2 {
		vals := make([]int, 0, maxY+1)
		for v := 0; v <= maxY; v++ {
			vals = append(vals, v)
		}
		return vals
	}
	return []int{0, maxY / 2, maxY}
}

// redondea deja un decimal para no ensuciar el SVG con floats largos.
func redondea(f float64) float64 {
	return float64(int(f*10)) / 10
}

// PuntoEloSVG es un punto de la gráfica de Elo con su texto de ayuda (fecha y Elo).
type PuntoEloSVG struct {
	X, Y   float64
	Titulo string
}

// GraficaElo es la geometría de la evolución del Elo de un jugador en su perfil.
type GraficaElo struct {
	Ancho, Alto    float64
	Puntos         []PuntoEloSVG
	PuntosStr      string
	EjeX, EjeY     []EtiquetaEje
	Y1500          float64 // altura de la línea de referencia (el Elo con el que empieza todo el mundo)
	PlotX0, PlotX1 float64
	Final, Delta   int // Elo actual y cuánto ha ganado o perdido desde 1500
	Vacia          bool
}

// construirGraficaElo dibuja el Elo del jugador tras cada draft que jugó, empezando en
// un punto «Inicio» con el Elo inicial. La escala siempre incluye 1500.
func construirGraficaElo(puntos []db.PuntoElo) GraficaElo {
	g := GraficaElo{Ancho: 680, Alto: 220}
	if len(puntos) == 0 {
		g.Vacia = true
		return g
	}
	padLeft, padRight, padTop, padBottom := 44.0, 26.0, 14.0, 30.0

	valores := []float64{db.EloInicial}
	for _, p := range puntos {
		valores = append(valores, p.Elo)
	}
	lo, hi := db.EloInicial, db.EloInicial
	for _, v := range valores {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	// Márgenes en múltiplos de 25 y un rango mínimo de 50 para que una variación pequeña no parezca enorme
	lo = math.Floor((lo-5)/25) * 25
	hi = math.Ceil((hi+5)/25) * 25
	if hi-lo < 50 {
		medio := (hi + lo) / 2
		lo, hi = math.Floor((medio-25)/25)*25, math.Ceil((medio+25)/25)*25
	}

	n := len(valores)
	plotW := g.Ancho - padLeft - padRight
	plotH := g.Alto - padTop - padBottom
	xDe := func(i int) float64 { return padLeft + float64(i)*plotW/float64(n-1) }
	yDe := func(v float64) float64 { return padTop + plotH - (v-lo)/(hi-lo)*plotH }

	var b strings.Builder
	for i, v := range valores {
		x, y := redondea(xDe(i)), redondea(yDe(v))
		etiqueta, titulo := "Inicio", fmt.Sprintf("Inicio de la temporada · %d", int(math.Round(v)))
		if i > 0 {
			etiqueta = puntos[i-1].Fecha.Format("02/01")
			titulo = fmt.Sprintf("%s · %d", puntos[i-1].Fecha.Format("02/01/2006"), int(math.Round(v)))
		}
		g.Puntos = append(g.Puntos, PuntoEloSVG{X: x, Y: y, Titulo: titulo})
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%g,%g", x, y)
		g.EjeX = append(g.EjeX, EtiquetaEje{X: x, Y: g.Alto - padBottom + 14, Texto: etiqueta})
	}
	g.PuntosStr = b.String()
	for _, v := range []float64{lo, hi} {
		g.EjeY = append(g.EjeY, EtiquetaEje{X: padLeft, Y: redondea(yDe(v)), Texto: strconv.Itoa(int(v))})
	}
	g.Y1500 = redondea(yDe(db.EloInicial))
	g.PlotX0, g.PlotX1 = padLeft, g.Ancho-padRight
	g.Final = int(math.Round(valores[n-1]))
	g.Delta = g.Final - int(db.EloInicial)
	return g
}
