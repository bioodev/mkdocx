package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// parrafo devuelve el XML del párrafo que contiene el texto.
func parrafo(t *testing.T, doc, texto string) string {
	t.Helper()
	for _, p := range regexp.MustCompile(`(?s)<w:p[ >].*?</w:p>`).FindAllString(doc, -1) {
		if strings.Contains(p, ">"+texto+"<") {
			return p
		}
	}
	t.Fatalf("no hay párrafo con %q", texto)
	return ""
}

func TestBuildRecuadros(t *testing.T) {
	in := escribir(t, "in.md", "> [!WARNING]\n> aviso\n>\n> - punto\n\n> cita\n\n```\ncodigo\n```\n\nnormal")
	base := filepath.Join(t.TempDir(), "base.docx")
	if code, _, se := exec(t, "", "base", "-o", base); code != 0 {
		t.Fatal(se)
	}
	for _, conBase := range []bool{false, true} {
		out := filepath.Join(t.TempDir(), "o.docx")
		args := []string{"build", in, "-o", out}
		if conBase {
			args = append(args, "--base", base)
		}
		if code, _, se := exec(t, "", args...); code != 0 || se != "" {
			t.Fatalf("code=%d stderr=%q", code, se)
		}
		doc := parte(t, out, "word/document.xml")
		// El alert es un recuadro con título, con o sin plantilla, listas incluidas.
		for _, texto := range []string{"Advertencia", "aviso", "punto"} {
			p := parrafo(t, doc, texto)
			if !strings.Contains(p, `w:color="9A6700"`) || !strings.Contains(p, `w:fill="FFF8C5"`) {
				t.Errorf("base=%v: %q sin recuadro: %s", conBase, texto, p)
			}
		}
		if strings.Contains(doc, "[!WARNING]") {
			t.Errorf("base=%v: quedó la marca", conBase)
		}
		// Cita y código solo se decoran sin plantilla: con ella mandan sus estilos.
		if got := strings.Contains(parrafo(t, doc, "cita"), "<w:pBdr"); got == conBase {
			t.Errorf("base=%v: barra en la cita = %v", conBase, got)
		}
		if got := strings.Contains(parrafo(t, doc, "codigo"), `w:fill="F2F2F2"`); got == conBase {
			t.Errorf("base=%v: fondo en el código = %v", conBase, got)
		}
		if p := parrafo(t, doc, "normal"); strings.Contains(p, "<w:pBdr") || strings.Contains(p, "<w:shd") {
			t.Errorf("base=%v: el recuadro se filtra: %s", conBase, p)
		}
	}
}

// Word dibuja la barra en «sangría izquierda menos francesa»: si cambia de un
// párrafo a otro, el recuadro se parte.
func TestBarraAlineada(t *testing.T) {
	in := escribir(t, "in.md", "> [!NOTE]\n> texto\n>\n> - punto\n>\n> ```\n> codigo\n> ```")
	out := filepath.Join(t.TempDir(), "o.docx")
	if code, _, se := exec(t, "", "build", in, "-o", out); code != 0 {
		t.Fatal(se)
	}
	doc := parte(t, out, "word/document.xml")
	attr := func(p, name string) int {
		m := regexp.MustCompile(`<w:ind [^>]*w:` + name + `="(\d+)"`).FindStringSubmatch(p)
		if m == nil {
			return 0
		}
		n, _ := strconv.Atoi(m[1])
		return n
	}
	for _, texto := range []string{"Nota", "texto", "punto", "codigo"} {
		p := parrafo(t, doc, texto)
		if got := attr(p, "left") - attr(p, "hanging"); got != 360 {
			t.Errorf("%q: barra en %d, quería 360", texto, got)
		}
	}
}
