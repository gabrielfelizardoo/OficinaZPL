package designer

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Texto de bloco com lines = 0 (automático) gera o ^FB com 50 linhas; girado, com as linhas que ocupa.
func TestLinhasAutomaticoUsaCinquentaLinhas(t *testing.T) {
	for rot, fb := range map[int]string{0: "^FB160,50,0,L,0", 90: "^FB160,3,0,L,0", 270: "^FB160,3,0,L,0"} {
		d := Design{WidthMM: 60, HeightMM: 40, Elements: []Element{
			{ID: "t", Type: "texto", X: 4, Y: 4, FontMM: 3, BlockMM: 20, Lines: 0, Rotation: rot, Text: "uma linha bem comprida que quebra"}}}
		raw, probs := Generate(d, Values{})
		if len(probs) != 0 {
			t.Fatalf("rotação %d: problemas %v", rot, probs)
		}
		if !strings.Contains(raw, fb) {
			t.Fatalf("rotação %d: quero %s no ZPL:\n%s", rot, fb, raw)
		}
	}
}

// Com lines >= 1 o ZPL é o de sempre (número de linhas escrito como está).
func TestLinhasEscolhidasContinuamIguais(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 40, Elements: []Element{
		{ID: "t", Type: "texto", X: 4, Y: 4, FontMM: 3, BlockMM: 20, Lines: 2, Text: "uma linha bem comprida que quebra"}}}
	raw, _ := Generate(d, Values{})
	if !strings.Contains(raw, "^FB160,2,0,L,0") {
		t.Fatalf("quero ^FB160,2,0,L,0 no ZPL:\n%s", raw)
	}
}

// A prévia não muda com o número de linhas do bloco girado; quem pode mudar é a impressora.
func TestDesenhoGiradoNaoMudaComAsLinhas(t *testing.T) {
	size := zpl.Size{WidthMM: 100, HeightMM: 100, Columns: 1}
	for _, rot := range []int{90, 180, 270} {
		var base []byte
		for _, n := range []int{1, 50} {
			d := Design{WidthMM: 60, HeightMM: 60, Elements: []Element{
				{ID: "t", Type: "texto", X: 20, Y: 20, FontMM: 3, BlockMM: 15, Lines: n, Rotation: rot, Text: "uma linha bem comprida que quebra em várias linhas"}}}
			raw := GenerateOnly(d, Values{}, "t")
			im, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
			if err != nil {
				t.Fatal(err)
			}
			png, err := render.PNG(im)
			if err != nil {
				t.Fatal(err)
			}
			if base == nil {
				base = png
			} else if !bytes.Equal(base, png) {
				t.Fatalf("rotação %d: o desenho mudou entre 1 e %d linhas; o automático precisa de outra regra", rot, n)
			}
		}
	}
}

// locked só existe na tela: não muda o ZPL, e etiqueta salva antes (sem o campo) continua igual.
func TestElementoTravadoNaoMudaOZPL(t *testing.T) {
	base := Element{ID: "t", Type: "texto", X: 4, Y: 4, FontMM: 3, Text: "Caneca"}
	trava := base
	trava.Locked = true
	a, _ := Generate(Design{WidthMM: 50, HeightMM: 30, Elements: []Element{base}}, Values{})
	b, _ := Generate(Design{WidthMM: 50, HeightMM: 30, Elements: []Element{trava}}, Values{})
	if a != b {
		t.Fatalf("travar mudou o ZPL:\n%s\n%s", a, b)
	}
	var e Element
	if err := json.Unmarshal([]byte(`{"id":"x","type":"texto","text":"antiga"}`), &e); err != nil || e.Locked {
		t.Fatalf("etiqueta antiga sem locked deveria abrir destravada: %v %+v", err, e)
	}
	out, err := json.Marshal(base)
	if err != nil || strings.Contains(string(out), "locked") {
		t.Fatalf("locked falso não deveria ir para o arquivo: %s", out)
	}
}
