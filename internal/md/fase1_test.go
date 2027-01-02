package md

import (
	"reflect"
	"strings"
	"testing"
)

func TestAvisaTextoLiteral(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"nota al pie", "Texto[^1].\n\n[^1]: Una nota larga.", "nota al pie"},
		{"nota de una palabra", "Texto[^1].\n\n[^1]: Nota", "nota al pie"},
		{"fórmula en línea", "Sea $x^2$.", "fórmula"},
		{"fórmula en bloque", "$$\\int_0^1 x$$", "fórmula"},
		{"custom-style", `[a]{custom-style="X"}`, "custom-style"},
		{"div", "::: note\nx\n:::", ":::"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := strings.Join(parse(t, c.in).Warnings, "|"); !strings.Contains(got, c.want) {
				t.Errorf("falta aviso %q en %q", c.want, got)
			}
		})
	}
}

func TestNoAvisaDeMas(t *testing.T) {
	for _, in := range []string{
		"Cuesta $100 y $200.", "Usa $HOME y $PATH.", "Rutas $a/$b.", "Un $ solo.",
		"`$x$` y `[^1]` y `{custom-style=}`", "```\n$x$\n::: a\n> [!NOTE]\n```", "> cita [!NOTE] al medio", "> [!NOTE]\n> x",
	} {
		if got := parse(t, in).Warnings; len(got) != 0 {
			t.Errorf("%q: avisos inesperados %q", in, got)
		}
	}
}

func TestTachado(t *testing.T) {
	r := parse(t, "a ~~b **c**~~")
	want := []Block{Paragraph{[]Inline{{Text: "a "}, {Text: "b ", Strike: true}, {Text: "c", Bold: true, Strike: true}}}}
	if !reflect.DeepEqual(r.Blocks, want) || len(r.Warnings) != 0 {
		t.Fatalf("got %#v %q", r.Blocks, r.Warnings)
	}
}

func TestMetadatosFrontMatter(t *testing.T) {
	cases := []struct{ name, in, title, author, date, warn string }{
		{"simples", "title: Mi doc\nauthor: Ana\ndate: 2027-01-02", "Mi doc", "Ana", "2027-01-02", ""},
		{"comillas y comentario", "title: \"A: \\\"b\\\"\"\nauthor: 'O''Neil' # x\n", `A: "b"`, "O'Neil", "", ""},
		{"lista en bloque", "author:\n  - Ana\n  - \"Beto\"\ntitle: T", "T", "Ana, Beto", "", ""},
		{"lista en línea", "author: [Ana, Beto]", "", "Ana, Beto", "", ""},
		{"claves ignoradas", "title: T\nlang: es-CL\ntoc: true", "T", "", "", "ignoradas: toc"},
		{"fecha no ISO", "date: 2 de enero", "", "", "", "AAAA-MM-DD"},
		{"multilínea", "title: |\n  Largo\n", "", "", "", "title"},
		{"clave anidada", "meta:\n  title: no", "", "", "", "meta"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := parse(t, "---\n"+c.in+"\n---\n# T")
			if r.Title != c.title || r.Author != c.author || r.Date != c.date {
				t.Errorf("got %q %q %q", r.Title, r.Author, r.Date)
			}
			got := strings.Join(r.Warnings, "|")
			if (c.warn == "" && got != "") || !strings.Contains(got, c.warn) {
				t.Errorf("aviso %q, quería %q", got, c.warn)
			}
		})
	}
}
