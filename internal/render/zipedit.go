package render

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/bioodev/mkdocx/internal/ooxml"
)

var calibriFonts = regexp.MustCompile(`w:(ascii|hAnsi|cs|eastAsia)="Calibri( Light)?"`)

// useDefaultFont sustituye la fuente que docxgo fija en los estilos de título
// (Calibri Light) por DefaultFont, para que todo el documento sea coherente.
func useDefaultFont(src []byte) ([]byte, error) {
	return ooxml.EditZip(src, func(name string, data []byte) []byte {
		if name == "word/styles.xml" {
			return calibriFonts.ReplaceAll(data, []byte(`w:$1="`+DefaultFont+`"`))
		}
		return data
	})
}

var (
	headingStyle = regexp.MustCompile(`(?s)<w:style [^>]*w:styleId="(?:Heading[1-6]|Title)".*?</w:style>`)
	hexColor     = regexp.MustCompile(`^#?([0-9A-Fa-f]{6})$`)
)

// NormalizeColor valida un color hexadecimal (#RRGGBB o RRGGBB) y lo devuelve en mayúsculas sin '#'.
func NormalizeColor(s string) (string, error) {
	m := hexColor.FindStringSubmatch(s)
	if m == nil {
		return "", &InputError{fmt.Errorf("color inválido %q: usa formato #RRGGBB", s)}
	}
	return strings.ToUpper(m[1]), nil
}

// colorHeadings aplica el color (RRGGBB) a los estilos Title y Heading1-6.
// En w:rPr el color va después de w:b y antes de w:sz.
func colorHeadings(src []byte, rrggbb string) ([]byte, error) {
	color := []byte(`<w:color w:val="` + rrggbb + `"/><w:sz `)
	return ooxml.EditZip(src, func(name string, data []byte) []byte {
		if name != "word/styles.xml" {
			return data
		}
		return headingStyle.ReplaceAllFunc(data, func(style []byte) []byte {
			if bytes.Contains(style, []byte("<w:color ")) {
				return style
			}
			return bytes.Replace(style, []byte("<w:sz "), color, 1)
		})
	})
}
