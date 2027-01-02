package main

import (
	"cmp"
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/bioodev/mkdocx/internal/md"
	"github.com/bioodev/mkdocx/internal/render"
)

func cmdBuild(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("o", "", "archivo de salida (- = stdout)")
	title := fs.String("title", "", "título del documento")
	author := fs.String("author", "", "autor del documento")
	base := fs.String("base", "", "plantilla .docx base (cabecera, pie, estilos)")
	typography := typographyFlags(fs)
	codeFont := fs.String("code-font", "", "fuente del código")
	in, err := parse(fs, args)
	if err != nil {
		return err
	}
	if in == "" || *out == "" {
		return userErr("uso: mkdocx build <entrada.md|-> -o <salida.docx|->")
	}
	if err := rechazarSobrescritura(*out, in, *base); err != nil {
		return err
	}
	if *base != "" {
		if _, err := os.Stat(*base); err != nil {
			return userErr("no se puede leer la plantilla base %s: %v", *base, err)
		}
	}
	src, err := readInput(in, stdin)
	if err != nil {
		return err
	}
	res, err := md.Parse(src)
	if err != nil {
		return err
	}
	for _, w := range res.Warnings {
		fprintln(stderr, "aviso:", w)
	}
	baseDir := "."
	if in != "-" {
		baseDir = filepath.Dir(in)
	}
	warn := func(w string) { fprintln(stderr, "aviso:", w) }
	fonts := typography()
	fonts.Code = *codeFont
	data, err := render.Render(res.Blocks, baseDir, render.Options{
		Title: cmp.Or(*title, res.Title), Author: cmp.Or(*author, res.Author), Date: res.Date, Lang: res.Lang, Base: *base, Warn: warn, Typography: fonts,
	})
	if err != nil {
		return asUserIfInput(err)
	}
	return writeOutput(*out, data, stdout)
}
