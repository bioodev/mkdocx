package fill

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/bioodev/mkdocx/internal/ooxml"
	"github.com/mmonterroca/docxgo/v2/pkg/template"
)

var (
	partesConTexto = regexp.MustCompile(`^word/(document|header\d*|footer\d*)\.xml$`)
	marcador       = template.BuildPattern(template.DefaultMergeOptions())
)

// cortes son los elementos de Word que separan el texto visible: un marcador no
// se une a través de ellos.
var cortes = map[string]bool{
	"tab": true, "ptab": true, "br": true, "cr": true, "noBreakHyphen": true, "sym": true,
	"drawing": true, "pict": true, "object": true, "fldChar": true, "instrText": true,
}

// trozo es un w:t: su posición en el XML original y su texto decodificado.
type trozo struct {
	ini, iniTexto, finTexto int // inicio de la etiqueta, del contenido y del cierre
	preserva                bool
	texto                   string
}

// cambio reemplaza los bytes [ini, fin) del XML original.
type cambio struct {
	ini, fin int
	nuevo    []byte
}

// normalizar deja entero en un solo w:t cada marcador que Word haya partido, en
// el cuerpo, las cabeceras y los pies del docx.
func normalizar(src []byte) ([]byte, error) {
	var fallo error
	out, err := ooxml.EditZip(src, func(name string, data []byte) []byte {
		if !partesConTexto.MatchString(name) {
			return data
		}
		nuevo, err := normalizarParte(data)
		if err != nil {
			fallo = err
			return data
		}
		return nuevo
	})
	if err != nil {
		return nil, err
	}
	return out, fallo
}

// normalizarParte empalma los cambios sobre el XML original, sin re-serializarlo,
// para no alterar nada fuera de los w:t afectados.
func normalizarParte(data []byte) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var (
		// Pila de párrafos abiertos: un cuadro de texto anida párrafos.
		parrafos [][]trozo
		actual   *trozo
		cambios  []cambio
	)
	// cerrar procesa el tramo de texto continuo del párrafo más interno.
	cerrar := func() {
		if n := len(parrafos); n > 0 {
			cambios = append(cambios, unirMarcadores(data, parrafos[n-1])...)
			parrafos[n-1] = nil
		}
	}
	for {
		ini := int(d.InputOffset())
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch {
			case !esWord(t.Name):
			case t.Name.Local == "p":
				parrafos = append(parrafos, nil)
			case t.Name.Local == "t":
				actual = &trozo{ini: ini, iniTexto: int(d.InputOffset()), preserva: tieneSpace(t)}
			case cortes[t.Name.Local]:
				cerrar()
			}
		case xml.CharData:
			if actual != nil {
				actual.texto += string(t)
			}
		case xml.EndElement:
			switch {
			case !esWord(t.Name):
			case t.Name.Local == "p":
				cerrar()
				parrafos = parrafos[:len(parrafos)-1]
			case t.Name.Local == "t" && actual != nil:
				if n := len(parrafos); n > 0 {
					actual.finTexto = ini
					parrafos[n-1] = append(parrafos[n-1], *actual)
				}
				actual = nil
			}
		}
	}
	return empalmar(data, cambios), nil
}

func esWord(n xml.Name) bool {
	return strings.HasSuffix(n.Space, "wordprocessingml/2006/main") || strings.HasSuffix(n.Space, "wordprocessingml/main")
}

func tieneSpace(t xml.StartElement) bool {
	for _, a := range t.Attr {
		if a.Name.Local == "space" {
			return true
		}
	}
	return false
}

// unirMarcadores asigna cada marcador completo al trozo donde empieza y devuelve
// los cambios de los w:t cuyo texto varía.
func unirMarcadores(data []byte, trozos []trozo) []cambio {
	var unido strings.Builder
	var duenio []int // trozo al que pertenece cada byte del texto unido
	for i, t := range trozos {
		unido.WriteString(t.texto)
		for range len(t.texto) {
			duenio = append(duenio, i)
		}
	}
	texto := unido.String()
	for _, m := range marcador.FindAllStringIndex(texto, -1) {
		for k := m[0]; k < m[1]; k++ {
			duenio[k] = duenio[m[0]]
		}
	}

	nuevos := make([]strings.Builder, len(trozos))
	for k, i := range duenio {
		nuevos[i].WriteByte(texto[k])
	}
	var cambios []cambio
	for i, t := range trozos {
		if s := nuevos[i].String(); s != t.texto {
			cambios = append(cambios, reescribir(data, t, s))
		}
	}
	return cambios
}

// reescribir genera el nuevo w:t, con xml:space="preserve" si hace falta para que
// Word no descarte los espacios de los bordes.
func reescribir(data []byte, t trozo, texto string) cambio {
	var b bytes.Buffer
	etiqueta := data[t.ini:t.iniTexto]
	if !t.preserva && texto != strings.TrimSpace(texto) {
		b.Write(etiqueta[:len(etiqueta)-1])
		b.WriteString(` xml:space="preserve">`)
	} else {
		b.Write(etiqueta)
	}
	xml.EscapeText(&b, []byte(texto)) // escribir en un bytes.Buffer no falla
	return cambio{ini: t.ini, fin: t.finTexto, nuevo: b.Bytes()}
}

// empalmar aplica los cambios, que no se solapan, sobre data.
func empalmar(data []byte, cambios []cambio) []byte {
	if len(cambios) == 0 {
		return data
	}
	// Un párrafo anidado se cierra antes que el que lo contiene, así que los
	// cambios pueden llegar desordenados.
	slices.SortFunc(cambios, func(a, b cambio) int { return a.ini - b.ini })
	var out bytes.Buffer
	pos := 0
	for _, c := range cambios {
		out.Write(data[pos:c.ini])
		out.Write(c.nuevo)
		pos = c.fin
	}
	out.Write(data[pos:])
	return out.Bytes()
}
