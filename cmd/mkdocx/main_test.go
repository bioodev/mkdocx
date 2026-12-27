package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exec(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func escribir(t *testing.T, name, content string) string {
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func esZipValido(t *testing.T, path string) {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("zip inválido: %v", err)
	}
	zr.Close()
}

func TestBuildArchivo(t *testing.T) {
	in := escribir(t, "in.md", "# Hola\n\ntexto")
	out := filepath.Join(t.TempDir(), "out.docx")
	code, so, se := exec(t, "", "build", in, "-o", out)
	if code != 0 || so != out+"\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, so, se)
	}
	esZipValido(t, out)
}

func TestBuildFlagsDespues(t *testing.T) {
	in := escribir(t, "in.md", "x")
	out := filepath.Join(t.TempDir(), "o.docx")
	if code, _, se := exec(t, "", "build", "-o", out, in, "--title", "T"); code != 0 {
		t.Fatalf("code=%d %s", code, se)
	}
}

func TestBuildStdinStdout(t *testing.T) {
	code, so, _ := exec(t, "# hola", "build", "-", "-o", "-")
	if code != 0 || !strings.HasPrefix(so, "PK") {
		t.Fatalf("code=%d, salida no es zip", code)
	}
}

// xmlBienFormado parsea todos los tokens para comprobar que el XML es válido.
func xmlBienFormado(t *testing.T, name, s string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("XML inválido en %s: %v", name, err)
		}
	}
}

// TestBuildEjemploEndToEnd genera el documento de testdata/ejemplo.md y valida
// el .docx completo: zip correcto, partes XML/rels bien formadas, contenido,
// numbering y al menos una imagen.
func TestBuildEjemploEndToEnd(t *testing.T) {
	out := filepath.Join(t.TempDir(), "ejemplo.docx")
	code, _, se := exec(t, "", "build", "../../testdata/ejemplo.md", "-o", out)
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, se)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatalf("zip inválido: %v", err)
	}
	defer zr.Close()

	var doc string
	tieneNumbering := false
	var media []string
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			xmlBienFormado(t, f.Name, string(data))
		}
		switch {
		case f.Name == "word/document.xml":
			doc = string(data)
		case f.Name == "word/numbering.xml":
			tieneNumbering = true
		case strings.HasPrefix(f.Name, "word/media/"):
			media = append(media, f.Name)
		}
	}
	if !strings.Contains(doc, "Informe de ejemplo") || !strings.Contains(doc, "Segunda página") {
		t.Error("word/document.xml no contiene 'Informe de ejemplo' y 'Segunda página'")
	}
	if !tieneNumbering {
		t.Error("falta word/numbering.xml")
	}
	if len(media) == 0 {
		t.Error("no hay archivos en word/media/")
	}
}

func TestBuildErrores(t *testing.T) {
	tmp := t.TempDir()
	casos := []struct {
		name string
		args []string
		want string
	}{
		{"entrada inexistente", []string{"build", "/no/existe.md", "-o", filepath.Join(tmp, "o.docx")}, "/no/existe.md"},
		{"sin -o", []string{"build", "x.md"}, "uso"},
		{"salida en dir inexistente", []string{"build", escribir(t, "a.md", "x"), "-o", "/no/dir/o.docx"}, "/no/dir"},
		{"imagen faltante", []string{"build", escribir(t, "b.md", "![x](nada.png)"), "-o", filepath.Join(tmp, "o.docx")}, "nada.png"},
		{"subcomando", []string{"nada"}, "desconocido"},
		{"sin args", nil, "Uso"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			code, _, se := exec(t, "", c.args...)
			if code != 1 || !strings.Contains(se, c.want) {
				t.Fatalf("code=%d stderr=%q, esperaba exit 1 con %q", code, se, c.want)
			}
		})
	}
}

func TestBuildAvisos(t *testing.T) {
	in := escribir(t, "in.md", "---\na: b\n---\n# T")
	out := filepath.Join(t.TempDir(), "o.docx")
	code, _, se := exec(t, "", "build", in, "-o", out)
	if code != 0 || !strings.Contains(se, "aviso: front matter") {
		t.Fatalf("code=%d stderr=%q", code, se)
	}
}

func TestVersion(t *testing.T) {
	if code, so, _ := exec(t, "", "--version"); code != 0 || !strings.Contains(so, "mkdocx") {
		t.Fatalf("code=%d %q", code, so)
	}
}

