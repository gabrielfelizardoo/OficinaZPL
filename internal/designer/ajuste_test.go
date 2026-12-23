package designer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

var letraRe = regexp.MustCompile(`\^A0[NRIB],(\d+),`)

func letra(t *testing.T, raw string) int {
	t.Helper()
	m := letraRe.FindStringSubmatch(raw)
	if m == nil {
		t.Fatalf("sem texto no ZPL: %s", raw)
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// Texto curto fica com a letra escolhida; o comprido diminui e continua em uma linha, nas 4 rotações.
func TestDiminuirLetraAteCaber(t *testing.T) {
	longo := "Caneca de cerâmica azul 350 ml personalizada"
	for _, rot := range []int{0, 90, 180, 270} {
		for _, bloco := range []float64{0, 30} {
			e := Element{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 4, Rotation: rot, BlockMM: bloco, Fit: true, Align: "C", Bold: bloco > 0}
			d := Design{WidthMM: 40, HeightMM: 40, Elements: []Element{e}}
			d.Elements[0].Text = "Caneca"
			raw, _ := Generate(d, Values{})
			if n := letra(t, raw); n != 32 {
				t.Errorf("rotação %d, bloco %g: texto curto deveria manter 32 pontos, veio %d", rot, bloco, n)
			}
			d.Elements[0].Text = longo
			raw, _ = Generate(d, Values{})
			n := letra(t, raw)
			if n >= 32 || n < menorLetra {
				t.Errorf("rotação %d, bloco %g: a letra deveria diminuir, veio %d", rot, bloco, n)
			}
			size := d.UnitSize()
			img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
			if err != nil {
				t.Fatal(err)
			}
			_, _, w, h, _ := render.ContentBox(img)
			if rot%180 != 0 {
				w, h = h, w
			}
			if limite := fitWidthMM(d, d.Elements[0], bloco); w > limite || h > float64(n)*1.3/zpl.DotsPerMM {
				t.Errorf("rotação %d, bloco %g: %.1f x %.1f mm não é uma linha dentro de %.1f mm", rot, bloco, w, h, limite)
			}
		}
	}
}

// Sem a opção, nada muda no ZPL de um texto comprido.
func TestSemDiminuirALetraEAMesma(t *testing.T) {
	d := Design{WidthMM: 40, HeightMM: 20, Elements: []Element{{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 4, Text: strings.Repeat("nome ", 20)}}}
	if raw, _ := Generate(d, Values{}); letra(t, raw) != 32 {
		t.Fatal("a letra não deveria mudar")
	}
}

// A conta por caractere tem de bater com o texto desenhado, em letras pequenas e grandes.
func TestLarguraDoTextoBateComODesenho(t *testing.T) {
	size := zpl.Size{WidthMM: 300, HeightMM: 20, Columns: 1}
	for _, s := range []string{"Caneca de cerâmica azul 350 ml", "WWWW iiii 1234567890", "PÃO DE AÇÚCAR – 50%", "AVATAR To Ty LT"} {
		for _, h := range []int{12, 20, 32, 80} {
			raw := fmt.Sprintf("^XA^CI28^FO0,0^A0N,%d,%d^FH^FD%s^FS^XZ", h, h, zpl.EncodeFH(s))
			img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
			if err != nil {
				t.Fatal(err)
			}
			x, _, w, _, _ := render.ContentBox(img)
			real := (x + w) * zpl.DotsPerMM
			if conta := float64(textWidth(s, h)); conta < real*0.985 || conta > real*1.06+3 {
				t.Errorf("%q com letra %d: a conta deu %.0f pontos e o desenho tem %.0f", s, h, conta, real)
			}
		}
	}
}
