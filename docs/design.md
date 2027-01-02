---
version: alpha
name: mkdocx
description: "De .md a .docx, con tus plantillas y sin Word."
colors:
  primary: "#C0470C"
  dark-background: "#101214"
  dark-text: "#CFD0D0"
  dark-accent: "#F16622"
  dark-decor: "#5E0D0C"
  light-background: "#FAF8F7"
  light-text: "#101214"
  light-accent: "#C0470C"
  light-decor: "#5E0D0C"
typography:
  wordmark:
    fontFamily: JetBrains Mono
    fontSize: 48px
    fontWeight: 800
    lineHeight: 1.1
  heading:
    fontFamily: JetBrains Mono
    fontSize: 24px
    fontWeight: 700
    lineHeight: 1.25
  body:
    fontFamily: JetBrains Mono
    fontSize: 15px
    fontWeight: 400
    lineHeight: 1.6
rounded:
  sm: 4px
  md: 8px
spacing:
  sm: 8px
  md: 16px
  lg: 32px
components:
  dark-surface:
    backgroundColor: "{colors.dark-background}"
    textColor: "{colors.dark-text}"
    typography: "{typography.body}"
  dark-highlight:
    backgroundColor: "{colors.dark-background}"
    textColor: "{colors.dark-accent}"
    typography: "{typography.heading}"
  dark-rule:
    backgroundColor: "{colors.dark-decor}"
    height: 2px
  light-surface:
    backgroundColor: "{colors.light-background}"
    textColor: "{colors.light-text}"
    typography: "{typography.body}"
  light-highlight:
    backgroundColor: "{colors.light-background}"
    textColor: "{colors.light-accent}"
    typography: "{typography.heading}"
  light-rule:
    backgroundColor: "{colors.light-decor}"
    height: 2px
---

# Identidad de mkdocx

## Overview

Eslogan: **«De .md a .docx, con tus plantillas y sin Word.»**

Le habla primero a quien usa agentes de código y necesita que el agente entregue en Word. El tono es
el de una herramienta de terminal: sobrio y directo. La identidad es propia: no evoca el azul de
Microsoft Word ni se parece a Pandoc.

## Colors

Naranja sobre casi negro, con una versión clara para fondos blancos.

| Papel | Oscura | Clara |
|---|---|---|
| Fondo | `#101214` | `#FAF8F7` |
| Texto | `#CFD0D0` | `#101214` |
| Acento 1 | `#F16622` | `#C0470C` |
| Acento 2, solo decorativo | `#5E0D0C` | `#5E0D0C` |

El naranja de la versión clara es más oscuro para que se lea sobre fondo claro. `primary` es ese
naranja.

## Typography

JetBrains Mono (licencia SIL OFL 1.1) en el logo y los diagramas. En el logo las letras van
convertidas a trazos, sin depender de que la fuente esté instalada.

Esta tipografía es de la marca. Los `.docx` que genera mkdocx usan por defecto Arial y Courier New (Consolas con `--base`).

## Layout

Espaciado en múltiplos de 8 px, alineado a la izquierda.

## Elevation & Depth

Sin sombras ni degradados: colores planos.

## Shapes

Esquinas poco redondeadas, de 4 u 8 px.

## Components

- **Superficie:** fondo y texto de la misma versión.
- **Resalte:** acento 1 sobre el fondo, en títulos y en la parte del logo que lleva color.
- **Filete:** acento 2, en líneas y detalles sin texto.

## Logo

Una hoja con la esquina doblada y una `#` (el Markdown de entrada), sobre una etiqueta `.docx` en
naranja (la salida), seguida del nombre `mkdocx`. Las letras van en trazos.

| Archivo | Uso |
|---|---|
| [assets/logo.svg](assets/logo.svg) | Logo completo sobre fondo claro |
| [assets/logo-dark.svg](assets/logo-dark.svg) | Logo completo sobre fondo oscuro |
| [assets/logo-card.svg](assets/logo-card.svg) | Logo con fondo propio, para el README: GitHub puede mostrar un tema distinto al del sistema |
| [assets/logo-mark.svg](assets/logo-mark.svg) | Solo la hoja, sin texto, para tamaños chicos, sobre fondo claro u oscuro |

La esquina doblada usa el acento 2. La hoja toma el color del texto de cada versión y la `#` queda
en el color del fondo.

## Do's and Don'ts

- Usa la versión que corresponda al fondo.
- No escribas texto con el acento 2: sobre el fondo oscuro no se lee.
- No uses `#F16622` para texto sobre fondo claro.
- No uses azul como acento.

## Diagramas

El diagrama de arquitectura usa [tema-trama.json](tema-trama.json): la versión clara, JetBrains Mono
([tema](tema), licencia OFL) y el logo. `grey` (`#5A5553`) y `line` (`#8F8783`) son grises derivados
que no están en los tokens. Se regenera desde un repo de Trama con:
`node cli/trama-render.mjs --trama <repo>/docs/arquitectura.trama --view arquitectura --theme-file <repo>/docs/tema-trama.json`.
