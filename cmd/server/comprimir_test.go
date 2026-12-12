package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAceptaGzip(t *testing.T) {
	casos := map[string]bool{
		"":                       false,
		"gzip":                   true,
		"gzip, deflate, br":      true,
		"br;q=1.0, gzip;q=0.8":   true,
		"GZIP":                   true,
		"*":                      true,
		"deflate, br":            false,
		"gzip;q=0":               false,
		"gzip; q=0.0, deflate":   false,
		"identity, gzip;q=0.001": true,
	}
	for cabecera, quiero := range casos {
		if got := aceptaGzip(cabecera); got != quiero {
			t.Errorf("aceptaGzip(%q) = %v, quiero %v", cabecera, got, quiero)
		}
	}
}

// descomprimir devuelve el cuerpo de la respuesta, descomprimido si viene en gzip.
func descomprimir(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if rec.Header().Get("Content-Encoding") != "gzip" {
		return rec.Body.String()
	}
	r, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip mal formado: %v", err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("leer gzip: %v", err)
	}
	return string(b)
}

func TestComprimir(t *testing.T) {
	html := "<!DOCTYPE html><html><body>" + strings.Repeat("<p>Arrolla y toque mortal</p>", 200) + "</body></html>"
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 2000)...)
	dir := t.TempDir()
	css := strings.Repeat(".rg-ficha { scroll-margin-top: 166px; }\n", 100)
	if err := os.WriteFile(filepath.Join(dir, "main.css"), []byte(css), 0o644); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/html", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, html) })
	mux.HandleFunc("/png", func(w http.ResponseWriter, r *http.Request) { w.Write(png) })
	mux.HandleFunc("/404", func(w http.ResponseWriter, r *http.Request) { http.Error(w, html, http.StatusNotFound) })
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(dir))))
	h := comprimir(mux)

	pide := func(metodo, ruta string, cabeceras map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, ruta, nil)
		for k, v := range cabeceras {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	gz := map[string]string{"Accept-Encoding": "gzip, deflate, br"}

	// HTML con gzip: comprimido, sin Content-Length, y se descomprime a lo mismo
	rec := pide("GET", "/html", gz)
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("el HTML debería ir comprimido; cabeceras %v", rec.Header())
	}
	if rec.Header().Get("Content-Length") != "" {
		t.Error("una respuesta comprimida no puede llevar el Content-Length del original")
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") {
		t.Error("falta Vary: Accept-Encoding")
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("Content-Type deducido %q", rec.Header().Get("Content-Type"))
	}
	if rec.Body.Len() >= len(html) {
		t.Errorf("no ha reducido el tamaño: %d >= %d", rec.Body.Len(), len(html))
	}
	if got := descomprimir(t, rec); got != html {
		t.Error("el HTML descomprimido no coincide con el original")
	}

	// Sin Accept-Encoding, o con gzip;q=0: tal cual
	for _, cab := range []map[string]string{nil, {"Accept-Encoding": "gzip;q=0"}} {
		rec = pide("GET", "/html", cab)
		if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != html {
			t.Errorf("con %v no debería comprimir", cab)
		}
	}

	// Una imagen, un error y una petición HEAD no se comprimen
	if rec = pide("GET", "/png", gz); rec.Header().Get("Content-Encoding") != "" || rec.Body.Len() != len(png) {
		t.Error("una imagen PNG no debería comprimirse")
	}
	if rec = pide("GET", "/404", gz); rec.Header().Get("Content-Encoding") != "" || rec.Code != http.StatusNotFound {
		t.Error("una respuesta de error no debería comprimirse")
	}
	if rec = pide("HEAD", "/static/main.css", gz); rec.Header().Get("Content-Encoding") != "" {
		t.Error("una petición HEAD no debería comprimirse")
	}

	// Un estático: comprimido y sin anunciar rangos; con Range, el trozo pedido sin comprimir
	rec = pide("GET", "/static/main.css", gz)
	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("Accept-Ranges") != "" {
		t.Errorf("el CSS debería ir comprimido y sin Accept-Ranges; cabeceras %v", rec.Header())
	}
	if got := descomprimir(t, rec); got != css {
		t.Error("el CSS descomprimido no coincide con el original")
	}
	rec = pide("GET", "/static/main.css", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-9"})
	if rec.Code != http.StatusPartialContent || rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != css[:10] {
		t.Errorf("con Range debería devolver el trozo sin comprimir: %d %q", rec.Code, rec.Body.String())
	}
}
