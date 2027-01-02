package main

import (
	"archive/zip"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func parte(t *testing.T, docx, name string) string {
	t.Helper()
	zr, err := zip.OpenReader(docx)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	f, err := zr.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBuildFrontMatterYTachado(t *testing.T) {
	in := escribir(t, "in.md", "---\ntitle: Del archivo\nauthor: Ana\ndate: 2027-01-02\n---\n~~x~~ [~~y~~](http://u)")
	base := filepath.Join(t.TempDir(), "base.docx")
	if code, _, se := exec(t, "", "base", "-o", base); code != 0 {
		t.Fatal(se)
	}
	for _, extra := range [][]string{nil, {"--base", base}} {
		out := filepath.Join(t.TempDir(), "o.docx")
		args := append([]string{"build", in, "-o", out, "--title", "Del flag"}, extra...)
		if code, _, se := exec(t, "", args...); code != 0 || se != "" {
			t.Fatalf("code=%d stderr=%q", code, se)
		}
		core := parte(t, out, "docProps/core.xml")
		for _, want := range []string{">Del flag<", ">Ana<", ">2027-01-02T00:00:00Z<"} {
			if !strings.Contains(core, want) {
				t.Errorf("%v: falta %q en %s", extra, want, core)
			}
		}
		if n := strings.Count(parte(t, out, "word/document.xml"), "<w:strike"); n != 2 {
			t.Errorf("%v: %d tramos tachados, quería 2", extra, n)
		}
	}
}

func TestFrontMatterConservaMetadatosDeLaBase(t *testing.T) {
	base := filepath.Join(t.TempDir(), "base.docx")
	if code, _, se := exec(t, "", "build", escribir(t, "e.md", ""), "-o", base, "--title", "Plantilla", "--author", "Corp"); code != 0 {
		t.Fatal(se)
	}
	out := filepath.Join(t.TempDir(), "o.docx")
	in := escribir(t, "in.md", "---\ntitle: Nuevo\n---\nx")
	if code, _, se := exec(t, "", "build", in, "--base", base, "-o", out); code != 0 {
		t.Fatal(se)
	}
	core := parte(t, out, "docProps/core.xml")
	for _, want := range []string{">Nuevo<", ">Corp<"} {
		if !strings.Contains(core, want) {
			t.Errorf("falta %q en %s", want, core)
		}
	}
}
