package md

import (
	"regexp"
	"strings"
)

// Sintaxis que no se interpreta y sale como texto: se avisa para que no pase
// inadvertida. La fórmula sigue la regla de pandoc para no confundir importes.
var (
	footnoteMark = regexp.MustCompile(`\[\^[^\]\s]+\]`)
	formula      = regexp.MustCompile(`\$\$[^$]+\$\$|(^|[^\\$\w])\$[^\s$]([^$]*[^\s$])?\$($|[^\w$])`)
)

const footnoteWarning = "nota al pie no soportada: queda como texto"

func (p *parser) warnLiteral(inlines []Inline) {
	var b strings.Builder
	for _, in := range inlines {
		if in.Code {
			b.WriteString(" x ") // el código no cuenta, pero separa
			continue
		}
		b.WriteString(in.Text)
	}
	text := b.String()
	if footnoteMark.MatchString(text) {
		p.warn(footnoteWarning)
	}
	if formula.MatchString(text) {
		p.warn("fórmula no soportada: queda como texto")
	}
	if strings.Contains(text, "{custom-style=") {
		p.warn("custom-style no soportado: queda como texto")
	}
	if strings.HasPrefix(text, ":::") {
		p.warn("bloques ::: no soportados: quedan como texto")
	}
}
