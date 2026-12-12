// logros.go — Títulos e insignias de temporada (cálculo en internal/logros).
package handlers

import (
	"log"
	"net/http"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/logros"
	"mtg-tracker/internal/models"
)

// logrosTemporada carga la temporada y calcula su palmarés. Solo optan los jugadores
// activos (lo decide logros.Calcular). Si la carga falla devuelve nil y lo deja en el
// log: las vistas se muestran igual, sin la sección de logros.
func (a *AppHandlers) logrosTemporada(temporadaID int) *logros.Resultado {
	datos, err := db.ObtenerDatosLogros(a.DB, temporadaID)
	if err != nil {
		log.Printf("logros de la temporada %d: %v", temporadaID, err)
		return nil
	}
	r := logros.Calcular(datos)
	return &r
}

// Logros muestra los títulos e insignias de la temporada seleccionada: carrera
// provisional si la temporada sigue abierta, palmarés si ya está cerrada.
func (a *AppHandlers) Logros(w http.ResponseWriter, r *http.Request) {
	temporada, temporadas, ok := a.resolverTemporada(r)
	if !ok {
		a.renderizar(w, "logros.html", map[string]interface{}{"SinDatos": true})
		return
	}
	// Salón de la fama: todas las temporadas, sea cual sea la elegida
	salon := a.salonDeLaFama(temporadas)
	palmares := a.logrosTemporada(temporada.ID)
	var cartas []CartaVista
	if palmares != nil {
		ranking, err := db.ObtenerRanking(a.DB, temporada.ID)
		if err != nil {
			log.Printf("ranking para las cartas de la temporada %d: %v", temporada.ID, err)
		}
		// Puesto y total entre activos, como en la vista de Ranking
		cartas = cartasTemporada(palmares, soloActivos(ranking), temporada)
	}
	a.renderizar(w, "logros.html", map[string]interface{}{
		"Temporada":   temporada,
		"Temporadas":  temporadas,
		"Logros":      palmares,
		"Cartas":      cartas,
		"Provisional": temporada.Estado == "activa",
		"SinDatos":    palmares == nil || palmares.Sesiones == 0,
		"Salon":       salon,
	})
}

// CartaVista es lo que pinta el partial cartaTemporada: la vitrina del jugador (con su
// carta) y lo que sale del ranking: su puesto, cuántos hay y la rareza de la carta.
type CartaVista struct {
	V         *logros.Vitrina
	Posicion  int // 0 si no está en el ranking
	Total     int
	Rareza    logros.Rareza
	Temporada models.Temporada
}

// nuevaCartaVista completa la carta con el puesto del jugador en el ranking.
func nuevaCartaVista(v *logros.Vitrina, posicion, total int, temporada models.Temporada) CartaVista {
	c := CartaVista{V: v, Posicion: posicion, Total: total, Temporada: temporada, Rareza: logros.Comun}
	if posicion > 0 {
		c.Rareza = logros.RarezaPorPuesto(posicion, total)
	}
	return c
}

// cartasTemporada devuelve la carta de cada jugador que opta a logros, en el orden del
// ranking que recibe (el puesto y el total salen de él: se le pasa el de activos).
func cartasTemporada(palmares *logros.Resultado, ranking []models.FilaRanking, temporada models.Temporada) []CartaVista {
	var cartas []CartaVista
	for i, f := range ranking {
		if v := palmares.VitrinaDe(f.Jugador.ID); v != nil {
			cartas = append(cartas, nuevaCartaVista(v, i+1, len(ranking), temporada))
		}
	}
	// Por si alguno no estuviera en el ranking (no debería pasar), al final
	if len(cartas) < len(palmares.Vitrinas) {
		for i := range palmares.Vitrinas {
			v := &palmares.Vitrinas[i]
			dentro := false
			for _, c := range cartas {
				dentro = dentro || c.V == v
			}
			if !dentro {
				cartas = append(cartas, nuevaCartaVista(v, 0, len(ranking), temporada))
			}
		}
	}
	return cartas
}
