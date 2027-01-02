package md

import (
	"reflect"
	"testing"
)

func TestAlerts(t *testing.T) {
	x := Paragraph{[]Inline{{Text: "x"}}}
	cases := []struct {
		name, in string
		want     Block
	}{
		{"seguido", "> [!NOTE]\n> x", Quote{Alert: "NOTE", Blocks: []Block{x}}},
		{"minúsculas y párrafo aparte", "> [!warning]\n>\n> x", Quote{Alert: "WARNING", Blocks: []Block{x}}},
		{"salto duro", "> [!TIP]  \n> x", Quote{Alert: "TIP", Blocks: []Block{x}}},
		{"formato después", "> [!CAUTION]\n> **x**", Quote{Alert: "CAUTION", Blocks: []Block{Paragraph{[]Inline{{Text: "x", Bold: true}}}}}},
		{"texto en la misma línea es cita", "> [!NOTE] x", Quote{Blocks: []Block{Paragraph{[]Inline{{Text: "[!NOTE] x"}}}}}},
		{"en lista", "- a\n\n  > [!IMPORTANT]\n  > x", List{Items: []ListItem{{Inlines: []Inline{{Text: "a"}}, Blocks: []Block{Quote{Alert: "IMPORTANT", Blocks: []Block{x}}}}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parse(t, c.in).Blocks
			if len(got) != 1 || !reflect.DeepEqual(got[0], c.want) {
				t.Errorf("got %#v\nwant %#v", got, c.want)
			}
		})
	}
}
