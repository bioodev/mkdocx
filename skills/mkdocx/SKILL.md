---
name: mkdocx
description: Crea documentos Word (.docx) desde Markdown o rellena plantillas .docx con datos JSON usando el CLI `mkdocx` (binario Go único, sin Word ni LibreOffice). Úsalo cuando el usuario pida generar, exportar o convertir contenido a .docx, un informe o carta en Word, o completar una plantilla con {{campos}}. No sirve para leer o editar .docx arbitrarios, ni para PDF.
---

# mkdocx

CLI Go liviano: Markdown → `.docx` y plantilla `.docx` + JSON → `.docx`.

## Instalación (si `mkdocx` no está en PATH)
Ejecuta el instalador incluido en este skill (Linux/macOS; descarga el binario del último release, verifica el SHA256 y lo deja en `~/.local/bin`):
```bash
sh <directorio-de-este-skill>/scripts/install.sh
mkdocx --version          # si ~/.local/bin no está en PATH: ~/.local/bin/mkdocx
```
- Versión concreta: `MKDOCX_VERSION=v0.3.0 sh …/install.sh`; otro destino: `MKDOCX_BIN_DIR=/ruta`.
- Windows: descarga `mkdocx-windows-amd64.exe` (o `-arm64`) desde https://github.com/bioodev/mkdocx/releases/latest y renómbralo a `mkdocx.exe`.
- Con Go instalado: `go install github.com/bioodev/mkdocx/cmd/mkdocx@latest`.

## Markdown → docx
```bash
mkdocx build informe.md -o informe.docx --title "Informe" --author "Ana"
cat informe.md | mkdocx build - -o -   > informe.docx     # stdin/stdout
```
Con `-o archivo`, stdout imprime solo la ruta generada. Los avisos (`aviso: ...`) van a stderr y no son errores.
Las imágenes relativas se resuelven respecto al `.md` (o al cwd si la entrada es `-`).

### Markdown soportado
Títulos `#`–`######`, párrafos, `**negrita**`, `*cursiva*`, `~~tachado~~`, `` `código` ``, enlaces y autoenlaces `<https://…>`, escapes (`\*`) y entidades (`&amp;`), listas con viñetas y numeradas (anidadas, numeración real de Word, respetan el número inicial `3.`), bloques de código (con sangría conservada), citas `>`, alerts de GitHub (`> [!NOTE]`, `TIP`, `IMPORTANT`, `WARNING`, `CAUTION`, con la marca sola en su línea: recuadro con título y color), tablas GFM (la primera fila va en negrita), bloques dentro de ítems de lista y de citas, imágenes PNG/JPEG locales (se escalan al área de página) y saltos de página con `<!-- pagebreak -->`.

Tipografía sin `--base`: Arial 11 pt, código en Courier New, títulos de 20/15/13 pt en negrita. Se cambia con `--font`, `--title-font`, `--code-font`, `--size`, `--title-size` y `--title-bold=false` (también en `base`, salvo `--code-font`, y en `preparar.py`). Las fuentes no se incrustan. Con `--base` manda la plantilla y el código usa Consolas.
Si la base define `Code`, `Code Char` o `Hyperlink`, esos estilos mandan en código y enlaces. Las
Sin `--base`, las citas llevan barra lateral, el código va en un recuadro gris y las tablas llevan
bordes suaves y encabezado sombreado. La alineación de columnas (`:--:`, `--:`) se respeta siempre. Las
tablas ocupan el ancho de la página. Un SVG avisa y deja su texto alternativo.

### No soportado (se avisa o se ignora)
HTML embebido, `---` (regla horizontal) e imágenes dentro de texto en línea se avisan en stderr y se ignoran. Las imágenes remotas (`http(s)://`) se convierten en un enlace con aviso. Notas al pie (`[^1]`), fórmulas, `custom-style` y bloques `:::` **no** se interpretan: salen como texto, con aviso.

