// Package render traduce el modelo de bloques de md a un documento docx.
// Es, junto con fill, el único paquete que importa docxgo.
package render

import (
	"bytes"
	"cmp"
	"fmt"
	"image"
	_ "image/jpeg" // registra decodificador para image.DecodeConfig
	_ "image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	docx "github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"

	"github.com/bioodev/mkdocx/internal/md"
)

// Options son los metadatos opcionales y la plantilla base del documento.
// Base es la ruta de un .docx (cuerpo vacío) cuyo encabezado, pie, estilos y
// márgenes se conservan; el contenido se añade a continuación. Si define los estilos
// Code, CodeChar o Hyperlink, mandan sobre el formato fijo de mkdocx.
// Warn recibe los avisos de lo que no se pudo insertar; puede ser nil.
type Options struct {
	Title, Author, Base string
	Date                string     // creación, AAAA-MM-DD
	Lang                string     // idioma del texto; se ignora con Base
	Typography          Typography // se ignora con Base
	Warn                func(string)
}

// DefaultFont es la fuente de los documentos nuevos (sin --base).
const DefaultFont = "Arial"

// newDocument crea un documento vacío con la fuente por defecto de mkdocx.
func newDocument() (domain.Document, error) {
	doc := docx.NewDocument()
	// NewDocumentBuilder().Build() rechaza documentos vacíos; docxgo expone el
	// ajuste por aserción de interfaz, igual que lo hace su propio builder.
	setter, ok := doc.(interface{ SetDefaultFont(string) error })
	if !ok {
		return nil, fmt.Errorf("docxgo ya no expone SetDefaultFont")
	}
	if err := setter.SetDefaultFont(DefaultFont); err != nil {
		return nil, err
	}
	return doc, nil
}

// maxImageWidthPx y maxImageHeightPx son el área útil aproximada (6,5" x 9"
// a 96 dpi); las imágenes se escalan manteniendo la proporción.
// fullWidthPct es el 100 % en las unidades de w:tblW (cincuentavos de punto porcentual).
const fullWidthPct = 5000

const (
	maxImageWidthPx  = 624
	maxImageHeightPx = 864
)

// InputError marca los errores que dependen de la entrada del usuario (por
// ejemplo, imágenes que no existen o con formato no soportado).
type InputError struct{ Err error }

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

type renderer struct {
	doc     domain.Document
	baseDir string
	ordered []int // inicio de cada lista ordenada emitida (una instancia de numeración cada una)
	styles  baseStyles
	warn    func(string)
	// template indica que hay plantilla base y sus estilos mandan.
	template bool
	box      *box // recuadro en curso
	codeFont string
	codeSize int // medios puntos; solo sin plantilla
	// lastBoxed es el último párrafo emitido dentro de un recuadro.
	lastBoxed domain.Paragraph
	// last es el último párrafo emitido fuera de las tablas.
	last domain.Paragraph
	// afterTable pide separar el próximo párrafo de la tabla anterior.
	afterTable bool
}

