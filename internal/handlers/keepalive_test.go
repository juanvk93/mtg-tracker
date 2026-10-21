package handlers

import (
	"testing"
	"time"
)

func TestKeepAlive(t *testing.T) {
	var k KeepAlive
	if k.Activo() {
		t.Fatal("recién creado debería estar apagado")
	}
	k.Activar(time.Hour)
	if !k.Activo() {
		t.Fatal("tras Activar debería estar encendido")
	}
	k.Desactivar()
	if k.Activo() {
		t.Fatal("tras Desactivar debería estar apagado")
	}
	k.Activar(-time.Second) // duración ya vencida: equivale al apagado automático
	if k.Activo() {
		t.Fatal("con la duración vencida debería estar apagado")
	}
}

func TestFormatearRestante(t *testing.T) {
	casos := map[time.Duration]string{
		0:                            "",
		-time.Minute:                 "",
		30 * time.Second:             "1 min",
		12 * time.Minute:             "12 min",
		59*time.Minute + time.Second: "1 h 00 min",
		3*time.Hour + 5*time.Minute:  "3 h 05 min",
	}
	for d, want := range casos {
		if got := formatearRestante(d); got != want {
			t.Errorf("formatearRestante(%v) = %q, quiero %q", d, got, want)
		}
	}
}

func TestHorasValidas(t *testing.T) {
	if !horasValidas(horasKeepAliveDefecto) {
		t.Error("la duración por defecto debe estar entre las opciones")
	}
	if horasValidas(0) || horasValidas(24) {
		t.Error("solo deben aceptarse las duraciones del panel")
	}
}
