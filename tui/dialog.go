package tui

import (
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/hatus/cli-kit/canvas"
)

// Medidas dos diálogos.
const (
	dialogWidth = 26 // largura mínima, para as caixas terem o mesmo porte
	minArea     = 18 // área menor que isto não limita a largura
	insideRows  = 10 // a partir daqui a caixa tenta não cobrir a moldura da área
)

// Row é uma linha de diálogo: um texto, ou um atalho quando Key não é vazio.
type Row struct {
	Key, Text string
	Short     string // rótulo do atalho quando Text não cabe
	Style     tcell.Style
}

// Say é uma linha de texto.
func Say(text string) Row { return Row{Text: text, Style: tcell.StyleDefault} }

// Action é a linha de um atalho: a tecla e o que ela faz.
func Action(key, text string) Row { return Row{Key: key, Text: text, Style: tcell.StyleDefault} }

// Dialog é a caixa de aviso: título na moldura e blocos separados por uma linha
// em branco. Bloco de atalhos fica alinhado à esquerda; os outros, centralizados.
type Dialog struct {
	Title      string // vazio: sem título
	TitleStyle tcell.Style
	Sections   [][]Row
}

// shape é o que o diálogo ocupa numa tela.
type shape struct {
	width, padding int
	sections       [][]Row // com os textos já quebrados
	margin, gap    int     // respiro vertical e entre blocos
}

func (s shape) height() int {
	height := 2 + 2*s.margin + max(len(s.sections)-1, 0)*s.gap
	for _, section := range s.sections {
		height += len(section)
	}
	return height
}

// room é a altura que um diálogo pode ter sem apertar a área.
func room(rows int) int {
	if rows >= insideRows {
		return rows - 4
	}
	return rows
}

// Draw desenha o diálogo no meio da área.
func (d Dialog) Draw(canvas canvas.Canvas, area Area) {
	plan := d.shape(canvas, area)
	x, y, width, height := openPanel(canvas, area, plan.width, plan.height(), d.Title, d.TitleStyle)
	inner := max(width-2-2*plan.padding, 1)
	left := x + 1 + plan.padding
	line := y + 1 + plan.margin
	last := y + height - 1 // a moldura de baixo
	for _, section := range plan.sections {
		columns := columnsFor(section, inner)
		for _, item := range section {
			if line >= last {
				return
			}
			columns.draw(canvas, item, left, line)
			line++
		}
		line += plan.gap
	}
}

// Fits diz se o diálogo cabe na altura da tela; a largura não conta, e um rótulo
// comprido pode sair cortado. A partir de 10 linhas, conta com 4 linhas de folga
// em volta da caixa.
func (d Dialog) Fits(canvas canvas.Canvas, area Area) bool {
	_, rows := canvas.Size()
	return d.shape(canvas, area).height() <= room(rows)
}

// DrawFirstFit desenha a primeira opção que cabe na tela; se nenhuma couber, a
// última. Vão da mais completa à menor.
func DrawFirstFit(canvas canvas.Canvas, area Area, options ...Dialog) {
	for i, option := range options {
		if i == len(options)-1 || option.Fits(canvas, area) {
			option.Draw(canvas, area)
			return
		}
	}
}

// shape escolhe largura e respiro. A caixa fica dentro da área, quebrando
// o texto, para não cortar o painel ao meio; em tela baixa sai primeiro a margem
// vertical, depois o espaço entre os blocos.
func (d Dialog) shape(canvas canvas.Canvas, area Area) shape {
	cols, rows := canvas.Size()
	plan := shape{padding: 1, margin: 1, gap: 1}
	limit := max(cols-2, 1)
	if area.Width >= minArea {
		limit = min(limit, area.Width)
	}
	longest := d.longestLine()
	switch {
	case longest+6 <= limit:
		plan.padding = 2
	case longest+4 > limit:
		plan.padding = 0 // atalho comprido: o respiro lateral cede
	}
	want := longest + 2 + 2*plan.padding
	if d.Title != "" {
		want = max(want, dialogWidth) // sem título, só o conteúdo
	}
	plan.width = min(want, limit)
	plan.sections = d.wrappedSections(max(plan.width-2-2*plan.padding, 1))
	if plan.height() > room(rows) {
		plan.margin = 0
	}
	if plan.height() > room(rows) {
		plan.gap = 0
	}
	return plan
}

// longestLine são as colunas da linha mais comprida, sem quebrar o texto.
func (d Dialog) longestLine() int {
	longest := utf8.RuneCountInString(d.Title) + 2
	for _, section := range d.Sections {
		keys := keyWidth(section)
		for _, item := range section {
			width := utf8.RuneCountInString(item.Text)
			if item.Key != "" {
				width += keys + 2
			}
			longest = max(longest, width)
		}
	}
	return longest
}

