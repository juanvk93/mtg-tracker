package handlers

import (
	"strings"
	"testing"
	"time"
)

func TestFormatFechaHora(t *testing.T) {
	casos := map[time.Time]string{
		time.Date(2027, 1, 9, 18, 0, 0, 0, time.UTC):  "sábado 9 de enero de 2027 · 18:00",
		time.Date(2026, 12, 13, 9, 5, 0, 0, time.UTC): "domingo 13 de diciembre de 2026 · 09:05",
		time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC):  "miércoles 31 de marzo de 2027 · 00:00",
	}
	for t0, quiero := range casos {
		if got := FormatFechaHora(t0); got != quiero {
			t.Errorf("FormatFechaHora(%v) = %q, quiero %q", t0, got, quiero)
		}
	}
}

func TestProximoVisible(t *testing.T) {
	ahora := time.Date(2027, 1, 9, 12, 0, 0, 0, time.UTC)
	casos := []struct {
		nombre  string
		cuando  time.Time
		hay     bool
		cerrada bool
		quiero  bool
	}{
		{"sin fecha apuntada", time.Time{}, false, false, false},
		{"más adelante", time.Date(2027, 2, 6, 18, 0, 0, 0, time.UTC), true, false, true},
		{"hoy, ya empezado", time.Date(2027, 1, 9, 10, 0, 0, 0, time.UTC), true, false, true},
		{"ayer: se deja al navegador (puede ser hoy en su hora local)", time.Date(2027, 1, 8, 23, 0, 0, 0, time.UTC), true, false, true},
		{"anteayer", time.Date(2027, 1, 7, 23, 0, 0, 0, time.UTC), true, false, false},
		{"mirando una temporada cerrada", time.Date(2027, 2, 6, 18, 0, 0, 0, time.UTC), true, true, false},
	}
	for _, c := range casos {
		if got := proximoVisible(c.cuando, c.hay, ahora, c.cerrada); got != c.quiero {
			t.Errorf("%s: %v, quiero %v", c.nombre, got, c.quiero)
		}
	}
}

func TestGenerarICS(t *testing.T) {
	cuando := time.Date(2027, 1, 9, 18, 0, 0, 0, time.UTC)
	ahora := time.Date(2026, 12, 12, 21, 30, 15, 0, time.UTC)
	ics := generarICS(cuando, ahora, "mtg.example.onrender.com:443")
	for _, quiero := range []string{
		"BEGIN:VCALENDAR\r\nVERSION:2.0\r\n",
		"\r\nBEGIN:VEVENT\r\n",
		"\r\nUID:draft-20270109T180000@mtg.example.onrender.com\r\n",
		"\r\nDTSTAMP:20261212T213015Z\r\n",
		// Hora local «flotante»: sin Z ni zona horaria
		"\r\nDTSTART:20270109T180000\r\n",
		"\r\nDTEND:20270109T220000\r\n",
		"\r\nSUMMARY:Draft de Magic\r\n",
		"\r\nEND:VCALENDAR\r\n",
	} {
		if !strings.Contains(ics, quiero) {
			t.Errorf("al .ics le falta %q:\n%s", quiero, ics)
		}
	}
	if strings.Contains(strings.ReplaceAll(ics, "\r\n", ""), "\n") {
		t.Error("las líneas de un .ics terminan en CRLF")
	}
	// Un Host raro no se cuela en el UID
	if !strings.Contains(generarICS(cuando, ahora, "evil\r\nX:1"), "UID:draft-20270109T180000@mtg-draft-tracker\r\n") {
		t.Error("con un Host no válido el UID debe usar el dominio por defecto")
	}
}
