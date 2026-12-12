package handlers

import (
	"testing"
	"time"

	"mtg-tracker/internal/db"
	"mtg-tracker/internal/models"
)

func TestConstruirColecciones(t *testing.T) {
	ana := models.Jugador{ID: 1, Nombre: "Ana", Activo: true}
	beto := models.Jugador{ID: 2, Nombre: "Beto", Activo: true}
	dani := models.Jugador{ID: 4, Nombre: "Dani", Activo: false}
	mar := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	abr := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	may := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	filas := []db.FilaColeccion{
		// DSK: dos drafts. Ana 3V-1D, Beto 3V-2D (empate a victorias); Dani, inactivo, 5V
		{Coleccion: "DSK", SesionID: 1, Fecha: mar, Jugador: ana, Victorias: 2, Derrotas: 0},
		{Coleccion: "DSK", SesionID: 1, Fecha: mar, Jugador: beto, Victorias: 1, Derrotas: 2},
		{Coleccion: "DSK", SesionID: 1, Fecha: mar, Jugador: dani, Victorias: 5, Derrotas: 0},
		{Coleccion: "DSK", SesionID: 3, Fecha: may, Jugador: ana, Victorias: 1, Derrotas: 1},
		{Coleccion: "DSK", SesionID: 3, Fecha: may, Jugador: beto, Victorias: 2, Derrotas: 0},
		// Cubo: un draft en abril, nadie ganó nada (solo cuenta el draft)
		{Coleccion: "Cubo", SesionID: 2, Fecha: abr, Jugador: ana, Victorias: 0, Derrotas: 0},
	}
	got := construirColecciones(filas)
	if len(got) != 2 {
		t.Fatalf("quiero 2 colecciones, hay %d", len(got))
	}
	dsk, cubo := got[0], got[1]
	if dsk.Codigo != "DSK" || dsk.Drafts != 2 || dsk.Jugadores != 3 || !dsk.Ultimo.Equal(may) {
		t.Errorf("DSK (la del draft más reciente, primero): %+v", dsk)
	}
	if len(dsk.Lideres) != 2 || dsk.Lideres[0].Jugador.Nombre != "Ana" || dsk.Lideres[1].Jugador.Nombre != "Beto" {
		t.Fatalf("en DSK empatan Ana y Beto (Dani está inactivo y no opta): %+v", dsk.Lideres)
	}
	if dsk.Lideres[0].Victorias != 3 || dsk.Lideres[0].Derrotas != 1 || dsk.Lideres[1].Derrotas != 2 {
		t.Errorf("cada líder lleva su propio balance: %+v", dsk.Lideres)
	}
	if cubo.Etiqueta != "Cubo" || cubo.Codigo != "" || cubo.Drafts != 1 || len(cubo.Lideres) != 0 {
		t.Errorf("Cubo: %+v", cubo)
	}
	if construirColecciones(nil) == nil || len(construirColecciones(nil)) != 0 {
		t.Error("sin filas: lista vacía")
	}
}
