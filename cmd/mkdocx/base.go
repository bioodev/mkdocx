package main

import (
	"flag"
	"io"

	"github.com/bioodev/mkdocx/internal/render"
)

func cmdBase(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("base", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("o", "", "archivo de salida")
	logo := fs.String("logo", "", "logo PNG/JPEG para la cabecera")
	footer := fs.String("footer", "", "texto del pie (p. ej. nombre de la empresa)")
	titleColor := fs.String("title-color", "", "color de los títulos, #RRGGBB")
	typography := typographyFlags(fs)
	extra, err := parse(fs, args)
	if err != nil {
		return err
	}
	if extra != "" || *out == "" || *out == "-" {
		return userErr("uso: mkdocx base -o <plantilla.docx> [--logo logo.png] [--footer \"Empresa\"]")
	}
	if err := rechazarSobrescritura(*out, *logo); err != nil {
		return err
	}
	data, err := render.NewBase(render.BaseOptions{Logo: *logo, Footer: *footer, TitleColor: *titleColor, Typography: typography()})
	if err != nil {
		return asUserIfInput(err)
	}
	return writeOutput(*out, data, stdout)
}
