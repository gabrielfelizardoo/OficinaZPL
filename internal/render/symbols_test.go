package render

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Etiqueta de teste: 100 x 60 mm, sem recorte, para os pixels ficarem nas coordenadas pedidas.
var symSize = &zpl.Size{WidthMM: 100, HeightMM: 60, Columns: 1}

func drawRaw(t *testing.T, raw string) image.Image {
	t.Helper()
	img, err := Image(Request{Raw: raw, Adjust: zpl.Adjust{Size: symSize}})
	if err != nil {
		t.Fatalf("Image(%q): %v", raw, err)
	}
	return img
}

func isBlack(img image.Image, x, y int) bool {
	b := img.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return false
	}
	return color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y < 128
}

// bitsAt lê n módulos de largura mod, a partir de (x0,y0), andando na horizontal (dx=1) ou na vertical (dx=0).
func bitsAt(img image.Image, x0, y0, n, mod int, horizontal bool) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		x, y := x0+i*mod+mod/2, y0
		if !horizontal {
			x, y = x0, y0+i*mod+mod/2
		}
		if isBlack(img, x, y) {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	return b.String()
}

func TestEAN8Bits(t *testing.T) {
	// Módulos escritos à mão: 101 + L(9 6 3 8) + 01010 + R(5 0 7 4) + 101.
	want := "101" + "0001011" + "0101111" + "0111101" + "0110111" + "01010" + "1001110" + "1110010" + "1000100" + "1011100" + "101"
	for _, in := range []string{"9638507", "96385074"} {
		bits, text, err := ean8Bits(in)
		if err != nil {
			t.Fatalf("ean8Bits(%s): %v", in, err)
		}
		if bits != want {
			t.Fatalf("ean8Bits(%s) = %s\nquer %s", in, bits, want)
		}
		if text != "96385074" {
			t.Fatalf("texto = %s", text)
		}
	}
	// como na impressora: o 8º número é ignorado (o verificador é calculado) e faltando, zeros
	if got, text, err := ean8Bits("96385070"); err != nil || text != "96385074" || got == "" {
		t.Fatalf("verificador errado: %q %v", text, err)
	}
	if _, text, err := ean8Bits("123"); err != nil || text[:7] != "0000123" {
		t.Fatalf("menos números: %q %v", text, err)
	}
	if _, _, err := ean8Bits("96385a74"); err == nil {
		t.Fatal("letra deveria dar erro")
	}
}

func TestUPCEBits(t *testing.T) {
	// 123456 com sistema 0: paridade EOOEEO (verificador 5). G = R invertido, L como na tabela.
	want := "101" + "0110011" + "0010011" + "0111101" + "0011101" + "0111001" + "0101111" + "010101"
	for _, in := range []string{"123456", "0123456", "01234500006", "1234500006"} {
		bits, text, err := upcEBits(in)
		if err != nil {
			t.Fatalf("upcEBits(%s): %v", in, err)
		}
		if bits != want {
			t.Fatalf("upcEBits(%s) = %s\nquer %s", in, bits, want)
		}
		if text != "01234565" {
			t.Fatalf("upcEBits(%s) texto = %s, quer 01234565", in, text)
		}
	}
	// Sistema 1 inverte a paridade. Verificador de 1 12345 00006 é 2 (paridade EEOOEO, invertida: OOEEOE).
	bits, text, err := upcEBits("1123456")
	if err != nil {
		t.Fatal(err)
	}
	wantSys1 := "101" + "0011001" + "0010011" + "0100001" + "0011101" + "0110001" + "0000101" + "010101"
	if bits != wantSys1 || text != "11234562" {
		t.Fatalf("sistema 1: %s %s", bits, text)
	}
	for _, in := range []string{"1234567890", "123456789", "1234512345", "12345678", "1234a6"} {
		if _, _, err := upcEBits(in); err == nil {
			t.Fatalf("upcEBits(%s) deveria dar erro", in)
		}
	}
}

// Os padrões de dígito do EAN-8/UPC-E devem ser os do EAN-13 que o zebrash desenha.
func TestEANTablesMatchZebrash(t *testing.T) {
	const data = "012345678901" // zebrash calcula o 13º
	img := drawRaw(t, "^XA^FO10,10^BY2^BEN,50,N,N^FD"+data+"^FS^XZ")
	full := bitsAt(img, 10, 35, 95, 2, true)
	// Primeiro dígito 0: os seis da esquerda são L (sem paridade trocada); à direita, R.
	sum := 0
	d := "012345678901"
	for i := 0; i < 12; i++ {
		w := 1
		if i%2 == 1 {
			w = 3
		}
		sum += int(d[i]-'0') * w
	}
	check := (10 - sum%10) % 10
	right := d[7:12] + string(rune('0'+check)) // 7 8 9 0 1 e o verificador (13º)
	var want strings.Builder
	want.WriteString("101")
	for _, c := range d[1:7] {
		want.WriteString(eanL[c-'0'])
	}
	want.WriteString("01010")
	for _, c := range right {
		want.WriteString(eanR[c-'0'])
	}
	want.WriteString("101")
	if full != want.String() {
		t.Fatalf("zebrash:\n%s\nnosso:\n%s", full, want.String())
	}
}

