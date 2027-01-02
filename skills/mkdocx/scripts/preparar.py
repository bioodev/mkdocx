#!/usr/bin/env python3
"""Prepara un Markdown para mkdocx y genera el .docx. Solo biblioteca estándar.

Resuelve: diagramas ```mermaid (mermaid-pele o mmdc) y ```trama (repo de Trama), imágenes SVG
(rsvg-convert), <img>/<picture>, pies de figura (el título de la imagen), listas de tareas, notas al
pie (al final), [TOC] (índice sin números de página) y \\newpage. Lo que falta o no puede, lo avisa y
sigue. Los dibujos se generan a unas 300 ppp.
"""
import argparse
import html
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile

FENCE = re.compile(r"^ {0,3}(`{3,}|~{3,})\s*([\w-]*)")
IMAGE = re.compile(r'!\[([^\]]*)\]\((<[^>]+>|[^)\s]+)(?:\s+"([^"]*)")?\)')
CODE_SPAN = re.compile(r"(`+[^`]*`+)")
FONT_OPTIONS = ("font", "title-font", "code-font", "size", "title-size")


class Unavailable(Exception):
    """Falta la herramienta que dibuja un diagrama."""


def _blocks(text):
    """(es_código, idioma, líneas) respetando los bloques delimitados."""
    prose, code, mark, lang = [], [], None, ""
    for line in text.split("\n"):
        if mark:
            code.append(line)
            if line.strip().startswith(mark) and not line.strip().strip(mark[0]):
                yield True, lang, code
                code, mark = [], None
        elif found := FENCE.match(line):
            if prose:
                yield False, "", prose
                prose = []
            mark, lang, code = found.group(1), found.group(2).lower(), [line]
        else:
            prose.append(line)
    if code:
        yield True, lang, code
    if prose:
        yield False, "", prose


def _from_html(text):
    """Convierte las imágenes en HTML (como las de un README) a Markdown."""
    def image(match):
        attributes = dict(re.findall(r'([\w-]+)="([^"]*)"', match.group(0)))
        return f"![{html.unescape(attributes.get('alt', ''))}]({attributes.get('src', '')})"

    text = re.sub(r"<picture>.*?(<img\b[^>]*>).*?</picture>", r"\1", text, flags=re.S)
    text = re.sub(r"<img\b[^>]*>", image, text)
    return re.sub(r"<(h[1-6]|p|div|figure)\b[^>]*>\s*(!\[[^\]]*\]\([^)]*\))\s*</\1>", r"\2", text, flags=re.S)


def _outside_code(line, change):
    parts = CODE_SPAN.split(line)
    return "".join(part if part.startswith("`") else change(part) for part in parts)


def prepare(text, base, out, render):
    """(markdown listo para mkdocx, avisos). `render(tipo, origen, destino)` dibuja un PNG."""
    warnings, notes, order, figures, count = [], {}, [], [0], [0]
    blocks = list(_blocks(text))

    def picture(kind, source):
        count[0] += 1
        target = pathlib.Path(out) / f"img{count[0]}.png"
        render(kind, source, target)
        return target.as_posix()

    def image(match):
        alt, path, title = match.group(1), match.group(2).strip("<>"), match.group(3)
        if re.match(r"[a-z]+:", path):
            return match.group(0)
        file = pathlib.Path(base) / path
        suffix = file.suffix.lower()
        try:
            if not file.is_file():
                raise Unavailable(f"no existe {path}")
            if suffix in (".svg", ".trama"):
                target = picture(suffix[1:], file)
            elif suffix in (".png", ".jpg", ".jpeg"):
                count[0] += 1
                target = (pathlib.Path(out) / f"img{count[0]}{suffix}").as_posix()
                shutil.copyfile(file, target)
            else:
                raise Unavailable(f"formato no admitido: {path}")
        except (Unavailable, OSError, subprocess.SubprocessError) as error:
            warnings.append(str(error))
            return f"[Imagen no disponible: {alt or file.name}]"
        result = f"![{alt}]({target})"
        if title:
            figures[0] += 1
            result += f"\n\n*Figura {figures[0]}. {title}*"
        return result

    def reference(match):
        key = match.group(1)
        if key not in notes:
            return match.group(0)
        if key not in order:
            order.append(key)
        return f" [{order.index(key) + 1}]"

    headings = []
    for is_code, _, lines in blocks:
        if not is_code:
            for line in lines:
                if found := re.match(r"(#{1,3})\s+(.*)", line):
                    headings.append((len(found.group(1)), found.group(2).strip()))
                if found := re.match(r"\[\^([^\]]+)\]:\s*(.*)", line):
                    notes[found.group(1)] = found.group(2)

    if sum(level == 1 for level, _ in headings) == 1:  # ese es el título, no una entrada
        headings = [entry for entry in headings if entry[0] != 1]

    def prose(part):
        part = IMAGE.sub(image, part)
        return re.sub(r"\[\^([^\]]+)\]", reference, part)

    result = []
    for is_code, lang, lines in blocks:
        if is_code:
            if lang in ("mermaid", "trama"):
                with tempfile.NamedTemporaryFile("w", suffix=f".{lang}", dir=out, delete=False,
                                                 encoding="utf-8") as handle:
                    handle.write("\n".join(lines[1:-1]) + "\n")
                try:
                    result.append(f"![Diagrama]({picture(lang, pathlib.Path(handle.name))})")
                    continue
                except (Unavailable, OSError, subprocess.SubprocessError) as error:
                    warnings.append(f"diagrama {lang} sin dibujar: {error}")
            result.extend(lines)
            continue
        done = []
        for line in _from_html("\n".join(lines)).split("\n"):
            if re.match(r"\[\^[^\]]+\]:", line):
                continue
            if line.strip() == "[TOC]":
                top = min((level for level, _ in headings), default=1)
                done.extend(f"{'  ' * (level - top)}- {title}" for level, title in headings)
                continue
            if line.strip() in ("\\newpage", "\\pagebreak"):
                done.append("<!-- pagebreak -->")
                continue
            line = re.sub(r"^(\s*[-*+] )\[([ xX])\] ", lambda m: m.group(1) + ("☐ " if m.group(2) == " " else "☑ "), line)
            done.append(_outside_code(line, prose))
        result.extend(done)
    text = "\n".join(result)
    if order:
        text = text.rstrip("\n") + "\n\n## Notas\n\n" + "\n".join(
            f"{number}. {notes[key]}" for number, key in enumerate(order, 1)) + "\n"
    return text, warnings


