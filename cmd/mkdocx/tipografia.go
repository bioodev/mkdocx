package main

import (
	"flag"

	"github.com/bioodev/mkdocx/internal/render"
)

// typographyFlags registra las opciones de fuente comunes a build y base.
func typographyFlags(fs *flag.FlagSet) func() render.Typography {
	var t render.Typography
	fs.StringVar(&t.Text, "font", "", "fuente del texto")
	fs.StringVar(&t.Title, "title-font", "", "fuente de los títulos")
	fs.Float64Var(&t.Size, "size", 0, "tamaño del texto en puntos")
	fs.Float64Var(&t.TitleSize, "title-size", 0, "tamaño del título 1 en puntos")
	bold := fs.Bool("title-bold", true, "títulos en negrita")
	return func() render.Typography {
		t.TitleRegular = !*bold
		return t
	}
}
