package render

import (
	"archive/zip"
	"io"
	"regexp"
	"strings"

	"github.com/bioodev/mkdocx/internal/ooxml"
)

// baseStyles indica qué estilos propios trae la plantilla.
type baseStyles struct{ code, codeChar, hyperlink bool }

func readBaseStyles(path string) (baseStyles, error) {
	var found baseStyles
	zr, err := zip.OpenReader(path)
	if err != nil {
		return found, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "word/styles.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return found, err
		}
		defer rc.Close()
		data, err := io.ReadAll(io.LimitReader(rc, 16<<20))
		if err != nil {
			return found, err
		}
		has := func(id string) bool { return strings.Contains(string(data), `w:styleId="`+id+`"`) }
		found = baseStyles{code: has("Code"), codeChar: has("CodeChar"), hyperlink: has("Hyperlink")}
	}
	return found, nil
}

var (
	runElement  = regexp.MustCompile(`(?s)<w:r>.*?</w:r>`)
	codeFonts   = regexp.MustCompile(`<w:rFonts [^>]*"Consolas"[^>]*?(/>|></w:rFonts>)`)
	linkDirect  = regexp.MustCompile(`<w:(color w:val="0000FF"|u w:val="single")( ?/>|></w:(color|u)>)`)
	codeDefined = regexp.MustCompile(`<w:pStyle w:val="Code" ?(/>|></w:pStyle>)`)
	paragraph   = regexp.MustCompile(`(?s)<w:p>.*?</w:p>`)
)

// useBaseStyles quita el formato directo que taparía los estilos de la plantilla.
// docxgo no permite asignar un estilo de carácter, así que se edita el XML.
func useBaseStyles(src []byte, styles baseStyles) ([]byte, error) {
	if styles == (baseStyles{}) {
		return src, nil
	}
	return ooxml.EditZip(src, func(name string, data []byte) []byte {
		if name != "word/document.xml" {
			return data
		}
		if styles.code {
			// Dentro de un bloque de código basta el estilo del párrafo.
			data = paragraph.ReplaceAllFunc(data, func(p []byte) []byte {
				if !codeDefined.Match(p) {
					return p
				}
				return codeFonts.ReplaceAll(p, nil)
			})
		}
		return runElement.ReplaceAllFunc(data, func(run []byte) []byte {
			if styles.hyperlink && strings.Contains(string(run), `<w:rStyle w:val="Hyperlink"`) {
				run = linkDirect.ReplaceAll(run, nil)
			}
			if styles.codeChar {
				run = codeFonts.ReplaceAll(run, []byte(`<w:rStyle w:val="CodeChar"></w:rStyle>`))
			}
			return run
		})
	})
}
