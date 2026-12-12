// Package colecciones tiene el catálogo de colecciones de draft (código, nombre oficial y año,
// según Scryfall) y, para cada una, las mecánicas suyas que tienen ficha en el reglamento.
// Lo usa la sesión para apuntar qué se drafteó. El catálogo está en catalogo.go, generado a
// partir de los datos de Scryfall (ver el comentario de ese archivo).
package colecciones

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"mtg-tracker/internal/reglamento"
)

// LargoMaximo es lo más largo que se guarda como colección escrita a mano (p. ej. "Cubo de Ana").
const LargoMaximo = 60

// Coleccion es una colección de draft del catálogo.
type Coleccion struct {
	Codigo    string   // código de la colección, en mayúsculas (p. ej. "DSK")
	Nombre    string   // nombre oficial, en inglés, como lo da Scryfall
	Anio      int      // año de salida
	Mecanicas []string // IDs de fichas del reglamento, de la que sale en más cartas a la que menos
}

// Opcion es el texto de la sugerencia del formulario: "DSK — Duskmourn: House of Horrors (2024)".
func (c Coleccion) Opcion() string {
	return c.Codigo + " — " + c.Nombre + " (" + strconv.Itoa(c.Anio) + ")"
}

// Enlace apunta a una ficha del reglamento.
type Enlace struct {
	ID     string
	Nombre string
}

// Vista es lo que se muestra de la colección de una sesión.
type Vista struct {
	Valor     string   // lo guardado en la sesión
	Etiqueta  string   // nombre para mostrar
	Codigo    string   // vacío si no es del catálogo
	Anio      int      // 0 si no es del catálogo
	Mecanicas []Enlace // fichas del reglamento de esa colección
}

var (
	porCodigo map[string]Coleccion
	porNombre map[string]string // nombre en minúsculas → código
	fichas    map[string]string // ID de ficha → nombre
)

func init() {
	porCodigo = make(map[string]Coleccion, len(catalogo))
	porNombre = make(map[string]string, len(catalogo))
	for _, c := range catalogo {
		porCodigo[c.Codigo] = c
		porNombre[strings.ToLower(c.Nombre)] = c.Codigo
	}
	fichas = make(map[string]string)
	for _, e := range reglamento.Todas() {
		fichas[e.ID] = e.Nombre
	}
}

// Todas devuelve el catálogo, de la colección más reciente a la más antigua.
func Todas() []Coleccion { return catalogo }

// Buscar devuelve la colección del catálogo con ese código (da igual mayúsculas o minúsculas).
func Buscar(codigo string) (Coleccion, bool) {
	c, ok := porCodigo[strings.ToUpper(strings.TrimSpace(codigo))]
	return c, ok
}

// Normalizar convierte lo que escribe el admin en lo que se guarda en la sesión: el código
// de la colección si la reconoce (por código, por la sugerencia «DSK — …» o por su nombre
// exacto) o, si no, el texto tal cual, sin espacios de más y con LargoMaximo letras como
// mucho (p. ej. "Cubo"). Vacío si no se escribió nada.
func Normalizar(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	if c, ok := Buscar(s); ok {
		return c.Codigo
	}
	if i := strings.Index(s, " — "); i > 0 {
		if c, ok := Buscar(s[:i]); ok {
			return c.Codigo
		}
	}
	if cod, ok := porNombre[strings.ToLower(s)]; ok {
		return cod
	}
	if utf8.RuneCountInString(s) > LargoMaximo {
		s = string([]rune(s)[:LargoMaximo])
	}
	return s
}

// Etiqueta es el nombre para mostrar: el de la colección del catálogo o el texto guardado.
func Etiqueta(valor string) string {
	if c, ok := Buscar(valor); ok {
		return c.Nombre
	}
	return valor
}

// VistaDe prepara la colección guardada en una sesión para mostrarla, con sus mecánicas.
func VistaDe(valor string) Vista {
	v := Vista{Valor: valor, Etiqueta: valor}
	c, ok := Buscar(valor)
	if !ok {
		return v
	}
	v.Etiqueta, v.Codigo, v.Anio = c.Nombre, c.Codigo, c.Anio
	for _, id := range c.Mecanicas {
		if nombre, ok := fichas[id]; ok {
			v.Mecanicas = append(v.Mecanicas, Enlace{ID: id, Nombre: nombre})
		}
	}
	return v
}

// TextoFormulario es como se rellena el campo del formulario al editar la sesión: la
// sugerencia completa si es del catálogo («DSK — … (2024)») o el texto guardado.
func (v Vista) TextoFormulario() string {
	if c, ok := Buscar(v.Codigo); ok && v.Codigo != "" {
		return c.Opcion()
	}
	return v.Valor
}
