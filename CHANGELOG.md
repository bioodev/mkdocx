# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [Sin publicar]

## [v0.3.0] - 2027-01-02

### Añadido
- Skill: `scripts/preparar.py` genera el `.docx` desde Markdown con Mermaid, Trama, SVG, pies de
  figura, tareas, notas al pie, índice y saltos de página.
- Texto tachado (`~~texto~~`).
- Alerts de GitHub (`> [!NOTE]` y demás) como recuadros con título y color.
- Opciones de tipografía: `--font`, `--title-font`, `--code-font`, `--size`, `--title-size` y
  `--title-bold`.
- Alineación de columnas de las tablas y encabezado repetido en cada página.
- `title`, `author` y `date` del front matter quedan como propiedades del documento, y `lang` fija
  el idioma del corrector.
- Aviso para notas al pie, fórmulas, `custom-style` y bloques `:::`, que no se interpretan.
- Con `--base`, los estilos `Code`, `Code Char` y `Hyperlink` de la plantilla mandan sobre el formato
  fijo de código y enlaces.

### Cambiado
- Texto de 11 pt y títulos de 20, 15 y 13 pt; sin `--base`, el código usa Courier New.
- Las tablas ocupan el ancho de la página.
- Sin `--base`, las citas llevan barra lateral, el código va en un recuadro gris con letra de 9,5 pt
  y las tablas tienen bordes suaves, margen en las celdas y encabezado sombreado.
- Sin `--base`, hay espacio entre párrafos y alrededor de listas, tablas y recuadros, y las listas
  son más compactas.
- Con `--base`, indicar solo el título o solo el autor conserva el resto de propiedades de la
  plantilla.
- Una imagen SVG avisa y deja su texto alternativo, en vez de detener el documento.

## [v0.2.1] - 2026-12-31

### Seguridad
- Los binarios se compilan en GitHub Actions con el Go estable más reciente. La v0.2.0 se compiló
  con Go 1.27.3 y arrastraba vulnerabilidades conocidas de la biblioteca estándar (`net/http`,
  `crypto/x509`, `encoding/json`, `mime/multipart`).
- Dependencias al día: `docxgo` v2.14.0 → v2.20.1 y `goldmark` v1.7.13 → v1.8.8, sin cambios en
  el documento generado.

### Añadido
- CI en cada push y semanal: `go vet`, `gofmt`, pruebas con `-race`, `govulncheck`, límite de
  tamaño del binario y ShellCheck del instalador. Dependabot para módulos Go y Actions.
- Release automático al publicar un tag; `make vuln`.

### Eliminado
- `scripts/release.sh` y `make publish`: los reemplaza el workflow de release.

## [v0.2.0] - 2026-12-28

### Añadido
- **Plantilla base** (`mkdocx base`): logo en la cabecera, pie con «Página X de Y» y color de
  títulos configurable (`--logo`, `--footer`, `--title-color`).
- **`build --base`**: añade el Markdown a una plantilla existente conservando cabecera, pie,
  estilos y márgenes, y fusiona su numeración.
- Fuente por defecto Arial para texto y títulos, y Consolas para código.

### Corregido
- `-o` ya no puede sobrescribir el archivo de entrada.
- `fill` reemplaza los marcadores `{{clave}}` aunque estén partidos en trozos con distinto formato.

## [v0.1.0] - 2026-10-11

Primera versión: `build` (Markdown a `.docx`) y `fill` (plantillas `.docx` con `{{campos}}` desde
JSON).
