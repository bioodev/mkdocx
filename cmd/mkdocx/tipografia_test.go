package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const niveles = "# a\n\n## b\n\n### c\n\n#### d\n\n###### f\n\ntexto\n\n```\ncodigo\n```"

func estilo(t *testing.T, estilos, id string) string {
	t.Helper()
	s := bloque(estilos, `<w:style [^>]*w:styleId="`+id+`".*?</w:style>`)
	if s == "" {
		t.Fatalf("falta el estilo %s", id)
	}
	return s
}

func tiene(t *testing.T, donde string, partes ...string) {
	t.Helper()
	for _, parte := range partes {
		if !strings.Contains(donde, parte) {
			t.Errorf("falta %s en %s", parte, donde)
		}
	}
}

func TestTipografiaPorDefecto(t *testing.T) {
	doc, estilos, _ := construir(t, niveles)
	tiene(t, bloque(estilos, `<w:rPrDefault>.*?</w:rPrDefault>`), `w:ascii="Arial"`, `<w:sz w:val="22"`)
	for id, sz := range map[string]string{"Heading1": "40", "Heading2": "30", "Heading3": "26", "Heading4": "22", "Heading6": "22"} {
		tiene(t, estilo(t, estilos, id), `w:ascii="Arial"`, `<w:sz w:val="`+sz+`"`, `<w:b w:val="true"`)
	}
	tiene(t, parrafo(t, doc, "codigo"), `w:ascii="Courier New"`, `<w:sz w:val="19"`)
}

func TestTipografiaElegida(t *testing.T) {
	flags := []string{"--font", "Georgia", "--title-font", "Verdana", "--code-font", "DejaVu Sans Mono",
		"--size", "12", "--title-size", "24", "--title-bold=false"}
	doc, estilos, avisos := construir(t, niveles, flags...)
	if avisos != "" {
		t.Errorf("avisos: %q", avisos)
	}
	tiene(t, bloque(estilos, `<w:rPrDefault>.*?</w:rPrDefault>`), `w:ascii="Georgia"`, `<w:sz w:val="24"`)
	tiene(t, estilo(t, estilos, "Heading1"), `w:ascii="Verdana"`, `<w:sz w:val="48"`, `<w:b w:val="false"`)
	tiene(t, parrafo(t, doc, "codigo"), `w:ascii="DejaVu Sans Mono"`, `<w:sz w:val="21"`)
}

func TestTipografiaEnPlantilla(t *testing.T) {
	base := filepath.Join(t.TempDir(), "b.docx")
	code, _, se := exec(t, "", "base", "-o", base, "--font", "Georgia", "--title-font", "Verdana", "--title-color", "#112233")
	if code != 0 {
		t.Fatal(se)
	}
	estilos := parte(t, base, "word/styles.xml")
	tiene(t, bloque(estilos, `<w:rPrDefault>.*?</w:rPrDefault>`), `w:ascii="Georgia"`)
	tiene(t, estilo(t, estilos, "Heading6"), `w:ascii="Verdana"`, `w:val="112233"`)

	// Con --base manda la plantilla: las opciones se avisan y no se aplican.
	_, estilos, avisos := construir(t, niveles, "--base", base, "--font", "Tahoma")
	if !strings.Contains(avisos, "--base") || strings.Contains(estilos, "Tahoma") {
		t.Errorf("avisos %q", avisos)
	}
}

func TestTipografiaNoValida(t *testing.T) {
	in := escribir(t, "in.md", "x")
	out := filepath.Join(t.TempDir(), "o.docx")
	for _, flags := range [][]string{{"--font", `A"<b>`}, {"--size", "2"}, {"--size", "-1"}, {"--title-size", "500"}, {"--size", "NaN"}} {
		if code, _, se := exec(t, "", append([]string{"build", in, "-o", out}, flags...)...); code != 1 {
			t.Errorf("%v: code=%d %s", flags, code, se)
		}
	}
}
