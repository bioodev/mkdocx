package md

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// Como en GitHub, la marca va sola en la primera línea de la cita.
var alertMark = regexp.MustCompile(`(?i)^\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\][ \t\r]*(\n|$)`)

// quote convierte una cita y reconoce si es un alert.
func (p *parser) quote(v *ast.Blockquote) Quote {
	q := Quote{Blocks: p.blocks(v)}
	first := v.FirstChild()
	if first == nil || first.Kind() != ast.KindParagraph || len(q.Blocks) == 0 {
		return q
	}
	mark := alertMark.FindStringSubmatch(p.lines(first))
	para, ok := q.Blocks[0].(Paragraph)
	if mark == nil || !ok || len(para.Inlines) == 0 {
		return q
	}
	q.Alert = strings.ToUpper(mark[1])
	// Se quita la marca del texto; si el párrafo queda vacío, sobra.
	_, rest, _ := strings.Cut(para.Inlines[0].Text, "]")
	para.Inlines[0].Text = strings.TrimLeft(rest, " \n")
	if para.Inlines[0].Text == "" {
		para.Inlines = para.Inlines[1:]
	}
	if len(para.Inlines) > 0 && strings.HasPrefix(para.Inlines[0].Text, "\n") {
		para.Inlines[0].Text = strings.TrimLeft(para.Inlines[0].Text, "\n")
	}
	if len(para.Inlines) == 0 {
		q.Blocks = q.Blocks[1:]
	} else {
		q.Blocks[0] = para
	}
	return q
}
