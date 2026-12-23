package zpl

import (
	"os"
	"strings"
	"testing"
)

// Dados fictícios. Os comandos de estado (^BY, ^CF, ^FW, ^LR, ^LH, ^CI) valem a partir do
// elemento onde aparecem, então separar ou juntar etiquetas não pode trocar o que sai.

func oneCol(raw string) string {
	return Split(raw, Columns{Count: 1})[0].Raw
}

func TestSplitKeepsFontOfEachElement(t *testing.T) {
	raw := "^XA^CF0,70^FO10,10^FDTITULO^FS^CF0,25^FO10,100^FDdesc^FS^XZ"
	if got := oneCol(raw); got != raw {
		t.Fatalf("1 coluna mudou a etiqueta:\n%s\n%s", got, raw)
	}
	cols := Columns{Count: 2, Boundary: 320, Pitch: 320}
	// a 2ª coluna herda o ^CF0,25 que veio de antes
	raw2 := "^XA^CF0,70^FO10,10^FDT^FS^CF0,25^FO10,100^FDd^FS^FO370,10^FDT2^FS^FO370,100^FDd2^FS^XZ"
	units := Split(raw2, cols)
	if len(units) != 2 {
		t.Fatalf("esperava 2 unidades, veio %d", len(units))
	}
	want := "^XA^CF0,25^FO50,10^FDT2^FS^FO50,100^FDd2^FS^XZ"
	if units[1].Raw != want {
		t.Fatalf("2ª coluna:\n%s\nesperava:\n%s", units[1].Raw, want)
	}
}

func TestSplitKeepsBarcodeHeightOfEachElement(t *testing.T) {
	raw := "^XA^BY3,3,70^FT40,120^BCN,,Y,N^FD>:ABC^FS^BY1,2,40^FT40,300^BCN,,Y,N^FD>:DEF^FS^XZ"
	if got := oneCol(raw); got != raw {
		t.Fatalf("ZebraDesigner mudou:\n%s\n%s", got, raw)
	}
}

func TestBYInheritedFromInsideElement(t *testing.T) {
	raw := "^XA^FO10,10^BY3^BCN,50,N,N^FDA1^FS^FO10,100^BCN,50,N,N^FDB2^FS^XZ"
	p := parse(raw)
	if got := seqOf(p.fields[1].state, "BY"); len(got) != 1 || got[0] != "^BY3,3,10" {
		t.Fatalf("o 2º elemento deveria herdar ^BY3, veio %v", got)
	}
	if got := oneCol(raw); got != raw {
		t.Fatalf("herança de ^BY mudou a saída:\n%s", got)
	}
}

func TestBYOmittedParamsKeepPrevious(t *testing.T) {
	raw := "^XA^BY3,3,70^FO10,10^FDa^FS^BY2^FO10,100^FDb^FS^XZ"
	want := "^XA^BY3,3,70^FO10,10^FDa^FS^BY2,3,70^FO10,100^FDb^FS^XZ"
	if got := oneCol(raw); got != want {
		t.Fatalf("^BY2 deveria manter proporção e altura:\n%s\nesperava:\n%s", got, want)
	}
}

func TestCFSequenceKept(t *testing.T) {
	raw := "^XA^CF0,70^CFA^FO10,10^FDa^FS^XZ"
	if got := oneCol(raw); got != raw {
		t.Fatalf("^CFA depois de ^CF0,70 não pode apagar o 70:\n%s", got)
	}
}