// TestVersionEfectiva cubre la resolución de versión: con -ldflags manda la
// inyectada y, sin ella, debe caer en la del build info o en "dev", nunca en
// "(devel)" ni vacío.
func TestVersionEfectiva(t *testing.T) {
	orig := version
	defer func() { version = orig }()

	version = "v1.2.3"
	if got := versionEfectiva(); got != "v1.2.3" {
		t.Errorf("con -ldflags: got %q, esperaba v1.2.3", got)
	}

	version = "dev"
	if got := versionEfectiva(); got == "" || got == "(devel)" {
		t.Errorf("sin -ldflags: got %q, esperaba una versión válida", got)
	}
}

func TestFillEndToEnd(t *testing.T) {
	tmp := t.TempDir()
	md := escribir(t, "t.md", "Hola {{nombre}}")
	tpl := filepath.Join(tmp, "t.docx")
	if code, _, se := exec(t, "", "build", md, "-o", tpl); code != 0 {
		t.Fatal(se)
	}
	out := filepath.Join(tmp, "o.docx")
	code, _, se := exec(t, `{"nombre":"Ana"}`, "fill", tpl, "--data", "-", "-o", out)
	if code != 0 {
		t.Fatalf("code=%d %s", code, se)
	}
	esZipValido(t, out)
	// strict con clave faltante -> exit 1 nombrando la clave
	code, _, se = exec(t, `{}`, "fill", tpl, "--data", "-", "-o", out, "--strict")
	if code != 1 || !strings.Contains(se, "nombre") {
		t.Fatalf("code=%d stderr=%q", code, se)
	}
	// JSON inválido -> exit 1
	if code, _, _ := exec(t, `{`, "fill", tpl, "--data", "-", "-o", out); code != 1 {
		t.Fatalf("JSON inválido: code=%d", code)
	}
	// plantilla inexistente -> exit 1
	if code, _, _ := exec(t, `{}`, "fill", "/no/t.docx", "--data", "-", "-o", out); code != 1 {
		t.Fatalf("plantilla inexistente: code=%d", code)
	}
}

func leerParte(t *testing.T, docx, parte string) string {
	t.Helper()
	zr, err := zip.OpenReader(docx)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == parte {
			rc, _ := f.Open()
			var b bytes.Buffer
			b.ReadFrom(rc)
			rc.Close()
			return b.String()
		}
	}
	return ""
}

func TestBaseYBuildConBase(t *testing.T) {
	tmp := t.TempDir()
	base := filepath.Join(tmp, "base.docx")
	logo := filepath.Join("..", "..", "testdata", "azul.png")
	if code, _, se := exec(t, "", "base", "-o", base, "--logo", logo, "--footer", "ACME"); code != 0 {
		t.Fatalf("base: code=%d %s", code, se)
	}
	if !strings.Contains(leerParte(t, base, "word/footer1.xml")+leerParte(t, base, "word/footer2.xml"), "ACME") {
		t.Error("el pie no contiene el texto")
	}
	md := escribir(t, "x.md", "# Hola\n\n- uno\n- dos\n\n1. a\n2. b")
	out := filepath.Join(tmp, "out.docx")
	if code, _, se := exec(t, "", "build", md, "--base", base, "-o", out); code != 0 {
		t.Fatalf("build --base: code=%d %s", code, se)
	}
	esZipValido(t, out)
	zr, _ := zip.OpenReader(out)
	defer zr.Close()
	var header bool
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "word/header") && strings.HasSuffix(f.Name, ".xml") {
			header = true
		}
	}
	if !header {
		t.Error("el docx final perdió la cabecera de la base")
	}
	// Segunda pasada: la salida ya trae numbering.xml, se usa como base (rama de fusión).
	out2 := filepath.Join(tmp, "out2.docx")
	if code, _, se := exec(t, "", "build", md, "--base", out, "-o", out2); code != 0 {
		t.Fatalf("base con numbering previo: code=%d %s", code, se)
	}
	if n := leerParte(t, out2, "word/numbering.xml"); strings.Count(n, `w:abstractNumId="9001"`) < 2 {
		t.Errorf("numbering no fusionado: %s", n)
	}
}

