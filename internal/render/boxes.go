package render

import (
	"github.com/mmonterroca/docxgo/v2/domain"

	"github.com/bioodev/mkdocx/internal/md"
)

// box es la decoración de párrafo de un recuadro: barra a la izquierda y, si
// hay, fondo.
type box struct {
	// indent es donde va la barra, en veinteavos de punto.
	indent int
	bar    domain.Color
	fill   *domain.Color
	frame  bool // borde fino en los cuatro lados, para el código
}

// Colores de los alerts de GitHub.
var alerts = map[string]struct {
	title     string
	bar, fill domain.Color
}{
	"NOTE":      {"Nota", rgb(0x0969DA), rgb(0xDDF4FF)},
	"TIP":       {"Consejo", rgb(0x1A7F37), rgb(0xDAFBE1)},
	"IMPORTANT": {"Importante", rgb(0x8250DF), rgb(0xFBEFFF)},
	"WARNING":   {"Advertencia", rgb(0x9A6700), rgb(0xFFF8C5)},
	"CAUTION":   {"Precaución", rgb(0xCF222E), rgb(0xFFEBE9)},
}

var (
	quoteBar = rgb(0xBFBFBF)
	codeFill = rgb(0xF2F2F2)
	// frameColor enmarca el código y las tablas.
	frameColor = rgb(0xD0D7DE)
)

const codeSize = 19 // 9,5 pt, en medios puntos

func rgb(v uint32) domain.Color {
	return domain.Color{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}
}

// paragraph añade un párrafo con la decoración del recuadro en curso.
func (r *renderer) paragraph() (domain.Paragraph, error) {
	p, err := r.doc.AddParagraph()
	if err != nil {
		return nil, err
	}
	r.last = p
	if r.afterTable {
		r.afterTable = false
		if err := p.SetSpacingBefore(paragraphSpace); err != nil {
			return nil, err
		}
	}
	if r.box == nil {
		return p, nil
	}
	left := domain.BorderStyle{Style: domain.BorderSingle, Width: 24, Color: r.box.bar}
	if r.box.frame {
		left.Width = 4
		if err := p.SetBorders(domain.ParagraphBorders{Top: left, Bottom: left, Left: left, Right: left}); err != nil {
			return nil, err
		}
	} else if err := p.SetBorderLeft(left); err != nil {
		return nil, err
	}
	if r.box.fill != nil {
		if err := p.SetShading(*r.box.fill); err != nil {
			return nil, err
		}
	}
	r.lastBoxed = p
	if r.box.fill != nil && !r.box.frame {
		// Bordes arriba y abajo del color del fondo: hacen de margen interior.
		pad := domain.BorderStyle{Style: domain.BorderSingle, Width: 32, Color: *r.box.fill}
		if err := p.SetBorderTop(pad); err != nil {
			return nil, err
		}
		if err := p.SetBorderBottom(pad); err != nil {
			return nil, err
		}
	}
	if err := p.SetSpacingAfter(boxSpace); err != nil {
		return nil, err
	}
	return p, p.SetIndent(domain.Indentation{Left: r.box.indent, Right: r.box.rightIndent()})
}

// rightIndent deja dentro del margen el borde derecho del código.
func (b *box) rightIndent() int {
	if b.frame {
		return 140
	}
	return 0
}

// Espacios en veinteavos de punto: entre párrafos y dentro de un recuadro.
const (
	paragraphSpace = 120
	boxSpace       = 40
)

// breathe añade el aire que los estilos no dan: tras una lista y alrededor de
// una tabla.
func (r *renderer) breathe(b md.Block) error {
	switch b.(type) {
	case md.List:
		return r.last.SetSpacingAfter(paragraphSpace)
	case md.Table:
		r.afterTable = true
	}
	return nil
}

// spacer separa dos recuadros seguidos.
func (r *renderer) spacer() error {
	p, err := r.doc.AddParagraph()
	if err != nil {
		return err
	}
	return p.SetSpacingAfter(0)
}

// listStep es la sangría de cada nivel de lista.
const listStep = 360

// indentItem mueve el ítem dentro del recuadro para que la barra no se corra; los
// niveles anidados sí se desplazan.
func (r *renderer) indentItem(p domain.Paragraph, level int) error {
	if r.box == nil {
		return nil
	}
	return p.SetIndent(domain.Indentation{Left: r.box.indent + listStep*(level+1), Hanging: listStep})
}

// quote emite una cita o un alert. El alert lleva siempre recuadro; la cita solo
// sin plantilla base, porque con ella manda su estilo Quote.
func (r *renderer) quote(q md.Quote) error {
	nested := r.box != nil
	r.lastBoxed = nil
	if err := r.frame(q); err != nil {
		return err
	}
	if nested || r.lastBoxed == nil {
		return nil
	}
	return r.lastBoxed.SetSpacingAfter(paragraphSpace)
}

func (r *renderer) frame(q md.Quote) error {
	outer := r.box
	defer func() { r.box = outer }()
	alert, isAlert := alerts[q.Alert]
	if !isAlert {
		if r.box == nil && !r.template {
			r.box = &box{bar: quoteBar, indent: 720}
		}
		return r.container(q.Blocks, domain.StyleIDQuote)
	}
	r.box = &box{bar: alert.bar, fill: &alert.fill, indent: listStep}
	p, err := r.paragraph()
	if err != nil {
		return err
	}
	if err := p.SetKeepNext(true); err != nil {
		return err
	}
	title, err := p.AddRun()
	if err != nil {
		return err
	}
	if err := title.SetText(alert.title); err != nil {
		return err
	}
	if err := title.SetBold(true); err != nil {
		return err
	}
	if err := title.SetColor(alert.bar); err != nil {
		return err
	}
	return r.container(q.Blocks, "")
}

// touching indica si dos bloques seguidos se verían como un solo recuadro.
func (r *renderer) touching(a, b md.Block) bool {
	framed := func(x md.Block) bool {
		switch v := x.(type) {
		case md.Quote:
			return v.Alert != "" || !r.template
		case md.CodeBlock:
			return !r.template
		}
		return false
	}
	return framed(a) && framed(b)
}
