package handlers

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"mtg-tracker/internal/db"
)

// El próximo draft es una fecha y hora que apunta el admin. Se guarda y se muestra tal cual,
// como hora de la quedada, sin zona horaria: la cuenta atrás de la portada la calcula el
// navegador de cada uno (static/js/proximo.js) y el .ics la da como hora local.

// FormatoProximo es el formato del campo datetime-local del formulario y del atributo
// data-cuando de la portada (el navegador lo lee como hora local).
const FormatoProximo = "2006-01-02T15:04"

// DuracionDraft es lo que dura el evento del calendario. Es una estimación de una noche de
// draft; solo afecta al .ics.
const DuracionDraft = 4 * time.Hour

var (
	diasSemana = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	meses      = []string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio",
		"agosto", "septiembre", "octubre", "noviembre", "diciembre"}
)

// FormatFechaHora escribe una fecha y hora en español: «sábado 9 de enero de 2027 · 18:00».
func FormatFechaHora(t time.Time) string {
	return fmt.Sprintf("%s %d de %s de %d · %s", diasSemana[t.Weekday()], t.Day(), meses[t.Month()], t.Year(), t.Format("15:04"))
}

// proximoVisible decide si la portada enseña el próximo draft: no si su día ya pasó (con un
// día de margen, porque el servidor no sabe la hora local de cada uno; el navegador lo
// afina) ni si se está mirando a propósito una temporada cerrada.
func proximoVisible(cuando time.Time, hay bool, ahora time.Time, temporadaCerrada bool) bool {
	if !hay || temporadaCerrada {
		return false
	}
	a := ahora.UTC()
	ayer := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)
	dia := time.Date(cuando.Year(), cuando.Month(), cuando.Day(), 0, 0, 0, 0, time.UTC)
	return !dia.Before(ayer)
}

var reDominio = regexp.MustCompile(`^[a-z0-9.-]+$`)

// generarICS crea el evento de calendario (RFC 5545) del próximo draft. DTSTART y DTEND van
// en hora local «flotante» (sin Z ni zona), que cada calendario interpreta en su hora local.
func generarICS(cuando, ahora time.Time, host string) string {
	const f = "20060102T150405"
	dominio := strings.ToLower(host)
	if i := strings.LastIndex(dominio, ":"); i >= 0 {
		dominio = dominio[:i]
	}
	if !reDominio.MatchString(dominio) {
		dominio = "mtg-draft-tracker"
	}
	lineas := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//MTG Draft Tracker//ES",
		"CALSCALE:GREGORIAN",
		"METHOD:PUBLISH",
		"BEGIN:VEVENT",
		"UID:draft-" + cuando.Format(f) + "@" + dominio,
		"DTSTAMP:" + ahora.UTC().Format(f) + "Z",
		"DTSTART:" + cuando.Format(f),
		"DTEND:" + cuando.Add(DuracionDraft).Format(f),
		"SUMMARY:Draft de Magic",
		"END:VEVENT",
		"END:VCALENDAR",
	}
	return strings.Join(lineas, "\r\n") + "\r\n"
}

// AdminGuardarProximo apunta o cambia la fecha y hora del próximo draft.
func (a *AppHandlers) AdminGuardarProximo(w http.ResponseWriter, r *http.Request) {
	cuando, err := time.Parse(FormatoProximo, strings.TrimSpace(r.FormValue("cuando")))
	if err != nil {
		http.Error(w, "Fecha u hora no válidas: elige el día y la hora del próximo draft.", http.StatusBadRequest)
		return
	}
	if err := db.GuardarProximoDraft(a.DB, cuando); err != nil {
		log.Println("Error al guardar el próximo draft:", err)
		http.Error(w, "No se pudo guardar el próximo draft", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// AdminBorrarProximo quita la fecha del próximo draft.
func (a *AppHandlers) AdminBorrarProximo(w http.ResponseWriter, r *http.Request) {
	if err := db.BorrarProximoDraft(a.DB); err != nil {
		log.Println("Error al quitar el próximo draft:", err)
		http.Error(w, "No se pudo quitar el próximo draft", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// ProximoDraftICS descarga el próximo draft como evento de calendario (.ics).
func (a *AppHandlers) ProximoDraftICS(w http.ResponseWriter, r *http.Request) {
	cuando, hay, err := db.ObtenerProximoDraft(a.DB)
	if err != nil {
		log.Println("Error al leer el próximo draft:", err)
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	if !hay {
		http.Error(w, "No hay ningún draft apuntado.", http.StatusNotFound)
		return
	}
	cuerpo := generarICS(cuando, time.Now(), r.Host)
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="draft-`+cuando.Format("2006-01-02")+`.ics"`)
	w.Header().Set("Cache-Control", "no-cache")
	w.Write([]byte(cuerpo))
}
