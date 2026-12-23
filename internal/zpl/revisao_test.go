package zpl

import (
	"strings"
	"testing"
)

// Achados da revisão: imagem redefinida, cópias com ^ID no fim e velocidade da etiqueta.

func TestSameRawDifferentGraphicIsNotTheSameLabel(t *testing.T) {
	doc := Parse("~DGR:L.GRF,2,1,FFFF\n^XA^XGR:L.GRF^FS^XZ\n~DGR:L.GRF,2,1,0000\n^XA^XGR:L.GRF^FS^XZ")
	if doc.Labels[0].Group == doc.Labels[1].Group {
		t.Fatal("imagens diferentes com o mesmo nome não são a mesma etiqueta")
	}
	igual := Parse("~DGR:L.GRF,2,1,FFFF\n^XA^XGR:L.GRF^FS^XZ\n^XA^XGR:L.GRF^FS^XZ\nlixo\n^XA^XGR:L.GRF^FS^XZ")
	if igual.Labels[0].Group != igual.Labels[2].Group {
		t.Fatal("a mesma imagem é a mesma etiqueta, mesmo com texto solto no meio")
	}
}

func TestJoinCopiesResendGraphicErasedAtTheEnd(t *testing.T) {
	doc := Parse("~DGR:L.GRF,2,1,FFFF\n^XA^XGR:L.GRF^FS^XZ\n^XA^IDR:L.GRF^FS^XZ")
	job := Join(BuildJob(doc.Labels, JobOptions{}), Adjust{}, 2)
	if n := strings.Count(job, "~DG"); n != 2 {
		t.Fatalf("a 2ª cópia precisa da imagem de novo (~DG %d vezes):\n%s", n, job)
	}
}

func TestSpeedDarknessOfTheLabelNotOfTheSetup(t *testing.T) {
	data := "^XA~TA000^PR4,4~SD15^JUS^XZ\n^XA^LT0^LS0^PR2~SD24^FO1,1^FDa^FS^XZ\n^XA^PR6^FO1,1^FDb^FS^XZ"
	if s, d := SpeedDarknessOf(data); s != 2 || d != 12 {
		t.Fatalf("velocidade %d densidade %d, esperava 2 e 12", s, d)
	}
	if s, d := SpeedDarknessOf("^XA^PR4~SD15^XZ^XA^FO1,1^FDa^FS^XZ"); s != 4 || d != 8 {
		t.Fatalf("só a configuração diz: %d %d", s, d)
	}
}
