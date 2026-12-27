package fill

import "testing"

// parrafos envuelve el cuerpo en un document.xml mínimo.
func parrafos(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body + `</w:body></w:document>`
}

func TestNormalizarParte(t *testing.T) {
	casos := []struct{ name, in, want string }{
		{
			"une en el primer trozo y marca los espacios",
			`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>{{to</w:t></w:r><w:r><w:t>tal}} fin</w:t></w:r></w:p>`,
			`<w:p><w:r><w:rPr><w:b/></w:rPr><w:t>{{total}}</w:t></w:r><w:r><w:t xml:space="preserve"> fin</w:t></w:r></w:p>`,
		},
		{
			"llaves repartidas, varios marcadores y trozos vacíos",
			`<w:p><w:r><w:t>a {</w:t></w:r><w:r><w:t>{x}</w:t></w:r><w:r><w:t>} {{y</w:t></w:r><w:r><w:t>}}</w:t></w:r></w:p>`,
			`<w:p><w:r><w:t>a {{x}}</w:t></w:r><w:r><w:t></w:t></w:r><w:r><w:t xml:space="preserve"> {{y}}</w:t></w:r><w:r><w:t></w:t></w:r></w:p>`,
		},
		{
			"el párrafo de un cuadro de texto cuenta aparte",
			`<w:p><w:r><w:t>{{a</w:t></w:r><w:r><w:drawing><w:txbxContent><w:p><w:r><w:t>{{b</w:t></w:r><w:r><w:t>}}</w:t></w:r></w:p></w:txbxContent></w:drawing></w:r><w:r><w:t>}}</w:t></w:r></w:p>`,
			`<w:p><w:r><w:t>{{a</w:t></w:r><w:r><w:drawing><w:txbxContent><w:p><w:r><w:t>{{b}}</w:t></w:r><w:r><w:t></w:t></w:r></w:p></w:txbxContent></w:drawing></w:r><w:r><w:t>}}</w:t></w:r></w:p>`,
		},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			got, err := normalizarParte([]byte(parrafos(c.in)))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != parrafos(c.want) {
				t.Errorf("got  %s\nwant %s", got, parrafos(c.want))
			}
		})
	}
}

// TestNormalizarParteSinCambios cubre lo que no se debe tocar: el XML sale
// idéntico byte a byte.
func TestNormalizarParteSinCambios(t *testing.T) {
	casos := map[string]string{
		"sin marcadores partidos": `<w:p><w:pPr><w:tabs><w:tab w:val="left" w:pos="1"/></w:tabs></w:pPr><w:r><w:t>{{a}} "x" &apos;y&apos; </w:t></w:r><w:r><w:t/></w:r></w:p>`,
		"entre párrafos":          `<w:p><w:r><w:t>{{a</w:t></w:r></w:p><w:p><w:r><w:t>b}}</w:t></w:r></w:p>`,
	}
	for _, corte := range []string{"tab", "br", "cr", "drawing", "sym", "fldChar", "instrText", "noBreakHyphen", "pict", "object", "ptab"} {
		casos[corte] = `<w:p><w:r><w:t>{{a</w:t><w:` + corte + `/><w:t>b}}</w:t></w:r></w:p>`
	}
	for name, body := range casos {
		t.Run(name, func(t *testing.T) {
			got, err := normalizarParte([]byte(parrafos(body)))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != parrafos(body) {
				t.Errorf("cambió: %s", got)
			}
		})
	}
}
