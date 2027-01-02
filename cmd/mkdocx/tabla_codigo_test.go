package main

import (
	"strings"
	"testing"
)

const tabla = "| Nombre | Estado | Monto |\n|---|:---:|---:|\n| a | b | 10 |"

func TestTablaAlineaColumnas(t *testing.T) {
	for _, extra := range [][]string{nil, {"--base", plantilla(t)}} {
		doc, _, _ := construir(t, tabla, extra...)
		for texto, jc := range map[string]string{"Estado": "center", "b": "center", "Monto": "right", "10": "right"} {
			if p := parrafo(t, doc, texto); !strings.Contains(p, `<w:jc w:val="`+jc+`"`) && !(jc == "right" && strings.Contains(p, `<w:jc w:val="end"`)) {
				t.Errorf("%v: %q sin alinear: %s", extra, texto, p)
			}
		}
	}
}

func TestTablaConAspecto(t *testing.T) {
	doc, estilos, _ := construir(t, tabla)
	estilo := bloque(estilos, `w:styleId="TableGrid".*?</w:style>`)
	if !strings.Contains(estilo, "<w:tblCellMar>") || !strings.Contains(estilo, `w:color="D0D7DE"`) {
		t.Errorf("tabla sin margen o con borde negro: %s", estilo)
	}
	if !strings.Contains(doc, `w:fill="F2F2F2"`) || !strings.Contains(doc, "<w:tblHeader") {
		t.Error("encabezado sin fondo o sin repetirse en cada página")
	}
	doc, _, _ = construir(t, tabla, "--base", plantilla(t))
	if strings.Contains(doc, `w:fill="F2F2F2"`) {
		t.Error("con --base manda el estilo de tabla de la plantilla")
	}
}

func TestCodigoEnmarcado(t *testing.T) {
	doc, _, _ := construir(t, "```\ncodigo\n```")
	p := parrafo(t, doc, "codigo")
	for _, want := range []string{"<w:top ", "<w:right ", `w:color="D0D7DE"`, `w:space="6"`, `<w:sz w:val="19"`} {
		if !strings.Contains(p, want) {
			t.Errorf("falta %s: %s", want, p)
		}
	}
	doc, _, _ = construir(t, "```\ncodigo\n```", "--base", plantilla(t))
	if p := parrafo(t, doc, "codigo"); strings.Contains(p, "<w:sz ") || strings.Contains(p, "<w:pBdr") {
		t.Errorf("con --base no se toca el código: %s", p)
	}
}