func TestEAN8Drawn(t *testing.T) {
	want := "101" + "0001011" + "0101111" + "0111101" + "0110111" + "01010" + "1001110" + "1110010" + "1000100" + "1011100" + "101"
	for _, c := range []struct {
		name, raw string
		mod       int
	}{
		{"FO, BY2", "^XA^FO10,10^BY2^B8N,50,N,N^FD9638507^FS^XZ", 2},
		{"FT, BY2", "^XA^FT10,60^BY2^B8N,50,N,N^FD9638507^FS^XZ", 2},
		{"FO, BY3", "^XA^FO10,10^BY3^B8N,50,N,N^FD9638507^FS^XZ", 3},
		{"FT, BY3", "^XA^FT10,60^BY3^B8N,50,N,N^FD9638507^FS^XZ", 3},
		{"BY dentro do campo", "^XA^FO10,10^BY3^B8N,50,N,N^FD9638507^FS^XZ", 3},
	} {
		img := drawRaw(t, c.raw)
		got := bitsAt(img, 10, 35, len(want), c.mod, true)
		if got != want {
			t.Fatalf("%s: %s\nquer %s", c.name, got, want)
		}
	}
}

// A posição (canto do primeiro módulo) bate com a de um ^BC do zebrash nas 4 orientações, ^FO e ^FT.
// Com ^FO o canto de cima-esquerda é o ponto dado, nas 4 orientações. Com ^FT o ponto dado é
// uma aresta do código: N (esquerda e base), R (esquerda e topo), I (direita e topo), B (direita e base).
// A largura é diferente entre EAN-8 e Code 128, então compara-se a aresta, não o canto.
func TestSymbolPositionMatchesBC(t *testing.T) {
	type box struct{ minX, minY, maxX, maxY int } // maxX/maxY exclusivos
	bbox := func(img image.Image) box {
		b := box{minX: 1 << 30, minY: 1 << 30, maxX: -1, maxY: -1}
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				if isBlack(img, x, y) {
					b.minX, b.minY = min(b.minX, x), min(b.minY, y)
					b.maxX, b.maxY = max(b.maxX, x+1), max(b.maxY, y+1)
				}
			}
		}
		return b
	}
	type pt struct{ x, y int }
	for _, o := range []string{"N", "R", "I", "B"} {
		for _, f := range []string{"^FO", "^FT"} {
			px, py := 10, 20
			if f == "^FT" {
				px, py = 300, 200
			}
			p := fmt.Sprintf("^XA%s%d,%d^BY2", f, px, py)
			ours := bbox(drawRaw(t, p+"^B8"+o+",40,N,N^FD9638507^FS^XZ"))
			ref := bbox(drawRaw(t, p+"^BC"+o+",40,N,N,N^FD9638507^FS^XZ"))
			// Âncora esperada do ponto dado (o mesmo para o nosso e o ^BC).
			var anchor pt
			var oursA, refA pt
			switch {
			case f == "^FO":
				anchor = pt{px, py}
				oursA, refA = pt{ours.minX, ours.minY}, pt{ref.minX, ref.minY}
			case o == "N":
				anchor = pt{px, py}
				oursA, refA = pt{ours.minX, ours.maxY}, pt{ref.minX, ref.maxY}
			case o == "R":
				anchor = pt{px, py}
				oursA, refA = pt{ours.minX, ours.minY}, pt{ref.minX, ref.minY}
			case o == "I":
				anchor = pt{px, py}
				oursA, refA = pt{ours.maxX, ours.minY}, pt{ref.maxX, ref.minY}
			default: // B
				anchor = pt{px, py}
				oursA, refA = pt{ours.maxX, ours.maxY}, pt{ref.maxX, ref.maxY}
			}
			if oursA != anchor || refA != anchor {
				t.Errorf("orientação %s %s: nosso %v, ^BC %v, esperado %v", o, f, oursA, refA, anchor)
			}
		}
	}
}

// ^BU com 11 números (sem verificador), com 12 (o 12º é ignorado) e com 10 (zero à esquerda)
// tem de sair igual ao ^BE com 0 + 11 números.
func TestUPCABEquivalence(t *testing.T) {
	ref := drawRaw(t, "^XA^FO10,10^BY2^BEN,50,Y,N^FD001234567890^FS^XZ")
	for _, data := range []string{"01234567890", "012345678905", "1234567890"} {
		img := drawRaw(t, "^XA^FO10,10^BY2^BUN,50,Y,N,N^FD"+data+"^FS^XZ")
		if !sameImage(img, ref) {
			t.Fatalf("UPC-A %s não bate com o ^BE equivalente", data)
		}
	}
}