func TestComposeOneAndTwoColumns(t *testing.T) {
	raw := "^XA^CF0,70^FO10,10^FDTITULO^FS^CF0,25^FO10,100^FDdesc^FS^XZ"
	one := Size{WidthMM: 100, HeightMM: 50, Columns: 1}
	rows := Compose([]ComposeItem{{Raw: oneCol(raw), Quantity: 1}}, one, SeparatorNone)
	if len(rows) != 1 || rows[0] != raw {
		t.Fatalf("Compose 1 coluna: %v", rows)
	}
	two := Size{WidthMM: 80, HeightMM: 50, Columns: 2}
	raw2 := "^XA^CF0,70^FO10,10^FDT^FS^CF0,25^FO10,100^FDd^FS^XZ"
	rows = Compose([]ComposeItem{{Raw: raw2, Quantity: 1}, {Raw: raw2, Quantity: 1}}, two, SeparatorNone)
	if len(rows) != 1 {
		t.Fatalf("esperava 1 linha com 2 unidades, veio %d", len(rows))
	}
	// cada coluna com a sua fonte: a 2ª começa com ^CF0,70 de novo, não com ^CF0,25
	want := "^XA^CF0,70^FO10,10^FDT^FS^CF0,25^FO10,100^FDd^FS^CF0,70^FO330,10^FDT^FS^CF0,25^FO330,100^FDd^FS^XZ"
	if rows[0] != want {
		t.Fatalf("Compose 2 colunas:\n%s\nesperava:\n%s", rows[0], want)
	}
}

func TestComposeResetsStateBetweenUnits(t *testing.T) {
	two := Size{WidthMM: 80, HeightMM: 50, Columns: 2}
	a := "^XA^CI28^FWR^FO10,10^FDa^FS^XZ"
	b := "^XA^FO10,10^FDb^FS^XZ" // não define FW: vale o padrão ^FWN
	rows := Compose([]ComposeItem{{Raw: a, Quantity: 1}, {Raw: b, Quantity: 1}}, two, SeparatorNone)
	want := "^XA^CI28^FWR^FO10,10^FDa^FS^FWN^CI0^FO330,10^FDb^FS^XZ"
	if len(rows) != 1 || rows[0] != want {
		t.Fatalf("volta ao padrão entre etiquetas:\n%v\nesperava:\n%s", rows, want)
	}
}

func TestTwoLabelsSameLineDifferentState(t *testing.T) {
	two := Size{WidthMM: 80, HeightMM: 50, Columns: 2}
	a := "^XA^CI28^CF0,30^FWR^FO10,10^FDa^FS^XZ"
	b := "^XA^CI0^CF0,50^FO10,10^FDb^FS^XZ"
	rows := Compose([]ComposeItem{{Raw: a, Quantity: 1}, {Raw: b, Quantity: 1}}, two, SeparatorNone)
	if len(rows) != 1 {
		t.Fatalf("linhas: %v", rows)
	}
	for _, s := range []string{"^CI0^CF0,50^FWN^FO330,10^FDb"} {
		if !strings.Contains(rows[0], s) {
			t.Fatalf("a 2ª etiqueta deveria trocar ^CI/^CF/^FW antes dos elementos:\n%s", rows[0])
		}
	}
}

func TestStateOutputIsIdempotent(t *testing.T) {
	samples := []string{
		"^XA^CF0,70^FO10,10^FDT^FS^CF0,25^FO10,100^FDd^FS^XZ",
		"^XA^BY3,3,70^FT40,120^BCN,,Y,N^FD>:ABC^FS^BY1,2,40^FT40,300^BCN,,Y,N^FD>:DEF^FS^XZ",
		"^XA^CI28^LH0,0^FO30,15^BY2,,0^BCN,54,N,N^FDAB1^FS^FO16,115^A0N,18,18^FB300,2,2,L^FH^FDtexto^FS^XZ",
		"^XA^CF0,70^CFA^FO10,10^FDa^FS^BY2^FO10,100^FDb^FS^FWR^FO20,20^FDc^FS^FWN^XZ",
	}
	for _, raw := range samples {
		once := oneCol(raw)
		if twice := oneCol(once); twice != once {
			t.Fatalf("não é idempotente:\n%s\n%s", once, twice)
		}
		if ContentKey(once) != ContentKey(raw) {
			t.Fatalf("a chave mudou ao reescrever:\n%s", raw)
		}
	}
}

