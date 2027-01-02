// mkdocx genera documentos .docx desde Markdown o rellena plantillas con JSON.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/bioodev/mkdocx/internal/fill"
)

var version = "dev"

// versionEfectiva devuelve la versión a mostrar. Los releases la inyectan con
// -ldflags; si no, la toma del build info del binario instalado con go install,
// descartando "(devel)" y valores vacíos.
func versionEfectiva() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return version
}

const usage = `mkdocx - genera documentos .docx

Uso:
  mkdocx build <entrada.md|-> -o <salida.docx|-> [--title T] [--author A]
  mkdocx build <entrada.md|-> --base <plantilla.docx> -o <salida.docx>
  mkdocx base  -o <plantilla.docx> [--logo logo.png] [--footer "Empresa"] [--title-color #RRGGBB]
  mkdocx fill  <plantilla.docx> --data <datos.json|-> -o <salida.docx|-> [--strict]
  mkdocx --version

Tipografía (build sin --base, y base):
  --font F  --title-font F  --size 11  --title-size 20  --title-bold=false
  --code-font F (solo build)

"-" significa stdin/stdout. Con -o archivo, stdout imprime solo la ruta generada.
Códigos de salida: 0 ok, 1 uso o entrada inválida, 2 fallo al generar.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	var err error
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Fprintln(stdout, "mkdocx", versionEfectiva())
		return 0
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "build":
		err = cmdBuild(args[1:], stdin, stdout, stderr)
	case "base":
		err = cmdBase(args[1:], stdout)
	case "fill":
		err = cmdFill(args[1:], stdin, stdout, stderr)
	default:
		err = userErr("subcomando desconocido %q\n%s", args[0], usage)
	}
	return report(err, stderr)
}

// usageError es un error del usuario (exit 1); cualquier otro es fallo interno (exit 2).
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func userErr(format string, a ...any) error { return &usageError{fmt.Sprintf(format, a...)} }

func report(err error, stderr io.Writer) int {
	if err == nil {
		return 0
	}
	fmt.Fprintln(stderr, "mkdocx:", err)
	var ue *usageError
	var ie *fill.InputError
	if errors.As(err, &ue) || errors.As(err, &ie) {
		return 1
	}
	return 2
}

// rechazarSobrescritura impide que out sea alguno de los archivos de entrada.
// Compara el archivo y no la ruta, así que cubre rutas relativas y enlaces
// simbólicos o duros. Ignora stdin/stdout, las entradas vacías y una salida que
// aún no existe.
func rechazarSobrescritura(out string, entradas ...string) error {
	if out == "-" {
		return nil
	}
	salida, err := os.Stat(out)
	if err != nil {
		return nil
	}
	for _, in := range entradas {
		if in == "" || in == "-" {
			continue
		}
		if st, err := os.Stat(in); err == nil && os.SameFile(salida, st) {
			return userErr("-o no puede sobrescribir un archivo de entrada: %s", in)
		}
	}
	return nil
}

// writeOutput escribe data en out ("-" = stdout) de forma atómica para archivos.
func writeOutput(out string, data []byte, stdout io.Writer) error {
	if out == "-" {
		_, err := stdout.Write(data)
		return err
	}
	dir := filepath.Dir(out)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return userErr("directorio de salida inexistente: %s", dir)
	}
	// Si la salida ya existe, conserva sus permisos; si no, deja que el sistema
	// aplique la umask a 0o666, igual que os.Create.
	perm := os.FileMode(0o666)
	existia := false
	if st, err := os.Stat(out); err == nil {
		perm = st.Mode().Perm()
		existia = true
	}
	tmp, err := crearTemp(dir, perm)
	if err != nil {
		return userErr("no se puede escribir en %s: %v", dir, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	// OpenFile filtra el modo por la umask incluso al pasar los permisos
	// originales, así que los reponemos explícitamente si ya existía.
	if existia {
		if err := tmp.Chmod(perm); err != nil {
			tmp.Close()
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), out); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, out)
	return err
}

// crearTemp abre un archivo temporal único en dir con los permisos indicados.
// Sustituye a os.CreateTemp, que fuerza 0600, para que la umask del proceso
// module el modo de un archivo nuevo; con O_EXCL nunca pisa uno existente.
func crearTemp(dir string, perm os.FileMode) (*os.File, error) {
	for i := 0; i < 10000; i++ {
		name := filepath.Join(dir, fmt.Sprintf(".mkdocx-%d-%d.tmp", os.Getpid(), i))
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if err == nil {
			return f, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("demasiados archivos temporales en %s", dir)
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, userErr("no se puede leer %s: %v", path, err)
	}
	return b, nil
}
