# Posibles mejoras de Markdown a .docx

Estado: **fases 1 y 2 hechas** (2027-01-02); el resto pendiente, sin aprobar. Salen de comparar mkdocx (`18d1438`) con una guía
de conversión con Pandoc y de revisar el resultado contra el código. El orden es una propuesta.

## Fase 1: avisos y cambios chicos

- [x] **Avisar de lo que sale como texto literal**: hoy notas al pie, fórmulas, `custom-style`,
  `::: note` y alerts no avisan.
- [x] **Tachado**: hoy avisa y quita el formato; docxgo ya permite escribirlo.
- [x] **Front matter YAML**: leer `title`, `author` y `date` como datos del documento; `--title` y
  `--author` mandan. `lang` queda aparte: docxgo no permite fijarlo con `--base`.

## Fase 2: alerts, cita y código

- [x] **Alerts de GitHub** (`> [!NOTE]`, `TIP`, `IMPORTANT`, `WARNING`, `CAUTION`): recuadro con barra
  de color, fondo suave y título. Hoy salen como cita con `[!NOTE]` dentro del texto.
- [x] **Bloques de código con fondo y citas con barra lateral** en la plantilla por defecto. Con
  `--base` mandan los estilos de la plantilla.
- Resuelto: listas y código quedan dentro del recuadro. Quedan fuera las tablas, y las listas
  anidadas corren la barra.

## Aspecto de la plantilla por defecto

- [x] Aire entre bloques, margen interior en recuadros y código, listas parejas e idioma con `lang`.
- [x] Tipografía: fuentes, tamaños y negrita elegibles, con jerarquía por defecto.
- [x] Código enmarcado y tablas con aspecto propio y columnas alineadas.

## Fase 3: índice

- [ ] Prueba corta: cómo se ve el campo TOC de docxgo al abrir el documento, antes de decidir.
- [ ] **Índice real** con números de página y profundidad configurable. Hoy `[TOC]` (en
  `preparar.py`) es una lista sin páginas.

## Fase 4: estilos propios

- [ ] `::: {custom-style="X"}` en bloques, con estilos de la plantilla `--base`.
- [ ] `[texto]{custom-style="X"}` en línea: exige editar el XML.

## Por decidir

- **Imagen ausente o no admitida**: avisar y seguir en vez de detener el documento. Hoy termina con
  código `1`, documentado en la skill; un script podría depender de ese error.
- **Notas al pie nativas** y **fórmulas** (OMML): [context.md](../context.md) las declara fuera de
  alcance; primero hay que cambiarlo. Las dos son caras (docxgo no ofrece cómo crear notas al pie).
- **Numeración de secciones**: prioridad baja.

## Descartado por ahora

- **Resaltado de sintaxis**: probablemente requiera una dependencia y el binario tiene un límite de
  10 MB (`make size`).
- **Conversión por lotes**: un bucle de shell lo resuelve.

## Ya cubierto

Plantilla de estilos (`base` y `--base`), tablas GFM nativas, imágenes incrustadas y saltos de página
(`<!-- pagebreak -->`; `\newpage` con `preparar.py`).
