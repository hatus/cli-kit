// Package config lê e grava configuração em YAML: padrões do schema, depois os
// arquivos pedidos, em ordem.
//
// O merge é por chave. Valor ausente fica no padrão; valor inválido é ignorado
// com um aviso; chave desconhecida é ignorada com aviso. Os avisos são
// devolvidos, não impressos: quem chama decide quando mostrá-los.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Kind é o tipo do valor de uma chave.
type Kind int

// Tipos aceitos.
const (
	String Kind = iota
	Int
	Bool
)

// Field descreve uma chave. Key é o caminho pontuado, como "speed.start".
//
// Default precisa ter o tipo de Kind (string, int ou bool), senão o acessor de
// Values entra em panic. Numa chave Int, Min e Max valem sempre e precisam ser
// informados: zerados, só o 0 é aceito.
type Field struct {
	Key      string
	Kind     Kind
	Default  any
	Min, Max int            // só para Int
	Match    *regexp.Regexp // só para String
}

// Values é a configuração pronta, indexada pelo caminho pontuado.
type Values map[string]any

// Int devolve o valor de uma chave Int do schema.
func (v Values) Int(key string) int { return v[key].(int) }

// Bool devolve o valor de uma chave Bool do schema.
func (v Values) Bool(key string) bool { return v[key].(bool) }

// Text devolve o valor de uma chave String do schema.
func (v Values) Text(key string) string { return v[key].(string) }

// Load lê <dir>/<name>.yaml de cada nome, em ordem, sobre os padrões de schema;
// o arquivo lido depois vence, chave a chave. dir vazio não lê nada e nomes vazios
// são pulados. Se uma chave se repete no schema, vale a última definição.
func Load(dir string, names []string, schema []Field) (Values, []string) {
	builder := newLoader(schema)
	if dir == "" {
		return builder.values, nil
	}
	for _, name := range names {
		if name != "" {
			builder.file = filepath.Join(dir, name+".yaml")
			builder.read()
		}
	}
	return builder.values, builder.warnings
}

// newLoader começa dos padrões de schema.
func newLoader(schema []Field) loader {
	builder := loader{fields: map[string]Field{}, values: Values{}}
	for _, field := range schema {
		builder.fields[field.Key] = field
		builder.values[field.Key] = field.Default
	}
	return builder
}

var errNotMapping = errors.New("esperava um mapa de chaves")

// parseDocument lê um YAML de config. root é o mapa de chaves, nil se o arquivo
// é vazio; errNotMapping se a raiz é outra coisa.
func parseDocument(data []byte) (doc yaml.Node, root *yaml.Node, err error) {
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return doc, nil, err
	}
	if len(doc.Content) == 0 || isNull(doc.Content[0]) {
		return doc, nil, nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return doc, nil, errNotMapping
	}
	return doc, doc.Content[0], nil
}

type loader struct {
	fields   map[string]Field
	values   Values
	file     string
	warnings []string
}

func (l *loader) warn(format string, args ...any) {
	l.warnings = append(l.warnings, l.file+": "+fmt.Sprintf(format, args...))
}

func (l *loader) read() {
	data, err := os.ReadFile(l.file)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		l.warn("não deu para ler, ignorado (%v)", err)
		return
	}
	_, root, err := parseDocument(data)
	switch {
	case errors.Is(err, errNotMapping):
		l.warn("%v, ignorado", err)
	case err != nil:
		l.warn("YAML inválido, ignorado (%v)", err)
	case root != nil:
		l.merge(root, "")
	}
}

// merge percorre um mapa em ordem alfabética, para os avisos saírem estáveis.
func (l *loader) merge(node *yaml.Node, prefix string) {
	entries := map[string]*yaml.Node{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		entries[node.Content[i].Value] = node.Content[i+1]
	}
	for _, key := range slices.Sorted(maps.Keys(entries)) {
		path, value := prefix+key, entries[key]
		field, isLeaf := l.fields[path]
		switch {
		case strings.Contains(key, "."): // "speed.start" numa linha só não vale
			l.warn("chave desconhecida '%s', ignorada", path)
		case isLeaf:
			if parsed, ok := parse(field, value); ok {
				l.values[path] = parsed
			} else {
				l.warn("valor inválido em '%s' (%s), usando o padrão (%v)", path, show(value), field.Default)
			}
		case !l.isGroup(path):
			l.warn("chave desconhecida '%s', ignorada", path)
		case value.Kind != yaml.MappingNode:
			l.warn("'%s' deveria ser um mapa, usando o padrão", path)
		default:
			l.merge(value, path+".")
		}
	}
}

func (l *loader) isGroup(path string) bool {
	for key := range l.fields {
		if strings.HasPrefix(key, path+".") {
			return true
		}
	}
	return false
}

var (
	isTrue    = regexp.MustCompile(`(?i)^(?:true|yes|on)$`)
	isFalse   = regexp.MustCompile(`(?i)^(?:false|no|off)$`)
	isInteger = regexp.MustCompile(`^-?\d+$`)
)

// parse valida o texto do YAML, sem confiar no tipo que o parser deduziu:
// "8" entre aspas é número e "on" é verdadeiro.
func parse(field Field, node *yaml.Node) (any, bool) {
	if node.Kind != yaml.ScalarNode || isNull(node) {
		return nil, false
	}
	text := node.Value
	switch field.Kind {
	case Bool:
		return isTrue.MatchString(text), isTrue.MatchString(text) || isFalse.MatchString(text)
	case Int:
		number, err := strconv.Atoi(text)
		return number, isInteger.MatchString(text) && err == nil && number >= field.Min && number <= field.Max
	default:
		return text, field.Match == nil || field.Match.MatchString(text)
	}
}

// isNull só vale para vazio e "~": "null" é texto.
func isNull(node *yaml.Node) bool {
	isBlank := node.Value == "" || node.Value == "~"
	return node.Kind == yaml.ScalarNode && node.ShortTag() == "!!null" && isBlank
}

// show é o valor recusado, como aparece no aviso.
func show(node *yaml.Node) string {
	switch {
	case node.Kind == yaml.MappingNode:
		return "HASH"
	case node.Kind == yaml.SequenceNode:
		return "ARRAY"
	case node.Kind != yaml.ScalarNode || isNull(node):
		return "~"
	}
	return node.Value
}
