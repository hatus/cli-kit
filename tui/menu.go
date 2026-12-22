package tui

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v3"
	"github.com/hatus/cli-kit/canvas"
	"github.com/hatus/cli-kit/input"
)

// Item é uma opção do menu.
type Item struct {
	Label, Detail string
}

// Menu é a lista centralizada de opções.
type Menu struct {
	Title    string
	Verb     string // o que Enter faz, no rodapé: "joga", "abre"
	Items    []Item
	Selected int // índice do item em destaque
}

// Atalhos do menu em tela estreita.
var menuShortKeys = []Hint{{Key: enterKey, Label: "ok"}, {Key: "q/Esc", Label: leaveLabel}}

func menuKeys(verb string) []Hint {
	return []Hint{{Key: "↑↓", Label: "escolhe"}, {Key: "Enter/→", Label: verb}, {Key: "1-9", Label: "direto"}, {Key: "q/Esc", Label: leaveLabel}}
}

// DrawMenu desenha o menu no meio da tela.
func DrawMenu(canvas canvas.Canvas, menu Menu) {
	cols, rows := canvas.Size()
	texts, longest := menuTexts(menu.Items)
	keys := menuKeys(menu.Verb)
	padding := 0
	if cols >= 30 {
		padding = 2
	}
	width := min(max(longest, HintsWidth(keys, cols))+2+2*padding, cols)
	margin := 1
	if len(menu.Items)+5 > rows { // lista, linha em branco, atalhos e moldura
		margin = 0
	}
	x, y, width, height := openPanel(canvas, Area{}, width, len(menu.Items)+3+3*margin, menu.Title, Title)
	left, inner := x+1+padding, max(width-2-2*padding, 1)
	line := y + 1 + margin
	for i, text := range texts {
		if line >= y+height-1 {
			return
		}
		style := tcell.StyleDefault
		if i == menu.Selected {
			style = Selected
		}
		// largura igual em todas as linhas: a faixa do selecionado fica inteira
		text = clipEllipsis(text, min(longest, inner))
		text += strings.Repeat(" ", max(min(longest, inner)-utf8.RuneCountInString(text), 0))
		canvas.Text(left+(inner-utf8.RuneCountInString(text))/2, line, text, style)
		line++
	}
	line += margin
	if line < y+height-1 {
		menuHints(canvas, left, line, inner, keys)
	}
}

// menuTexts são as linhas do menu e a largura da maior.
func menuTexts(items []Item) (texts []string, longest int) {
	texts = make([]string, len(items))
	for i, item := range items {
		texts[i] = fmt.Sprintf(" %-12s %s ", item.Label, item.Detail)
		longest = max(longest, utf8.RuneCountInString(texts[i]))
	}
	return texts, longest
}

// menuHints centraliza os atalhos do menu nas inner colunas a partir de left.
func menuHints(canvas canvas.Canvas, left, line, inner int, keys []Hint) {
	if HintsWidth(keys, inner) > inner {
		keys = menuShortKeys
	}
	Hints(canvas, left+max(inner-HintsWidth(keys, inner), 0)/2, line, inner, keys)
}

// Choice é o efeito de um evento sobre o menu.
type Choice int

// Efeitos.
const (
	Choosing Choice = iota
	Chosen
	Cancelled
)

// MenuKey aplica um evento a um menu de count itens e devolve o item
// selecionado depois dele. As setas dão a volta, e os dígitos escolhem direto.
// count precisa ser maior que zero.
func MenuKey(event input.Event, selected, count int) (int, Choice) {
	switch event.Kind {
	case input.Quit, input.Interrupt, input.Esc, input.EOF:
		return selected, Cancelled
	case input.Enter, input.Right:
		return selected, Chosen
	case input.Up:
		return (selected + count - 1) % count, Choosing
	case input.Down:
		return (selected + 1) % count, Choosing
	case input.Char:
		if digit := int(event.Rune - '0'); digit >= 1 && digit <= min(count, 9) {
			return digit - 1, Chosen
		}
	}
	return selected, Choosing
}

// Choose mostra o menu na tela e devolve o item escolhido; false se a pessoa
// desistiu (q, Ctrl+C, Esc), o terminal sumiu ou ctx foi cancelado. translate é a
// tradução de teclas do aplicativo. O índice é sempre o do item em destaque, mesmo
// com false. menu precisa ter ao menos um item.
func Choose(
	ctx context.Context, screen tcell.Screen, menu Menu, translate func(tcell.Event) (input.Event, bool),
) (int, bool) {
	target := canvas.New(screen)
	for {
		target.Clear()
		DrawMenu(target, menu)
		screen.Show()
		select {
		case <-ctx.Done():
			return menu.Selected, false
		case event := <-screen.EventQ():
			if _, ok := event.(*tcell.EventResize); ok {
				screen.Sync()
				continue
			}
			translated, ok := translate(event)
			if !ok {
				continue
			}
			var choice Choice
			menu.Selected, choice = MenuKey(translated, menu.Selected, len(menu.Items))
			switch choice {
			case Chosen:
				return menu.Selected, true
			case Cancelled:
				return menu.Selected, false
			}
		}
	}
}
