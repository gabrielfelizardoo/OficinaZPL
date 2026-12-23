package zpl

import (
	"strings"
	"testing"
)

// Bloco de configuração do ZebraDesigner (dados fictícios no mesmo formato).
const cfgBlock = "^XA~TA000~JSN^LT0^MNW^MTD^PON^PMN^LH0,0^JMA^PR4,4~SD15^JUS^LRN^CI0^XZ"

func lab(sku string) string {
	return "^XA^FO20,20^A0N,30,30^FDProduto " + sku + "^FS^FO20,60^A0N,20,20^FDSKU: " + sku + "^FS^XZ"
}

func TestConfigBlockIsNotALabel(t *testing.T) {
	doc := Parse(cfgBlock + "\n" + lab("A1") + "\n" + cfgBlock + "\n" + lab("B2") + "\n")
	if len(doc.Labels) != 2 {
		t.Fatalf("o bloco de configuração não pode contar como etiqueta: veio %d", len(doc.Labels))
	}
	if doc.Labels[1].Index != 1 {
		t.Fatalf("o índice deveria ser 0,1… na nova lista, veio %d", doc.Labels[1].Index)
	}
	if !strings.Contains(doc.Labels[0].Before, "^MNW") || !strings.Contains(doc.Labels[1].Before, "^MNW") {
		t.Fatalf("a configuração deveria ir no Before: %q", doc.Labels[1].Before)
	}
	if strings.Contains(doc.Labels[0].Raw, "~TA") || strings.Contains(doc.Labels[1].Raw, "^MNW") {
		t.Fatal("a configuração não pode estar dentro do Raw da etiqueta")
	}
}

func TestNonPrintingBlocks(t *testing.T) {
	cases := []struct {
		raw  string
		want bool // é etiqueta?
	}{
		{"^XA^DFR:MODELO.ZPL^FS^FO10,10^FDx^FS^XZ", false},
		{"^XA^IDR:LOGO.GRF^FS^XZ", false},
		{"^XA^BY2,2,50^FS^XZ", false},
		{"^XA^FO0,0^GB1,1,1,W^FS^XZ", true},
		{"^XA^BCN,100,Y,N,N^FD123^FS^XZ", true},
		{"^XA^FDx^FS^XZ", true},
	}
	for _, c := range cases {
		if got := len(Parse(c.raw).Labels) == 1; got != c.want {
			t.Errorf("%s: é etiqueta? %v, esperado %v", c.raw, got, c.want)
		}
	}
	if sep := Parse(BlankLabel).Labels; len(sep) != 1 || !sep[0].IsSeparator {
		t.Fatal("o separador em branco continua sendo etiqueta e separador")
	}
}

func TestTextAfterLastLabelGoesToAfter(t *testing.T) {
	doc := Parse(lab("A1") + "\nfim do arquivo\n")
	if len(doc.Labels) != 1 || doc.Labels[0].After != "fim do arquivo" {
		t.Fatalf("After errado: %+v", doc.Labels)
	}
}

func TestUnterminated(t *testing.T) {
	if !Parse("^XA^FO1,1^FDx^FS").Unterminated {
		t.Fatal("^XA sem ^XZ e sem etiqueta deveria marcar Unterminated")
	}
	if Parse("^XA^FO1,1^FDx^FS^XZ").Unterminated || Parse("^XA^DFR:M.ZPL^FS^XZ").Unterminated {
		t.Fatal("bloco fechado não pode marcar Unterminated")
	}
}

func TestContextHoldsOnlyWhatTheLabelUses(t *testing.T) {
	text := "~DGR:LOGO_A.GRF,4,1,AAAAAAAA\n" +
		"~DGR:LOGO_B.GRF,4,1,BBBBBBBB\n" +
		"^XA^FO10,10^XGr:logo_a,1,1^FS^FO10,60^FDA^FS^XZ\n" +
		"^XA^FO10,10^IMR:LOGO_B^FS^FO10,60^FDB^FS^XZ\n" +
		"^XA^FO10,10^FDsem figura^FS^XZ\n"
	doc := Parse(text)
	if len(doc.Labels) != 3 {
		t.Fatalf("esperava 3 etiquetas, veio %d", len(doc.Labels))
	}
	a, b := doc.Labels[0].Context, doc.Labels[1].Context
	if !strings.Contains(a, "AAAAAAAA") || strings.Contains(a, "BBBBBBBB") {
		t.Fatalf("contexto da etiqueta A errado: %q", a)
	}
	if !strings.Contains(b, "BBBBBBBB") || strings.Contains(b, "AAAAAAAA") {
		t.Fatalf("contexto da etiqueta B errado: %q", b)
	}
	if doc.Labels[2].Context != "" {
		t.Fatalf("etiqueta sem gráfico deveria ter Context vazio: %q", doc.Labels[2].Context)
	}
	if b0 := doc.Labels[0].Before; !strings.Contains(b0, "AAAAAAAA") || !strings.Contains(b0, "BBBBBBBB") {
		t.Fatalf("os gráficos definidos antes da primeira etiqueta vão no Before dela: %q", b0)
	}
}