func sameImage(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			if isBlack(a, x, y) != isBlack(b, x, y) {
				return false
			}
		}
	}
	return true
}

func TestSNBecomesFD(t *testing.T) {
	got, err := expandSymbols("^FO10,10^SN123,1,Y^FS")
	if err != nil {
		t.Fatal(err)
	}
	if got != "^FO10,10^FD123^FS" {
		t.Fatalf("^SN: %q", got)
	}
}

func TestSymbolDataErrors(t *testing.T) {
	for _, raw := range []string{
		"^XA^FO10,10^B8N,50,N,N^FDABC^FS^XZ",
		"^XA^FO10,10^B9N,50,N,N^FD1234567890123^FS^XZ",
		"^XA^FO10,10^BUN,50,N,N,N^FD^FS^XZ",
	} {
		if _, err := expandSymbols(raw); err == nil {
			t.Fatalf("%q deveria dar erro", raw)
		}
	}
}

func TestUnsupported(t *testing.T) {
	got := Unsupported("^XA^BRN^FD1^FS^BZ^BR^PMY^GE^IM^XZ")
	want := []string{"GS1 DataBar", "código postal", "impressão espelhada", "elipse", "imagem gravada na impressora"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("Unsupported = %q\nquer %q", got, want)
	}
	if got := Unsupported("^XA^BCN^FD1^FS^B8N^FD1234567^FS^BUN^FD1^FS^XZ"); len(got) != 0 {
		t.Fatalf("códigos suportados não deveriam aparecer: %q", got)
	}
	// Depois da troca, EAN-8 não aparece mais como sem desenho.
	exp, err := expandSymbols("^XA^FO10,10^B8N,50,N,N^FD9638507^FS^XZ")
	if err != nil {
		t.Fatal(err)
	}
	if len(Unsupported(exp)) != 0 {
		t.Fatalf("EAN-8 trocado ainda aparece: %q", Unsupported(exp))
	}
}

// Código que o zebrash não desenha continua sem desenho, e a falha vira frase útil sem o texto do Go.
func TestDrawErrorMessage(t *testing.T) {
	_, err := Image(Request{Raw: "^XA^FO10,10^BCN,80,Y,N,N^FDção12^FS^XZ", Adjust: zpl.Adjust{Size: symSize}})
	if err == nil {
		t.Skip("este conteúdo não provoca o pânico do zebrash")
	}
	if strings.Contains(err.Error(), "runtime error") || !strings.Contains(err.Error(), "acento num código de barras Code 128") {
		t.Fatalf("mensagem: %q", err.Error())
	}
	var de *drawFailed
	if !errors.As(err, &de) || errors.Unwrap(err) == nil {
		t.Fatalf("o detalhe técnico deveria estar embrulhado: %v", err)
	}
}

// Os módulos saem na ordem certa em cada orientação: N da esquerda para a direita; R de cima para baixo;
// I da direita para a esquerda; B de baixo para cima. Ponto de referência: ^FO10,20, altura 50, módulo 2.
func TestEAN8DrawnOrientations(t *testing.T) {
	const x0, y0, h, mod = 10, 20, 50, 2
	want, _, err := ean8Bits("9638507")
	if err != nil {
		t.Fatal(err)
	}
	n := len(want)
	for _, o := range []string{"N", "R", "I", "B"} {
		img := drawRaw(t, "^XA^FO10,20^BY2^B8"+o+",50,N,N^FD9638507^FS^XZ")
		var got strings.Builder
		for i := 0; i < n; i++ {
			var x, y int
			switch o {
			case "N":
				x, y = x0+i*mod+mod/2, y0+h/2
			case "R":
				x, y = x0+h/2, y0+i*mod+mod/2
			case "I": // 180°: o módulo i fica na posição espelhada; lido ali, sai na ordem original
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
		// Se a imagem não tivesse girado, I e B leriam a sequência invertida: por isso o teste distingue.
		if got.String() != want {
			t.Fatalf("orientação %s: %s\nquer %s", o, got.String(), want)
		}
	}
}

// UPC-E desenhado (^B9) tem os mesmos módulos que upcEBits, com ^FO e ^FT.
func TestUPCEDrawn(t *testing.T) {
	want, _, err := upcEBits("123456")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, raw string }{
		{"FO", "^XA^FO10,10^BY2^B9N,50,N,N^FD123456^FS^XZ"},
		{"FT", "^XA^FT10,60^BY2^B9N,50,N,N^FD123456^FS^XZ"},
	} {
		img := drawRaw(t, c.raw)
		if got := bitsAt(img, 10, 35, len(want), 2, true); got != want {
			t.Fatalf("%s: %s\nquer %s", c.name, got, want)
		}
	}
}
