<div align="center">

<h1>
  <img src="docs/assets/logo-card.svg" alt="mkdocx" width="390">
</h1>

<p><b>De .md a .docx, con tus plantillas y sin Word.</b></p>

<p>CLI en Go, liviano y sin dependencias de runtime, que genera <code>.docx</code><br>desde Markdown y rellena plantillas, sin Word ni LibreOffice.</p>

<p>
  <a href="https://github.com/bioodev/mkdocx/actions/workflows/ci.yml"><img src="https://github.com/bioodev/mkdocx/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/bioodev/mkdocx/releases"><img src="https://img.shields.io/github/v/release/bioodev/mkdocx" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licencia-MIT-blue" alt="Licencia MIT"></a>
  <a href="https://skills.sh/bioodev/mkdocx"><img src="https://skills.sh/b/bioodev/mkdocx" alt="skills.sh"></a>
</p>

<p>
  <a href="#cómo-funciona">Cómo funciona</a> ·
  <a href="#instalar">Instalación</a> ·
  <a href="docs/README.md">Documentación</a> ·
  <a href="CHANGELOG.md">Cambios</a>
</p>

<p><img src="docs/img/loop.gif" alt="Animación: de un informe en Markdown a un documento Word con mkdocx (recreación)" width="560"></p>

</div>

Pensado para que tu agente de código entregue en Word.

<img src="docs/img/ejemplo.png" width="520" alt="Documento Word generado desde Markdown, visto en OnlyOffice">


```
mkdocx build entrada.md -o salida.docx [--title T] [--author A]
mkdocx fill  plantilla.docx --data datos.json -o salida.docx [--strict]
mkdocx base  -o base.docx --logo logo.png --footer "Empresa" --title-color "#0380F9"   # base con logo, pie y color de títulos
mkdocx build entrada.md --base base.docx -o salida.docx       # usa la base (cabecera, pie, estilos)
```

`title`, `author` y `date` del front matter YAML quedan como propiedades del documento (no se ven en
la página); `--title` y `--author` mandan sobre el archivo. `lang` (p. ej. `es-CL`) fija el idioma del
corrector ortográfico.

Los alerts de GitHub (`> [!NOTE]`, `TIP`, `IMPORTANT`, `WARNING`, `CAUTION`) salen como recuadros con
título y color, también con `--base`. Sin plantilla, las citas llevan barra lateral, los bloques de
código van en un recuadro gris y las tablas con bordes suaves y encabezado sombreado; con `--base` mandan los estilos `Quote` y `Code` de la plantilla.

- Binario estático de ~5 MB (`make size` falla si supera 10 MB).
- Dependencias: [docxgo](https://github.com/mmonterroca/docxgo) v2.20.1 y goldmark v1.8.8.
- Skill para agentes: [`skills/mkdocx/SKILL.md`](skills/mkdocx/SKILL.md).

## Cómo funciona
![Arquitectura de mkdocx: build convierte Markdown y fill rellena plantillas](docs/img/arquitectura.png)

Diagrama generado con Trama desde [`docs/arquitectura.trama`](docs/arquitectura.trama). Más detalle en [docs/architecture.md](docs/architecture.md) y el índice de la documentación en [docs/](docs/README.md).

## Instalar
```bash
npx skills add bioodev/mkdocx                     # skill para tu agente (Claude Code, Cursor, Codex…)
sh skills/mkdocx/scripts/install.sh               # binario desde el último release (Linux/macOS)
go install github.com/bioodev/mkdocx/cmd/mkdocx@latest   # alternativa con Go
```

## Compilar
```bash
make test      # vet + tests
make build     # bin/mkdocx
make vuln      # govulncheck (módulos y biblioteca estándar)
make release   # dist/ para linux/mac/windows (amd64+arm64) + SHA256SUMS
```

## Publicar un release
Se publica con un tag: `git tag -a vX.Y.Z -m "…" && git push origin vX.Y.Z`. El workflow
`.github/workflows/release.yml` corre las pruebas y `govulncheck`, compila las 6 plataformas con el
Go estable más reciente, genera `SHA256SUMS` y usa la entrada de [CHANGELOG.md](CHANGELOG.md) como
notas. La CI (`ci.yml`) revisa cada push y una vez por semana.

## Tipografía
Sin plantilla: texto y títulos en **Arial**, código en **Courier New**; texto de 11 pt, títulos de 20,
15 y 13 pt (del cuarto nivel en adelante, el tamaño del texto), en negrita.

| Opción | Qué cambia | Por defecto |
|---|---|---|
| `--font` | fuente del texto | Arial |
| `--title-font` | fuente de los títulos | la del texto |
| `--code-font` | fuente del código (solo `build`) | Courier New |
| `--size` | tamaño del texto, 6 a 72 pt; el código va 1,5 pt más chico | 11 |
| `--title-size` | tamaño del título 1, 8 a 96 pt; los demás se ajustan | 20 |
| `--title-bold=false` | títulos sin negrita | con negrita |

```bash
mkdocx build informe.md -o informe.docx --font "Georgia" --title-font "Verdana" --size 12
mkdocx base -o empresa.docx --font "Georgia" --title-font "Verdana"   # lo mismo, en una plantilla
```
Las fuentes **no se incrustan**: quien abre el documento necesita tenerlas. Con `--base` mandan los
estilos de la plantilla (las opciones se ignoran con aviso) y el código usa Consolas; si la plantilla
define `Code`, `Code Char` o `Hyperlink`, esos estilos mandan sobre el código y los enlaces.

## Limitaciones
- Plantillas: solo `{{clave}}` / `{{a.b}}` planas (sin bucles ni arrays).
- Markdown: sin notas al pie, HTML embebido, fórmulas, `custom-style` ni bloques `:::`; salen como
  texto, con aviso.
- Recuadros: las tablas dentro de una cita o alerta quedan fuera del recuadro, y las listas anidadas
  corren la barra.
- Front matter: solo `title`, `author`, `date` (AAAA-MM-DD) y `lang`; las demás claves se avisan.
  Con `--base`, `lang` se ignora con aviso: manda el idioma de la plantilla.
- Imágenes: solo PNG y JPEG locales; las remotas se convierten en enlace y un SVG avisa y deja su
  texto alternativo. Para SVG, Mermaid, notas al pie o índice usa
  [`preparar.py`](skills/mkdocx/scripts/preparar.py), de la skill.
- `--base`: el cuerpo de la plantilla debe estar vacío (el contenido se añade al final).

## Errores conocidos
Comprobados en diciembre de 2026:

- **`fill` no reemplaza ni avisa** (tampoco con `--strict`) los marcadores dentro de cuadros de texto,
  controles de contenido, tablas anidadas o texto insertado con control de cambios.
- Una imagen local que no existe, o en un formato no admitido que no sea SVG, detiene todo el documento.
- Un `.md` con BOM UTF-8 deja el primer título como texto.
- Las listas de tareas salen como `[ ]` y `[x]`.
- `build --help` responde con error en vez de la ayuda.
- Los mensajes ante una salida que es un directorio o una plantilla inválida son poco claros.

## Códigos de salida
`0` ok · `1` uso o entrada inválida · `2` fallo interno.

## Autoría y licencia
Enrique Fernández Mora ([@bioodev](https://github.com/bioodev)). Licencia [MIT](LICENSE).
Usa [docxgo](https://github.com/mmonterroca/docxgo) y [goldmark](https://github.com/yuin/goldmark), ambos MIT.
