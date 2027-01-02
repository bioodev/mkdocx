package render

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"regexp"
	"strings"

	"github.com/bioodev/mkdocx/internal/ooxml"
	docx "github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"
)

// logoWidthPx es el ancho del logo en la cabecera (~2", a 96 dpi).
const logoWidthPx = 192

// BaseOptions describe una plantilla base: logo en la cabecera y pie con texto
// opcional más "Página X de Y".
type BaseOptions struct {
	Logo   string // ruta PNG/JPEG; vacío = sin cabecera
	Footer string // texto del pie (p. ej. nombre de la empresa)

	// TitleColor es el color de los títulos (#RRGGBB); vacío = el del estilo por defecto.
	TitleColor string

	// Typography son las fuentes y tamaños de la plantilla.
	Typography Typography
}

// NewBase genera un .docx vacío con cabecera y pie, para usarlo con build --base.
func NewBase(o BaseOptions) ([]byte, error) {
	color := ""
	if o.TitleColor != "" {
		var err error
		if color, err = NormalizeColor(o.TitleColor); err != nil {
			return nil, err
		}
	}
	typography, err := o.Typography.resolve()
	if err != nil {
		return nil, err
	}
	doc, err := newDocument()
	if err != nil {
		return nil, err
	}
	sec, err := doc.DefaultSection()
	if err != nil {
		return nil, err
	}
	if o.Logo != "" {
		w, h, err := imageSize(o.Logo)
		if err != nil {
			return nil, err
		}
		h = h * logoWidthPx / w
		hdr, err := sec.Header(domain.HeaderDefault)
		if err != nil {
			return nil, err
		}
		p, err := hdr.AddParagraph()
		if err != nil {
			return nil, err
		}
		if _, err := p.AddImageWithSize(o.Logo, domain.NewImageSize(logoWidthPx, h)); err != nil {
			return nil, &InputError{fmt.Errorf("logo no válido %s: %v", o.Logo, err)}
		}
	}
	ftr, err := sec.Footer(domain.FooterDefault)
	if err != nil {
		return nil, err
	}
	p, err := ftr.AddParagraph()
	if err != nil {
		return nil, err
	}
	if err := p.SetAlignment(domain.AlignmentRight); err != nil {
		return nil, err
	}
	gray := domain.Color{R: 0x80, G: 0x80, B: 0x80}
	add := func(text string, field domain.Field) error {
		r, err := p.AddRun()
		if err != nil {
			return err
		}
		if field != nil {
			if err := r.AddField(field); err != nil {
				return err
			}
		} else if err := r.AddText(text); err != nil {
			return err
		}
		if err := r.SetSize(18); err != nil { // 9 pt (medios puntos)
			return err
		}
		return r.SetColor(gray)
	}
	if o.Footer != "" {
		if err := add(o.Footer+"  ·  ", nil); err != nil {
			return nil, err
		}
	}
	steps := []struct {
		t string
		f domain.Field
	}{{"Página ", nil}, {"", docx.NewPageNumberField()}, {" de ", nil}, {"", docx.NewPageCountField()}}
	for _, s := range steps {
		if err := add(s.t, s.f); err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	if _, err := doc.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("escribir docx: %w", err)
	}
	b, err := styleFieldRuns(buf.Bytes())
	if err != nil {
		return nil, err
	}
	if b, err = useDefaultFont(b); err != nil {
		return nil, err
	}
	if b, err = applyTypography(b, typography); err != nil || color == "" {
		return b, err
	}
	return colorHeadings(b, color)
}

var fieldRun = regexp.MustCompile(`<w:r>(\s*)<w:(fldChar|instrText)`)

// styleFieldRuns da formato (9 pt, gris) a las ejecuciones de control de los campos
// del pie: docxgo no se lo pone y Word/LibreOffice lo toman de ahí.
func styleFieldRuns(src []byte) ([]byte, error) {
	return ooxml.EditZip(src, func(name string, data []byte) []byte {
		if strings.HasPrefix(name, "word/footer") && strings.HasSuffix(name, ".xml") {
			return fieldRun.ReplaceAll(data, []byte(`<w:r><w:rPr><w:color w:val="808080"/><w:sz w:val="18"/><w:szCs w:val="18"/></w:rPr>$1<w:$2`))
		}
		return data
	})
}

// imageSize valida que la imagen sea PNG/JPEG y devuelve sus dimensiones.
func imageSize(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, &InputError{fmt.Errorf("imagen no encontrada: %s", path)}
	}
	defer f.Close()
	cfg, format, err := image.DecodeConfig(f)
	if err != nil || (format != "png" && format != "jpeg") || cfg.Width == 0 {
		return 0, 0, &InputError{fmt.Errorf("imagen no soportada (solo PNG y JPEG): %s", path)}
	}
	return cfg.Width, cfg.Height, nil
}