SHARP = 3  # píxeles por cada punto de pantalla: unas 300 ppp impresas
EMU = 9525  # unidades de Word por punto de pantalla


def pixels(png):
    if png[1:4] != b"PNG":
        return None
    return int.from_bytes(png[16:20], "big"), int.from_bytes(png[20:24], "big")


def renderer(mermaid_vars, trama_dir, theme, sizes):
    """`sizes` recibe, por cada dibujo, el ancho en pantalla que le toca a su tamaño en píxeles."""
    def svg_to_png(source, target, shown=None):
        if not shutil.which("rsvg-convert"):
            raise Unavailable("falta rsvg-convert")
        if shown is None:
            head = source.read_text(encoding="utf-8", errors="replace")[:2000]
            size = re.search(r'<svg\b[^>]*?\swidth="([\d.]+)(?:px)?"', head)
            shown = int(min(float(size.group(1)) if size else 624, 624))
        subprocess.run(["rsvg-convert", "--width", str(shown * SHARP), "--keep-aspect-ratio", "-b", "white",
                        "-o", str(target), str(source)], check=True, capture_output=True)
        sizes[pixels(target.read_bytes())] = shown

    def mermaid(source, target):
        svg = target.with_suffix(".svg")
        if shutil.which("mermaid-pele"):
            command = ["mermaid-pele", "-f", str(source), "--format", "svg", "--flatten"]
            for pair in mermaid_vars:
                command += ["--var", pair]
            svg.write_bytes(subprocess.run(command, check=True, capture_output=True).stdout)
        elif shutil.which("mmdc"):
            subprocess.run(["mmdc", "-i", str(source), "-o", str(svg), "-b", "white"], check=True,
                           capture_output=True)
        else:
            raise Unavailable("no está mermaid-pele ni mmdc")
        box = re.search(r'viewBox="[\d.-]+ [\d.-]+ ([\d.]+)', svg.read_text(encoding="utf-8")[:2000])
        natural = float(box.group(1)) if box else 624
        svg_to_png(svg, target, int(min(max(natural * 2, 320), 624)))

    def trama(source, target):
        cli = pathlib.Path(trama_dir) / "cli/trama-render.mjs" if trama_dir else None
        if not cli or not cli.is_file():
            raise Unavailable("no encuentro Trama; indica su repo con --trama-dir o TRAMA_DIR")
        command = ["node", str(cli), "--trama", str(source), "--format", "png", "--out", str(target.parent),
                   "--name", target.stem]
        if theme:
            command += ["--theme-file", str(theme)]
        subprocess.run(command, check=True, capture_output=True)
        (target.parent / f"{target.stem}-16x9.png").rename(target)

    def render(kind, source, target):
        {"svg": svg_to_png, "mermaid": mermaid, "trama": trama}[kind](source, target)

    return render


