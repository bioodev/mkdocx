# Arquitectura

Estado actual (v0.3.0). Binario único en Go, sin servidor ni estado.

![Arquitectura de mkdocx](img/arquitectura.png)

Fuente del diagrama: [arquitectura.trama](arquitectura.trama).

## Paquetes

```
cmd/mkdocx/          subcomandos build, base y fill; flags; códigos de salida
internal/md/         Markdown → modelo de bloques (goldmark)
internal/render/     bloques → docx (docxgo); plantilla base; numeración; ajustes de estilos
internal/fill/       relleno de {{clave}} en plantillas; unión de marcadores partidos
internal/ooxml/      edición del zip de un .docx
skills/mkdocx/       skill para agentes, instalador y preparación del Markdown
```

| Paquete | Responsabilidad |
| --- | --- |
| `cmd/mkdocx` | `run` despacha `build`, `base` y `fill`, acepta `-` como stdin/stdout, evita que `-o` pise la entrada y traduce errores a códigos de salida (`0` ok, `1` entrada inválida, `2` fallo interno). |
| `internal/md` | `Parse` convierte Markdown en bloques propios (títulos, párrafos, listas, tablas, código, citas y alerts, imágenes, saltos de página), lee `title`, `author`, `date` y `lang` del front matter y devuelve avisos por lo que no soporta. No depende de docx. |
| `internal/render` | `Render` recorre los bloques y arma el documento con docxgo: escala imágenes al área útil, numeración real de Word (una instancia por lista ordenada), recuadros de alerts, citas y código (`boxes.go`: borde y fondo de párrafo), estilo y alineación de tablas, tipografía (`typography.go`: fuentes y tamaños en los estilos) y color de títulos. `NewBase` crea la plantilla base; con `--base`, fusiona numeración y estilos con los de la plantilla. |
| `internal/fill` | `ParseData` y `Flatten` pasan el JSON a claves planas (`a.b`); `Fill` une los marcadores partidos (`normalizar.go`) y reemplaza en cuerpo, cabeceras y pies. Con `--strict`, falla si quedan marcadores sin dato. |
| `internal/ooxml` | `EditZip` reescribe partes de un `.docx` sin tocar el resto. |

## Flujo

- **`build`**: lee el Markdown → `md.Parse` → `render.Render` (con `--base`, parte de la plantilla)
  → escribe el `.docx`.
- **`base`**: `render.NewBase` con logo, pie y color → `.docx` con cuerpo vacío.
- **`fill`**: lee el JSON → abre la plantilla → normaliza marcadores → reemplaza → escribe el
  `.docx` y avisa de los marcadores sin dato.

La skill trae además `scripts/preparar.py` (Python, biblioteca estándar): traduce Mermaid, Trama,
SVG, notas e índice a lo que `build` admite, lo llama y ajusta las imágenes. El binario no depende de
él.

Los ajustes que docxgo no expone (numeración, fuente de títulos, color, estilos de código y enlace) se aplican editando el XML
del zip al final, con `ooxml.EditZip`.

## Dependencias

- [docxgo](https://github.com/mmonterroca/docxgo) v2.20.1 (MIT): construcción del documento.
- [goldmark](https://github.com/yuin/goldmark) v1.8.8 (MIT): parser de Markdown con extensiones GFM.
- Go 1.27 o superior para compilar. Sin CGO. Binario de ~5 MB; `make size` falla sobre 10 MB.

## Pruebas

Pruebas en `cmd/mkdocx` (subcomandos de punta a punta), `internal/md`, `internal/render` e
`internal/fill`, con archivos de `testdata/`. Sin red. `make test` las corre con `go vet`.
La preparación se prueba con `python3 -I tests/test_preparar.py`.

## CI y releases

- `.github/workflows/ci.yml`: `go vet`, `gofmt`, pruebas con `-race`, `govulncheck`, límite de
  tamaño y ShellCheck del instalador; en cada push, en cada PR y una vez por semana.
- `.github/workflows/release.yml`: al publicar un tag, prueba, corre `govulncheck`, compila las 6
  plataformas (`make release`) con el Go estable más reciente y publica los binarios con
  `SHA256SUMS`; las notas salen de [CHANGELOG.md](../CHANGELOG.md).
- `.github/dependabot.yml`: actualizaciones mensuales de módulos Go y de Actions.
- `skills/mkdocx/scripts/install.sh`: instala el binario del último release (o de
  `MKDOCX_VERSION`) verificando `SHA256SUMS`.
