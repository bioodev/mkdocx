# mkdocx

CLI en Go, liviano y sin dependencias de runtime, que genera `.docx` desde Markdown y rellena plantillas.
No necesita Word ni LibreOffice.

<img src="docs/img/ejemplo.png" width="520" alt="Documento Word generado desde Markdown, visto en LibreOffice">


```
mkdocx build entrada.md -o salida.docx [--title T] [--author A]
mkdocx fill  plantilla.docx --data datos.json -o salida.docx [--strict]
mkdocx base  -o base.docx --logo logo.png --footer "Empresa" --title-color "#0380F9"   # base con logo, pie y color de títulos
mkdocx build entrada.md --base base.docx -o salida.docx       # usa la base (cabecera, pie, estilos)
```

- Binario estático de ~5 MB (`make size` falla si supera 10 MB).
- Dependencias: [docxgo](https://github.com/mmonterroca/docxgo) v2.14.0 y goldmark.
- Skill para agentes: [`skills/mkdocx/SKILL.md`](skills/mkdocx/SKILL.md).

[![skills.sh](https://skills.sh/b/bioodev/mkdocx)](https://skills.sh/bioodev/mkdocx)

## Cómo funciona
![Arquitectura de mkdocx: build convierte Markdown y fill rellena plantillas](docs/img/arquitectura.png)

Diagrama generado con Trama desde [`docs/arquitectura.trama`](docs/arquitectura.trama).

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
make release   # dist/ para linux/mac/windows (amd64+arm64) + SHA256SUMS
```

## Publicar un release
Desde `main` limpio y al día:
```bash
DRY_RUN=1 make publish VERSION=v0.1.0             # ensayo: tests + binarios, sin push ni API
MANUAL=1 make publish VERSION=v0.1.0              # sin token: tag por SSH; luego subes dist/ en la web (el script indica cómo)
GITHUB_TOKEN=… make publish VERSION=v0.1.0        # todo automático vía API (token fine-grained, Contents: write)
```
SSH solo sirve para Git (commits y tags); los releases y sus binarios son de la plataforma GitHub y solo se crean desde la web o la API (con token). Si falla a medias, vuelve a ejecutarlo: reutiliza el tag y el release y sube solo lo que falta.

## Fuente
Los documentos nuevos usan **Arial** (títulos y texto) y Consolas para código. Con `--base` se respeta la fuente de la plantilla. Para cambiar el default, edita `DefaultFont` en `internal/render/render.go`.

## Limitaciones
- Plantillas: solo `{{clave}}` / `{{a.b}}` planas (sin bucles ni arrays).
- Markdown: sin notas al pie, HTML embebido, fórmulas ni tachado.
- Imágenes: solo PNG y JPEG locales; las remotas se convierten en enlace.
- `--base`: el cuerpo de la plantilla debe estar vacío (el contenido se añade al final).

## Errores conocidos
Comprobados en diciembre de 2026:

- **`fill` puede dejar un marcador sin reemplazar y no avisar**, ni con `--strict`: pasa cuando Word
  parte `{{clave}}` en trozos con formato distinto. Revisa el documento de salida.
- **`-o` igual a la entrada sobrescribe el archivo de origen** sin preguntar.
- Una imagen local que no existe, o en formato no admitido, detiene todo el documento.
- Un `.md` con BOM UTF-8 deja el primer título como texto.
- Las listas de tareas salen como `[ ]` y `[x]`.
- `build --help` responde con error en vez de la ayuda.
- Los mensajes ante una salida que es un directorio o una plantilla inválida son poco claros.

## Códigos de salida
`0` ok · `1` uso o entrada inválida · `2` fallo interno.

## Autoría y licencia
Enrique Fernández Mora ([@bioodev](https://github.com/bioodev)). Licencia [MIT](LICENSE).
Usa [docxgo](https://github.com/mmonterroca/docxgo) y [goldmark](https://github.com/yuin/goldmark), ambos MIT.
