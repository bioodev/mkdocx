import contextlib
import importlib.util
import io
import pathlib
import re
import shutil
import subprocess
import tempfile
import unittest
import zipfile

PATH = pathlib.Path(__file__).resolve().parents[1] / "skills/mkdocx/scripts/preparar.py"
spec = importlib.util.spec_from_file_location("preparar", PATH)
d = importlib.util.module_from_spec(spec)
spec.loader.exec_module(d)

SVG = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 10" width="40" height="10"><rect width="40" height="10"/></svg>'


def fake(kind, source, out):
    out.write_bytes(b"PNG " + kind.encode())


class Preparar(unittest.TestCase):
    def run_prepare(self, text, files=(), render=fake):
        folder = pathlib.Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, folder)
        for name, content in files:
            (folder / name).write_text(content)
        (folder / "out").mkdir()
        return d.prepare(text, folder, folder / "out", render)

    def test_mermaid_pasa_a_imagen(self):
        text, warnings = self.run_prepare("```mermaid\nflowchart LR\nA-->B\n```\n")
        self.assertRegex(text, r"^!\[Diagrama\]\(.+\.png\)")
        self.assertNotIn("flowchart", text)
        self.assertEqual(warnings, [])

    def test_sin_dibujante_el_diagrama_queda_como_codigo_y_avisa(self):
        def broken(kind, source, out):
            raise d.Unavailable("no hay mermaid-pele")
        text, warnings = self.run_prepare("```mermaid\nA-->B\n```\n", render=broken)
        self.assertIn("```mermaid", text)
        self.assertIn("mermaid-pele", warnings[0])

    def test_el_codigo_no_se_toca(self):
        source = "```md\n![x](a.svg)\n- [x] no\n[TOC]\n\\newpage\n```\nusa `![y](b.svg)` y `[^1]`\n"
        text, warnings = self.run_prepare(source)
        self.assertEqual(text, source)
        self.assertEqual(warnings, [])

    def test_svg_se_convierte_y_el_titulo_es_pie_de_figura(self):
        text, _ = self.run_prepare('![logo](logo.svg "El logo")\n', [("logo.svg", SVG)])
        self.assertRegex(text, r"!\[logo\]\(.+\.png\)")
        self.assertIn("*Figura 1. El logo*", text)

    def test_una_imagen_que_falta_no_tumba_el_documento(self):
        text, warnings = self.run_prepare("![mapa](no.png)\n")
        self.assertIn("[Imagen no disponible: mapa]", text)
        self.assertIn("no.png", warnings[0])

    def test_html_de_readme_pasa_a_imagen(self):
        source = '<h1>\n  <picture>\n    <source srcset="dark.svg">\n    <img src="logo.svg" alt="marca">\n  </picture>\n</h1>\n'
        text, _ = self.run_prepare(source, [("logo.svg", SVG)])
        self.assertRegex(text, r"!\[marca\]\(.+\.png\)")
        self.assertNotIn("<", text.replace("](<", ""))

    def test_tareas_saltos_notas_e_indice(self):
        source = "[TOC]\n\n# Uno\n\n- [x] hecho\n- [ ] falta\n\n\\newpage\n\n## Dos\n\n# Tres\n\nTexto[^a].\n\n[^a]: la nota\n"
        text, _ = self.run_prepare(source)
        self.assertIn("- ☑ hecho", text)
        self.assertIn("- ☐ falta", text)
        self.assertIn("<!-- pagebreak -->", text)
        self.assertIn("- Uno\n  - Dos\n- Tres", text)
        self.assertIn("Texto [1].", text)
        self.assertIn("## Notas\n\n1. la nota", text)


class Indice(unittest.TestCase):
    def test_no_repite_el_unico_titulo_del_documento(self):
        with tempfile.TemporaryDirectory() as folder:
            text, _ = d.prepare("# Informe\n\n[TOC]\n\n## A\n\n## B\n", folder, folder, fake)
        self.assertIn("- A\n- B", text)
        self.assertNotIn("- Informe", text)


HAS_ALL = all(shutil.which(tool) for tool in ("mkdocx", "mermaid-pele", "rsvg-convert"))


@unittest.skipUnless(HAS_ALL, "sin mkdocx, mermaid-pele o rsvg-convert")
class Entero(unittest.TestCase):
    def test_un_md_con_svg_y_mermaid_llega_a_word(self):
        with tempfile.TemporaryDirectory() as folder:
            folder = pathlib.Path(folder)
            (folder / "logo.svg").write_text(SVG)
            (folder / "a.md").write_text('# T\n\n![l](logo.svg "Logo")\n\n```mermaid\nflowchart LR\n  A-->B\n```\n')
            # Con plantilla: ahí docxgo escribe atributos en los párrafos con imagen.
            subprocess.run(["mkdocx", "base", "-o", str(folder / "b.docx"), "--footer", "x"],
                           check=True, capture_output=True)
            with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
                code = d.main([str(folder / "a.md"), "-o", str(folder / "a.docx"), "--base", str(folder / "b.docx")])
            self.assertEqual(code, 0)
            with zipfile.ZipFile(folder / "a.docx") as package:
                body = package.read("word/document.xml").decode()
                media = {n: package.read(n) for n in package.namelist() if n.startswith("word/media/")}
            self.assertEqual(len(media), 2)
            self.assertNotIn("flowchart", body)
            pictures = [p for p in re.findall(r"<w:p[ >].*?</w:p>", body, re.S) if "<w:drawing>" in p]
            self.assertEqual(len(pictures), 2)
            for paragraph in pictures:
                self.assertIn('<w:jc w:val="center"', paragraph)
            widths = [int(w) for w in re.findall(r'<wp:extent cx="(\d+)"', body)]
            for data, width in zip(media.values(), widths):
                self.assertGreater(len(data), 0)
            for width in widths:
                ppp = max(d.pixels(data)[0] for data in media.values()) / (width / 914400)
                self.assertGreaterEqual(ppp, 250)


if __name__ == "__main__":
    unittest.main()