// Render devuelve el contenido de un .docx. Las rutas de imagen relativas se
// resuelven contra baseDir.
func Render(blocks []md.Block, baseDir string, meta Options) ([]byte, error) {
	r := &renderer{baseDir: baseDir, warn: meta.Warn, template: meta.Base != ""}
	typography, err := meta.Typography.resolve()
	if err != nil {
		return nil, err
	}
	r.codeFont, r.codeSize = typography.Code, typography.codeSize()
	if meta.Base != "" {
		r.codeFont = templateCodeFont
		if meta.Typography.custom() && r.warn != nil {
			r.warn("opciones de fuente ignoradas: con --base mandan los estilos de la plantilla")
		}
	}
	if meta.Base != "" {
		r.doc, err = docx.OpenDocument(meta.Base)
		if err != nil {
			return nil, &InputError{fmt.Errorf("plantilla base no válida %s: %v", meta.Base, err)}
		}
		if r.styles, err = readBaseStyles(meta.Base); err != nil {
			return nil, &InputError{fmt.Errorf("plantilla base no válida %s: %v", meta.Base, err)}
		}
	} else if r.doc, err = newDocument(); err != nil {
		return nil, err
	}
	if meta.Title != "" || meta.Author != "" || meta.Date != "" {
		// Se parte de los de la plantilla: lo que no venga se conserva.
		data := &domain.Metadata{}
		if current := r.doc.Metadata(); current != nil {
			*data = *current
		}
		data.Title = cmp.Or(meta.Title, data.Title)
		data.Creator = cmp.Or(meta.Author, data.Creator)
		if meta.Date != "" {
			data.Created = meta.Date + "T00:00:00Z"
		}
		if err := r.doc.SetMetadata(data); err != nil {
			return nil, err
		}
	}
	switch {
	case meta.Lang == "":
	case meta.Base != "":
		if r.warn != nil {
			r.warn("lang ignorado: con --base manda el idioma de la plantilla")
		}
	default:
		if err := r.doc.SetLanguage(&domain.Language{Val: meta.Lang}); err != nil {
			return nil, err
		}
	}
	if len(blocks) == 0 {
		if _, err := r.doc.AddParagraph(); err != nil {
			return nil, err
		}
	}
	for i, b := range blocks {
		if i > 0 && r.touching(blocks[i-1], b) {
			if err := r.last.SetSpacingAfter(0); err != nil {
				return nil, err
			}
			if err := r.spacer(); err != nil {
				return nil, err
			}
		}
		if err := r.block(b); err != nil {
			return nil, err
		}
		if !r.template {
			if err := r.breathe(b); err != nil {
				return nil, err
			}
		}
	}
	var buf bytes.Buffer
	if _, err := r.doc.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("escribir docx: %w", err)
	}
	out, err := injectNumbering(buf.Bytes(), r.ordered)
	if err != nil {
		return nil, err
	}
	if meta.Base != "" {
		return useBaseStyles(out, r.styles) // con --base se respeta el formato de la plantilla
	}
	if out, err = useDefaultSpacing(out); err != nil {
		return nil, err
	}
	if out, err = useDefaultFont(out); err != nil {
		return nil, err
	}
	return applyTypography(out, typography)
}

func (r *renderer) block(b md.Block) error {
	switch v := b.(type) {
	case md.Heading:
		r.afterTable = false
		level := min(max(v.Level, 1), 6)
		p, err := r.paragraph()
		if err != nil {
			return err
		}
		if err := p.SetStyle(fmt.Sprintf("Heading%d", level)); err != nil {
			return err
		}
		return r.inlines(p, v.Inlines)
	case md.Paragraph:
		p, err := r.paragraph()
		if err != nil {
			return err
		}
		return r.inlines(p, v.Inlines)
	case md.Quote:
		return r.quote(v)
	case md.CodeBlock:
		return r.codeBlock(v)
	case md.List:
		numID := numIDBullet
		if v.Ordered {
			numID = r.newNumbering(v.Start)
		}
		return r.list(&v, numID, 0)
	case md.Table:
		return r.table(v)
	case md.Image:
		return r.image(v)
	case md.PageBreak:
		return r.doc.AddPageBreak()
	}
	return nil
}

// container renderiza bloques de un contenedor (cita o ítem de lista). Los
// párrafos reciben el estilo indicado; el resto de bloques se emiten en orden.
func (r *renderer) container(blocks []md.Block, style string) error {
	for _, b := range blocks {
		switch v := b.(type) {
		case md.Paragraph:
			p, err := r.paragraph()
			if err != nil {
				return err
			}
			if style != "" {
				if err := p.SetStyle(style); err != nil {
					return err
				}
			}
			if err := r.inlines(p, v.Inlines); err != nil {
				return err
			}
		default:
			if err := r.block(b); err != nil {
				return err
			}
		}
	}
	return nil
}

// containerAt es como container pero anida las listas en un nivel de sangría.
func (r *renderer) containerAt(blocks []md.Block, level int) error {
	for _, b := range blocks {
		switch v := b.(type) {
		case md.Paragraph:
			if err := r.container([]md.Block{v}, ""); err != nil {
				return err
			}
		case md.List:
			numID := numIDBullet
			if v.Ordered {
				numID = r.newNumbering(v.Start)
			}
			if err := r.list(&v, numID, level+1); err != nil {
				return err
			}
		default:
			if err := r.block(b); err != nil {
				return err
			}
		}
	}
	return nil
}

