package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func construir(t *testing.T, md string, extra ...string) (doc, estilos, avisos string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "o.docx")
	code, _, se := exec(t, "", append([]string{"build", escribir(t, "in.md", md), "-o", out}, extra...)...)
	if code != 0 {
		t.Fatalf("code=%d %s", code, se)
	}
	return parte(t, out, "word/document.xml"), parte(t, out, "word/styles.xml"), se
}

func plantilla(t *testing.T) string {
	t.Helper()
	base := filepath.Join(t.TempDir(), "base.docx")
	if code, _, se := exec(t, "", "base", "-o", base); code != 0 {
		t.Fatal(se)
	}
	return base
}

func bloque(estilos, patron string) string {
	return regexp.MustCompile(`(?s)` + patron).FindString(estilos)
}

func TestAire(t *testing.T) {
	const md = "texto\n\n|a|\n|-|\n|1|"
	_, estilos, _ := construir(t, md)
	if d := bloque(estilos, `<w:pPrDefault>.*?</w:pPrDefault>`); !strings.Contains(d, `w:after="120"`) {
		t.Errorf("párrafos sin espacio: %s", d)
	}
	if s := bloque(estilos, `w:styleId="TableGrid".*?</w:style>`); !strings.Contains(s, `w:after="0"`) {
		t.Errorf("las celdas no deben heredar el espacio: %s", s)
	}
	_, estilos, _ = construir(t, md, "--base", plantilla(t))
	if d := bloque(estilos, `<w:pPrDefault>.*?</w:pPrDefault>`); strings.Contains(d, `w:after="120"`) {
		t.Errorf("con --base no se toca el espaciado: %s", d)
	}
}

func TestRecuadroConMargenYRitmoParejo(t *testing.T) {
	doc, _, _ := construir(t, "> [!NOTE]\n> texto\n>\n> - uno\n> - dos\n\nfuera\n\n```\nprimera\nultima\n```")
	for _, texto := range []string{"Nota", "texto", "uno", "primera"} {
		p := parrafo(t, doc, texto)
		if !strings.Contains(p, "<w:top ") || !strings.Contains(p, "<w:bottom ") {
			t.Errorf("%q sin margen interior: %s", texto, p)
		}
	}
	for texto, after := range map[string]string{"texto": "40", "uno": "40", "dos": "120", "primera": "0", "ultima": "120"} {
		if p := parrafo(t, doc, texto); !strings.Contains(p, `w:after="`+after+`"`) {
			t.Errorf("%q: quería espacio %s: %s", texto, after, p)
		}
	}
	// El código suelto se alinea con los recuadros.
	if p := parrafo(t, doc, "primera"); !strings.Contains(p, `w:left="360"`) {
		t.Errorf("código sin sangría: %s", p)
	}
}

func TestIdioma(t *testing.T) {
	const md = "---\nlang: es-CL\n---\nx"
	_, estilos, avisos := construir(t, md)
	if !strings.Contains(estilos, `w:val="es-CL"`) || avisos != "" {
		t.Errorf("idioma sin declarar, avisos %q", avisos)
	}
	if _, estilos, avisos = construir(t, md, "--base", plantilla(t)); !strings.Contains(avisos, "lang") || strings.Contains(estilos, "es-CL") {
		t.Errorf("con --base debe avisar: %q", avisos)
	}
	if _, _, avisos = construir(t, "---\nlang: \"<x>\"\n---\nx"); !strings.Contains(avisos, "lang") {
		t.Errorf("idioma no válido sin aviso: %q", avisos)
	}
}

func TestAireAlrededorDeTablasYRecuadros(t *testing.T) {
	doc, _, _ := construir(t, "- item\n\n|a|\n|-|\n|1|\n\ndespues\n\n> [!TIP]\n> uno\n\n> [!TIP]\n> dos")
	if p := parrafo(t, doc, "item"); !strings.Contains(p, `w:after="120"`) {
		t.Errorf("la lista queda pegada a la tabla: %s", p)
	}
	if p := parrafo(t, doc, "despues"); !strings.Contains(p, `w:before="120"`) {
		t.Errorf("el texto queda pegado a la tabla: %s", p)
	}
	// Entre dos recuadros basta el párrafo separador.
	if p := parrafo(t, doc, "uno"); !strings.Contains(p, `w:after="0"`) {
		t.Errorf("separación doble entre recuadros: %s", p)
	}
}
