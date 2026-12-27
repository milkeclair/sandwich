package input

import "testing"

func TestJISQuote(t *testing.T) {
	if symbol, ok := punctuation("Symbol:\""); !ok || symbol != '"' {
		t.Fatal("JIS Shift+2")
	}
}

func TestUSAt(t *testing.T) {
	if symbol, ok := punctuation("At"); !ok || symbol != '@' {
		t.Fatal("US Shift+2")
	}
}

func TestMultipleCharacters(t *testing.T) {
	if _, ok := punctuation("Symbol:@@"); ok {
		t.Fatal("複数文字を受理")
	}
}
