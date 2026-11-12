package render

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
)

// IDs altos para no chocar con la numeración que ya traiga una plantilla base.
// numIDBullet es la lista con viñetas; las ordenadas usan numIDBullet+1, +2, ...
// (una instancia por lista para que cada una reinicie en su valor inicial).
const (
	absBullet   = 9001
	absDecimal  = 9002
	numIDBullet = 9001
)

// abstractNums define las dos listas base: viñetas y decimal multinivel.
func abstractNums() string {
	var b strings.Builder
	for abs, spec := range []struct{ fmtName, text string }{{"bullet", "\u2022"}, {"decimal", ""}} {
		fmt.Fprintf(&b, `<w:abstractNum w:abstractNumId="%d"><w:multiLevelType w:val="hybridMultilevel"/>`, absBullet+abs)
		for lvl := 0; lvl < 9; lvl++ {
			text := spec.text
			if spec.fmtName == "decimal" {
				text = fmt.Sprintf("%%%d.", lvl+1)
			}
			fmt.Fprintf(&b, `<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="%s"/><w:lvlText w:val="%s"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr></w:lvl>`,
				lvl, spec.fmtName, text, 720*(lvl+1))
		}
		b.WriteString(`</w:abstractNum>`)
	}
	return b.String()
}

// numInstances crea la instancia de viñetas y una por cada lista ordenada,
// con su valor inicial (starts).
func numInstances(starts []int) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<w:num w:numId="%d"><w:abstractNumId w:val="%d"/></w:num>`, numIDBullet, absBullet)
	for i, start := range starts {
		if start < 1 {
			start = 1
		}
		fmt.Fprintf(&b, `<w:num w:numId="%d"><w:abstractNumId w:val="%d"/>`, numIDBullet+1+i, absDecimal)
		for lvl := 0; lvl < 9; lvl++ {
			fmt.Fprintf(&b, `<w:lvlOverride w:ilvl="%d"><w:startOverride w:val="%d"/></w:lvlOverride>`, lvl, start)
		}
		b.WriteString(`</w:num>`)
	}
	return b.String()
}

func numberingXML(starts []int) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		abstractNums() + numInstances(starts) + `</w:numbering>`
}

// mergeNumbering inserta nuestras definiciones en un numbering.xml existente:
// los abstractNum deben ir antes del primer w:num y los w:num al final.
func mergeNumbering(existing string, starts []int) (string, error) {
	// Raíz autocerrada (<w:numbering .../>): Word lo escribe así cuando no hay listas.
	if t := strings.TrimSpace(existing); strings.HasSuffix(t, "/>") && strings.Contains(t, "<w:numbering") && !strings.Contains(t, "</w:numbering>") {
		return t[:len(t)-2] + ">" + abstractNums() + numInstances(starts) + "</w:numbering>", nil
	}
	end := strings.LastIndex(existing, "</w:numbering>")
	if end < 0 {
		return "", &InputError{fmt.Errorf("numbering.xml de la plantilla base no es válido")}
	}
	first := strings.Index(existing, "<w:num ")
	if first < 0 || first > end {
		first = end
	}
	return existing[:first] + abstractNums() + existing[first:end] + numInstances(starts) + existing[end:], nil
}

// injectNumbering agrega word/numbering.xml (docxgo no lo genera en documentos nuevos)
// junto con su content-type y su relación. Si la plantilla base ya lo trae, lo fusiona.
func injectNumbering(src []byte, starts []int) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	hasNumbering := false
	for _, f := range zr.File {
		if f.Name == "word/numbering.xml" {
			hasNumbering = true
		}
	}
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
		switch {
		case f.Name == "word/numbering.xml":
			merged, err := mergeNumbering(string(data), starts)
			if err != nil {
				return nil, err
			}
			data = []byte(merged)
		case f.Name == "[Content_Types].xml" && !hasNumbering:
			data = []byte(strings.Replace(string(data), "</Types>",
				`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/></Types>`, 1))
		case f.Name == "word/_rels/document.xml.rels" && !hasNumbering:
			data = []byte(strings.Replace(string(data), "</Relationships>",
				`<Relationship Id="rIdNum1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/></Relationships>`, 1))
		}
		w, err := zw.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if !hasNumbering {
		w, err := zw.Create("word/numbering.xml")
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(numberingXML(starts))); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
