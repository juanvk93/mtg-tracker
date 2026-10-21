// Keep-alive bajo demanda: el admin lo enciende al empezar a jugar y lo apaga al acabar
package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// HorasKeepAlive son las duraciones que ofrece el panel. El apagado automático evita
// que el servicio se quede despierto para siempre si se olvida apagarlo.
var HorasKeepAlive = []int{2, 4, 6, 8}

// horasKeepAliveDefecto es la opción preseleccionada en el panel
const horasKeepAliveDefecto = 4

// KeepAlive guarda hasta cuándo debe mantenerse despierto el servicio. Vive solo en
// memoria: si Render reinicia o duerme el servicio, arranca apagado (que es lo que
// se quiere: sin sesión en curso, que duerma).
type KeepAlive struct {
	mu    sync.Mutex
	hasta time.Time
}

// Activar lo mantiene encendido durante d a partir de ahora
func (k *KeepAlive) Activar(d time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.hasta = time.Now().Add(d)
}

// Desactivar lo apaga en el acto
func (k *KeepAlive) Desactivar() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.hasta = time.Time{}
}

// Hasta devuelve la hora de apagado y si sigue activo en este momento
func (k *KeepAlive) Hasta() (time.Time, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.hasta, time.Now().Before(k.hasta)
}

// Activo indica si ahora mismo hay que generar actividad
func (k *KeepAlive) Activo() bool {
	_, activo := k.Hasta()
	return activo
}

// AdminKeepAlive enciende (accion=activar, con horas=N de HorasKeepAlive) o apaga
// (accion=desactivar) el keep-alive
func (a *AppHandlers) AdminKeepAlive(w http.ResponseWriter, r *http.Request) {
	switch r.FormValue("accion") {
	case "activar":
		horas, err := strconv.Atoi(r.FormValue("horas"))
		if err != nil || !horasValidas(horas) {
			http.Error(w, "Duración inválida", http.StatusBadRequest)
			return
		}
		a.KeepAlive.Activar(time.Duration(horas) * time.Hour)
	case "desactivar":
		a.KeepAlive.Desactivar()
	default:
		http.Error(w, "Acción inválida", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// formatearRestante da el tiempo que queda como "3 h 05 min" o "12 min" (redondeando
// hacia arriba, para no mostrar "0 min" mientras sigue activo)
func formatearRestante(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	mins := int((d + time.Minute - 1) / time.Minute)
	if mins < 60 {
		return fmt.Sprintf("%d min", mins)
	}
	return fmt.Sprintf("%d h %02d min", mins/60, mins%60)
}

func horasValidas(h int) bool {
	for _, v := range HorasKeepAlive {
		if v == h {
			return true
		}
	}
	return false
}