// wrappedSections quebra os textos em linhas de width colunas e descarta os
// blocos que ficam vazios; os atalhos não quebram.
func (d Dialog) wrappedSections(width int) [][]Row {
	var sections [][]Row
	for _, section := range d.Sections {
		var out []Row
		for _, item := range section {
			if item.Key != "" {
				out = append(out, item)
				continue
			}
			for _, text := range wrap(item.Text, width) {
				out = append(out, Row{Text: text, Style: item.Style})
			}
		}
		if len(out) > 0 {
			sections = append(sections, out)
		}
	}
	return sections
}

// columns são as medidas de um bloco, que alinham os atalhos dele.
type columns struct {
	inner int // largura útil da caixa
	keys  int // largura da maior tecla
	block int // largura do bloco de atalhos, que vai centralizado
	gap   int // entre a tecla e o rótulo
}

func columnsFor(section []Row, inner int) columns {
	sizes := columns{inner: inner, keys: keyWidth(section), gap: 2} // o gap vale no bloco todo
	for _, item := range section {
		if item.Key != "" {
			sizes.block = max(sizes.block, sizes.keys+2+utf8.RuneCountInString(item.Text))
		}
	}
	sizes.block = min(sizes.block, inner)
	for _, item := range section {
		if item.Key != "" && sizes.keys+sizes.gap+utf8.RuneCountInString(item.label(inner-sizes.keys-1)) > inner {
			sizes.gap = 1
		}
	}
	return sizes
}

// draw escreve uma linha do diálogo: texto centralizado, ou tecla e rótulo.
func (c columns) draw(canvas canvas.Canvas, item Row, left, line int) {
	if item.Key == "" {
		text := clipEllipsis(item.Text, c.inner)
		canvas.Text(left+(c.inner-utf8.RuneCountInString(text))/2, line, text, item.Style)
		return
	}
	start := left + (c.inner-c.block)/2
	labelWidth := c.inner - c.keys - c.gap
	canvas.Text(start, line, clip(item.Key, c.inner), Title)
	canvas.Text(start+c.keys+c.gap, line, clipEllipsis(item.label(labelWidth), labelWidth), item.Style)
}

// label é o rótulo do atalho para width colunas.
func (r Row) label(width int) string {
	if r.Short != "" && utf8.RuneCountInString(r.Text) > width {
		return r.Short
	}
	return r.Text
}

func keyWidth(section []Row) (width int) {
	for _, item := range section {
		width = max(width, utf8.RuneCountInString(item.Key))
	}
	return width
}

// openPanel abre o lugar de uma caixa, desenha moldura e título e devolve o canto
// (x, y) e o tamanho (boxWidth, boxHeight) com que ela ficou.
//
// A caixa se centraliza na área. Havendo sobra, limpa uma coluna de cada lado,
// sem apagar a moldura da área. Se é quase da largura da tela e alta demais para
// caber dentro da área, toma a largura toda. Da largura da tela, apaga também o
// que sobra em volta, para não ficar pedaço de moldura.
func openPanel(canvas canvas.Canvas, area Area, width, height int, title string, style tcell.Style) (x, y, boxWidth, boxHeight int) {
	cols, rows := canvas.Size()
	boxHeight = min(height, rows)
	boxWidth = min(width, cols)
	if rows >= insideRows && boxHeight > room(rows) && cols-boxWidth <= 4 {
		boxWidth = cols
	}
	x = min(max(area.X+area.Cols(canvas)/2-boxWidth/2, 0), cols-boxWidth)
	y = (rows - boxHeight) / 2
	left, blank := x, boxWidth
	// numa área, a margem só entra se não apagar a moldura dela
	fitsArea := area.Width == 0 || boxWidth+2 <= area.Width
	if cols >= boxWidth+6 && fitsArea {
		left, blank = max(x-1, 0), min(x+boxWidth+1, cols)-max(x-1, 0)
	}
	if boxWidth == cols {
		canvas.Clear()
	}
	for line := y; line < y+boxHeight; line++ {
		canvas.Text(left, line, strings.Repeat(" ", blank), tcell.StyleDefault)
	}
	Frame(canvas, x, y, boxWidth, boxHeight)
	if title != "" && boxWidth > 4 {
		text := clip(" "+title+" ", boxWidth-2)
		canvas.Text(x+(boxWidth-utf8.RuneCountInString(text))/2, y, text, style)
	}
	return x, y, boxWidth, boxHeight
}
