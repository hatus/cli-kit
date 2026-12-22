package input

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestTranslateWith(t *testing.T) {
	const help = Custom
	runes := DefaultRunes()
	runes['?'] = help
	typed := func(char string) tcell.Event {
		return tcell.NewEventKey(tcell.KeyRune, char, tcell.ModNone)
	}
	for _, tc := range []struct {
		name string
		got  func() (Event, bool)
		want Event
	}{
		{"tecla do aplicativo", func() (Event, bool) { return TranslateWith(typed("?"), runes) }, Event{Kind: help}},
		{"padrão não muda", func() (Event, bool) { return Translate(typed("?")) }, Event{Kind: Char, Rune: '?'}},
		{"P alterna a pausa", func() (Event, bool) { return Translate(typed("P")) }, Event{Kind: PauseToggle}},
	} {
		if got, ok := tc.got(); !ok || got != tc.want {
			t.Errorf("%s: %+v %v, esperava %+v", tc.name, got, ok, tc.want)
		}
	}
}

func TestDefaultKindsAreBelowCustom(t *testing.T) {
	if End >= Custom {
		t.Errorf("End = %d invade a faixa do aplicativo (%d)", End, Custom)
	}
}
