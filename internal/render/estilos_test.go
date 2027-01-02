package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bioodev/mkdocx/internal/md"
	"github.com/bioodev/mkdocx/internal/ooxml"
)

const muestra = "[web](https://example.com) y `en linea`\n\n```\nuna linea\n```\n\n| a |\n|---|\n| 1 |\n"

// baseCon crea una plantilla base y le añade los estilos dados.
func baseCon(t *testing.T, styles string) string {
	t.Helper()
	data, err := NewBase(BaseOptions{Footer: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if data, err = ooxml.EditZip(data, func(name string, b []byte) []byte {
		if name == "word/styles.xml" {
			return []byte(strings.Replace(string(b), "</w:styles>", styles+"</w:styles>", 1))
		}
		return b
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "base.docx")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func renderizar(t *testing.T, src string, opts Options) map[string]string {
	t.Helper()
	res, err := md.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(res.Blocks, t.TempDir(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return unzip(t, b)
}

const estilos = `<w:style w:type="paragraph" w:styleId="Code"><w:name w:val="Code"/></w:style>` +
	`<w:style w:type="character" w:styleId="CodeChar"><w:name w:val="Code Char"/></w:style>`

func TestBaseConEstilosMandaSobreElFormatoFijo(t *testing.T) {
	doc := renderizar(t, muestra, Options{Base: baseCon(t, estilos)})["word/document.xml"]
	for _, prohibido := range []string{`w:val="0000FF"`, "Consolas"} {
		if strings.Contains(doc, prohibido) {
			t.Errorf("no debería quedar %q", prohibido)
		}
	}
	for _, esperado := range []string{`<w:pStyle w:val="Code"`, `<w:rStyle w:val="CodeChar"`, `<w:rStyle w:val="Hyperlink"`} {
		if !strings.Contains(doc, esperado) {
			t.Errorf("falta %q", esperado)
		}
	}
}

func TestBaseSinEstilosConservaElFormato(t *testing.T) {
	base := baseCon(t, "")
	data, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	// La plantilla de «mkdocx base» ya trae Hyperlink: se quita para probar una sin él.
	data, err = ooxml.EditZip(data, func(name string, b []byte) []byte {
		if name == "word/styles.xml" {
			return []byte(strings.ReplaceAll(string(b), `w:styleId="Hyperlink"`, `w:styleId="Otro"`))
		}
		return b
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base, data, 0o600); err != nil {
		t.Fatal(err)
	}
	doc := renderizar(t, muestra, Options{Base: base})["word/document.xml"]
	for _, esperado := range []string{"Consolas", `w:val="0000FF"`} {
		if !strings.Contains(doc, esperado) {
			t.Errorf("falta %q", esperado)
		}
	}
}

func TestLasTablasOcupanElAncho(t *testing.T) {
	doc := renderizar(t, muestra, Options{})["word/document.xml"]
	if !strings.Contains(doc, `<w:tblW w:type="pct" w:w="5000">`) && !strings.Contains(doc, `<w:tblW w:w="5000" w:type="pct"`) {
		t.Errorf("la tabla no ocupa el ancho: %s", doc[strings.Index(doc, "<w:tblPr"):][:200])
	}
}

func TestUnSVGAvisaYNoDetieneElDocumento(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.svg"), []byte(`<svg viewBox="0 0 1 1"/>`), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := md.Parse([]byte("antes\n\n![el mapa](a.svg)\n\ndespués\n"))
	if err != nil {
		t.Fatal(err)
	}
	var avisos []string
	b, err := Render(res.Blocks, dir, Options{Warn: func(s string) { avisos = append(avisos, s) }})
	if err != nil {
		t.Fatal(err)
	}
	doc := unzip(t, b)["word/document.xml"]
	if !strings.Contains(doc, "el mapa") || !strings.Contains(doc, "después") {
		t.Error("falta el texto alternativo o el resto del documento")
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], "SVG") {
		t.Errorf("avisos = %q", avisos)
	}
}

func TestUnSVGQueNoExisteSigueSiendoError(t *testing.T) {
	res, _ := md.Parse([]byte("![x](no.svg)\n"))
	if _, err := Render(res.Blocks, t.TempDir(), Options{}); err == nil {
		t.Error("una imagen que no existe debe fallar")
	}
}