// codeBlock emite cada línea del bloque como un párrafo con espaciado 0 (las
// líneas de código no deben quedar separadas).
func (r *renderer) codeBlock(b md.CodeBlock) error {
	// Sin plantilla, el código suelto va en su propio recuadro.
	if r.box == nil && !r.template {
		r.box = &box{bar: frameColor, fill: &codeFill, indent: listStep, frame: true}
		defer func() { r.box = nil }()
	}
	var last domain.Paragraph
	for _, line := range strings.Split(b.Text, "\n") {
		p, err := r.paragraph()
		if err != nil {
			return err
		}
		if r.styles.code {
			if err := p.SetStyle("Code"); err != nil {
				return err
			}
		}
		last = p
		// Dentro de una cita, que no tiene fondo, el código sí lo lleva.
		if !r.template && r.box.fill == nil {
			if err := p.SetShading(codeFill); err != nil {
				return err
			}
		}
		if err := p.SetSpacingBefore(0); err != nil {
			return err
		}
		if err := p.SetSpacingAfter(0); err != nil {
			return err
		}
		if err := r.inlines(p, []md.Inline{{Text: line, Code: true}}); err != nil {
			return err
		}
		if !r.template {
			for _, run := range p.Runs() {
				if err := run.SetSize(r.codeSize); err != nil {
					return err
				}
			}
		}
	}
	// El espacio de la última línea separa el bloque de lo que sigue.
	if !r.template && r.box.frame {
		return last.SetSpacingAfter(paragraphSpace)
	}
	return nil
}

// newNumbering reserva una instancia de numeración nueva para una lista
// ordenada que empieza en start (1 por defecto).
func (r *renderer) newNumbering(start int) int {
	if start < 1 {
		start = 1
	}
	r.ordered = append(r.ordered, start)
	return numIDBullet + len(r.ordered)
}

func (r *renderer) list(l *md.List, numID, level int) error {
	lvl := min(level, 8)
	for _, it := range l.Items {
		p, err := r.paragraph()
		if err != nil {
			return err
		}
		if err := p.SetStyle(domain.StyleIDListParagraph); err != nil {
			return err
		}
		if err := p.SetNumbering(domain.NumberingReference{ID: numID, Level: lvl}); err != nil {
			return err
		}
		if err := r.indentItem(p, lvl); err != nil {
			return err
		}
		if err := r.inlines(p, it.Inlines); err != nil {
			return err
		}
		if err := r.containerAt(it.Blocks, lvl); err != nil {
			return err
		}
	}
	return nil
}