def arrange_images(path, sizes):
    """Fija el tamaño de los dibujos, centra imágenes y pies, y avisa de las que se verán borrosas."""
    with zipfile.ZipFile(path) as package:
        parts = [(info, package.read(info.filename)) for info in package.infolist()]
    content = {info.filename: data for info, data in parts}
    relations = content.get("word/_rels/document.xml.rels", b"").decode()
    targets = {}
    for tag in re.findall(r"<Relationship\b[^>]*>", relations):
        attributes = dict(re.findall(r'(\w+)="([^"]*)"', tag))
        targets[attributes.get("Id")] = "word/" + attributes.get("Target", "").removeprefix("/word/")
    warnings, number = [], [0]

    def resize(match):
        drawing = match.group(0)
        number[0] += 1
        embed = re.search(r'r:embed="([^"]+)"', drawing)
        extent = re.search(r'<wp:extent cx="(\d+)" cy="(\d+)"', drawing)
        size = embed and pixels(content.get(targets.get(embed.group(1)), b"")[:24])
        if not size or not extent:
            return drawing
        width, height = int(extent.group(1)), int(extent.group(2))
        if size not in sizes:
            if size[0] / (width / 914400) < 150:
                warnings.append(f"la imagen {number[0]} ({size[0]}×{size[1]} px) se verá borrosa: usa una más grande")
            return drawing
        new = f'cx="{sizes[size] * EMU}" cy="{round(sizes[size] * EMU * height / width)}"'
        return drawing.replace(f'cx="{width}" cy="{height}"', new)

    def center(match):
        paragraph = match.group(0)
        text = "".join(re.findall(r"<w:t(?: [^>]*)?>([^<]*)</w:t>", paragraph))
        picture = "<w:drawing>" in paragraph and not text
        caption = re.match(r"Figura \d+\. ", text) and "<w:i " in paragraph
        if not (picture or caption):
            return paragraph
        # docxgo ya escribe una alineación a la izquierda: se sustituye.
        paragraph = re.sub(r"<w:jc [^>]*?(/>|></w:jc>)", "", paragraph)
        paragraph = re.sub(r"<w:pPr ?/>|<w:pPr></w:pPr>", "<w:pPr></w:pPr>", paragraph, count=1)
        if "</w:pPr>" in paragraph:
            return paragraph.replace("</w:pPr>", '<w:jc w:val="center"/></w:pPr>', 1)
        # docxgo escribe atributos en algunos <w:p>: se inserta tras la etiqueta de apertura.
        return re.sub(r"^(<w:p\b[^>]*>)", r'\1<w:pPr><w:jc w:val="center"/></w:pPr>', paragraph)

    body = content["word/document.xml"].decode()
    body = re.sub(r"<w:drawing>.*?</w:drawing>", resize, body, flags=re.S)
    body = re.sub(r"<w:p(?: [^>]*[^>/])?>.*?</w:p>", center, body, flags=re.S)
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as package:
        for info, data in parts:
            package.writestr(info, body.encode() if info.filename == "word/document.xml" else data)
    return warnings


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("source", help="documento Markdown")
    parser.add_argument("-o", "--out", required=True, help="documento .docx")
    parser.add_argument("--base", help="plantilla .docx (ver «mkdocx base»)")
    parser.add_argument("--title")
    parser.add_argument("--author")
    for name in FONT_OPTIONS:
        parser.add_argument(f"--{name}", help="tipografía, como en «mkdocx build»")
    parser.add_argument("--title-bold", choices=("true", "false"), help="títulos en negrita")
    parser.add_argument("--mermaid-var", action="append", default=[], metavar="nombre=valor",
                        help="color para mermaid-pele (bg, fg, accent, line, border, surface); repetible")
    parser.add_argument("--trama-dir", default=os.environ.get("TRAMA_DIR"), help="repo de Trama")
    parser.add_argument("--trama-theme", help="tema de Trama (--theme-file)")
    parser.add_argument("--keep", metavar="carpeta", help="conserva el Markdown preparado y las imágenes")
    args = parser.parse_args(argv)
    try:
        source = pathlib.Path(args.source)
        with tempfile.TemporaryDirectory() as temporary:
            folder = pathlib.Path(args.keep or temporary).resolve()
            folder.mkdir(parents=True, exist_ok=True)
            sizes = {}
            theme = pathlib.Path(args.trama_theme).resolve() if args.trama_theme else None
            trama_dir = pathlib.Path(args.trama_dir).expanduser() if args.trama_dir else None
            render = renderer(args.mermaid_var, trama_dir, theme, sizes)
            text, warnings = prepare(source.read_text(encoding="utf-8"), source.resolve().parent, folder, render)
            ready = folder / "documento.md"
            ready.write_text(text, encoding="utf-8")
            command = ["mkdocx", "build", str(ready), "-o", args.out]
            for flag, value in (("--base", args.base), ("--title", args.title), ("--author", args.author)):
                if value:
                    command += [flag, value]
            for name in FONT_OPTIONS:
                if value := getattr(args, name.replace("-", "_")):
                    command += [f"--{name}", value]
            if args.title_bold:
                command.append(f"--title-bold={args.title_bold}")
            done = subprocess.run(command, capture_output=True, text=True)
            if done.returncode:
                raise ValueError(done.stderr.strip() or "mkdocx falló")
            warnings += [line for line in done.stderr.splitlines() if line.startswith("aviso:")]
            warnings += arrange_images(args.out, sizes)
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        print(f"preparar: {error}", file=sys.stderr)
        return 1
    for warning in warnings:
        print(f"preparar: {warning}", file=sys.stderr)
    print(args.out)
    return 0


if __name__ == "__main__":
    sys.exit(main())
