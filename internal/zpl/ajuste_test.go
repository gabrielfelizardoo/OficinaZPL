package zpl

import (
	"strings"
	"testing"
)

func TestApplySumsFilePositionWithPanel(t *testing.T) {
	// 1 mm para cima = 8 pontos; o arquivo já pede ^LT10 e ^LS-5.
	out := Adjust{UpMM: 1}.Apply("^XA^LT10^LS-5^FO10,10^FDoi^FS^XZ")
	if !strings.Contains(out, "^LT2^LS-5") {
		t.Fatalf("a posição do arquivo deveria somar com a do painel: %s", out)
	}
	if n := strings.Count(out, "^LT"); n != 1 {
		t.Fatalf("^LT deveria aparecer uma vez só, apareceu %d: %s", n, out)
	}
}

func TestApplyPositionLowercaseAndNewline(t *testing.T) {
	out := Adjust{}.Apply("^XA^lt 4\n^ls-2\n^FO10,10^FDoi^FS^XZ")
	up := strings.ToUpper(out)
	if strings.Count(up, "^LT") != 1 || strings.Count(up, "^LS") != 1 {
		t.Fatalf("minúsculas e quebras de linha não podem deixar o comando do arquivo: %s", out)
	}
	if !strings.Contains(out, "^LT4^LS-2") {
		t.Fatalf("o valor do arquivo deveria valer no prefixo: %s", out)
	}
}

func TestApplySpeedDarknessOnlyWhenPanelChooses(t *testing.T) {
	raw := "^XA^PR6,6~SD20^MD10^FO1,1^FDx^FS^XZ"
	keep := Adjust{}.Apply(raw)
	if !strings.Contains(keep, "^PR6,6") || !strings.Contains(keep, "~SD20") || !strings.Contains(keep, "^MD10") {
		t.Fatalf("com o painel em 0, velocidade e densidade do arquivo ficam: %s", keep)
	}
	out := Adjust{Speed: 4, Darkness: 10}.Apply(raw)
	if strings.Contains(out, "^PR6") || strings.Contains(out, "^MD10") {
		t.Fatalf("o painel escolheu: o ^PR e o ^MD do arquivo saem: %s", out)
	}
	if !strings.Contains(out, "^PR4") || strings.Count(out, "~SD") != 1 || !strings.Contains(out, "~SD20") {
		t.Fatalf("velocidade e densidade do painel deveriam entrar uma vez: %s", out)
	}
}

func TestApplyTwoBlocksDoNotDoubleTheShift(t *testing.T) {
	raw := "^XA^LT10^FO1,1^FDa^FS^XZ\n^XA^LT10^FO1,1^FDb^FS^XZ"
	out := Adjust{UpMM: 1}.Apply(raw)
	if n := strings.Count(out, "^LT2"); n != 2 {
		t.Fatalf("cada bloco deveria levar o mesmo deslocamento (2), levou %d: %s", n, out)
	}
	if strings.Contains(out, "^LT8") || strings.Contains(out, "^LT12") {
		t.Fatalf("a conta não pode dobrar: %s", out)
	}
}

func TestPrefixWithZeroAdjustKeepsOldText(t *testing.T) {
	if p := (Adjust{}).Prefix(); p != "^LT0^LS0" {
		t.Fatalf("prefixo sem ajuste mudou: %q", p)
	}
}

func TestShiftJobAddsToEveryPosition(t *testing.T) {
	data := "^XA^LT2^LS-3^FO1,1^FDa^FS^XZ\n^XA^lt2^ls-3^FO1,1^FDb^FS^XZ"
	got := ShiftJob(data, 5, 1)
	if strings.Count(got, "^LT7^LS-2") != 2 {
		t.Fatalf("deslocamento errado: %s", got)
	}
}
