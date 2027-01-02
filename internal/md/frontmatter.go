package md

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// langTag es una etiqueta de idioma como es, es-CL o zh-Hans.
var langTag = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[a-zA-Z0-9]{2,8})*$`)

// frontMatter toma title, author, date y lang del bloque YAML y avisa de lo demás. Solo
// entiende valores simples y listas; no es un parser de YAML.
func frontMatter(block string, res *Result) {
	var ignored []string
	lines := strings.Split(strings.ReplaceAll(block, "\r", ""), "\n")
	for i := 0; i < len(lines); i++ {
		key, value, ok := strings.Cut(lines[i], ":")
		if !ok || key == "" || strings.ContainsAny(key[:1], " \t#-") {
			continue
		}
		// Las líneas sangradas o de lista que siguen pertenecen a esta clave.
		var nested []string
		for i+1 < len(lines) && (lines[i+1] == "" || strings.ContainsAny(lines[i+1][:1], " \t-")) {
			i++
			if line := strings.TrimSpace(lines[i]); line != "" {
				nested = append(nested, line)
			}
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		values, ok := yamlValues(value, nested)
		text := strings.Join(values, ", ")
		switch {
		case !ok || !slices.Contains([]string{"title", "author", "date", "lang"}, key):
			ignored = append(ignored, key)
		case key == "title":
			res.Title = text
		case key == "author":
			res.Author = text
		case key == "lang":
			if langTag.MatchString(text) {
				res.Lang = text
			} else if text != "" {
				res.Warnings = append(res.Warnings, "front matter: lang ignorado, usa algo como es-CL")
			}
		case text != "":
			if _, err := time.Parse(time.DateOnly, text); err != nil {
				res.Warnings = append(res.Warnings, "front matter: date ignorada, usa AAAA-MM-DD")
			} else {
				res.Date = text
			}
		}
	}
	if len(ignored) > 0 {
		res.Warnings = append(res.Warnings, "front matter: claves ignoradas: "+strings.Join(ignored, ", "))
	}
}

// yamlValues interpreta un valor simple, una lista en línea o una en bloque.
// Devuelve false con las formas que no entiende.
func yamlValues(value string, nested []string) ([]string, bool) {
	var items []string
	switch {
	case value == "":
		for _, line := range nested {
			item, ok := strings.CutPrefix(line, "- ")
			if !ok {
				return nil, false
			}
			items = append(items, item)
		}
	case len(nested) > 0 || strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">") || strings.HasPrefix(value, "{"):
		return nil, false
	case strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]"):
		items = strings.Split(value[1:len(value)-1], ",")
	default:
		items = []string{value}
	}
	for i, item := range items {
		items[i] = yamlScalar(strings.TrimSpace(item))
	}
	return items, true
}

func yamlScalar(s string) string {
	if strings.HasPrefix(s, `"`) {
		if quoted, err := strconv.QuotedPrefix(s); err == nil {
			out, _ := strconv.Unquote(quoted)
			return out
		}
	}
	if strings.HasPrefix(s, "'") {
		if end := strings.LastIndex(s, "'"); end > 0 {
			return strings.ReplaceAll(s[1:end], "''", "'")
		}
	}
	s, _, _ = strings.Cut(s, " #")
	return strings.TrimSpace(s)
}
