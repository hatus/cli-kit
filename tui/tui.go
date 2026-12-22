// Package tui são as peças de tela de um aplicativo de terminal: moldura, caixas
// de diálogo, menu, configurações, rodapé de atalhos e aviso de terminal pequeno.
//
// Todo texto é de uma coluna por caractere (sem emoji nem CJK).
package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/hatus/cli-kit/canvas"
)

// Estilos comuns às telas. São de leitura: reatribuí-los muda todas as telas do
// programa.
var (
	Border   = tcell.StyleDefault.Foreground(tcell.PaletteColor(245))
	Title    = tcell.StyleDefault.Foreground(tcell.PaletteColor(220)).Bold(true)
	Dim      = tcell.StyleDefault.Foreground(tcell.PaletteColor(244))
	Selected = tcell.StyleDefault.Foreground(tcell.PaletteColor(0)).Background(tcell.PaletteColor(114)).Bold(true)

	alert = tcell.StyleDefault.Foreground(tcell.PaletteColor(167)).Bold(true)
)

// Textos que se repetem nos rodapés.
const (
	enterKey   = "Enter"
	leaveLabel = "sai"
)

// Area é a faixa de colunas onde uma caixa é centralizada. O valor zero é a tela
// toda. Com Width de 18 ou mais, também limita a largura da caixa.
type Area struct {
	X, Width int
}

// Cols são as colunas da área; na área zero, as da tela.
func (a Area) Cols(canvas canvas.Canvas) int {
	if a.Width == 0 {
		cols, _ := canvas.Size()
		return cols
	}
	return a.Width
}

// Frame desenha uma moldura de cantos arredondados.
func Frame(canvas canvas.Canvas, x, y, width, height int) {
	edge := strings.Repeat("─", max(width-2, 0))
	canvas.Text(x, y, "╭"+edge+"╮", Border)
	canvas.Text(x, y+height-1, "╰"+edge+"╯", Border)
	for row := y + 1; row < y+height-1; row++ {
		canvas.Put(x, row, "│", Border)
		canvas.Put(x+width-1, row, "│", Border)
	}
}

// TooSmall troca a tela toda pelo aviso de terminal pequeno; extra são os atalhos
// que valem ali além do q.
func TooSmall(canvas canvas.Canvas, needCols, needRows int, extra ...Hint) {
	canvas.Clear()
	cols, rows := canvas.Size()
	texts := []string{
		"Terminal pequeno",
		fmt.Sprintf("Precisa %dx%d", needCols, needRows),
		fmt.Sprintf("Atual %dx%d", cols, rows),
	}
	for i, text := range texts[:max(min(len(texts), rows-1), 0)] {
		style := Dim
		if i == 0 {
			style = Title
		}
		text = clip(text, cols)
		canvas.Text((cols-utf8.RuneCountInString(text))/2, i, text, style)
	}
	Hints(canvas, 0, rows-1, cols, append([]Hint{{Key: "q", Label: "sair"}}, extra...))
}

// Hint é um atalho do rodapé: a tecla e o que ela faz.
type Hint struct{ Key, Label string }

// Hints escreve atalhos lado a lado, a tecla em destaque; o que
// não couber fica de fora.
func Hints(canvas canvas.Canvas, x, y, width int, hints []Hint) {
	used := 0
	for i, hint := range hints {
		gap := 0
		if i > 0 {
			gap = hintGap(width)
		}
		size := hintSize(hint)
		if used+gap+size > width {
			return
		}
		used += gap
		canvas.Text(x+used, y, hint.Key, Title)
		canvas.Text(x+used+utf8.RuneCountInString(hint.Key)+1, y, hint.Label, Dim)
		used += size
	}
}

// HintsWidth são as colunas que Hints precisa para escrever todos os atalhos numa
// linha de width colunas.
func HintsWidth(hints []Hint, width int) (total int) {
	for _, hint := range hints {
		total += hintSize(hint)
	}
	return total + max(len(hints)-1, 0)*hintGap(width)
}

// hintGap é o espaço entre dois atalhos: menor em linha estreita.
func hintGap(width int) int {
	if width < 30 {
		return 2
	}
	return 3
}

// hintSize é a largura de um atalho: tecla, espaço e ação.
func hintSize(hint Hint) int {
	return utf8.RuneCountInString(hint.Key) + 1 + utf8.RuneCountInString(hint.Label)
}

// clip corta o texto para caber em width colunas.
func clip(text string, width int) string {
	if runes := []rune(text); len(runes) > width {
		return string(runes[:max(width, 0)])
	}
	return text
}

// clipEllipsis corta o texto para width colunas, marcando o corte com ….
func clipEllipsis(text string, width int) string {
	if utf8.RuneCountInString(text) <= width {
		return text
	}
	if width <= 0 {
		return ""
	}
	return clip(text, width-1) + "…"
}

// wrap quebra o texto em linhas de até width colunas, entre palavras quando dá.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for word := range strings.FieldsSeq(text) {
		if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
		for remaining := []rune(line); len(remaining) > width && width > 0; remaining = []rune(line) {
			lines = append(lines, string(remaining[:width]))
			line = string(remaining[width:])
		}
	}
	if line != "" || len(lines) == 0 {
		lines = append(lines, line)
	}
	return lines
}
