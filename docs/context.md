# Contexto

## Propósito

Generar documentos Word sin tener Word ni LibreOffice: informes, cartas o minutas escritos en
Markdown, o documentos repetitivos que salen de una plantilla con datos. Pensado para la terminal,
scripts y agentes de IA, que escriben Markdown con facilidad pero no pueden producir un `.docx`.

## Audiencia

- Personas que escriben en Markdown y entregan en Word.
- Agentes de código (Claude Code, OpenCode, Codex…) a través de la skill incluida.
- Scripts que generan documentos en lote desde JSON.

## Alcance

Dentro:
- Markdown común (títulos, listas anidadas con numeración real, tablas GFM, código, citas, alerts de GitHub,
  imágenes PNG/JPEG locales, saltos de página).
- Plantilla base con logo, pie «Página X de Y» y color de títulos.
- Relleno de marcadores `{{clave}}` y `{{a.b}}` en cuerpo, cabeceras y pies.

Fuera:
- Leer o editar `.docx` arbitrarios, convertir a PDF.
- Plantillas con lógica (bucles, condicionales, arrays).
- Notas al pie, HTML embebido, fórmulas.

## Glosario

- **OOXML**: formato de los `.docx`; un zip con partes XML (`word/document.xml`, estilos, numeración).
- **Plantilla base**: `.docx` con cuerpo vacío cuya cabecera, pie, estilos y márgenes se conservan
  al hacer `build --base`.
- **Marcador**: texto `{{clave}}` que `fill` reemplaza por un valor del JSON.
- **Marcador partido**: Word guarda a veces un marcador en varios `w:t` con distinto formato;
  `fill` los une antes de reemplazar.
- **`w:t`**: elemento de texto de un párrafo en OOXML.