func (r *renderer) inlines(p domain.Paragraph, ins []md.Inline) error {
	for _, in := range ins {
		var run domain.Run
		var err error
		if in.URL != "" {
			run, err = p.AddHyperlink(in.URL, in.Text)
		} else {
			run, err = p.AddRun()
			if err == nil {
				err = r.setText(run, in.Text)
			}
		}
		if err != nil {
			return err
		}
		if in.Bold {
			if err := run.SetBold(true); err != nil {
				return err
			}
		}
		if in.Italic {
			if err := run.SetItalic(true); err != nil {
				return err
			}
		}
		if in.Strike {
			if err := run.SetStrike(true); err != nil {
				return err
			}
		}
		if in.Code {
			if err := run.SetFont(domain.Font{Name: r.codeFont}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *renderer) setText(run domain.Run, text string) error {
	for i, part := range strings.Split(text, "\n") {
		if i > 0 {
			if err := run.AddBreak(domain.BreakTypeLine); err != nil {
				return err
			}
		}
		if part == "" {
			continue
		}
		if i == 0 {
			if err := run.SetText(part); err != nil {
				return err
			}
		} else if err := run.AddText(part); err != nil {
			return err
		}
	}
	return nil
}

func (r *renderer) table(t md.Table) error {
	cols := len(t.Header)
	for _, row := range t.Rows {
		cols = max(cols, len(row))
	}
	rows := len(t.Rows)
	if t.Header != nil {
		rows++
	}
	if rows == 0 || cols == 0 {
		return nil
	}
	tbl, err := r.doc.AddTable(rows, cols)
	if err != nil {
		return err
	}
	if err := tbl.SetStyle(domain.TableStyleGrid); err != nil {
		return err
	}
	// Ancho completo: con ancho automático y sin columnas medidas, Word la deja angosta.
	if err := tbl.SetWidth(domain.TableWidth{Type: domain.WidthPct, Value: fullWidthPct}); err != nil {
		return err
	}
	fill := func(i int, cells [][]md.Inline, bold bool) error {
		row, err := tbl.Row(i)
		if err != nil {
			return err
		}
		for j := 0; j < cols; j++ {
			cell, err := row.Cell(j)
			if err != nil {
				return err
			}
			p, err := cell.AddParagraph()
			if err != nil {
				return err
			}
			if j >= len(cells) {
				continue
			}
			ins := cells[j]
			if bold {
				ins = append([]md.Inline(nil), ins...)
				for k := range ins {
					ins[k].Bold = true
				}
			}
			if j < len(t.Align) && t.Align[j] != "" {
				align := domain.AlignmentCenter
				if t.Align[j] == "right" {
					align = domain.AlignmentRight
				}
				if err := p.SetAlignment(align); err != nil {
					return err
				}
			}
			if bold && !r.template {
				if err := cell.SetShading(codeFill); err != nil {
					return err
				}
			}
			if err := r.inlines(p, ins); err != nil {
				return err
			}
		}
		return nil
	}
	i := 0
	if t.Header != nil {
		if err := fill(0, t.Header, true); err != nil {
			return err
		}
		header, err := tbl.Row(0)
		if err != nil {
			return err
		}
		if err := header.SetRepeatAsHeader(true); err != nil {
			return err
		}
		i = 1
	}
	for _, row := range t.Rows {
		if err := fill(i, row, false); err != nil {
			return err
		}
		i++
	}
	return nil
}

func (r *renderer) image(im md.Image) error {
	path := im.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(r.baseDir, path)
	}
	f, err := os.Open(path)
	if err != nil {
		// La ruta puede venir codificada (por ejemplo, espacios como %20).
		if dec, derr := url.PathUnescape(path); derr == nil && dec != path {
			if f2, err2 := os.Open(dec); err2 == nil {
				f, path, err = f2, dec, nil
			}
		}
	}
	if err != nil {
		return &InputError{fmt.Errorf("imagen no encontrada: %s", path)}
	}
	cfg, format, err := image.DecodeConfig(f)
	f.Close()
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		return r.skipImage(im, "imagen SVG no soportada (convierte a PNG): "+path)
	}
	if err != nil || (format != "png" && format != "jpeg") {
		return &InputError{fmt.Errorf("imagen no soportada (solo PNG y JPEG): %s", path)}
	}
	w, h := fitImage(cfg.Width, cfg.Height)
	p, err := r.paragraph()
	if err != nil {
		return err
	}
	_, err = p.AddImageWithSize(path, domain.NewImageSize(w, h))
	return err
}

// skipImage avisa y deja el texto alternativo en el lugar de la imagen.
func (r *renderer) skipImage(im md.Image, reason string) error {
	if r.warn != nil {
		r.warn(reason)
	}
	p, err := r.paragraph()
	if err != nil {
		return err
	}
	alt := im.Alt
	if alt == "" {
		alt = filepath.Base(im.Path)
	}
	run, err := p.AddRun()
	if err != nil {
		return err
	}
	return run.SetText("[Imagen: " + alt + "]")
}

// fitImage reduce w x h para que quepa en el área útil manteniendo la proporción.
func fitImage(w, h int) (int, int) {
	if w <= maxImageWidthPx && h <= maxImageHeightPx {
		return w, h
	}
	nw, nh := w, h
	if w > maxImageWidthPx {
		nh = h * maxImageWidthPx / w
		nw = maxImageWidthPx
	}
	if nh > maxImageHeightPx {
		nw = nw * maxImageHeightPx / nh
		nh = maxImageHeightPx
	}
	return max(nw, 1), max(nh, 1)
}
