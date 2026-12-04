package zpl

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Linha de 2 colunas no mesmo formato gerado por sistemas de etiqueta de produto (dados fictícios).
func row(code, name, sku string) string {
	return "^XA^CI28\n^LH0,0\n" +
		"^FO30,15^BY2,,0^BCN,54,N,N^FD" + code + "^FS^FO105,75^A0N,20,25^FH^FD" + code + "^FS" +
		"^FO16,115^A0N,18,18^FB300,2,2,L^FH^FD" + name + "^FS^FO16,172^A0N,18,18^FH^FDSKU: " + sku + "\n" +
		"^FS^FO350,15^BY2,,0^BCN,54,N,N^FD" + code + "^FS^FO425,75^A0N,20,25^FH^FD" + code + "^FS" +
		"^FO346,115^A0N,18,18^FB300,2,2,L^FH^FD" + name + "^FS^FO346,172^A0N,18,18^FH^FDSKU: " + sku + "\n^FS^XZ"
}

func sample() string {
	var b strings.Builder
	for i := 0; i < 3; i++ {
		b.WriteString(row("AAA111", "Produto Exemplo Azul", "EX_2DA") + "\n")
	}
	b.WriteString(BlankLabel + "\n")
	for i := 0; i < 2; i++ {
		b.WriteString(row("BBB222", "Produto Exemplo Verde", "EX_2DB") + "\n")
	}
	return b.String()
}

func TestParseGroupsAndSeparators(t *testing.T) {
	doc := Parse(sample())
	if len(doc.Labels) != 6 {
		t.Fatalf("esperava 6 linhas, veio %d", len(doc.Labels))
	}
	if !doc.Labels[3].IsSeparator {
		t.Fatal("a linha 4 deveria ser separador")
	}
	if doc.Labels[0].Group != 0 || doc.Labels[4].Group != 1 {
		t.Fatalf("grupos errados: %d %d", doc.Labels[0].Group, doc.Labels[4].Group)
	}
	if doc.Labels[0].SKU != "EX-A" {
		t.Fatalf("SKU decodificado errado: %q", doc.Labels[0].SKU)
	}
}

func TestGuessAndSplitColumns(t *testing.T) {
	doc := Parse(sample())
	cols := GuessColumns(doc.Labels, nil)
	if cols.Count != 2 {
		t.Fatalf("esperava 2 colunas, veio %+v", cols)
	}
	units := Split(doc.Labels[0].Raw, cols)
	if len(units) != 2 || !units[0].Splittable {
		t.Fatalf("esperava 2 unidades separáveis, veio %d", len(units))
	}
	if units[0].Key != units[1].Key {
		t.Fatal("as duas colunas têm o mesmo conteúdo e deveriam ter a mesma chave")
	}
	other := Split(doc.Labels[4].Raw, cols)
	if other[0].Key == units[0].Key {
		t.Fatal("produtos diferentes não podem ter a mesma chave")
	}
	if strings.Contains(units[1].Raw, "^FO350") {
		t.Fatal("a 2ª coluna deveria ter sido puxada para a esquerda")
	}
}

func TestComposeTwoColumnsWithSeparator(t *testing.T) {
	doc := Parse(sample())
	cols := GuessColumns(doc.Labels, nil)
	a := Split(doc.Labels[0].Raw, cols)[0].Raw
	b := Split(doc.Labels[4].Raw, cols)[0].Raw
	size := Size{WidthMM: 85, HeightMM: 25, Columns: 2, PitchMM: 41.25}
	rows := Compose([]ComposeItem{{Raw: a, Name: "A", Quantity: 3}, {Raw: b, Name: "B", Quantity: 2}}, size, SeparatorBlank)
	// A x3 = 2 linhas (a 2ª com uma só), separador, B x2 = 1 linha
	if len(rows) != 4 {
		t.Fatalf("esperava 4 linhas, veio %d", len(rows))
	}
	if rows[2] != BlankLabel {
		t.Fatal("a 3ª linha deveria ser o separador")
	}
	if strings.Count(rows[0], "^BC") != 2 || strings.Count(rows[1], "^BC") != 1 {
		t.Fatal("encaixe nas colunas errado")
	}
	again := Parse(strings.Join(rows, "\n"))
	if GuessColumns(again.Labels, &size).Count != 2 {
		t.Fatal("linhas montadas deveriam continuar com 2 colunas")
	}
}

func TestAdjustAndJoin(t *testing.T) {
	adj := Adjust{Size: &Size{WidthMM: 85, HeightMM: 25, Columns: 2}, UpMM: 2.5}
	out := Join("", []JobItem{{Raw: "^XA^FO1,1^FDx^FS^XZ"}}, adj, 2)
	if strings.Count(out, "^XA^MNY^PW680^LL200^LT-20^LS0") != 2 {
		t.Fatalf("ajuste ou cópias errados: %s", out)
	}
}

