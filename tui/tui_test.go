package tui

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/hatus/cli-kit/canvas"
	"github.com/hatus/cli-kit/input"
	"github.com/hatus/cli-kit/screentest"
)

func newCanvas(t *testing.T, cols, rows int) canvas.Canvas {
	t.Helper()
	_, screen := screentest.New(t, cols, rows)
	return canvas.New(screen)
}

// text é o quadro desenhado, uma linha da tela por linha.
func text(target canvas.Canvas) string {
	cols, rows := target.Size()
	lines := make([]string, rows)
	for y := range lines {
		var b strings.Builder
		for x := range cols {
			glyph, _, _ := target.At(x, y)
			b.WriteString(glyph)
		}
		lines[y] = b.String()
	}
	return strings.Join(lines, "\n")
}

func match(t *testing.T, target canvas.Canvas, pattern, what string) {
	t.Helper()
	if got := text(target); !regexp.MustCompile(pattern).MatchString(got) {
		t.Errorf("%s: %q não está em\n%s", what, pattern, got)
	}
}

func noEllipsis(t *testing.T, target canvas.Canvas, what string) {
	t.Helper()
	if got := text(target); strings.Contains(got, "…") {
		t.Errorf("%s: texto cortado\n%s", what, got)
	}
}

func TestSmall(t *testing.T) {
	target := newCanvas(t, 40, 12)
	TooSmall(target, 60, 20)
	match(t, target, `Terminal pequeno`, "aviso")
	match(t, target, `Precisa 60x20`, "tamanho necessário")
	match(t, target, `Atual 40x12`, "tamanho atual")
	match(t, target, `q sair`, "saída")
}

func TestTinyScreensDoNotPanic(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {2, 2}, {5, 1}, {1, 5}, {3, 3}} {
		target := newCanvas(t, size[0], size[1])
		for _, area := range []Area{{}, {X: 0, Width: 1}} {
			Dialog{Title: "Aviso", Sections: [][]Row{{Say("texto"), Action("q", "Sair")}}}.Draw(target, area)
			DrawFirstFit(target, area, Dialog{Sections: [][]Row{{Say("texto")}}})
		}
		TooSmall(target, 22, 12)
		DrawMenu(target, Menu{Title: "menu", Verb: "abre", Items: []Item{{"snake", "cobrinha"}}})
		SettingsBox(target, sample())
	}
}

func TestMenu(t *testing.T) {
	target := newCanvas(t, 60, 12)
	items := []Item{{"snake", "cobrinha"}, {"outro", ""}}
	DrawMenu(target, Menu{Title: "games", Verb: "joga", Items: items, Selected: 1})
	match(t, target, `games[\s\S]*snake +cobrinha[\s\S]*outro[\s\S]*↑↓ escolhe +Enter/→ joga +1-9 direto +q/Esc sai`, "itens")

	selected := 0
	cols, rows := target.Size()
	for y := range rows {
		for x := range cols {
			if _, style, _ := target.At(x, y); style == Selected {
				selected++
			}
		}
	}
	// " %-12s %s " com o detalhe mais longo: a faixa cobre a linha inteira
	if want := len(" snake        cobrinha "); selected != want {
		t.Errorf("faixa do selecionado com %d colunas, quero %d", selected, want)
	}
}

func TestMenuKey(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ev       input.Event
		selected int
		want     int
		choice   Choice
	}{
		{"cima dá a volta", input.Event{Kind: input.Up}, 0, 2, Choosing},
		{"baixo dá a volta", input.Event{Kind: input.Down}, 2, 0, Choosing},
		{"enter", input.Event{Kind: input.Enter}, 1, 1, Chosen},
		{"direita", input.Event{Kind: input.Right}, 1, 1, Chosen},
		{"dígito", input.Event{Kind: input.Char, Rune: '3'}, 0, 2, Chosen},
		{"dígito sem item", input.Event{Kind: input.Char, Rune: '4'}, 1, 1, Choosing},
		{"zero", input.Event{Kind: input.Char, Rune: '0'}, 1, 1, Choosing},
		{"q", input.Event{Kind: input.Quit}, 1, 1, Cancelled},
		{"ctrl+c", input.Event{Kind: input.Interrupt}, 1, 1, Cancelled},
		{"esc", input.Event{Kind: input.Esc}, 1, 1, Cancelled},
		{"eof", input.Event{Kind: input.EOF}, 1, 1, Cancelled},
		{"outro", input.Event{Kind: input.Custom}, 1, 1, Choosing},
	} {
		got, choice := MenuKey(tc.ev, tc.selected, 3)
		if got != tc.want || choice != tc.choice {
			t.Errorf("%s: %d e %d, quero %d e %d", tc.name, got, choice, tc.want, tc.choice)
		}
	}
}

