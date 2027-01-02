package render

import (
	"fmt"
	"math"
	"regexp"

	"github.com/bioodev/mkdocx/internal/ooxml"
)

// Typography elige fuentes y tamaños (en puntos). El valor cero es el de mkdocx.
type Typography struct {
	Text, Title, Code string
	Size, TitleSize   float64
	TitleRegular      bool // títulos sin negrita
}

const (
	defaultSize      = 11
	defaultTitleSize = 20
	// defaultCodeFont es la de los documentos sin plantilla: está también en Linux.
	defaultCodeFont = "Courier New"
	// templateCodeFont es la que se usa con --base.
	templateCodeFont = "Consolas"
)

var fontName = regexp.MustCompile(`^[\p{L}\p{N} _.-]{1,64}$`)

// custom indica si se pidió algo distinto de lo por defecto.
func (t Typography) custom() bool { return t != Typography{} }

// resolve completa lo que falte y valida lo pedido.
func (t Typography) resolve() (Typography, error) {
	for _, font := range []string{t.Text, t.Title, t.Code} {
		if font != "" && !fontName.MatchString(font) {
			return t, &InputError{fmt.Errorf("nombre de fuente no válido: %q", font)}
		}
	}
	// Las comparaciones negadas rechazan también NaN.
	if t.Size != 0 && !(t.Size >= 6 && t.Size <= 72) {
		return t, &InputError{fmt.Errorf("tamaño de texto no válido: %v (de 6 a 72 puntos)", t.Size)}
	}
	if t.TitleSize != 0 && !(t.TitleSize >= 8 && t.TitleSize <= 96) {
		return t, &InputError{fmt.Errorf("tamaño de título no válido: %v (de 8 a 96 puntos)", t.TitleSize)}
	}
	if t.Text == "" {
		t.Text = DefaultFont
	}
	if t.Title == "" {
		t.Title = t.Text
	}
	if t.Code == "" {
		t.Code = defaultCodeFont
	}
	if t.Size == 0 {
		t.Size = defaultSize
	}
	if t.TitleSize == 0 {
		t.TitleSize = defaultTitleSize
	}
	return t, nil
}

// halfPoints pasa de puntos a la unidad de w:sz.
func halfPoints(points float64) int { return int(math.Round(points * 2)) }

// codeSize es algo menor que el texto, para que las líneas quepan.
func (t Typography) codeSize() int { return halfPoints(t.Size) - 3 }

// headingSize da el tamaño de cada nivel: del cuarto en adelante, el del texto.
func (t Typography) headingSize(level int) int {
	scale := map[int]float64{1: 1, 2: 0.75, 3: 0.65}[level]
	return max(halfPoints(t.TitleSize*scale), halfPoints(t.Size))
}

var (
	runDefaults = regexp.MustCompile(`(?s)<w:rPrDefault>.*?</w:rPrDefault>`)
	titleStyle  = regexp.MustCompile(`(?s)<w:style [^>]*w:styleId="(Heading([1-6])|Title)".*?</w:style>`)
	runProps    = regexp.MustCompile(`(?s)<w:rPr>.*?</w:rPr>`)
	styleSize   = regexp.MustCompile(`<w:sz w:val="(\d+)"`)
	language    = regexp.MustCompile(`<w:lang [^>]*?(/>|></w:lang>)`)
)

func fonts(name string) string {
	return fmt.Sprintf(`<w:rFonts w:ascii="%[1]s" w:hAnsi="%[1]s" w:cs="%[1]s" w:eastAsia="%[1]s"/>`, name)
}

// applyTypography escribe las fuentes y tamaños en los estilos, para que se
// puedan cambiar después desde Word.
func applyTypography(src []byte, t Typography) ([]byte, error) {
	return ooxml.EditZip(src, func(name string, data []byte) []byte {
		if name != "word/styles.xml" {
			return data
		}
		size := halfPoints(t.Size)
		// El idioma ya escrito se conserva; en w:rPr va después del tamaño.
		data = runDefaults.ReplaceAllFunc(data, func(defaults []byte) []byte {
			return fmt.Appendf(nil,
				`<w:rPrDefault><w:rPr>%s<w:sz w:val="%d"/><w:szCs w:val="%d"/>%s</w:rPr></w:rPrDefault>`,
				fonts(t.Text), size, size, language.Find(defaults))
		})
		return titleStyle.ReplaceAllFunc(data, func(style []byte) []byte {
			found := titleStyle.FindSubmatch(style)
			half := 0
			if len(found[2]) > 0 {
				half = t.headingSize(int(found[2][0] - '0'))
			} else if old := styleSize.FindSubmatch(style); old != nil {
				fmt.Sscan(string(old[1]), &half) // Title conserva su tamaño
			}
			return runProps.ReplaceAll(style, fmt.Appendf(nil,
				`<w:rPr>%s<w:b w:val="%t"/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr>`,
				fonts(t.Title), !t.TitleRegular, half, half))
		})
	})
}
