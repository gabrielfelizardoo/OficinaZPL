package zpl

import (
	"strings"
	"testing"
)

// Etiqueta no padrão antigo da Zebra (tabela 850, ^FH\\): mostra os acentos, edita com acentos e
// não mexe no que não mudou.
func TestOldCodePageAccents(t *testing.T) {
	raw := "^XA^FO10,10^A0N,30,30^FH\\^FDPre\\87o promocional^FS^FO10,60^A0N,30,30^FH\\^FDa\\87\\C6o^FS^XZ"
	if got := Parse(raw).Labels[0].Title; got != "Preço promocional" {
		t.Fatalf("título: %q", got)
	}
	fs := Fields(raw)
	if fs[0].Text != "Preço promocional" || fs[1].Text != "ação" {
		t.Fatalf("campos: %+v", fs)
	}
	out, err := SetTexts(raw, map[int]string{fs[0].Index: "Promoção", fs[1].Index: fs[1].Text})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "^FDPromo\\87\\C6o^FS") || !strings.Contains(out, "^FDa\\87\\C6o^FS") {
		t.Fatalf("editado: %s", out)
	}
	if _, err := SetTexts(raw, map[int]string{fs[0].Index: "preço €"}); err != ErrNoAccents {
		t.Fatalf("letra que a tabela não tem: %v", err)
	}
	outra := strings.Replace(raw, "^XA", "^XA^CI27", 1)
	if _, err := SetTexts(outra, map[int]string{Fields(outra)[0].Index: "Promoção"}); err != ErrNoAccents {
		t.Fatalf("outra tabela de letras: %v", err)
	}
}
