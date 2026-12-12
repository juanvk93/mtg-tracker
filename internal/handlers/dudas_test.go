package handlers

import (
	"strings"
	"testing"
)

func TestValidarDuda(t *testing.T) {
	texto, autor, problema := validarDuda("  ¿Cuenta el daño de comandante con infectar?  ", "  Ana   María ")
	if problema != "" || texto != "¿Cuenta el daño de comandante con infectar?" || autor != "Ana María" {
		t.Errorf("duda válida: %q %q %q", texto, autor, problema)
	}
	if _, _, p := validarDuda(" \n ", ""); p == "" {
		t.Error("una duda vacía no vale")
	}
	if _, _, p := validarDuda(strings.Repeat("ñ", MaxLargoDuda), ""); p != "" {
		t.Errorf("%d caracteres (aunque sean ñ) sí caben: %q", MaxLargoDuda, p)
	}
	if _, _, p := validarDuda(strings.Repeat("a", MaxLargoDuda+1), ""); p == "" {
		t.Error("una duda demasiado larga no vale")
	}
	if _, _, p := validarDuda("Duda", strings.Repeat("b", MaxLargoAutor+1)); p == "" {
		t.Error("un nombre demasiado largo no vale")
	}
}
