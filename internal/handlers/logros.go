// logros.go — Títulos e insignias de temporada (cálculo en internal/logros).
package handlers

import (
	"log"
	"net/http"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/logros"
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
	palmares := a.logrosTemporada(temporada.ID)
	a.renderizar(w, "logros.html", map[string]interface{}{
		"Temporada":   temporada,
		"Temporadas":  temporadas,
		"Logros":      palmares,
		"Provisional": temporada.Estado == "activa",
		"SinDatos":    palmares == nil || palmares.Sesiones == 0,
	})
}
