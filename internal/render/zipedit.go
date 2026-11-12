package render

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// editZip reescribe cada parte de un zip con fn (que devuelve el contenido nuevo).
func editZip(src []byte, fn func(name string, data []byte) []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		w, err := zw.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(fn(f.Name, data)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var calibriFonts = regexp.MustCompile(`w:(ascii|hAnsi|cs|eastAsia)="Calibri( Light)?"`)

// useDefaultFont sustituye la fuente que docxgo fija en los estilos de título
// (Calibri Light) por DefaultFont, para que todo el documento sea coherente.
func useDefaultFont(src []byte) ([]byte, error) {
	return editZip(src, func(name string, data []byte) []byte {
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
	return editZip(src, func(name string, data []byte) []byte {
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
