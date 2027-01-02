# AGENTS.md

Notas operativas para agentes de código que trabajan en este repositorio.

## Qué es

CLI en Go que genera `.docx` desde Markdown (`build`), crea plantillas base con logo y pie (`base`)
y rellena plantillas `.docx` con JSON (`fill`). Binario estático, sin Word ni LibreOffice.

- `cmd/mkdocx/`: subcomandos, flags, códigos de salida (`run` es `main` sin `os.Exit`).
- `internal/md/`: Markdown → modelo de bloques propio (goldmark). No conoce docx.
- `internal/render/`: modelo de bloques → docx (docxgo), plantilla base, numeración de listas.
- `internal/fill/`: rellena `{{clave}}` en una plantilla; `normalizar.go` une marcadores partidos.
- `internal/ooxml/`: utilidades sobre el zip de un `.docx`.
- `skills/mkdocx/`: skill para agentes e instalador del binario.

Detalle en [docs/architecture.md](docs/architecture.md).

## Comandos

```bash
make test      # go vet + pruebas
make build     # bin/mkdocx
make size      # build y falla si el binario supera 10 MB
make vuln      # govulncheck
python3 -I tests/test_preparar.py   # preparación del Markdown de la skill
go run ./cmd/mkdocx build testdata/ejemplo.md -o /tmp/ejemplo.docx
```

## Reglas

- Solo `internal/render` e `internal/fill` importan docxgo. `internal/md` no sabe nada de docx.
- Los errores que dependen de la entrada del usuario se envuelven en `InputError` (exit `1`); el
  resto es fallo interno (exit `2`). No mezclar.
- `fill` edita el XML original por empalmes de bytes, sin re-serializarlo, para no alterar nada
  fuera de los `w:t` afectados. Mantener ese enfoque.
- La numeración propia usa IDs altos para no chocar con la de una plantilla base.
- Binario liviano: una dependencia nueva necesita justificación y no debe romper `make size`.
- Con `-o archivo`, stdout imprime solo la ruta. Los avisos van a stderr con prefijo `aviso:`.
- Un cambio de comportamiento actualiza el README, la skill (`skills/mkdocx/SKILL.md`) y
  `CHANGELOG.md`.

## Releases

Se publican con un tag `vX.Y.Z`; el workflow compila con el Go estable más reciente. No compilar
releases en local.