func TestBaseErrores(t *testing.T) {
	tmp := t.TempDir()
	if code, _, se := exec(t, "", "base", "-o", filepath.Join(tmp, "b.docx"), "--logo", "/no/logo.png"); code != 1 || !strings.Contains(se, "/no/logo.png") {
		t.Errorf("logo inexistente: code=%d %q", code, se)
	}
	md := escribir(t, "x.md", "hola")
	if code, _, se := exec(t, "", "build", md, "--base", "/no/base.docx", "-o", filepath.Join(tmp, "o.docx")); code != 1 || !strings.Contains(se, "/no/base.docx") {
		t.Errorf("base inexistente: code=%d %q", code, se)
	}
	corrupta := escribir(t, "c.docx", "no soy zip")
	if code, _, _ := exec(t, "", "build", md, "--base", corrupta, "-o", filepath.Join(tmp, "o.docx")); code != 1 {
		t.Errorf("base corrupta: code=%d", code)
	}
}

func TestBaseColorTitulos(t *testing.T) {
	tmp := t.TempDir()
	base := filepath.Join(tmp, "b.docx")
	if code, _, se := exec(t, "", "base", "-o", base, "--title-color", "#0380f9"); code != 0 {
		t.Fatalf("code=%d %s", code, se)
	}
	md := escribir(t, "x.md", "# T\n\n## S")
	out := filepath.Join(tmp, "o.docx")
	if code, _, se := exec(t, "", "build", md, "--base", base, "-o", out); code != 0 {
		t.Fatalf("code=%d %s", code, se)
	}
	st := leerParte(t, out, "word/styles.xml")
	for _, id := range []string{"Heading1", "Heading2", "Title"} {
		i := strings.Index(st, `w:styleId="`+id+`"`)
		j := i + strings.Index(st[i:], "</w:style>")
		if !strings.Contains(st[i:j], `<w:color w:val="0380F9"/>`) {
			t.Errorf("%s sin color", id)
		}
	}
	// el color no debe tocar el texto normal ni el orden del esquema (color antes de sz)
	if !strings.Contains(st, `<w:color w:val="0380F9"/><w:sz `) {
		t.Error("color mal ubicado")
	}
	if code, _, se := exec(t, "", "base", "-o", filepath.Join(tmp, "c.docx"), "--title-color", "azul"); code != 1 || !strings.Contains(se, "azul") {
		t.Errorf("color inválido: code=%d %q", code, se)
	}
}

// TestSalidaNoSobrescribeEntrada comprueba que -o no pueda apuntar a un archivo
// de entrada: sale con código 1, lo nombra y lo deja byte a byte intacto.
func TestSalidaNoSobrescribeEntrada(t *testing.T) {
	tmp := t.TempDir()
	en := func(name string) string { return filepath.Join(tmp, name) }
	md := en("in.md")
	tpl := en("t.docx")
	datos := en("d.json")
	logo := en("l.png")
	enlace := en("enlace.docx")
	png, err := os.ReadFile(filepath.Join("..", "..", "testdata", "azul.png"))
	if err != nil {
		t.Fatal(err)
	}
	for p, b := range map[string][]byte{md: []byte("Hola {{n}}"), datos: []byte(`{"n":"Ana"}`), logo: png} {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if code, _, se := exec(t, "", "base", "-o", tpl); code != 0 {
		t.Fatalf("base: code=%d %s", code, se)
	}
	if err := os.Symlink(md, enlace); err != nil {
		t.Skipf("sin enlaces simbólicos: %v", err)
	}

	casos := []struct {
		name    string
		entrada string
		args    []string
	}{
		{"build sobre el md", md, []string{"build", md, "-o", md}},
		{"build sobre la base", tpl, []string{"build", md, "--base", tpl, "-o", tpl}},
		{"fill sobre la plantilla", tpl, []string{"fill", tpl, "--data", datos, "-o", tpl}},
		{"fill sobre los datos", datos, []string{"fill", tpl, "--data", datos, "-o", datos}},
		{"base sobre el logo", logo, []string{"base", "--logo", logo, "-o", logo}},
		{"build sobre un enlace al md", md, []string{"build", md, "-o", enlace}},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			antes, err := os.ReadFile(c.entrada)
			if err != nil {
				t.Fatal(err)
			}
			code, _, se := exec(t, "", c.args...)
			if code != 1 || !strings.Contains(se, c.entrada) {
				t.Errorf("code=%d stderr=%q, esperaba exit 1 nombrando %s", code, se, c.entrada)
			}
			despues, err := os.ReadFile(c.entrada)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(antes, despues) {
				t.Errorf("%s fue modificado", c.entrada)
				os.WriteFile(c.entrada, antes, 0o644)
			}
		})
	}
}