func TestContentKeyKeepsDataExact(t *testing.T) {
	if ContentKey("^XA^FO10,10^BQN,2,6^FDQA,/AbC^FS^XZ") == ContentKey("^XA^FO10,10^BQN,2,6^FDQA,/aBc^FS^XZ") {
		t.Fatal("QR com maiúsculas diferentes não podem ter a mesma chave")
	}
	if ContentKey("^XA^FO10,10^FDAB 1^FS^XZ") == ContentKey("^XA^FO10,10^FDA B1^FS^XZ") {
		t.Fatal("espaços no texto mudam a etiqueta")
	}
	if ContentKey("^XA^CF0,70^FO10,10^FDx^FS^XZ") == ContentKey("^XA^CF0,30^FO10,10^FDx^FS^XZ") {
		t.Fatal("o tamanho da fonte faz parte do conteúdo")
	}
	if ContentKey("^XA^FO10,10^FDx^FS^XZ") != ContentKey("^XA^FO200,300^FDx^FS^XZ") {
		t.Fatal("a posição não entra na chave")
	}
}

func TestGuessColumnsWideLabelNotCut(t *testing.T) {
	// 100x50 mm com três textos diferentes de cada lado: é uma etiqueta só
	wide := Parse("^XA^PW800^FO20,20^FDNome um^FS^FO20,60^FDNome dois^FS^FO20,100^FDNome tres^FS" +
		"^FO420,20^FDOutro um^FS^FO420,60^FDOutro dois^FS^FO420,100^FDOutro tres^FS^XZ").Labels
	if c := GuessColumns(wide, nil); c.Count != 1 {
		t.Fatalf("etiqueta larga não pode ser cortada: %+v", c)
	}
	// mesmo desenho dos dois lados com código de barras: são duas etiquetas
	bc := Parse("^XA^FO20,20^BCN,50,N,N^FDAAA^FS^FO420,20^BCN,50,N,N^FDBBB^FS^XZ").Labels
	if c := GuessColumns(bc, nil); c.Count != 2 {
		t.Fatalf("códigos de barras dos dois lados deveriam dar 2 colunas: %+v", c)
	}
}

// Os rolos de 2 colunas dos exemplos continuam sendo reconhecidos (a regra nova não pode
// deixar de separar o que já separava).
func TestExemplo2ColunasContinuaSeparando(t *testing.T) {
	data, err := os.ReadFile("../../exemplos/produtos-2-colunas-40x25.zpl")
	if err != nil {
		t.Fatal(err)
	}
	if c := GuessColumns(Parse(string(data)).Labels, nil); c.Count != 2 {
		t.Fatalf("o exemplo de 2 colunas deveria dar 2 colunas: %+v", c)
	}
}

// Cada linha é desenhada sozinha na prévia, em TSPL/EPL e no PDF: ela precisa trazer todo o
// estado que usa, mesmo quando a linha anterior terminou com o mesmo valor.
func TestComposeRowsAreSelfContained(t *testing.T) {
	one := Size{WidthMM: 60, HeightMM: 40, Columns: 1}
	a := "^XA^CF0,70^FO10,10^FDT^FS^CF0,25^FO10,100^FDd^FS^XZ"
	b := "^XA^CF0,25^FO10,10^FDb^FS^XZ"
	c := "^XA^FO10,10^FDc^FS^XZ" // não define a fonte: volta ao padrão
	rows := Compose([]ComposeItem{{Raw: a, Quantity: 2}, {Raw: b, Quantity: 1}, {Raw: c, Quantity: 1}}, one, SeparatorNone)
	want := []string{a, a, b, "^XA^CFA,9,5^FO10,10^FDc^FS^XZ"}
	if len(rows) != len(want) {
		t.Fatalf("linhas: %q", rows)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Fatalf("linha %d:\n%s\nesperava:\n%s", i+1, rows[i], want[i])
		}
	}
}

// Comando explícito igual ao padrão não some: a impressora pode ter ficado com outro valor.
func TestExplicitDefaultIsKept(t *testing.T) {
	raw := "^XA^CI0^FWN^LH0,0^FO10,10^FDa^FS^XZ"
	if got := oneCol(raw); got != raw {
		t.Fatalf("sumiu comando:\n%s", got)
	}
}