func TestContextUsesLastDefinitionOfAName(t *testing.T) {
	text := "~DGR:LOGO.GRF,4,1,VELHO\n~DGR:LOGO.GRF,4,1,NOVO\n^XA^XGR:LOGO.GRF^FS^FDx^FS^XZ"
	c := Parse(text).Labels[0].Context
	if !strings.Contains(c, "NOVO") || strings.Contains(c, "VELHO") {
		t.Fatalf("deveria valer o último ~DG do nome: %q", c)
	}
}

func TestContextIncludesFormatAndItsGraphics(t *testing.T) {
	text := "~DGR:LOGO.GRF,4,1,GRAFICO\n" +
		"^XA^DFR:MODELO.ZPL^FS^XGR:LOGO.GRF,1,1^FS^FO10,10^FN1^FDx^FS^XZ\n" +
		"^XA^XFR:MODELO.ZPL^FN1^FDOLA^FS^XZ\n"
	doc := Parse(text)
	if len(doc.Labels) != 1 {
		t.Fatalf("o bloco ^DF não é etiqueta: veio %d", len(doc.Labels))
	}
	c := doc.Labels[0].Context
	if !strings.Contains(c, "^DFR:MODELO.ZPL") || !strings.Contains(c, "GRAFICO") {
		t.Fatalf("o modelo e o gráfico dele deveriam estar no Context: %q", c)
	}
	if strings.Index(c, "GRAFICO") > strings.Index(c, "^DFR:MODELO.ZPL") {
		t.Fatal("a ordem do arquivo deve ser mantida")
	}
}

func TestPickCarriesTextToNextChosen(t *testing.T) {
	text := lab("A1") + "\n~DGR:A.GRF,4,1,AAAA\n" + lab("B2") + "\n" + lab("C3") + "\nfim do arquivo\n"
	labels := Parse(text).Labels
	got := Pick(labels, []int{2})
	if len(got) != 1 || !strings.Contains(got[0].Before, "AAAA") || got[0].After != "fim do arquivo" {
		t.Fatalf("escolha da última: %+v", got)
	}
	got = Pick(labels, []int{0})
	if len(got) != 1 || !strings.Contains(got[0].After, "AAAA") || !strings.Contains(got[0].After, "fim do arquivo") {
		t.Fatalf("o que vem depois da última escolhida deveria ir para o After: %+v", got)
	}
}

func TestJoinSendsFirstBeforeOnceWhenNothingElseDefines(t *testing.T) {
	items := []JobItem{{Raw: "^XA^FO1,1^FDa^FS^XZ", Before: "~DGR:A.GRF,4,1,AAAA"}, {Raw: "^XA^FO1,1^FDb^FS^XZ"}}
	out := Join(items, Adjust{}, 3)
	if n := strings.Count(out, "AAAA"); n != 1 {
		t.Fatalf("o Before do primeiro item deveria sair uma vez, saiu %d", n)
	}
	if n := strings.Count(out, "^FDa"); n != 3 {
		t.Fatalf("cópias do primeiro item: %d", n)
	}
	items[1].Before = "~DGR:B.GRF,4,1,BBBB"
	out = Join(items, Adjust{}, 3)
	if n := strings.Count(out, "AAAA"); n != 3 {
		t.Fatalf("com outra definição depois, o Before repete por cópia: saiu %d", n)
	}
}

func TestBuildJobCarriesTextOfRemovedSeparator(t *testing.T) {
	text := lab("A1") + "\n~DGR:S.GRF,4,1,SSSS\n" + BlankLabel + "\n" + lab("B2")
	items := BuildJob(Parse(text).Labels, JobOptions{RemoveExisting: true})
	if len(items) != 2 {
		t.Fatalf("o separador em branco do arquivo deveria sair: %d itens", len(items))
	}
	if !strings.Contains(items[1].Before, "SSSS") {
		t.Fatalf("o texto do separador retirado deveria passar para a próxima: %q", items[1].Before)
	}
}