### Front matter
`title`, `author` (texto o lista) y `date` (AAAA-MM-DD) quedan como propiedades del documento; no se ven en la página. `--title` y `--author` mandan. `lang` (p. ej. `es-CL`) fija el idioma del corrector; con `--base` se ignora con aviso. Las demás claves se avisan. Incluye `lang` en los documentos que generes.

## Markdown con diagramas, SVG, notas o índice
Si el documento tiene algo de lo «no soportado», usa el script de esta skill en vez de `build`:
```bash
python3 <directorio-de-este-skill>/scripts/preparar.py informe.md -o informe.docx [--base empresa.docx]
```
- Dibuja ```` ```mermaid ```` ([mermaid-pele](https://github.com/bioodev/mermaid-pele) o `mmdc`) y ```` ```trama ```` o
  enlaces a `.trama` (`--trama-dir`, un repo de [Trama](https://github.com/bioodev/trama)).
- Convierte SVG y las imágenes en `<img>`/`<picture>` (`rsvg-convert`), a unas 300 ppp.
- El título de una imagen (`![x](a.png "Título")`) pasa a pie «Figura N».
- Listas de tareas con casillas, notas al pie (al final), `[TOC]` (sin números de página) y `\newpage`.
- Son opcionales: si falta una herramienta, avisa y sigue. Lee los avisos y cuéntalos; no instales
  nada sin permiso.

## Plantilla base (cabecera con logo, pie, estilos)
`--base` añade el contenido Markdown a un `.docx` existente conservando su cabecera, pie, estilos y márgenes. **El cuerpo de la base debe estar vacío**: si tiene texto de ejemplo, el contenido se añade después.
```bash
mkdocx base -o empresa.docx --logo logo.png --footer "Mi Empresa" --title-color "#0380F9"
# crea la base: logo arriba, "Empresa · Página X de Y" abajo, títulos del color indicado (opcional)
mkdocx build informe.md --base empresa.docx -o informe.docx
```
Si ya existe una plantilla corporativa en el equipo del usuario, úsala con `--base` en lugar de crear otra. El logo es PNG/JPEG y se escala a ~2" de ancho.

## Plantilla + datos
La plantilla es un `.docx` con marcadores `{{clave}}` o `{{cliente.nombre}}` (también en tablas, encabezados y pies).
```bash
echo '{"nombre":"Ana","cliente":{"empresa":"ACME"},"total":1250.5}' > datos.json
mkdocx fill plantilla.docx --data datos.json -o salida.docx [--strict]
```
- JSON anidado se aplana a `a.b`; números y booleanos se convierten a texto; `null` = vacío.
- Los arrays no se soportan (usa claves planas: `item1`, `item2`).
- Los marcadores van **sin espacios**: `{{total}}` sí, `{{ total }}` no se reemplaza (queda literal, sin aviso).
- No se reemplazan ni avisan, tampoco con `--strict`, los marcadores dentro de cuadros de texto, controles de contenido, tablas anidadas o texto con control de cambios.
- Sin `--strict`, un marcador sin dato queda intacto y se avisa en stderr (`aviso: marcador sin dato ...`).
- `--strict` falla con exit 1 si falta un dato; el mensaje nombra la clave (p. ej. `template: missing keys: total`) y no se crea el archivo.
- Tip: para crear una plantilla rápida, escribe un `.md` con `{{campos}}` y conviértelo con `build`.

## Códigos de salida
`0` ok · `1` uso o entrada inválida (archivo inexistente, JSON inválido, imagen faltante, `--strict`) · `2` fallo interno al generar.

## Verificar el resultado
```bash
unzip -tq salida.docx          # el zip es válido
unzip -p salida.docx word/document.xml | grep -o '<w:t[^>]*>[^<]*'   # texto final, sin herramientas extra
soffice --headless --convert-to txt:Text salida.docx                 # opcional, si hay LibreOffice (el texto lleva BOM)
```
`mkdocx --version` imprime `mkdocx dev` en compilaciones locales y la etiqueta en los releases.
