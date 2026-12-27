// Package ooxml reúne utilidades sobre el contenedor zip de un .docx.
package ooxml

import (
	"archive/zip"
	"bytes"
	"io"
)

// EditZip reescribe cada parte de un zip con fn (que devuelve el contenido nuevo).
func EditZip(src []byte, fn func(name string, data []byte) []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		w, err := zw.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(fn(f.Name, data)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