// Teste opcional com um arquivo real: ZPL_ARQUIVO=/caminho/etiquetas.zpl go test ./internal/zpl -run Real -v
func TestRealFile(t *testing.T) {
	path := os.Getenv("ZPL_ARQUIVO")
	if path == "" {
		t.Skip("defina ZPL_ARQUIVO para testar com um arquivo real")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := Parse(string(data))
	cols := GuessColumns(doc.Labels, nil)
	unique := map[string]bool{}
	units := 0
	for _, l := range doc.Labels {
		if l.IsSeparator {
			continue
		}
		for _, u := range Split(l.Raw, cols) {
			units++
			unique[u.Key] = true
		}
	}
	t.Logf("%d linhas, colunas=%+v, %d etiquetas, %d diferentes", len(doc.Labels), cols, units, len(unique))
}

func TestFieldsAndEdit(t *testing.T) {
	doc := Parse(row("AAA111", "Caneca Azul", "EX_2DA"))
	unit := Split(doc.Labels[0].Raw, GuessColumns(doc.Labels, nil))[0].Raw
	fields := Fields(unit)
	kinds := map[FieldKind]int{}
	var nameIdx = -1
	for _, f := range fields {
		kinds[f.Kind]++
		if f.Text == "Caneca Azul" {
			nameIdx = f.Index
			if !f.Editable {
				t.Fatal("o nome deveria ser editável")
			}
		}
		if (f.Kind == KindBarcode || f.Kind == KindBarcodeTxt) && f.Editable {
			t.Fatalf("código de barras não pode ser editável: %+v", f)
		}
	}
	if kinds[KindBarcode] != 1 || kinds[KindBarcodeTxt] != 1 || nameIdx < 0 {
		t.Fatalf("classificação errada: %+v", fields)
	}
	edited, err := SetTexts(unit, map[int]string{nameIdx: "Caneca Rosa Ç", 0: "HACK"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(edited, "Caneca Rosa _C3_87") {
		t.Fatalf("acento deveria ir em hexadecimal: %s", edited)
	}
	if strings.Contains(edited, "HACK") || !strings.Contains(edited, "^FDAAA111") {
		t.Fatal("o código de barras não pode mudar")
	}
	if ContentKey(edited) == ContentKey(unit) {
		t.Fatal("etiqueta editada deveria ter outra chave")
	}
	// Sem ^CI28 não aceita acento
	plain := "^XA^FO10,10^A0N,30,30^FDTexto^FS^XZ"
	if _, err := SetTexts(plain, map[int]string{0: "Ação"}); err != ErrNoAccents {
		t.Fatalf("esperava erro de acento, veio %v", err)
	}
	qr := "^XA^CI28^FO10,10^BQN,2,5^FDQA,https://exemplo.com^FS^FO10,200^A0N,30,30^FDLeia o QR^FS^XZ"
	f := Fields(qr)
	if f[0].Kind != KindQR || f[0].Editable || f[0].Text != "https://exemplo.com" || !f[1].Editable {
		t.Fatalf("QR mal classificado: %+v", f)
	}
}

// Arquivo de 2 colunas sem ^PW, com o tamanho "Envio 100 x 150" (1 coluna) escolhido:
// precisa separar mesmo assim. Uma etiqueta de envio larga não pode ser cortada.
func TestColumnsDetectedWithOneColumnSize(t *testing.T) {
	row := "^XA^CI28^LH0,0^FO30,15^BY2,,0^BCN,54,N,N^FDABC123^FS^FO105,75^A0N,20,25^FH^FDABC123^FS" +
		"^FO16,115^A0N,18,18^FB300,2,2,L^FH^FDCaneca Azul^FS^FO16,172^A0N,18,18^FH^FDSKU: CN-1^FS" +
		"^FO350,15^BY2,,0^BCN,54,N,N^FDABC123^FS^FO425,75^A0N,20,25^FH^FDABC123^FS" +
		"^FO346,115^A0N,18,18^FB300,2,2,L^FH^FDCaneca Azul^FS^FO346,172^A0N,18,18^FH^FDSKU: CN-1^FS^XZ"
	envio := &Size{WidthMM: 100, HeightMM: 150, Columns: 1}
	doc := Parse(row + "\n" + row)
	cols := GuessColumns(doc.Labels, envio)
	if cols.Count != 2 || !cols.Detected {
		t.Fatalf("esperava 2 colunas detectadas, veio %+v", cols)
	}
	units := Split(doc.Labels[0].Raw, cols)
	if len(units) != 2 || units[0].Key != units[1].Key {
		t.Fatalf("as duas colunas deviam virar a mesma etiqueta: %d unidades", len(units))
	}
	if strings.Contains(units[0].Raw, "^FO350") || strings.Contains(units[0].Raw, "^FO346") {
		t.Fatal("a etiqueta separada ainda tem elementos da 2ª coluna")
	}

	ship, _ := os.ReadFile("../../exemplos/envio-ficticio-100x150.zpl")
	if c := GuessColumns(Parse(string(ship)).Labels, envio); c.Count != 1 {
		t.Fatalf("etiqueta de envio de 100 mm não pode ser separada: %+v", c)
	}
}

// Texto com várias linhas no editor da biblioteca: vira bloco ^FB com "\&" e volta igual.
func TestSetTextsMultiline(t *testing.T) {
	raw := "^XA^CI28^PW320^FO10,10^A0N,24,24^FH^FDLinha única^FS^FO10,80^A0N,20,20^FB300,1,0,L,0^FH^FDBloco^FS^XZ"
	fs := Fields(raw)
	out, err := SetTexts(raw, map[int]string{fs[0].Index: "Primeira\nSegunda", fs[1].Index: "A\nB\nC"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "^FH^FB310,2,0,L,0^FDPrimeira\\&Segunda") {
		t.Fatalf("campo sem bloco devia ganhar ^FB de 2 linhas: %s", out)
	}
	if !strings.Contains(out, "^FB300,3,0,L,0^FH^FDA\\&B\\&C") {
		t.Fatalf("bloco existente devia passar para 3 linhas: %s", out)
	}
	back := Fields(out)
	if back[0].Text != "Primeira\nSegunda" || back[1].Text != "A\nB\nC" {
		t.Fatalf("ao reabrir, as quebras deviam voltar: %q %q", back[0].Text, back[1].Text)
	}
}

func TestIsShipping(t *testing.T) {
	for _, c := range []struct {
		w, h float64
		want bool
	}{{100, 150, true}, {150, 100, true}, {101.6, 152.4, true}, {40, 25, false}, {85, 25, false}, {100, 100, false}} {
		if got := IsShipping(c.w, c.h); got != c.want {
			t.Errorf("IsShipping(%v, %v) = %v, esperado %v", c.w, c.h, got, c.want)
		}
	}
}

func TestShippingLabelsNeverGetSeparators(t *testing.T) {
	lbl := func(pw, ll int, sku string) string {
		return fmt.Sprintf("^XA^PW%d^LL%d^FO20,20^A0N,30,30^FDProduto %s^FS^FO20,60^A0N,20,20^FDSKU: %s^FS^XZ\n", pw, ll, sku, sku)
	}
	count := func(items []JobItem) (n int) {
		for _, it := range items {
			if it.Generated {
				n++
			}
		}
		return
	}
	envio := Parse(lbl(800, 1200, "A1") + lbl(800, 1200, "B2")).Labels
	if n := count(BuildJob(envio, JobOptions{Separator: SeparatorText})); n != 0 {
		t.Fatalf("10x15 pelo tamanho do arquivo: %d separador(es)", n)
	}
	pequena := Parse(lbl(320, 200, "A1") + lbl(320, 200, "B2")).Labels
	if n := count(BuildJob(pequena, JobOptions{Separator: SeparatorText})); n != 1 {
		t.Fatalf("40x25 deveria ganhar 1 separador, ganhou %d", n)
	}
	// rolo 10x15 escolhido no painel vale mesmo se o arquivo não diz o tamanho
	semTam := Parse("^XA^FO20,20^FDA^FS^FO20,60^FDSKU: A1^FS^XZ\n^XA^FO20,20^FDB^FS^FO20,60^FDSKU: B2^FS^XZ\n").Labels
	if n := count(BuildJob(semTam, JobOptions{Separator: SeparatorBlank, Adjust: Adjust{Size: &Size{WidthMM: 100, HeightMM: 150, Columns: 1}}})); n != 0 {
		t.Fatalf("rolo 10x15 no painel: %d separador(es)", n)
	}
	rows := Compose([]ComposeItem{{Raw: lbl(800, 1200, "A1"), Name: "A", Quantity: 2}, {Raw: lbl(800, 1200, "B2"), Name: "B", Quantity: 1}},
		Size{WidthMM: 100, HeightMM: 150, Columns: 1}, SeparatorText)
	if len(rows) != 3 {
		t.Fatalf("fila 10x15 deveria ter 3 linhas sem separador, veio %d", len(rows))
	}
}

func TestSpeedDarkness(t *testing.T) {
	adj := Adjust{Speed: 4, Darkness: 10}
	got := adj.Apply("^XA^FO10,10^FDoi^FS^XZ")
	if !strings.Contains(got, "^PR4") || !strings.Contains(got, "~SD20") {
		t.Fatalf("velocidade/densidade não entraram: %s", got)
	}
	if s, d := SpeedDarknessOf(got); s != 4 || d != 10 {
		t.Fatalf("leitura errada: %d %d", s, d)
	}
	// reimpressão: troca a densidade, mantém a velocidade
	re := SetSpeedDarkness(got, -1, 6)
	if s, d := SpeedDarknessOf(re); s != 4 || d != 6 || strings.Count(re, "~SD") != 1 {
		t.Fatalf("troca errada: %s", re)
	}
	// 0 = volta a valer o da impressora
	if re = SetSpeedDarkness(got, 0, 0); strings.Contains(re, "^PR") || strings.Contains(re, "~SD") {
		t.Fatalf("deveria tirar os comandos: %s", re)
	}
	if p := (Adjust{}).Prefix(); strings.Contains(p, "^PR") || strings.Contains(p, "~SD") {
		t.Fatalf("sem escolha não pode mandar velocidade/densidade: %s", p)
	}
}
