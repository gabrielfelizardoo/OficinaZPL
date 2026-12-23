package render

import (
	"strings"
	"testing"
)

// Code 93 "A": * A C K * — C = A (10), K = U (30); padrões escritos à mão (1 = barra, 9 módulos).
func TestCode93PadroesAA(t *testing.T) {
	want := "101011110" + "110101000" + "110101000" + "110010110" + "101011110" + "1"
	bits, text, err := code93Bits("A", false)
	if err != nil {
		t.Fatal(err)
	}
	if bits != want || text != "A" {
		t.Fatalf("bits %s / texto %q\nquer %s / \"A\"", bits, text, want)
	}
}

// Code 93 "AB": C = V (31), K = - (36); com e=Y o texto mostra os dois verificadores.
func TestCode93VerificadoresAB(t *testing.T) {
	want := "101011110" + "110101000" + "110100100" + "110011010" + "100101110" + "101011110" + "1"
	bits, text, err := code93Bits("AB", true)
	if err != nil {
		t.Fatal(err)
	}
	if bits != want || text != "ABV-" {
		t.Fatalf("bits %s / texto %q\nquer %s / \"ABV-\"", bits, text, want)
	}
	if _, text, _ := code93Bits("AB", false); text != "AB" {
		t.Fatalf("sem e=Y o texto é só o dado: %q", text)
	}
}

// Minúscula vai como (+)A, com o símbolo especial (+) (46), que não é o "+" do dado: C = 8, K = P.
// Escrita como a impressora aceita, ")A", dá o mesmo código.
func TestCode93MinusculaEVerificadores(t *testing.T) {
	want := "101011110" + "100110010" + "110101000" + "100010010" + "100010110" + "101011110" + "1"
	bits, _, err := code93Bits("a", false)
	if err != nil {
		t.Fatal(err)
	}
	if bits != want {
		t.Fatalf("bits %s\nquer %s", bits, want)
	}
	if outro, _, _ := code93Bits(")A", false); outro != want {
		t.Fatalf(")A deveria ser o mesmo que a: %s", outro)
	}
}

// O verificador pode ser um dos símbolos especiais: o texto não pode travar o desenho.
func TestCode93VerificadorEspecialNoTexto(t *testing.T) {
	for c := byte(0); c < 128; c++ {
		if _, _, err := code93Bits(string(rune(c)), true); err != nil {
			t.Fatalf("%q: %v", c, err)
		}
	}
	if _, _, err := code93Bits(strings.Repeat("1", 5000), false); err == nil {
		t.Fatal("código enorme deveria ser recusado")
	}
}

func TestCode93Invalido(t *testing.T) {
	for _, d := range []string{"", "é"} {
		if _, _, err := code93Bits(d, false); err == nil {
			t.Fatalf("%q deveria dar erro", d)
		}
	}
}

// Codabar A1A com módulo 2 e proporção 3: estreito = 2 px, largo = 6 px; um espaço estreito entre caracteres.
func TestCodabarLarguraA1A(t *testing.T) {
	want := []int{2, 2, 6, 6, 2, 6, 2, 2, 2, 2, 2, 2, 6, 6, 2, 2, 2, 2, 6, 6, 2, 6, 2}
	got, text, err := codabarElems("1", "A", "A", 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if text != "A1A" || len(got) != len(want) {
		t.Fatalf("texto %q, elementos %v", text, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("elemento %d: %d, quer %d (todos: %v)", i, got[i], want[i], got)
		}
	}
}

func TestCodabarInvalido(t *testing.T) {
	if _, _, err := codabarElems("A", "A", "A", 2, 3); err == nil {
		t.Fatal("letra no meio do dado deveria dar erro")
	}
	if _, _, err := codabarElems("1", "E", "A", 2, 3); err == nil {
		t.Fatal("início fora de A-D deveria dar erro")
	}
	if _, _, err := codabarElems("1x", "A", "A", 2, 3); err == nil {
		t.Fatal("caractere fora da tabela deveria dar erro")
	}
}

// orientBits desenha o raw e lê n módulos a partir de (x0,y0), com a orientação do ZPL (N, R, I, B).
func orientBits(t *testing.T, raw string, o string, x0, y0, h, n, mod int) string {
	t.Helper()
	img := drawRaw(t, raw)
	var got strings.Builder
	for i := 0; i < n; i++ {
		var x, y int
		switch o {
		case "N":
			x, y = x0+i*mod+mod/2, y0+h/2
		case "R":
			x, y = x0+h/2, y0+i*mod+mod/2
		case "I":
			x, y = x0+n*mod-1-(i*mod+mod/2), y0+h/2
		case "B":
			x, y = x0+h/2, y0+n*mod-1-(i*mod+mod/2)
		}
		if isBlack(img, x, y) {
			got.WriteByte('1')
		} else {
			got.WriteByte('0')
		}
	}
	return got.String()
}

// Code 93 desenhado (^BA) tem os módulos de code93Bits nas 4 orientações, com ^FO e com ^FT.
func TestCode93DesenhadoOrientacoes(t *testing.T) {
	const x0, y0, h, mod = 10, 20, 50, 2
	want, _, err := code93Bits("AB", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range []string{"N", "R", "I", "B"} {
		got := orientBits(t, "^XA^FO10,20^BY2^BA"+o+",50,N,N,N^FDAB^FS^XZ", o, x0, y0, h, len(want), mod)
		if got != want {
			t.Fatalf("^FO orientação %s:\n%s\nquer\n%s", o, got, want)
		}
	}
	// ^FT na orientação N: o ponto de referência é a linha de base, então o topo fica h acima.
	got := orientBits(t, "^XA^FT10,70^BY2^BAN,50,N,N,N^FDAB^FS^XZ", "N", x0, y0, h, len(want), mod)
	if got != want {
		t.Fatalf("^FT N:\n%s\nquer\n%s", got, want)
	}
}

// Codabar desenhado (^BK) tem os pixels de codabarElems nas 4 orientações (módulo 1, proporção 3).
func TestCodabarDesenhadoOrientacoes(t *testing.T) {
	const x0, y0, h = 10, 20, 50
	widths, _, err := codabarElems("1", "B", "C", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	for i, w := range widths {
		c := byte('0')
		if i%2 == 0 {
			c = '1'
		}
		want.WriteString(strings.Repeat(string(c), w))
	}
	for _, o := range []string{"N", "R", "I", "B"} {
		got := orientBits(t, "^XA^FO10,20^BY1,3^BK"+o+",N,50,N,N,B,C^FD1^FS^XZ", o, x0, y0, h, want.Len(), 1)
		if got != want.String() {
			t.Fatalf("orientação %s:\n%s\nquer\n%s", o, got, want.String())
		}
	}
}

// Codabar e Code 93 saem da lista sem desenho.
func TestCodabarCode93SairamDaLista(t *testing.T) {
	exp, err := expandSymbols("^XA^FO10,10^BKN,50,N,N,A,B^FD1^FS^FO10,80^BAN,50,N,N,N^FD12^FS^XZ")
	if err != nil {
		t.Fatal(err)
	}
	if got := Unsupported(exp); len(got) != 0 {
		t.Fatalf("ainda sem desenho: %q", got)
	}
	if got := Unsupported("^XA^BKN,N,50^FD1^FS^BAN,50^FD1^FS^XZ"); strings.Join(got, "|") != "" {
		t.Fatalf("Unsupported deveria estar vazio, veio %q", got)
	}
}
