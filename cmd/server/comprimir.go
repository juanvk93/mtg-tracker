package main

import (
	"compress/gzip"
	"net/http"
	"strings"
)

// comprimir envía con gzip las respuestas de texto (HTML, CSS, JS, JSON, SVG) cuando el
// navegador lo acepta. El reglamento pasa de más de 1 MB a menos de 200 KB, y se nota al
// abrirlo con el móvil en la mesa. No comprime las peticiones HEAD ni las de un trozo de
// archivo (Range), ni las respuestas que no son 2xx o que ya vienen comprimidas.
func comprimir(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method == http.MethodHead || r.Header.Get("Range") != "" || !aceptaGzip(r.Header.Get("Accept-Encoding")) {
			next.ServeHTTP(w, r)
			return
		}
		e := &escritorGzip{ResponseWriter: w}
		defer e.cerrar()
		next.ServeHTTP(e, r)
	})
}

// aceptaGzip mira si la cabecera Accept-Encoding admite gzip (o "*") sin q=0.
func aceptaGzip(cabecera string) bool {
	for _, parte := range strings.Split(cabecera, ",") {
		trozos := strings.Split(parte, ";")
		nombre := strings.ToLower(strings.TrimSpace(trozos[0]))
		if nombre != "gzip" && nombre != "*" {
			continue
		}
		rechazado := false
		for _, p := range trozos[1:] {
			p = strings.ReplaceAll(strings.TrimSpace(p), " ", "")
			if p == "q=0" || p == "q=0.0" || p == "q=0.00" || p == "q=0.000" {
				rechazado = true
			}
		}
		if !rechazado {
			return true
		}
	}
	return false
}

// tipoComprimible dice si merece la pena comprimir un Content-Type: el texto sí, las
// imágenes y los archivos que ya van comprimidos no.
func tipoComprimible(tipo string) bool {
	tipo = strings.ToLower(strings.TrimSpace(strings.SplitN(tipo, ";", 2)[0]))
	switch tipo {
	case "application/javascript", "application/json", "application/manifest+json",
		"application/xml", "image/svg+xml", "text/javascript":
		return true
	}
	return strings.HasPrefix(tipo, "text/")
}

// escritorGzip decide si comprime al escribir la cabecera, cuando ya se conocen el código y
// el Content-Type de la respuesta.
type escritorGzip struct {
	http.ResponseWriter
	gz       *gzip.Writer
	decidido bool
}

func (e *escritorGzip) WriteHeader(codigo int) {
	if !e.decidido {
		e.decidir(codigo)
	}
	e.ResponseWriter.WriteHeader(codigo)
}

func (e *escritorGzip) Write(b []byte) (int, error) {
	if !e.decidido {
		// Como haría net/http: sin Content-Type, se deduce del principio del cuerpo
		if e.Header().Get("Content-Type") == "" {
			e.Header().Set("Content-Type", http.DetectContentType(b))
		}
		e.WriteHeader(http.StatusOK)
	}
	if e.gz != nil {
		return e.gz.Write(b)
	}
	return e.ResponseWriter.Write(b)
}

func (e *escritorGzip) decidir(codigo int) {
	e.decidido = true
	h := e.Header()
	if codigo < 200 || codigo >= 300 || codigo == http.StatusNoContent || codigo == http.StatusPartialContent ||
		h.Get("Content-Encoding") != "" || !tipoComprimible(h.Get("Content-Type")) {
		return
	}
	h.Set("Content-Encoding", "gzip")
	// La longitud y los rangos se refieren al cuerpo sin comprimir: ya no valen
	h.Del("Content-Length")
	h.Del("Accept-Ranges")
	e.gz = gzip.NewWriter(e.ResponseWriter)
}

// cerrar termina el flujo gzip (escribe el final del archivo comprimido).
func (e *escritorGzip) cerrar() {
	if e.gz != nil {
		e.gz.Close()
	}
}

// Unwrap deja que http.ResponseController llegue al ResponseWriter original.
func (e *escritorGzip) Unwrap() http.ResponseWriter { return e.ResponseWriter }
