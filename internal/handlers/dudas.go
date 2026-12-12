package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"mtg-tracker/internal/db"
)

// Dudas de la mesa: cualquiera puede enviar una desde el reglamento, con su nombre si quiere;
// caben como mucho db.MaxDudasPendientes sin resolver y, con la bandeja llena, la nueva se
// descarta y se avisa (decisiones del usuario). El admin las revisa en su panel.

const (
	MaxLargoDuda  = 500 // caracteres de la duda
	MaxLargoAutor = 40  // caracteres del nombre
)

// respuestaDuda es lo que recibe la página al enviar una duda.
type respuestaDuda struct {
	OK      bool   `json:"ok"`
	Mensaje string `json:"mensaje"`
}

// validarDuda limpia y comprueba lo que llega del formulario. Devuelve el texto, el autor y
// un mensaje de error para el usuario (vacío si todo está bien). Función pura.
func validarDuda(texto, autor string) (string, string, string) {
	texto = strings.TrimSpace(texto)
	autor = strings.Join(strings.Fields(autor), " ")
	switch {
	case texto == "":
		return "", "", "Escribe tu duda antes de enviarla."
	case utf8.RuneCountInString(texto) > MaxLargoDuda:
		return "", "", fmt.Sprintf("La duda es demasiado larga: como mucho %d caracteres.", MaxLargoDuda)
	case utf8.RuneCountInString(autor) > MaxLargoAutor:
		return "", "", fmt.Sprintf("El nombre es demasiado largo: como mucho %d caracteres.", MaxLargoAutor)
	}
	return texto, autor, ""
}

// EnviarDuda guarda una duda enviada desde el reglamento (POST /reglamento/duda).
func (a *AppHandlers) EnviarDuda(w http.ResponseWriter, r *http.Request) {
	responder := func(estado int, ok bool, mensaje string) {
		// Sin JavaScript el formulario se envía normal: se vuelve al reglamento
		if !strings.Contains(r.Header.Get("Accept"), "application/json") {
			http.Redirect(w, r, "/reglamento", http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(estado)
		json.NewEncoder(w).Encode(respuestaDuda{OK: ok, Mensaje: mensaje})
	}
	if !mismoOrigen(r) {
		responder(http.StatusForbidden, false, "Petición rechazada: no procede de esta web.")
		return
	}
	// Campo trampa: invisible para las personas; si viene relleno, es un bot. Se le contesta
	// como si nada para no darle pistas
	if r.FormValue("web") != "" {
		responder(http.StatusOK, true, "Duda enviada.")
		return
	}
	texto, autor, problema := validarDuda(r.FormValue("texto"), r.FormValue("autor"))
	if problema != "" {
		responder(http.StatusBadRequest, false, problema)
		return
	}
	creada, err := db.CrearDuda(a.DB, texto, autor)
	if err != nil {
		log.Println("Error al guardar una duda:", err)
		responder(http.StatusInternalServerError, false, "No se pudo enviar la duda. Prueba otra vez en un momento.")
		return
	}
	if !creada {
		responder(http.StatusConflict, false, fmt.Sprintf(
			"La bandeja de dudas está llena (%d pendientes): tu duda no se ha guardado. Prueba de nuevo cuando se hayan revisado.", db.MaxDudasPendientes))
		return
	}
	responder(http.StatusOK, true, "Duda enviada. Se revisará para la próxima tanda del reglamento.")
}

// AdminResolverDuda marca una duda como resuelta (deja sitio en la bandeja).
func (a *AppHandlers) AdminResolverDuda(w http.ResponseWriter, r *http.Request) {
	a.accionDuda(w, r, db.ResolverDuda, "resolver")
}

// AdminBorrarDuda borra una duda.
func (a *AppHandlers) AdminBorrarDuda(w http.ResponseWriter, r *http.Request) {
	a.accionDuda(w, r, db.BorrarDuda, "borrar")
}

func (a *AppHandlers) accionDuda(w http.ResponseWriter, r *http.Request, accion func(*sql.DB, int) error, nombre string) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Duda no válida", http.StatusBadRequest)
		return
	}
	if err := accion(a.DB, id); err != nil {
		errorBD(w, err, nombre+" la duda", "La duda no existe.", "")
		return
	}
	http.Redirect(w, r, "/admin#dudas", http.StatusFound)
}