func TestMenuVerb(t *testing.T) {
	target := newCanvas(t, 60, 12)
	DrawMenu(target, Menu{Title: "tools", Verb: "abre", Items: []Item{{"pomodoro", "foco"}}})
	match(t, target, `Enter/→ abre`, "verbo")
}

func TestDialogInShiftedArea(t *testing.T) {
	target := newCanvas(t, 80, 24)
	Dialog{Sections: [][]Row{{Say("meio")}}}.Draw(target, Area{X: 40, Width: 20})
	for line := range strings.SplitSeq(text(target), "\n") {
		before, _, found := strings.Cut(line, "meio")
		if column := len([]rune(before)); found && (column < 40 || column >= 60) {
			t.Errorf("caixa fora da área: texto na coluna %d", column)
		}
	}
	match(t, target, `meio`, "texto")
}

func TestShortLabel(t *testing.T) {
	box := Dialog{Sections: [][]Row{{{Key: "c", Text: "Configurações", Short: "Config"}}}}
	wide := newCanvas(t, 40, 10)
	box.Draw(wide, Area{})
	match(t, wide, `c +Configurações`, "rótulo inteiro")
	narrow := newCanvas(t, 16, 10)
	box.Draw(narrow, Area{})
	match(t, narrow, `c +Config +│`, "rótulo curto")
}

func TestDrawFirstFit(t *testing.T) {
	big := Dialog{Title: "grande", Sections: [][]Row{{Say("1"), Say("2"), Say("3"), Say("4"), Say("5")}}}
	small := Dialog{Title: "menor", Sections: [][]Row{{Say("1")}}}
	for _, tc := range []struct {
		rows    int
		present string
	}{{20, "grande"}, {6, "menor"}, {2, "menor"}} {
		target := newCanvas(t, 40, tc.rows)
		DrawFirstFit(target, Area{}, big, small)
		match(t, target, tc.present, "opção desenhada")
	}
	if big.Fits(newCanvas(t, 40, 6), Area{}) {
		t.Error("o diálogo grande não cabe em 6 linhas")
	}
	DrawFirstFit(newCanvas(t, 40, 6), Area{})
}

func TestChoose(t *testing.T) {
	key := func(code tcell.Key, str string) tcell.Event { return tcell.NewEventKey(code, str, tcell.ModNone) }
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name   string
		ctx    context.Context
		events []tcell.Event
		want   int
		ok     bool
	}{
		{"enter", t.Context(), []tcell.Event{key(tcell.KeyDown, ""), key(tcell.KeyEnter, "")}, 1, true},
		{"dígito", t.Context(), []tcell.Event{key(tcell.KeyRune, "2")}, 1, true},
		{"resize não escolhe", t.Context(), []tcell.Event{tcell.NewEventResize(40, 12), key(tcell.KeyEnter, "")}, 0, true},
		{"cancela no item atual", t.Context(), []tcell.Event{key(tcell.KeyDown, ""), key(tcell.KeyEscape, "")}, 1, false},
		{"terminal sumiu", t.Context(), []tcell.Event{nil}, 0, false},
		{"contexto cancelado", cancelled, nil, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, screen := screentest.New(t, 40, 12)
			queue := screen.EventQ()
			for len(queue) > 0 {
				<-queue
			}
			for _, event := range tc.events {
				queue <- event
			}
			menu := Menu{Title: "menu", Verb: "abre", Items: []Item{{Label: "a"}, {Label: "b"}}}
			got, ok := Choose(tc.ctx, screen, menu, input.Translate)
			if got != tc.want || ok != tc.ok {
				t.Errorf("Choose = %d, %v; quero %d, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
